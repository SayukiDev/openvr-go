//go:build !windows && !linux

package openvr

// This declaration makes unsupported operating systems fail to compile with a
// readable message.
var _ = openvr_supports_only_windows_and_linux
