package openvr

import "github.com/ebitengine/purego"

const libraryName = "libopenvr_api.so"

// RTLD_LOCAL keeps the symbols of libopenvr_api.so (it exports parts of a
// statically linked C++ runtime) out of the global namespace. The library
// loads vrclient.so with RTLD_LOCAL itself and vrclient.so imports nothing
// from it, so nothing depends on global visibility.
func openLibrary(path string) (uintptr, error) {
	return purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_LOCAL)
}

func closeLibrary(handle uintptr) { _ = purego.Dlclose(handle) }

func findSymbol(handle uintptr, name string) (uintptr, error) {
	return purego.Dlsym(handle, name)
}
