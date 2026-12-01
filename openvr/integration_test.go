package openvr

import (
	"errors"
	"os"
	"testing"
	"unsafe"
)

// The integration tests talk to a real OpenVR runtime. They run only when
// OPENVR_API_PATH points to the native library, e.g.
//
//	OPENVR_API_PATH=../ref/openvr/bin/win64/openvr_api.dll go test ./openvr

func needRuntime(t *testing.T) {
	t.Helper()
	if os.Getenv(EnvLibraryPath) == "" {
		t.Skip(EnvLibraryPath + " not set")
	}
	if err := Load(); err != nil {
		t.Fatal(err)
	}
	if !IsRuntimeInstalled() {
		t.Skip("OpenVR runtime not installed")
	}
}

// TestUtility uses VRApplication_Utility, which does not need an HMD, to
// exercise the function tables. On Linux the runtime starts a headless
// vrserver (no vrmonitor, no compositor) for it, which exits by itself a few
// seconds after Shutdown.
func TestUtility(t *testing.T) {
	needRuntime(t)
	if p, err := RuntimePath(); err != nil || p == "" {
		t.Fatalf("RuntimePath = %q, %v", p, err)
	}

	if err := Init(VRApplicationUtility); err != nil {
		t.Fatal(err)
	}
	defer Shutdown()

	if !IsInterfaceVersionValid(IVRSettingsVersion) {
		t.Fatal("IVRSettings version not supported by the runtime")
	}

	settings := VRSettings()
	if settings == nil {
		t.Fatal("VRSettings() = nil")
	}
	if settings != VRSettings() {
		t.Error("VRSettings() is not cached")
	}
	// const char * return value.
	if s := settings.GetSettingsErrorNameFromEnum(VRSettingsErrorUnsetSettingHasNoDefault); s == "" {
		t.Error("GetSettingsErrorNameFromEnum returned an empty string")
	} else {
		t.Log("settings error name:", s)
	}
	// Write and read back every value kind: bool, int32, float32 and string
	// arguments / return values, plus error out parameters.
	const section, key = "openvr-go.test", "value"
	var serr EVRSettingsError
	defer settings.RemoveSection(section, &serr)

	settings.SetInt32(section, key+"Int", -123456, &serr)
	if serr != VRSettingsErrorNone {
		t.Fatal("SetInt32:", serr)
	}
	if v := settings.GetInt32(section, key+"Int", &serr); v != -123456 || serr != VRSettingsErrorNone {
		t.Errorf("GetInt32 = %d, %v", v, serr)
	}
	settings.SetFloat(section, key+"Float", 1.5, &serr)
	if v := settings.GetFloat(section, key+"Float", &serr); v != 1.5 || serr != VRSettingsErrorNone {
		t.Errorf("GetFloat = %v, %v", v, serr)
	}
	settings.SetBool(section, key+"Bool", true, &serr)
	if v := settings.GetBool(section, key+"Bool", &serr); !v || serr != VRSettingsErrorNone {
		t.Errorf("GetBool = %v, %v", v, serr)
	}
	const text = "héllo, OpenVR ✓"
	settings.SetString(section, key+"String", text, &serr)
	if v := settings.GetString(section, key+"String", &serr); v != text || serr != VRSettingsErrorNone {
		t.Errorf("GetString = %q, %v", v, serr)
	}
	// Error reporting through the out parameter, and the error interface.
	settings.GetInt32(section, "doesNotExist", &serr)
	if serr == VRSettingsErrorNone {
		t.Error("reading a missing key reported no error")
	}
	if err := serr.Err(); err == nil || !errors.Is(err, serr) {
		t.Errorf("Err() = %v", err)
	}
	if VRSettingsErrorNone.Err() != nil {
		t.Error("Err() of the success value must be nil")
	}

	// Strings returned through buffers, with and without a reported length.
	apps := VRApplications()
	if apps == nil {
		t.Fatal("VRApplications() = nil")
	}
	n := apps.GetApplicationCount()
	t.Logf("%d applications registered", n)
	for i := uint32(0); i < n && i < 3; i++ {
		appKey, aerr := apps.GetApplicationKeyByIndex(i)
		if aerr != VRApplicationErrorNone || appKey == "" {
			t.Errorf("GetApplicationKeyByIndex(%d) = %q, %v", i, appKey, aerr)
			continue
		}
		name := apps.GetApplicationPropertyString(appKey, VRApplicationPropertyNameString, &aerr)
		t.Logf("  %s: %q installed=%v (%v)", appKey, name, apps.IsApplicationInstalled(appKey), aerr)
	}
	if s := apps.GetApplicationsErrorNameFromEnum(VRApplicationErrorUnknownApplication); s == "" {
		t.Error("GetApplicationsErrorNameFromEnum returned an empty string")
	}
}

// TestInitError checks the error returned when no runtime connection can be made.
func TestInitError(t *testing.T) {
	needRuntime(t)
	// The error is not always Init_NoServerForBackgroundApp: the vrserver
	// started by TestUtility may still be alive and report a driver error.
	err := Init(VRApplicationBackground)
	if err == nil {
		// SteamVR is running; nothing to check here.
		Shutdown()
		t.Skip("SteamVR is running")
	}
	var ie *InitError
	if !errors.As(err, &ie) || ie.Code == VRInitErrorNone || ie.Symbol == "" {
		t.Fatalf("unexpected error %#v", err)
	}
	if !errors.Is(err, ie.Code) {
		t.Error("errors.Is does not match the error code")
	}
	t.Log(err)
	if VRSystem() != nil {
		t.Error("VRSystem() must be nil without a runtime connection")
	}
}

// TestSystem needs a running SteamVR and exercises struct and float returns.
func TestSystem(t *testing.T) {
	needRuntime(t)
	if err := Init(VRApplicationBackground); err != nil {
		t.Skip("SteamVR not running or no HMD:", err)
	}
	defer Shutdown()
	sys := VRSystem()
	if sys == nil {
		t.Fatal("VRSystem() = nil")
	}
	t.Log("runtime version:", sys.GetRuntimeVersion())
	var w, h uint32
	sys.GetRecommendedRenderTargetSize(&w, &h)
	if w == 0 || h == 0 {
		t.Errorf("render target size %dx%d", w, h)
	}
	p := sys.GetProjectionMatrix(EyeLeft, 0.1, 100)
	if p.M[3][2] != -1 || p.M[0][0] == 0 {
		t.Errorf("unexpected projection matrix %v", p.M)
	}
	poses := make([]TrackedDevicePose, MaxTrackedDeviceCount)
	sys.GetDeviceToAbsoluteTrackingPose(TrackingUniverseStanding, 0, poses)
	var perr ETrackedPropertyError
	model := sys.GetStringTrackedDeviceProperty(TrackedDeviceIndexHmd, PropModelNumberString, &perr)
	t.Logf("HMD model %q (%v), connected=%v", model, perr, poses[0].DeviceIsConnected)
	var ev VREvent
	for i := 0; i < 16 && sys.PollNextEvent(&ev); i++ {
		t.Logf("event %s", sys.GetEventTypeNameFromEnum(EVREventType(ev.EventType)))
	}
}

// TestOverlay needs a running SteamVR. It creates an overlay without showing
// it and exercises float arguments, structs passed by value and by pointer.
func TestOverlay(t *testing.T) {
	needRuntime(t)
	if err := Init(VRApplicationBackground); err != nil {
		t.Skip("SteamVR not running or no HMD:", err)
	}
	defer Shutdown()
	overlay := VROverlay()
	if overlay == nil {
		t.Fatal("VROverlay() = nil")
	}
	const key = "openvr-go.test.overlay"
	var h VROverlayHandle
	if err := overlay.CreateOverlay(key, "openvr-go test", &h).Err(); err != nil {
		t.Fatal("CreateOverlay:", err)
	}
	defer overlay.DestroyOverlay(h)

	var oerr EVROverlayError
	if k := overlay.GetOverlayKey(h, &oerr); k != key || oerr != VROverlayErrorNone {
		t.Errorf("GetOverlayKey = %q, %v", k, oerr)
	}
	if n := overlay.GetOverlayName(h, &oerr); n != "openvr-go test" {
		t.Errorf("GetOverlayName = %q, %v", n, oerr)
	}
	var found VROverlayHandle
	if err := overlay.FindOverlay(key, &found).Err(); err != nil || found != h {
		t.Errorf("FindOverlay = %#x, %v; want %#x", found, err, h)
	}
	if e := overlay.FindOverlay("openvr-go.test.missing", &found); e != VROverlayErrorUnknownOverlay {
		t.Errorf("FindOverlay(missing) = %v", e)
	}

	// uint64 + float arguments, float out parameters.
	if err := overlay.SetOverlayWidthInMeters(h, 0.75).Err(); err != nil {
		t.Fatal(err)
	}
	var width float32
	overlay.GetOverlayWidthInMeters(h, &width)
	if width != 0.75 {
		t.Errorf("width = %v", width)
	}
	if err := overlay.SetOverlayColor(h, 0.25, 0.5, 0.75).Err(); err != nil {
		t.Fatal(err)
	}
	var r, g, b float32
	overlay.GetOverlayColor(h, &r, &g, &b)
	if r != 0.25 || g != 0.5 || b != 0.75 {
		t.Errorf("color = %v %v %v", r, g, b)
	}

	// Struct by pointer in both directions.
	want := HmdMatrix34{M: [3][4]float32{{1, 0, 0, 0.5}, {0, 1, 0, 1.25}, {0, 0, 1, -2}}}
	if err := overlay.SetOverlayTransformAbsolute(h, TrackingUniverseStanding, &want).Err(); err != nil {
		t.Fatal(err)
	}
	var origin ETrackingUniverseOrigin
	var got HmdMatrix34
	if err := overlay.GetOverlayTransformAbsolute(h, &origin, &got).Err(); err != nil {
		t.Fatal(err)
	}
	if got != want || origin != TrackingUniverseStanding {
		t.Errorf("transform = %v (origin %v), want %v", got, origin, want)
	}

	// Texture data from a Go buffer.
	const size = 16
	pixels := make([]byte, size*size*4)
	for i := range pixels {
		pixels[i] = 0xff
	}
	if err := overlay.SetOverlayRaw(h, unsafe.Pointer(&pixels[0]), size, size, 4).Err(); err != nil {
		t.Fatal("SetOverlayRaw:", err)
	}
	// A struct passed by value (HmdVector2_t). What the runtime answers for an
	// overlay that is not shown is not specified, so the result is only logged;
	// the calling convention itself is covered by TestABI.
	var at HmdMatrix34
	e := overlay.GetTransformForOverlayCoordinates(h, TrackingUniverseStanding, HmdVector2{V: [2]float32{0.5, 0.5}}, &at)
	t.Logf("GetTransformForOverlayCoordinates: %v %v", e, at.M)
	// A 16 byte struct returned by value (HmdColor_t) and a float return value.
	if comp := VRCompositor(); comp != nil {
		c := comp.GetCurrentFadeColor(false)
		t.Logf("fade color %+v, grid alpha %v", c, comp.GetCurrentGridAlpha())
	}
}
