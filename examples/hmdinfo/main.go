// Command hmdinfo connects to SteamVR as a background application, lists the
// tracked devices and prints events for a few seconds.
//
//	go run ./examples/hmdinfo -lib path/to/openvr_api.dll
package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/SayukiDev/openvr-go/openvr"
)

func main() {
	libPath := flag.String("lib", "", "path to openvr_api.dll / libopenvr_api.so (default: search)")
	watch := flag.Duration("watch", 3*time.Second, "how long to print events")
	flag.Parse()

	if *libPath != "" {
		if err := openvr.SetLibraryPath(*libPath); err != nil {
			log.Fatal(err)
		}
	}
	from, err := openvr.LibraryPath()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("library:          ", from)
	fmt.Println("runtime installed:", openvr.IsRuntimeInstalled())
	if p, err := openvr.RuntimePath(); err == nil {
		fmt.Println("runtime path:     ", p)
	}
	fmt.Println("HMD present:      ", openvr.IsHmdPresent())

	// VRApplicationBackground does not start SteamVR; it fails if it is not running.
	if err := openvr.Init(openvr.VRApplicationBackground); err != nil {
		log.Fatal(err)
	}
	defer openvr.Shutdown()

	sys := openvr.VRSystem()
	if sys == nil {
		log.Fatal("IVRSystem is not available")
	}
	fmt.Println("runtime version:  ", sys.GetRuntimeVersion())

	var w, h uint32
	sys.GetRecommendedRenderTargetSize(&w, &h)
	fmt.Printf("render target:     %dx%d\n", w, h)
	proj := sys.GetProjectionMatrix(openvr.EyeLeft, 0.1, 100)
	fmt.Printf("left projection:   %v\n", proj.M[0])
	fmt.Printf("left eye to head:  %v\n", sys.GetEyeToHeadTransform(openvr.EyeLeft).M[0])

	poses := make([]openvr.TrackedDevicePose, openvr.MaxTrackedDeviceCount)
	sys.GetDeviceToAbsoluteTrackingPose(openvr.TrackingUniverseStanding, 0, poses)

	for i := openvr.TrackedDeviceIndex(0); i < openvr.MaxTrackedDeviceCount; i++ {
		class := sys.GetTrackedDeviceClass(i)
		if class == openvr.TrackedDeviceClassInvalid {
			continue
		}
		var perr openvr.ETrackedPropertyError
		model := sys.GetStringTrackedDeviceProperty(i, openvr.PropModelNumberString, &perr)
		if perr != openvr.TrackedPropSuccess {
			model = "(" + sys.GetPropErrorNameFromEnum(perr) + ")"
		}
		serial := sys.GetStringTrackedDeviceProperty(i, openvr.PropSerialNumberString, nil)
		battery := sys.GetFloatTrackedDeviceProperty(i, openvr.PropDeviceBatteryPercentageFloat, &perr)
		fmt.Printf("device %2d: class=%d connected=%v model=%q serial=%q", i, class, sys.IsTrackedDeviceConnected(i), model, serial)
		if perr == openvr.TrackedPropSuccess {
			fmt.Printf(" battery=%.0f%%", battery*100)
		}
		if p := poses[i]; p.PoseIsValid {
			m := p.DeviceToAbsoluteTracking.M
			fmt.Printf(" pos=(%.2f, %.2f, %.2f)", m[0][3], m[1][3], m[2][3])
		}
		fmt.Println()

		if class == openvr.TrackedDeviceClassController {
			var state openvr.VRControllerState
			if sys.GetControllerState(i, &state) {
				fmt.Printf("           packet=%d pressed=%#x axis0=(%.2f, %.2f)\n",
					state.PacketNum, state.ButtonPressed, state.Axis[0].X, state.Axis[0].Y)
			}
		}
	}

	fmt.Printf("watching events for %v ...\n", *watch)
	deadline := time.Now().Add(*watch)
	for time.Now().Before(deadline) {
		var ev openvr.VREvent
		for sys.PollNextEvent(&ev) {
			t := openvr.EVREventType(ev.EventType)
			fmt.Printf("event %-40s device=%d age=%.3fs", sys.GetEventTypeNameFromEnum(t), ev.TrackedDeviceIndex, ev.EventAgeSeconds)
			switch t {
			case openvr.VREventButtonPress, openvr.VREventButtonUnpress, openvr.VREventButtonTouch, openvr.VREventButtonUntouch:
				btn := openvr.EVRButtonId(ev.Data.Controller().Button)
				fmt.Printf(" button=%s", sys.GetButtonIdNameFromEnum(btn))
			case openvr.VREventQuit:
				fmt.Println(" -> quitting")
				return
			}
			fmt.Println()
		}
		time.Sleep(20 * time.Millisecond)
	}
}
