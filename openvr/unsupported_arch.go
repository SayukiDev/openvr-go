//go:build !amd64 && !arm64

package openvr

// The struct layouts and the pointer handling of this package assume a 64-bit
// little-endian target. This declaration makes other targets fail to compile
// with a readable message.
var _ = openvr_supports_only_64_bit_targets_amd64_and_arm64
