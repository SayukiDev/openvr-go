package main

import (
	"reflect"
	"testing"
)

func TestParseC(t *testing.T) {
	tests := []struct {
		in   string
		want ctype
	}{
		{"uint32_t", ctype{base: "uint32_t"}},
		{"vr::TrackedDeviceIndex_t", ctype{base: "TrackedDeviceIndex_t"}},
		{"const char *", ctype{base: "char", ptr: 1, isConst: true}},
		{"const char *const", ctype{base: "char", ptr: 1, isConst: true}},
		{"char *", ctype{base: "char", ptr: 1}},
		{"void **", ctype{base: "void", ptr: 2}},
		{"const void **", ctype{base: "void", ptr: 2, isConst: true}},
		{"struct vr::HmdMatrix34_t", ctype{base: "HmdMatrix34_t"}},
		{"const struct vr::VREvent_t *", ctype{base: "VREvent_t", ptr: 1, isConst: true}},
		{"const vr::VRControllerState_t *", ctype{base: "VRControllerState_t", ptr: 1, isConst: true}},
		{"struct vr::RenderModel_t **", ctype{base: "RenderModel_t", ptr: 2}},
		{"enum vr::ETextureType", ctype{base: "ETextureType"}},
		{"class vr::IVRSettings *", ctype{base: "IVRSettings", ptr: 1}},
		{"float [3][4]", ctype{base: "float", dims: []int{3, 4}}},
		{"char [128]", ctype{base: "char", dims: []int{128}}},
		{"struct vr::HmdVector3_t [4]", ctype{base: "HmdVector3_t", dims: []int{4}}},
		{"union VREvent_Data_t", ctype{base: "VREvent_Data_t"}},
	}
	for _, tt := range tests {
		if got := parseC(tt.in); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("parseC(%q) = %+v, want %+v", tt.in, got, tt.want)
		}
	}
}

func TestStripHungarian(t *testing.T) {
	tests := map[string]string{
		"unPacketNum":       "PacketNum",
		"ulButtonPressed":   "ButtonPressed",
		"bPoseIsValid":      "PoseIsValid",
		"m_nSize":           "Size",
		"m_flTotalRenderMs": "TotalRenderMs",
		"pchValue":          "Value",
		"rAxis":             "Axis",
		"m_Rectangle":       "Rectangle",
		// Not Hungarian: the lower-case run is a word, or nothing follows it.
		"eventType":   "eventType",
		"deltaX":      "deltaX",
		"handle":      "handle",
		"x":           "x",
		"overlayName": "overlayName",
	}
	for in, want := range tests {
		if got := stripHungarian(in); got != want {
			t.Errorf("stripHungarian(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTypeName(t *testing.T) {
	tests := map[string]string{
		"vr::TrackedDevicePose_t":                   "TrackedDevicePose",
		"Compositor_FrameTiming":                    "CompositorFrameTiming",
		"VRControllerState001_t":                    "VRControllerState",
		"VRControllerState_t":                       "VRControllerState",
		"glSharedTextureHandle_t":                   "GlSharedTextureHandle",
		"EVRInitError":                              "EVRInitError",
		"HeadsetViewMode_t":                         "HeadsetViewMode",
		"RenderModel_TextureMap_t":                  "RenderModelTextureMap",
		"VREvent_t":                                 "VREvent",
		"VREvent_Data_t":                            "VREventData",
		"VREvent_Mouse_t":                           "VREventMouseData",
		"VREvent_ShowUI_t":                          "VREventShowUIData",
		"VROverlayView_t":                           "VROverlayViewInfo",
		"VROverlayIntersectionMaskPrimitive_Data_t": "VROverlayIntersectionMaskPrimitiveData",
	}
	for in, want := range tests {
		if got := typeName(in); got != want {
			t.Errorf("typeName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestConstAndEnumValueNames(t *testing.T) {
	consts := map[string]string{
		"k_unMaxTrackedDeviceCount":  "MaxTrackedDeviceCount",
		"k_unTrackedDeviceIndex_Hmd": "TrackedDeviceIndexHmd",
		"k_nSteamVRVersionMajor":     "SteamVRVersionMajor",
		"k_pch_SteamVR_Section":      "SteamVRSection",
		"k_ulOverlayHandleInvalid":   "OverlayHandleInvalid",
		"IVRSystem_Version":          "IVRSystemVersion",
		"MaxDmabufPlaneCount":        "MaxDmabufPlaneCount",
	}
	for in, want := range consts {
		if got := constName(in); got != want {
			t.Errorf("constName(%q) = %q, want %q", in, got, want)
		}
	}
	values := map[string]string{
		"Eye_Left":                      "EyeLeft",
		"Prop_ModelNumber_String":       "PropModelNumberString",
		"VRInitError_Init_HmdNotFound":  "VRInitErrorInitHmdNotFound",
		"k_EButton_System":              "ButtonSystem",
		"k_eControllerAxis_TrackPad":    "ControllerAxisTrackPad",
		"k_EGamepadTextInputModeNormal": "GamepadTextInputModeNormal",
	}
	for in, want := range values {
		if got := enumValueName(in); got != want {
			t.Errorf("enumValueName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFieldNames(t *testing.T) {
	tests := []struct{ in, want []string }{
		{[]string{"unPacketNum", "ulButtonPressed", "rAxis"}, []string{"PacketNum", "ButtonPressed", "Axis"}},
		{[]string{"m_nSize", "m_flSystemTimeInSeconds", "m_HmdPose"}, []string{"Size", "SystemTimeInSeconds", "HmdPose"}},
		{[]string{"eventType", "trackedDeviceIndex", "data"}, []string{"EventType", "TrackedDeviceIndex", "Data"}},
		{[]string{"m_nPreviousUniverse_deprecated"}, []string{"PreviousUniverseDeprecated"}},
		// Stripping would make uMin/vMin collide, so the whole struct keeps its prefixes.
		{[]string{"uMin", "vMin", "uMax", "vMax"}, []string{"UMin", "VMin", "UMax", "VMax"}},
		{[]string{"ulPath", "pszPath", "pvBuffer"}, []string{"UlPath", "PszPath", "PvBuffer"}},
	}
	for _, tt := range tests {
		if got := fieldNames(tt.in); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("fieldNames(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestParamNames(t *testing.T) {
	tests := []struct{ in, want []string }{
		{[]string{"unDeviceIndex", "prop", "pError"}, []string{"deviceIndex", "prop", "err"}},
		{[]string{"peError"}, []string{"err"}},
		{[]string{"eEye", "eType"}, []string{"eye", "eType"}}, // "type" is a keyword
		{[]string{"pchBuffer", "unBufferSize"}, []string{"buffer", "bufferSize"}},
		{[]string{"ulOverlayHandle", "pmatTransform"}, []string{"overlayHandle", "transform"}},
		{[]string{"nCount"}, []string{"nCount"}}, // "count" is used by generated code
		// A collision after stripping keeps the prefixes for every parameter.
		{[]string{"pnWidth", "unWidth"}, []string{"pnWidth", "unWidth"}},
	}
	for _, tt := range tests {
		if got := paramNames(tt.in); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("paramNames(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestLowerFirst(t *testing.T) {
	tests := map[string]string{
		"DeviceIndex": "deviceIndex",
		"HMDIndex":    "hmdIndex",
		"ID":          "id",
		"X":           "x",
		"already":     "already",
	}
	for in, want := range tests {
		if got := lowerFirst(in); got != want {
			t.Errorf("lowerFirst(%q) = %q, want %q", in, got, want)
		}
	}
}
