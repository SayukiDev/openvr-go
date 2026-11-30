package openvr

import "unsafe"

// On Linux VREvent_t and VRControllerState_t are compiled with
// #pragma pack(4) ("mis-packed, preserved for compatibility" according to
// openvr.h). Go cannot express packed structs, so the wrappers copy between
// the naturally aligned Go struct and a packed buffer around each call.
//
// In both structs the only difference is 4 bytes of padding in front of the
// first 8 byte aligned member:
//
//	                      Go / Windows        Linux
//	VREvent_t             12 + pad 4 + 48     12 + 48
//	VRControllerState_t    4 + pad 4 + 56      4 + 56

const (
	goPackedSize     = 64 // size of the Go structs
	nativePackedSize = 60 // size of the pack(4) C structs

	eventHead           = 12 // bytes before VREvent_t.data
	controllerStateHead = 4  // bytes before VRControllerState_t.ulButtonPressed
)

// The size assumptions above are verified at compile time.
var (
	_ [goPackedSize]byte = [unsafe.Sizeof(VREvent{})]byte{}
	_ [goPackedSize]byte = [unsafe.Sizeof(VRControllerState{})]byte{}
)

type packedBuf struct {
	p    unsafe.Pointer // Go struct, nil if the caller passed nil
	head int
	buf  *[nativePackedSize / 4]uint32 // 4 byte aligned packed copy
}

func newPackedBuf(p unsafe.Pointer, head int) packedBuf {
	n := packedBuf{p: p, head: head}
	if p == nil {
		return n
	}
	n.buf = new([nativePackedSize / 4]uint32)
	src := (*[goPackedSize]byte)(p)
	dst := (*[nativePackedSize]byte)(unsafe.Pointer(n.buf))
	copy(dst[:head], src[:head])
	copy(dst[head:], src[head+4:])
	return n
}

func (n packedBuf) ptr() unsafe.Pointer { return unsafe.Pointer(n.buf) }
func (n packedBuf) size() uint32        { return nativePackedSize }

// done copies the packed buffer back into the Go struct.
func (n packedBuf) done() {
	if n.p == nil {
		return
	}
	dst := (*[goPackedSize]byte)(n.p)
	src := (*[nativePackedSize]byte)(unsafe.Pointer(n.buf))
	copy(dst[:n.head], src[:n.head])
	copy(dst[n.head+4:], src[n.head:])
}

type nativeEvent = packedBuf

func toNativeEvent(p *VREvent) nativeEvent { return newPackedBuf(unsafe.Pointer(p), eventHead) }

type nativeControllerState = packedBuf

func toNativeControllerState(p *VRControllerState) nativeControllerState {
	return newPackedBuf(unsafe.Pointer(p), controllerStateHead)
}
