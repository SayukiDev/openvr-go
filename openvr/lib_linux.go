package openvr

import "github.com/ebitengine/purego"

const libraryName = "libopenvr_api.so"

func openLibrary(path string) (uintptr, error) {
	return purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
}

func closeLibrary(handle uintptr) { _ = purego.Dlclose(handle) }

func findSymbol(handle uintptr, name string) (uintptr, error) {
	return purego.Dlsym(handle, name)
}
