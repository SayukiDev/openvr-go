//go:build !linux

package openvr

import "unsafe"

// CompositorFrameTimingSize is sizeof( Compositor_FrameTiming ) as seen by the
// runtime. Store it in CompositorFrameTiming.Size before calling
// IVRCompositor.GetFrameTiming or GetFrameTimings.
const CompositorFrameTimingSize = uint32(unsafe.Sizeof(CompositorFrameTiming{}))

// GetFrameTimings calls IVRCompositor::GetFrameTimings. Set Size of the first
// element to [CompositorFrameTimingSize] before the call.
func (s *IVRCompositor) GetFrameTimings(timing []CompositorFrameTiming) uint32 {
	return s.fnGetFrameTimings(unsafe.SliceData(timing), uint32(len(timing)))
}
