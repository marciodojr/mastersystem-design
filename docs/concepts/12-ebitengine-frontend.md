# Ebitengine and the Frontend

[Ebitengine](https://ebitengine.org/) is the Go library used for the desktop window, graphics, host input, and audio playback. It is not the emulated Master System: the CPU, VDP, PSG, input ports, and their shared timing live in hardware-independent packages. See [Ebitengine's documentation](https://ebitengine.org/en/documents/) and the [frontend decision](../hardware-decisions/07-frontend-and-rom-launch.md).

## From Update to Draw

[`Run`](../../internal/frontend/ebiten/window.go) configures Ebitengine at 60 updates per second and starts its game loop. `Update` delegates to the [playback coordinator](../../internal/playback/orchestrator.go), which polls host input, submits complete logical controller states, and uses a rational frame-credit pacer. When a raster is due, it calls whole `Machine.Step` operations until a new completed frame appears, then presents the frame and queues the generated audio. The emulated raster rate is not exactly 60 frames per second; the pacer accounts for the selected NTSC timing.

The presenter converts the VDP's RGB24 snapshot to RGBA for an Ebitengine image. `Draw` displays the most recently uploaded image with nearest-neighbor filtering and aspect correction. `Layout` describes the host drawing area. Neither `Draw` nor an audio read calls `Machine.Step`; the [machine](../../internal/emulator/machine.go) owns emulated time, not the host's rendering or sound callback.

The [adapter](../../internal/frontend/ebiten/controller.go) samples keyboard and gamepad input. The [playback package](../../internal/playback) combines them into logical controller states and converts mono samples to stereo PCM for its bounded host queue. Its focus-aware reader supplies silence when it observes an unfocused read; update suspension and audio-buffer behavior depend on the host/backend. See the [user manual](../user-manual.md#video-audio-and-focus) for observed behavior and its host-specific limits.

## Read and Run a Headless Test

```sh
go test -count=1 ./internal/playback -run '^TestCoordinatorStepsWholeInstructionsAndConsumesOnlyFreshFrames$' -v
```

From the repository root, expect `PASS`. The test in [`playback_test.go`](../../internal/playback/playback_test.go) uses a fake machine and sinks to check whole-step pacing and fresh-frame handling. It does not open a window or require a ROM or audio device. Desktop builds on Linux still need the native development dependencies listed in the [Ubuntu contributor setup](../contributor-setup.md#ubuntu). Passing the test does not verify graphics drivers, audible playback, or game compatibility.

The tile and sound editors use Ebitengine’s text renderer and the Go Regular font from `golang.org/x/image/font/gofont/goregular`. The font is distributed under the Go project’s license. [Go fonts](https://go.dev/blog/go-fonts)
