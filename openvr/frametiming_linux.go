package openvr

import "unsafe"

// CompositorFrameTimingSize is sizeof( Compositor_FrameTiming ) as seen by the
// runtime. Store it in CompositorFrameTiming.Size before calling
// IVRCompositor.GetFrameTiming or GetFrameTimings.
//
// On Linux the struct is compiled with #pragma pack(4): the member offsets
// are the same as in the Go struct, but it has no tail padding (188 instead
// of 192 bytes).
const CompositorFrameTimingSize uint32 = 188

// GetFrameTimings calls IVRCompositor::GetFrameTimings. Set Size of the first
// element to [CompositorFrameTimingSize] before the call.
func (s *IVRCompositor) GetFrameTimings(timing []CompositorFrameTiming) uint32 {
	if len(timing) == 0 {
		return s.fnGetFrameTimings(nil, 0)
	}
	// The runtime strides through the array in 188 byte steps, the Go slice in
	// 192 byte steps, so go through a packed copy.
	const size = int(CompositorFrameTimingSize)
	buf := make([]uint32, (len(timing)*size)/4+1)
	base := unsafe.Pointer(&buf[0])
	for i := range timing {
		copy(unsafe.Slice((*byte)(unsafe.Add(base, i*size)), size), unsafe.Slice((*byte)(unsafe.Pointer(&timing[i])), size))
	}
	n := s.fnGetFrameTimings((*CompositorFrameTiming)(base), uint32(len(timing)))
	for i := range timing {
		copy(unsafe.Slice((*byte)(unsafe.Pointer(&timing[i])), size), unsafe.Slice((*byte)(unsafe.Add(base, i*size)), size))
	}
	return n
}
