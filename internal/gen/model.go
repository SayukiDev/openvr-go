package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

// API mirrors the structure of openvr_api.json.
type API struct {
	Typedefs []struct {
		Typedef string `json:"typedef"`
		Type    string `json:"type"`
	} `json:"typedefs"`
	Enums []struct {
		Name   string `json:"enumname"`
		Values []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"values"`
	} `json:"enums"`
	Consts []struct {
		Name string `json:"constname"`
		Type string `json:"consttype"`
		Val  string `json:"constval"`
	} `json:"consts"`
	Structs []Struct `json:"structs"`
	Methods []Method `json:"methods"`
}

type Struct struct {
	Name   string  `json:"struct"`
	Fields []Field `json:"fields"`
}

type Field struct {
	Name string `json:"fieldname"`
	Type string `json:"fieldtype"`
}

type Method struct {
	Class  string  `json:"classname"`
	Name   string  `json:"methodname"`
	Return string  `json:"returntype"`
	Params []Param `json:"params"`
}

type Param struct {
	Name           string  `json:"paramname"`
	Type           string  `json:"paramtype"`
	ArrayCount     string  `json:"array_count"`
	OutArrayCount  string  `json:"out_array_count"`
	OutBufferCount string  `json:"out_buffer_count"`
	OutString      *string `json:"out_string"`
}

func loadAPI(path string) *API {
	b, err := os.ReadFile(path)
	if err != nil {
		fatal(err)
	}
	var api API
	if err := json.Unmarshal(b, &api); err != nil {
		fatal(err)
	}
	return &api
}

func fatal(args ...any) {
	fmt.Fprintln(os.Stderr, append([]any{"gen:"}, args...)...)
	os.Exit(1)
}

// ---------------------------------------------------------------------------
// C type parsing

type ctype struct {
	base    string
	ptr     int
	dims    []int
	isConst bool
}

func stripNS(s string) string { return strings.ReplaceAll(s, "vr::", "") }

func parseC(s string) ctype {
	var t ctype
	s = strings.TrimSpace(stripNS(s))
	if i := strings.Index(s, "["); i >= 0 {
		for _, d := range strings.Split(strings.Trim(s[i:], "[]"), "][") {
			n, err := strconv.Atoi(d)
			if err != nil {
				fatal("bad array dimension in", s)
			}
			t.dims = append(t.dims, n)
		}
		s = strings.TrimSpace(s[:i])
	}
	s = strings.TrimSpace(strings.TrimSuffix(s, "const")) // "const char *const"
	for strings.HasSuffix(s, "*") {
		t.ptr++
		s = strings.TrimSpace(strings.TrimSuffix(s, "*"))
	}
	if strings.HasPrefix(s, "const ") {
		t.isConst = true
		s = s[6:]
	}
	for _, p := range []string{"struct ", "enum ", "class ", "union "} {
		s = strings.TrimPrefix(s, p)
	}
	t.base = s
	return t
}

var primitives = map[string]string{
	"bool": "bool", "_Bool": "bool",
	"char": "byte",
	"int":  "int32", "int32_t": "int32",
	"unsigned int": "uint32", "uint32_t": "uint32",
	"int64_t": "int64", "uint64_t": "uint64",
	"short": "int16", "int16_t": "int16",
	"unsigned short": "uint16", "uint16_t": "uint16",
	"unsigned char": "uint8", "uint8_t": "uint8",
	"float": "float32", "double": "float64",
	"vrshared_double": "float64", "vrshared_uint64_t": "uint64",
}

// Types that are only ever used through pointers and that we do not model.
func isOpaque(base string) bool {
	switch base {
	case "void", "VkDevice_T", "VkPhysicalDevice_T", "VkInstance_T", "VkQueue_T",
		"ID3D12Resource", "ID3D12CommandQueue":
		return true
	}
	return strings.HasPrefix(base, "IVR")
}

// ---------------------------------------------------------------------------
// Naming

// Hungarian prefixes used by the OpenVR headers.
var hungarian = map[string]bool{
	"un": true, "ul": true, "n": true, "b": true, "fl": true, "f": true, "e": true,
	"v": true, "m": true, "r": true, "rf": true, "rub": true, "pch": true, "psz": true,
	"pv": true, "p": true, "u": true, "c": true, "rch": true, "pn": true, "pun": true,
	"pe": true, "pb": true, "pf": true, "pfl": true, "ppv": true, "pp": true, "pul": true,
	"ph": true, "h": true, "pmat": true, "cch": true, "uncb": true, "sz": true, "peg": true, "pvr": true,
}

// stripHungarian removes "m_" and a leading Hungarian prefix when the rest
// starts with an upper-case letter.
func stripHungarian(s string) string {
	s = strings.TrimPrefix(s, "m_")
	i := 0
	for i < len(s) && unicode.IsLower(rune(s[i])) {
		i++
	}
	if i > 0 && i < len(s) && unicode.IsUpper(rune(s[i])) && hungarian[s[:i]] {
		return s[i:]
	}
	return s
}

// camel joins underscore separated parts, upper-casing the first letter of each.
func camel(s string) string {
	var sb strings.Builder
	for _, p := range strings.Split(s, "_") {
		if p == "" {
			continue
		}
		sb.WriteString(strings.ToUpper(p[:1]) + p[1:])
	}
	return sb.String()
}

func lowerFirst(s string) string {
	// Lower-case a leading run of capitals ("HMDIndex" -> "hmdIndex", "ID" -> "id").
	r := []rune(s)
	for i := range r {
		if !unicode.IsUpper(r[i]) {
			break
		}
		if i > 0 && i+1 < len(r) && unicode.IsLower(r[i+1]) {
			break
		}
		r[i] = unicode.ToLower(r[i])
	}
	return string(r)
}

// typeName converts a C type name (struct / enum / typedef) into a Go name.
func typeName(c string) string {
	c = stripNS(c)
	if c == "VRControllerState001_t" {
		c = "VRControllerState_t"
	}
	switch {
	case c == "VROverlayView_t":
		// "VROverlayView" is the accessor of the IVROverlayView interface.
		return "VROverlayViewInfo"
	case strings.HasPrefix(c, "VREvent_") && strings.HasSuffix(c, "_t") && c != "VREvent_Data_t" && c != "VREvent_t":
		// VREvent_Mouse_t -> VREventMouseData; "VREventMouse..." names are taken by
		// the EVREventType values (VREvent_ShowUI vs VREvent_ShowUI_t).
		return camel(strings.TrimSuffix(c, "_t")) + "Data"
	}
	c = strings.TrimSuffix(c, "_t")
	return camel(c)
}

var goKeywords = map[string]bool{
	"break": true, "case": true, "chan": true, "const": true, "continue": true, "default": true,
	"defer": true, "else": true, "fallthrough": true, "for": true, "func": true, "go": true,
	"goto": true, "if": true, "import": true, "interface": true, "map": true, "package": true,
	"range": true, "return": true, "select": true, "struct": true, "switch": true, "type": true,
	"var": true,
	// identifiers we would rather not shadow inside generated wrappers
	"error": true, "string": true, "len": true, "cap": true, "bool": true, "unsafe": true,
	"ret": true, "buf": true, "s": true, "n": true, "count": true, "nil": true, "true": true,
	"false": true, "uint32": true, "int32": true, "copy": true, "new": true, "make": true,
}

// fieldNames returns exported Go names for the given C member names.
// Hungarian prefixes are stripped unless that would create duplicates.
func fieldNames(cnames []string) []string {
	out := make([]string, len(cnames))
	seen := map[string]bool{}
	dup := false
	for i, c := range cnames {
		out[i] = camel(stripHungarian(c))
		if seen[out[i]] {
			dup = true
		}
		seen[out[i]] = true
	}
	if dup {
		for i, c := range cnames {
			out[i] = camel(strings.TrimPrefix(c, "m_"))
		}
	}
	return out
}

// paramNames returns unexported Go names for the given C parameter names.
func paramNames(cnames []string) []string {
	out := make([]string, len(cnames))
	seen := map[string]bool{}
	dup := false
	for i, c := range cnames {
		n := lowerFirst(camel(stripHungarian(c)))
		if n == "error" {
			n = "err"
		}
		if goKeywords[n] {
			n = lowerFirst(camel(c))
		}
		if goKeywords[n] {
			n += "_"
		}
		out[i] = n
		if seen[n] {
			dup = true
		}
		seen[n] = true
	}
	if dup {
		for i, c := range cnames {
			out[i] = lowerFirst(camel(c))
			if goKeywords[out[i]] {
				out[i] += "_"
			}
		}
	}
	return out
}
