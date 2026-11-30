// Command overlay shows a generated checkerboard image as a world-locked
// overlay one meter in front of the HMD for a few seconds.
//
//	go run ./examples/overlay -lib path/to/openvr_api.dll
package main

import (
	"flag"
	"fmt"
	"log"
	"time"
	"unsafe"

	"github.com/SayukiDev/openvr-go/openvr"
)

func main() {
	libPath := flag.String("lib", "", "path to openvr_api.dll / libopenvr_api.so (default: search)")
	duration := flag.Duration("duration", 10*time.Second, "how long to show the overlay")
	flag.Parse()

	if *libPath != "" {
		if err := openvr.SetLibraryPath(*libPath); err != nil {
			log.Fatal(err)
		}
	}
	// An overlay application starts SteamVR if it is not running yet.
	if err := openvr.Init(openvr.VRApplicationOverlay); err != nil {
		log.Fatal(err)
	}
	defer openvr.Shutdown()

	overlay := openvr.VROverlay()
	sys := openvr.VRSystem()
	if overlay == nil || sys == nil {
		log.Fatal("IVROverlay / IVRSystem is not available")
	}
	var handle openvr.VROverlayHandle
	if err := overlay.CreateOverlay("openvr-go.example.overlay", "openvr-go example", &handle).Err(); err != nil {
		log.Fatal("CreateOverlay: ", err)
	}
	defer overlay.DestroyOverlay(handle)

	// 256x256 RGBA checkerboard.
	const size = 256
	pixels := make([]byte, size*size*4)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			c := byte(40)
			if (x/32+y/32)%2 == 0 {
				c = 230
			}
			copy(pixels[(y*size+x)*4:], []byte{c, c / 2, 255 - c, 255})
		}
	}
	check(overlay.SetOverlayRaw(handle, unsafe.Pointer(&pixels[0]), size, size, 4))
	check(overlay.SetOverlayWidthInMeters(handle, 0.5))

	// Place the overlay one meter in front of where the HMD is right now.
	poses := make([]openvr.TrackedDevicePose, 1)
	sys.GetDeviceToAbsoluteTrackingPose(openvr.TrackingUniverseStanding, 0, poses)
	transform := openvr.HmdMatrix34{M: [3][4]float32{
		{1, 0, 0, 0},
		{0, 1, 0, 1.5},
		{0, 0, 1, -1},
	}}
	if poses[0].PoseIsValid {
		hmd := poses[0].DeviceToAbsoluteTracking.M
		transform = poses[0].DeviceToAbsoluteTracking
		for i := 0; i < 3; i++ {
			transform.M[i][3] = hmd[i][3] - hmd[i][2] // position - forward axis (-Z is forward)
		}
	}
	check(overlay.SetOverlayTransformAbsolute(handle, openvr.TrackingUniverseStanding, &transform))
	check(overlay.ShowOverlay(handle))

	var oerr openvr.EVROverlayError
	key := overlay.GetOverlayKey(handle, &oerr)
	check(oerr)
	fmt.Printf("showing overlay %q for %v\n", key, *duration)

	deadline := time.Now().Add(*duration)
	for time.Now().Before(deadline) {
		var ev openvr.VREvent
		for overlay.PollNextOverlayEvent(handle, &ev) {
			if openvr.EVREventType(ev.EventType) == openvr.VREventQuit {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func check(e openvr.EVROverlayError) {
	if err := e.Err(); err != nil {
		log.Fatal(err)
	}
}
