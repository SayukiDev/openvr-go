package openvr

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
)

// TestABI compiles testdata/abi.c with the system C compiler (the test is
// skipped when there is none) and calls it with the same Go types the
// generated bindings use. It verifies that structs and floats passed and
// returned by value follow the platform calling convention.
func TestABI(t *testing.T) {
	cc, err := exec.LookPath("gcc")
	if err != nil {
		if cc, err = exec.LookPath("cc"); err != nil {
			t.Skip("no C compiler found")
		}
	}
	name := "libabitest.so"
	if runtime.GOOS == "windows" {
		name = "abitest.dll"
	}
	out := filepath.Join(t.TempDir(), name)
	if b, err := exec.Command(cc, "-shared", "-fPIC", "-O1", "-o", out, filepath.Join("testdata", "abi.c")).CombinedOutput(); err != nil {
		t.Skipf("cannot build helper library: %v\n%s", err, b)
	}
	h, err := openLibrary(out)
	if err != nil {
		t.Fatal(err)
	}
	defer closeLibrary(h) // otherwise the file cannot be removed on Windows
	bind := func(fn any, sym string) {
		t.Helper()
		addr, err := findSymbol(h, sym)
		if err != nil {
			t.Fatal(sym, err)
		}
		purego.RegisterFunc(fn, addr)
	}

	var (
		vec2     func(handle VROverlayHandle, origin ETrackingUniverseOrigin, coords HmdVector2, out *HmdMatrix34) EVROverlayError
		color    func(c HmdColor) float32
		rect     func(handle VROverlayHandle, r HmdRect2) float32
		ret34    func(eye EVREye) abiHmdMatrix34
		ret44    func(eye EVREye, nearZ, farZ float32) abiHmdMatrix44
		retColor func(background bool) HmdColor
		retMesh  func(eye EVREye, typ EHiddenAreaMeshType) HiddenAreaMesh
		floats   func(seconds, r, g, b, a float32, background bool) float32
		mixed    func(action VRActionHandle, start, duration, freq, amplitude float32, device VRInputValueHandle) float64
		boolFn   func(in bool, out *bool) bool
		str      func(which int32) string
		strLen   func(s string) uint32
		many     func(a uint64, b uint32, c unsafe.Pointer, d, e, f, g, h uint32, i unsafe.Pointer, j, k *uint32) uint32
	)
	bind(&vec2, "abi_vec2")
	bind(&color, "abi_color")
	bind(&rect, "abi_rect")
	bind(&ret34, "abi_ret34")
	bind(&ret44, "abi_ret44")
	bind(&retColor, "abi_retcolor")
	bind(&retMesh, "abi_retmesh")
	bind(&floats, "abi_floats")
	bind(&mixed, "abi_mixed")
	bind(&boolFn, "abi_bool")
	bind(&str, "abi_str")
	bind(&strLen, "abi_strlen")
	bind(&many, "abi_many")

	var m HmdMatrix34
	if r := vec2(3, 2, HmdVector2{V: [2]float32{0.25, 0.75}}, &m); r != 7 || m.M[0] != [4]float32{0.25, 0.75, 3, 2} {
		t.Errorf("vec2 = %d, %v", r, m.M[0])
	}
	if r := color(HmdColor{R: 1, G: 2, B: 3, A: 4}); r != 1+4+12+32 {
		t.Errorf("color = %v", r)
	}
	if r := rect(100, HmdRect2{TopLeft: HmdVector2{V: [2]float32{1, 2}}, BottomRight: HmdVector2{V: [2]float32{3, 4}}}); r != 1+4+12+32+100 {
		t.Errorf("rect = %v", r)
	}
	r34 := ret34(1)
	m34 := *(*HmdMatrix34)(unsafe.Pointer(&r34))
	for i := 0; i < 12; i++ {
		if m34.M[i/4][i%4] != float32(100+i) {
			t.Errorf("ret34 = %v", m34.M)
			break
		}
	}
	r44 := ret44(2, 0.5, 1000)
	m44 := *(*HmdMatrix44)(unsafe.Pointer(&r44))
	for i := 0; i < 16; i++ {
		if m44.M[i/4][i%4] != float32(200+i)+0.5+1000 {
			t.Errorf("ret44 = %v", m44.M)
			break
		}
	}
	if c := retColor(true); c != (HmdColor{R: 0.25, G: 0.5, B: 0.75, A: 1}) {
		t.Errorf("retColor(true) = %+v", c)
	}
	if c := retColor(false); c.A != 2 {
		t.Errorf("retColor(false) = %+v", c)
	}
	mesh := retMesh(1, 2)
	if mesh.TriangleCount != 12 || mesh.VertexData == nil {
		t.Errorf("retMesh = %+v", mesh)
	} else if v := unsafe.Slice(mesh.VertexData, 3); v[2].V != [2]float32{5, 6} {
		t.Errorf("retMesh vertices = %v", v)
	}
	if r := floats(1, 2, 3, 4, 5, true); r != 1+4+12+32+80+32 {
		t.Errorf("floats = %v", r)
	}
	if r := mixed(1000, 1, 2, 3, 4, 10); r != 1000+1+4+12+32+160 {
		t.Errorf("mixed = %v", r)
	}
	var b bool
	if r := boolFn(true, &b); !r || b {
		t.Errorf("boolFn(true) = %v, out %v", r, b)
	}
	if r := boolFn(false, &b); r || !b {
		t.Errorf("boolFn(false) = %v, out %v", r, b)
	}

	// const char * return values, including NULL, and string arguments.
	if got := str(1); got != "VRInitError_None" {
		t.Errorf("str(1) = %q", got)
	}
	if got := str(0); got != "" {
		t.Errorf("str(0) (NULL) = %q", got)
	}
	if n := strLen("héllo"); n != 6 {
		t.Errorf("strLen = %d", n)
	}
	if n := strLen(""); n != 0 {
		t.Errorf("strLen(\"\") = %d", n)
	}

	// 11 arguments: most of them are passed on the stack.
	var x, j, k uint32 = 5, 0, 0
	if r := many(1, 2, unsafe.Pointer(&x), 3, 4, 5, 6, 7, unsafe.Pointer(&x), &j, &k); r != 1+2+5+3+4+5+6+7+5 || j != 10 || k != 11 {
		t.Errorf("many = %d, out %d %d", r, j, k)
	}
}
