package openvr

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// EnvLibraryPath is the environment variable that may hold the path of the
// OpenVR API library.
const EnvLibraryPath = "OPENVR_API_PATH"

// Global entry points exported by openvr_api.
var api struct {
	initInternal2          func(peError *EVRInitError, eType EVRApplicationType, pStartupInfo *byte) uint32
	shutdownInternal       func()
	isHmdPresent           func() bool
	isRuntimeInstalled     func() bool
	getRuntimePath         func(pchPathBuffer *byte, unBufferSize uint32, punRequiredBufferSize *uint32) bool
	getGenericInterface    func(pchInterfaceVersion string, peError *EVRInitError) unsafe.Pointer
	isInterfaceVersionOK   func(pchInterfaceVersion string) bool
	getInitToken           func() uint32
	initErrorAsSymbol      func(e EVRInitError) string
	initErrorAsDescription func(e EVRInitError) string
}

var lib struct {
	mu     sync.Mutex
	path   string // set by SetLibraryPath
	loaded bool
	from   string
	err    error
}

// SetLibraryPath sets the path of openvr_api.dll / libopenvr_api.so. It must
// be called before any other function of this package; once the library has
// been loaded it returns an error.
func SetLibraryPath(path string) error {
	lib.mu.Lock()
	defer lib.mu.Unlock()
	if lib.loaded {
		return errors.New("openvr: library already loaded from " + lib.from)
	}
	lib.path = path
	lib.err = nil
	return nil
}

// LibraryPath loads the native library if necessary and reports the path it
// was loaded from.
func LibraryPath() (string, error) {
	if err := Load(); err != nil {
		return "", err
	}
	return lib.from, nil
}

// Load loads the native library. It is called implicitly by every other
// function, so calling it is only needed to detect a missing library early.
func Load() error {
	lib.mu.Lock()
	defer lib.mu.Unlock()
	if lib.loaded || lib.err != nil {
		return lib.err
	}
	lib.err = load()
	lib.loaded = lib.err == nil
	return lib.err
}

func candidates() []string {
	var c []string
	if lib.path != "" {
		return []string{lib.path}
	}
	if p := os.Getenv(EnvLibraryPath); p != "" {
		return []string{p}
	}
	if exe, err := os.Executable(); err == nil {
		c = append(c, filepath.Join(filepath.Dir(exe), libraryName))
	}
	return append(c, libraryName)
}

func load() error {
	var handle uintptr
	var errs []error
	for _, p := range candidates() {
		if filepath.IsAbs(p) || p != libraryName {
			if _, err := os.Stat(p); err != nil {
				errs = append(errs, err)
				continue
			}
		}
		h, err := openLibrary(p)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p, err))
			continue
		}
		handle, lib.from = h, p
		break
	}
	if handle == 0 {
		return fmt.Errorf("openvr: cannot load %s (use SetLibraryPath or %s): %w", libraryName, EnvLibraryPath, errors.Join(errs...))
	}

	syms := []struct {
		fn   any
		name string
	}{
		{&api.initInternal2, "VR_InitInternal2"},
		{&api.shutdownInternal, "VR_ShutdownInternal"},
		{&api.isHmdPresent, "VR_IsHmdPresent"},
		{&api.isRuntimeInstalled, "VR_IsRuntimeInstalled"},
		{&api.getRuntimePath, "VR_GetRuntimePath"},
		{&api.getGenericInterface, "VR_GetGenericInterface"},
		{&api.isInterfaceVersionOK, "VR_IsInterfaceVersionValid"},
		{&api.getInitToken, "VR_GetInitToken"},
		{&api.initErrorAsSymbol, "VR_GetVRInitErrorAsSymbol"},
		{&api.initErrorAsDescription, "VR_GetVRInitErrorAsEnglishDescription"},
	}
	// Resolve everything before binding anything, so that a library with a
	// missing symbol leaves no half initialized state behind.
	addrs := make([]uintptr, len(syms))
	for i, s := range syms {
		addr, err := findSymbol(handle, s.name)
		if err != nil {
			from := lib.from
			closeLibrary(handle)
			lib.from = ""
			return fmt.Errorf("openvr: %s: symbol %s not found: %w", from, s.name, err)
		}
		addrs[i] = addr
	}
	for i, s := range syms {
		purego.RegisterFunc(s.fn, addrs[i])
	}
	return nil
}

// InitError is returned by [Init] and [FnTable]. It carries the OpenVR error
// code together with the description reported by the runtime.
type InitError struct {
	Code        EVRInitError
	Symbol      string // e.g. "VRInitError_Init_HmdNotFound"
	Description string // English description
}

func (e *InitError) Error() string {
	return fmt.Sprintf("openvr: %s: %s", e.Symbol, e.Description)
}

// Unwrap returns the underlying EVRInitError so that errors.Is / errors.As work.
func (e *InitError) Unwrap() error { return e.Code }

func newInitError(code EVRInitError) error {
	return &InitError{Code: code, Symbol: api.initErrorAsSymbol(code), Description: api.initErrorAsDescription(code)}
}

// Init connects to the VR runtime as the given kind of application. It is the
// equivalent of vr::VR_Init. Call [Shutdown] when done.
func Init(appType EVRApplicationType) error {
	return InitWithStartupInfo(appType, "")
}

// InitWithStartupInfo is like [Init] but also passes a startup info string
// (a JSON document, see vr::VR_Init) to the runtime.
func InitWithStartupInfo(appType EVRApplicationType, startupInfo string) error {
	if err := Load(); err != nil {
		return err
	}
	var info *byte
	if startupInfo != "" {
		info = BytePtrFromString(startupInfo)
	}
	var code EVRInitError
	api.initInternal2(&code, appType, info)
	if code != VRInitErrorNone {
		return newInitError(code)
	}
	if !api.isInterfaceVersionOK(IVRSystemVersion) {
		api.shutdownInternal()
		return newInitError(VRInitErrorInitInterfaceNotFound)
	}
	return nil
}

// Shutdown disconnects from the VR runtime. All interface objects obtained
// before become invalid. It does nothing if the native library has not been
// loaded.
func Shutdown() {
	lib.mu.Lock()
	loaded := lib.loaded
	lib.mu.Unlock()
	if !loaded {
		return
	}
	ctx.mu.Lock()
	defer ctx.mu.Unlock()
	api.shutdownInternal()
	ctx.clear()
}

// IsHmdPresent reports whether an HMD appears to be attached. It is a quick
// check that works without calling [Init]. It returns false if the native
// library cannot be loaded.
func IsHmdPresent() bool {
	return Load() == nil && api.isHmdPresent()
}

// IsRuntimeInstalled reports whether the OpenVR runtime (SteamVR) is
// installed. It works without calling [Init].
func IsRuntimeInstalled() bool {
	return Load() == nil && api.isRuntimeInstalled()
}

// RuntimePath returns the installation directory of the OpenVR runtime.
func RuntimePath() (string, error) {
	if err := Load(); err != nil {
		return "", err
	}
	buf := make([]byte, 1024)
	var required uint32
	ok := api.getRuntimePath(&buf[0], uint32(len(buf)), &required)
	if !ok && int(required) > len(buf) {
		buf = make([]byte, required)
		ok = api.getRuntimePath(&buf[0], uint32(len(buf)), &required)
	}
	if !ok {
		return "", errors.New("openvr: runtime path not found")
	}
	return bytesToString(buf), nil
}

// IsInterfaceVersionValid reports whether the runtime supports the given
// interface version, e.g. [IVRSystemVersion].
func IsInterfaceVersionValid(version string) bool {
	return Load() == nil && api.isInterfaceVersionOK(version)
}

// FnTable returns the C function table of the interface with the given
// version string (e.g. [IVROverlayVersion]). Most programs use the typed
// accessors such as [VRSystem] instead.
func FnTable(version string) (unsafe.Pointer, error) {
	if err := Load(); err != nil {
		return nil, err
	}
	var code EVRInitError
	p := api.getGenericInterface("FnTable:"+version, &code)
	if code != VRInitErrorNone {
		return nil, newInitError(code)
	}
	if p == nil {
		return nil, newInitError(VRInitErrorInitInterfaceNotFound)
	}
	return p, nil
}

// checkToken drops cached interfaces when the runtime connection changed
// (Shutdown followed by another Init). Called with c.mu held.
func (c *vrContext) checkToken() {
	if Load() != nil {
		return
	}
	if t := api.getInitToken(); t != c.token {
		c.clear()
		c.token = t
	}
}
