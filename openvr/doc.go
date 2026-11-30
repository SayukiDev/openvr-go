// Package openvr provides Go bindings for the OpenVR SDK without cgo.
//
// The bindings call openvr_api.dll / libopenvr_api.so through
// github.com/ebitengine/purego. Every OpenVR interface (IVRSystem,
// IVROverlay, IVRInput, ...) is exposed as a Go type with one method per
// API function. Almost everything is generated from openvr_api.json.
//
// # Conventions
//
// Methods map 1:1 to the C API with a few adaptations:
//
//   - "const char *" parameters and return values are Go strings.
//   - Buffer + size pairs that receive a string are replaced by a string
//     return value; the buffer handling happens inside the wrapper.
//   - Pointer + count pairs are slices.
//   - sizeof parameters that go with a struct pointer (uncbVREvent,
//     unActionDataSize, ...) are filled in automatically.
//   - All other output parameters remain pointers.
//
// Error enums (EVRInitError, EVROverlayError, ...) implement error; use their
// Err method to turn the "none" value into nil.
//
// # Platforms
//
// Windows and Linux on 64-bit architectures (amd64, arm64) are supported.
// Other targets fail to compile.
//
// # Native library
//
// The native library is not bundled. It is searched in this order: the path
// given to [SetLibraryPath], the OPENVR_API_PATH environment variable, the
// directory of the executable, and finally the default search path of the
// operating system.
//
// # Usage
//
//	if err := openvr.Init(openvr.VRApplicationBackground); err != nil {
//		log.Fatal(err)
//	}
//	defer openvr.Shutdown()
//
//	sys := openvr.VRSystem()
//	name := sys.GetStringTrackedDeviceProperty(openvr.TrackedDeviceIndexHmd, openvr.PropModelNumberString, nil)
package openvr

//go:generate go run ../internal/gen -json ../ref/openvr/headers/openvr_api.json -out .
