//go:build !linux

package openvr

import "unsafe"

// On Windows VREvent_t and VRControllerState_t use natural alignment, which is
// exactly the layout of the Go structs, so they are passed through unchanged.

type nativeEvent struct{ p *VREvent }

func toNativeEvent(p *VREvent) nativeEvent { return nativeEvent{p} }
func (n nativeEvent) ptr() unsafe.Pointer  { return unsafe.Pointer(n.p) }
func (n nativeEvent) size() uint32         { return uint32(unsafe.Sizeof(VREvent{})) }
func (n nativeEvent) done()                {}

type nativeControllerState struct{ p *VRControllerState }

func toNativeControllerState(p *VRControllerState) nativeControllerState {
	return nativeControllerState{p}
}
func (n nativeControllerState) ptr() unsafe.Pointer { return unsafe.Pointer(n.p) }
func (n nativeControllerState) size() uint32        { return uint32(unsafe.Sizeof(VRControllerState{})) }
func (n nativeControllerState) done()               {}
