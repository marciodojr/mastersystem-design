# Milestone 7: User-Facing Frontend and ROM Launch

**Status:** Recommended architecture and dependency decisions for Milestone 7; frontend behavior is not implemented or verified by this record.
**Scope:** Desktop window, frame presentation, standard keyboard/gamepad input, host PCM playback, ROM command-line launch, and host pacing for the existing SMS II / NTSC machine.
**Roadmap status:** This record does not change the roadmap status.

## Decision Summary

Use Ebitengine v2.9.8 (`github.com/hajimehoshi/ebiten/v2`) for the desktop frontend. It provides the needed game loop, keyboard and standardized gamepad input, pixel image upload, and PCM playback APIs. Set the project minimum to Go 1.24 and update `go.mod` and the README requirement to Go 1.24 during implementation. The current module and README still say Go 1.23; that is stale and must be raised to the dependency's Go 1.24.0 minimum, without requiring newer compilers than needed.

Accept exactly one ROM path as a positional argument (`mastersystem <rom-file>`). Read and validate it, and construct the ROM-backed machine before creating the window or audio player. Return contextual errors to stderr and a nonzero process status for missing/extra arguments, file access, unsupported ROM data, machine construction, or window/audio startup failures. Do not bundle ROMs or infer console model/region from the filename.

Keep the machine as the only emulation clock owner. In Ebitengine `Update`, submit complete logical controller states, then execute whole `Machine.Step` calls until the machine reports a newly completed VDP frame. Upload a snapshot only once for a new frame sequence; `Draw` draws the latest uploaded texture and never steps the machine or drains PSG data. A small machine API addition is needed: expose a monotonically increasing completed-frame sequence from `VDP` through `Machine`. The existing sticky availability flag/snapshot cannot distinguish new from already-consumed frames. Do not add a second timing owner or a speculative run-to-frame subsystem API for this one frontend client.

Drain generated mono signed PCM16 batches from `Update` after machine stepping, convert to Ebitengine's interleaved stereo signed-16 little-endian stream by duplicating each sample, and place the bytes in a bounded thread-safe queue consumed by Ebitengine's `io.Reader`. The reader must only provide queued samples (silence on underrun); it must never call `Step`, `Advance`, or otherwise advance hardware. For v2.9.8, set `SetRunnableOnUnfocused(false)`, which lets `Update` stop while unfocused. The active audio reader may poll concurrent-safe `IsFocused()` on its callback goroutine; when it observes false, it fills that read with silence and atomically marks focus loss as observed. On the first resumed `Update`, consume that marker and run the coordinator's unfocused transition (release both logical controller states, suspend stepping/frame credit, clear queued PCM, and pause/close the player), then poll and submit complete controller states and create a fresh player before any machine step. This signal is conditional: if the audio backend suspends reads while unfocused, the marker may never be set. Ebitengine itself pauses updates in that case, but the application cannot guarantee the player's internal buffered audio is flushed until focus loss can be observed.

## Repository Contracts and Current State

- [README](../../README.md) documents the implemented M0-M7 source scope, Go 1.24, Ebitengine v2.9.8, Linux prerequisites, and one-ROM launch command. No ROM is bundled.
- [go.mod](../../go.mod) declares `go 1.24.0` and pins Ebitengine v2.9.8.
- [cmd/mastersystem/main.go](../../cmd/mastersystem/main.go) accepts one ROM path, validates it, constructs the machine, and then starts the frontend. Automated CLI tests cover startup errors.
- [Frame](../../internal/vdp/frame.go) is caller-owned, tightly packed 256x192 RGB24 with 8:7 display-aspect metadata. The machine implements `CompletedFrame()` as a snapshot getter. The VDP has private `frameAvailable` and keeps it true after the first full raster; there is no public sequence/count or consume-on-read event, so repeated reads after frame one are indistinguishable from a fresh frame.
- [Machine.Step](../../internal/emulator/machine.go) runs one whole CPU instruction/interrupt/HALT step and advances devices by the result's full machine ticks. CPU effects precede aggregate device advancement; this is instruction-stepped, not bus-cycle timing. `Machine.Now()` exposes elapsed ticks, but there is no run-to-frame helper.
- [audio.Batch](../../internal/audio/batch.go) exposes configured-rate mono signed PCM16; `Machine.DrainAudio()` transfers generated samples without advancing emulation. [ControllerSink](../../internal/input/controller.go) accepts complete logical held-button sets for ports 1 and 2. These contracts already keep host types out of hardware packages.
- [Architecture](../architecture.md) assigns windowing, scaling, host input, audio device negotiation, and playback pacing to `internal/frontend`; the machine owns emulated timing. Completed Milestones 3-6 and their decisions confirm that host presentation and callbacks must not advance device time.

These are implemented contracts. Headless frontend and CLI tests pass. On the tested Wayland/NVIDIA host, the default EGL startup crashes; `EGL_PLATFORM=x11` allows the desktop app to create its X11 window. Legal-ROM interaction remains unverified.

## Library, Go, License, and Build Prerequisites

Pin `github.com/hajimehoshi/ebiten/v2 v2.9.8` and require Go 1.24+. The v2.9.8 tag's `go.mod` declares Go 1.24.0, and its v2 APIs include the required keyboard/gamepad input, `Image.WritePixels`, and audio `Context`, `NewPlayer`, `Player.Close`, `Player.Pause`, and `SetBufferSize` operations. This preserves the project's broadest practical compiler compatibility while providing the selected frontend features. Unlike the v2.10 pure-Go path, v2.9.8 uses Cgo/GLX on Linux and therefore requires a C toolchain for builds. Runtime requires a working Linux X11 display, GLX/OpenGL support and compatible graphics drivers (Mesa where applicable), plus the system audio runtime: a PulseAudio-compatible service such as PipeWire's PulseAudio service, or the ALSA fallback and its runtime library. These libraries do not configure a display, graphics driver, audio server, or device permissions.

Environment validation for this decision: Ebitengine v2.10.6 reproducibly terminated with SIGSEGV during GLFW `initEGL`/`eglGetDisplay` initialization on the tested Linux setup, prompting the v2.9.8 selection. A window-only v2.9.8 probe and the application also crashed on the default Wayland/NVIDIA EGL path. GDB traced the failure through `libEGL_nvidia.so` and `libnvidia-egl-wayland.so` to `wl_proxy_create_wrapper`, where `pthread_mutex_lock` received an invalid mutex. Forcing the EGL platform with `EGL_PLATFORM=x11` allowed the probe and application to create an X11 window; `xwininfo` confirmed the 768x504 application window. Go 1.24 tests, frontend race test, vet, and build pass. This workaround and failure are specific to the tested host and do not establish behavior on other systems.

Ebitengine is Apache-2.0. Preserve license and copyright notices as required by that license, and include/retain the dependency's `NOTICE.md` and applicable notices for bundled third-party dependencies when distributing binaries. Review the transitive dependency license set during release packaging; the engine's main license alone is not the complete attribution inventory.

Go 1.24 is the project toolchain decision for this milestone, matching the v2.9.8 tag's declared Go 1.24.0 requirement. During implementation, update both `go.mod` and the README from Go 1.23 to Go 1.24, then build and test using that minimum. Preserve Linux Cgo/GLX build requirements and X11/Mesa/OpenGL and audio runtime prerequisites in developer and deployment guidance.

## ROM Launch and Errors

- Parse a single required positional ROM path. No argument prints concise usage and exits nonzero; extra arguments are rejected rather than ignored. Support `-h`/`--help` if the chosen standard-library flag parsing supports it cleanly.
- Read bytes with `os.ReadFile`; preserve the supplied path in wrapped errors. Pass the raw bytes to `NewROMMachine(DefaultConfig(), rom)` and preserve its contextual cartridge/profile/device error chain.
- Construct and validate everything possible before starting Ebitengine. A bad path/image or invalid machine must not leave a stray window. Never silently substitute a bundled/test ROM or claim ROM redistribution rights. Keep user-supplied ROMs out of version control as current repository guidance states.
- Report command-line, file-read, ROM/machine, and Ebitengine startup errors to stderr with nonzero exit status. Keep the error source (`read ROM`, `construct machine`, `start frontend`) visible; do not panic or print a success-looking scaffold message. Ebitengine `RunGame` errors include graphics/audio initialization and any error returned by `Update`, so wrap and propagate them to `main`.

## Video Presentation and Fresh-Frame Semantics

Create one reusable 256x192 Ebitengine image and a reusable RGBA byte buffer. On a *new* completed frame, validate `Width`, `Height`, RGB24 format, aspect metadata, and `len(Pixels) == 256*192*3`; expand each RGB triple to RGBA with alpha 255 and upload via `Image.WritePixels`. Its required 4-byte-per-pixel premultiplied RGBA representation is compatible with opaque pixels, but RGB24 cannot be passed to `WritePixels` unchanged. Avoid per-pixel `Image.Set` and per-frame GPU image allocation; Ebitengine documents `WritePixels` as the bulk path and recommends image reuse.

Apply the native display geometry to presentation, not to the stored frame: 256x192 has a 4:3 storage ratio, while the declared 8:7 pixel aspect yields a displayed ratio of `(256*8):(192*7) = 32:21`. Fit and letterbox/pillarbox that corrected rectangle in the window, preserving the 8:7 aspect and using nearest-neighbor/pixelated filtering. Ebitengine's layout/draw transform owns this scaling. No host-sized or aspect-corrected buffer belongs in `internal/vdp`.

### Frame freshness gap and smallest API boundary

Add a monotonically increasing `FrameNumber() uint64` to the VDP, incremented exactly when its full 262-line raster completes and reset to zero, then expose that value read-only from `Machine`. Keep `CompletedFrame()` as the existing caller-owned snapshot API. Frontend logic remembers the last consumed sequence and only obtains/uploads a snapshot when the sequence increases. This one counter is the narrowest boundary: it fixes the existing sticky `frameAvailable` ambiguity without changing `FrameSource` pixel ownership, exposing the VDP pointer, adding a callback, or moving frontend policy into the emulator. Tests should define wrap/reset behavior; `uint64` wrap is practically unreachable, but comparison can use inequality if the frontend adopts a documented sequence contract.

The initial reset state has no completed frame. The frontend must run until its first frame is generated before treating a frame as valid, or initialize the display texture to black while that first frame is produced. Do not mistake the zero-value `Frame{}` for a black completed snapshot.

`Update` uses the last frame sequence as a fence:

1. Poll keyboard/gamepads and submit complete `ControllerState` values before stepping so the next CPU I/O read sees them at the established instruction boundary.
2. Record `before := machine.FrameNumber()` and call `Step()` repeatedly while `FrameNumber() == before`. Propagate any error immediately. Steps are indivisible; never truncate a `StepResult` to land exactly on raster completion.
3. When the counter changes, call `CompletedFrame()` once, validate the contract, upload it, remember the new sequence, and drain audio generated by those machine steps.
4. If pacing says no emulated raster is due this host update, do not step or drain. Keep the existing texture. If Ebitengine calls `Draw` more frequently than `Update`, `Draw` may draw that cached texture to satisfy the cleared screen; this is normal display refresh, not a new emulated frame. It must not re-read/re-upload the same snapshot or advance emulation.

The VDP raster duration is exactly `179,208` master ticks, and `Machine.Step` can cross its boundary only after the current CPU step completes. The frame snapshot corresponds to the VDP crossing; machine `Now()` may be a few ticks beyond that boundary due to instruction-step scheduling. Accept this documented granularity and preserve every instruction/device tick. Do not “correct” it by skipping ticks or letting render/audio timing feed back into the machine.

## Frame Pacing

Ebitengine's default `Update` rate is 60 TPS and is independent of monitor FPS. The selected raster profile is `10,738,635 / 179,208 = about 59.9227` frames/s, not exactly 60. Running exactly one emulated raster on each fixed 60 TPS update would run the machine about 0.129% fast relative to nominal NTSC time, and using `Draw` or the audio device callback as a clock would be incorrect.

Use Ebitengine's fixed 60 TPS for the practical frontend loop, with a small integer/rational frame-credit accumulator to schedule the selected emulated frame rate: accumulate `NTSCClockHz` per host update and run one whole VDP frame when the credit reaches `NTSCFrameTicks * 60`, subtracting that threshold. This schedules 59.9227 frames/s on average without wall-clock floating point; occasional host updates have no emulation step. At those updates retain the current screen image and let the bounded audio queue cover the brief gap. Handle multiple Ebitengine updates after a delayed render according to each fixed update tick; never execute partial CPU instructions or discard accumulated machine ticks. When paused/unfocused, do not accumulate frame credit; reset/rebase the accumulator on resume to avoid catch-up bursts. This is host pacing policy, not hardware behavior.

If performance falls behind, do not let an unbounded “catch-up until wall clock” loop monopolize the UI thread. Bound work per update and report/preserve backlog with a documented policy, or deliberately skip presentation of intermediate completed snapshots while still running every machine step and draining/handling all audio samples. Never skip hardware time merely to recover graphics FPS. No audio callback or buffer size may call `Machine.Step`, `Advance`, or a run-to-frame helper.

## Keyboard, Gamepad, and Focus

Use Ebitengine's keyboard state and standard-gamepad APIs only inside the host adapter. Map device controls to the existing six logical signals; do not put Ebitengine key/button IDs in `internal/input` or change the electrical active-low behavior there.

Recommended defaults: player 1 uses arrows for directions and Z/X for Button1/Button2; player 2 uses WASD and F/G. Map the first connected standard-layout gamepad to Port1 and the next to Port2, using its D-pad or left stick (with a documented dead zone for axes) for directions and bottom/right face buttons for Button1/Button2. OR keyboard and assigned gamepad controls for the same port. Ebitengine documents that ordinary gamepad button indices vary by environment; prefer its standard layout methods when available and treat unsupported/unmapped layouts as absent rather than assigning arbitrary physical buttons. Keyboard defaults are deterministic and remain available. No separate Start/Pause action is added to the SMS logical controller contract; Pause/NMI is explicitly deferred by the input hardware decision.

Set `ebiten.SetRunnableOnUnfocused(false)`. In v2.9.8, `IsFocused()` returns true only when `IsRunnableOnUnfocused` is false; setting it true therefore makes `IsFocused()` remain false, so the former `SetRunnableOnUnfocused(true)` plus `Update` polling policy is invalid. With the recommended false setting, Ebitengine stops calling `Update` while unfocused, so `Update` alone cannot observe focus loss.

Allow the active audio reader to poll the documented concurrent-safe `IsFocused()` from its callback goroutine. If it observes false, fill the entire requested read buffer with silence and atomically set an unfocused-observed marker. Do not perform coordinator/player lifecycle operations on the callback goroutine. On the first `Update` after focus returns, if the marker is set, first run the coordinator's unfocused transition exactly once: submit empty logical controller states for both ports, suspend stepping/frame-credit accumulation, clear queued PCM, and pause then close the current player. Then poll and submit complete current logical controller states for both ports, rebase frame credit, clear the queue as needed, and create a fresh player from the existing audio `Context` before any machine step. Do not reset the emulated machine. The emulator's logical pause is separate from SMS Pause-button/NMI hardware.

This marker is best-effort, not a guaranteed focus event: if the audio backend suspends reads while unfocused, the reader cannot set it. In that case Ebitengine has still paused updates itself, but the application cannot guarantee that the player's internal buffer was flushed until focus loss becomes observable. Do not claim guaranteed stale-buffer removal. If this signal limitation is unacceptable, the alternative is to keep the game runnable and not promise focus pause; `IsFocused()` must not be presented as working with `SetRunnableOnUnfocused(true)`. Reader underruns return silence, and the audio reader must never step or otherwise advance emulation.

## Audio Playback Boundary
For v2.9.8 focus handling, when the coordinator observes the unfocused marker on the first resumed `Update`, call `Player.Pause()` and then `Player.Close()`; after resampling and submitting both controller states, create a replacement player with `NewPlayer` from the existing audio `Context` and apply `SetBufferSize` before playback or any machine step. The callback reader returns silence and atomically records the marker, but does not manage the player. If the backend does not request reads while unfocused, the application cannot guarantee flushing the player's internal buffer. Do not use `PauseAndStopReading`, which is not available in v2.9.8.


Ebitengine's audio package is initialized as part of its game lifecycle and accepts PCM streams at one context sample rate. The documented PCM16 player stream is headerless signed 16-bit little-endian stereo, while the emulator batch is mono `[]int16`. Choose the machine's configured 44,100 Hz sample rate for the first frontend (matching `DefaultConfig`); the Ebitengine context must use that same rate. For each `audio.Batch`, validate signed PCM16 and matching sample-rate metadata, encode each sample little-endian, and duplicate it to left and right channels. This preserves samples without resampling or changing machine time.

Feed a bounded ring/FIFO from `Update` with the encoded batch. Ebitengine's player reads from a host audio goroutine, so protect queue state across producer/reader access. The reader fills the requested buffer, returns zero-valued PCM for temporarily unavailable samples (never blocks waiting for emulation), and has no reference capable of stepping the machine. Keep only a small bounded amount of latency; define an explicit overrun policy (prefer dropping oldest queued host samples to recover low latency, never altering PSG state). `Machine.DrainAudio()` transfers only already-generated audio. It does not advance PSG phase or machine time.

Use an Ebitengine player with a real-time stream and a small documented player buffer; call `Play` only after a valid player/source exists. Audio is optional from the machine's perspective but host initialization/playback failures should be surfaced clearly for this first user-facing milestone, not silently reported as a successful run. On focus loss, stop/close the player and clear the queue; on regain, create a new player from the existing audio `Context` and feed it only fresh samples. Reader underruns return silence and never advance the machine. The callback's sample demand can reveal underruns; it is not a timing input.

## Headless Frontend Tests

Keep orchestration testable without importing or initializing Ebitengine. In `internal/frontend`, define the narrow machine-facing dependency around `Step`, `FrameNumber`, `CompletedFrame`, `DrainAudio`, and `SetState`; keep image upload, keyboard/gamepad polling, and actual player creation in an Ebitengine adapter. Drive orchestration with a fake machine and recording fake presentation/audio sinks. Tests must not require a physical ROM, display server, GPU, or audio device.

Focused fake-driven checks should cover:

- A fake machine that completes a frame after a deterministic number of `Step` calls; assert every whole step is executed, snapshot sequence advances once, and no snapshot is consumed/uploaded again when no new frame exists.
- Frame-counter reset and absence of a completed frame at startup; malformed dimensions/format/pixel length are reported without unsafe upload.
- RGB24-to-opaque-RGBA conversion, exact 32:21 display layout derived from 8:7 metadata, and preservation of the same host texture when no new frame is due.
- Keyboard and standard gamepad mapping into independent logical ports, OR behavior, axis dead zone, callback focus observation returning silence and setting the atomic marker, and on resumed `Update` the ordered loss transition/player closure followed by complete controller-state resampling, rebased credit, fresh player creation, and only then any step. Also document/test the no-read limitation: without a callback while unfocused, the app cannot promise an internal player-buffer flush.
- PCM format/rate validation, signed little-endian conversion, mono-to-stereo duplication, ring ordering and bounds, underrun silence/overrun handling, and proof that reads/drains do not change fake machine tick/step counts.
- Rational frame-credit behavior over a large synthetic update count, pause/resume rebasing, bounded work policy, and machine errors stopping the update path.
- CLI argument count, readable/unreadable path, malformed/unsupported ROM, machine construction error, and frontend startup error propagation without starting UI for earlier failures.

Do not make normal unit tests depend on Ebitengine's window/audio backend. Ebitengine v2.10's experimental virtualization path can support automated input/render/audio checks, but the official docs say its host still requires a graphics environment and it is not a software renderer for CI systems without a GPU/windowing stack. Keep that as an optional desktop integration check, not the headless test strategy.

## Unresolved Questions and Consequences

- The selected project minimum is Go 1.24 for Ebitengine v2.9.8; implementation must update `go.mod` and the README from Go 1.23 to Go 1.24 and test against that minimum.
- Exact key defaults, second-gamepad selection/reassignment, and whether no-audio devices should allow a muted run are product behavior choices. The defaults above provide a deterministic initial implementation; expose remapping/settings only if separately scoped.
- The video API addition should remain a frame sequence counter, not a callback. A future general-purpose `RunUntilFrame` helper can be considered if another client needs it; it is not required for this frontend.
- Instruction-step frame-boundary overshoot and the small integer host/frame pacing ratio are known project constraints, not evidence of cycle accuracy or exact hardware frame rate under every host scheduler.
- No frontend code, dependency, module version, README, or roadmap status is changed by this record.

## References

### Official Ebitengine documentation

- [Ebitengine installation guide](https://ebitengine.org/en/documents/install.html) — Linux Cgo/GLX build setup and display/audio runtime prerequisites; confirm platform instructions for the pinned v2.9.8 release.
- [Ebitengine v2.9.8 API reference](https://pkg.go.dev/github.com/hajimehoshi/ebiten/v2@v2.9.8) — `Game.Update` 60 TPS default, `Draw` refresh-dependent, focus behavior, keyboard/gamepad APIs, standard gamepad mapping, `Image.WritePixels` RGBA layout, and game loop errors.
- [Ebitengine v2.9.8 audio API](https://pkg.go.dev/github.com/hajimehoshi/ebiten/v2/audio@v2.9.8) — context sample rate, PCM stream representation, player/read lifecycle, buffer sizing, `Pause`, and `Close`.
- [Ebitengine v2.9.8 go.mod](https://github.com/hajimehoshi/ebiten/blob/v2.9.8/go.mod) — tagged Go 1.24.0 requirement.
- [Ebitengine v2.9.8 release](https://github.com/hajimehoshi/ebiten/releases/tag/v2.9.8) — selected release tag/version.
- [Ebitengine LICENSE](https://github.com/hajimehoshi/ebiten/blob/v2.9.8/LICENSE) and [NOTICE](https://github.com/hajimehoshi/ebiten/blob/v2.9.8/NOTICE.md) — Apache-2.0 and bundled third-party attribution notices.

### Project references reviewed

- [README](../../README.md), [go.mod](../../go.mod), and [CLI entry point](../../cmd/mastersystem/main.go) — current Go 1.24/Ebitengine v2.9.8 requirements, one-ROM launch instructions, and CLI startup flow.
- [Architecture](../architecture.md), [roadmap](../roadmap.md), and completed [Milestone 0](00-hardware-scope-and-core-interfaces.md), [3](03-machine-lifecycle-and-shared-timing.md), [4](04-vdp-and-video-output.md), [5](05-controller-input-and-io-ports.md), and [6](06-psg-and-audio-pipeline.md) decisions — hardware profile, machine timing ownership, host boundaries, display geometry, input semantics, and audio contract.
- [Machine](../../internal/emulator/machine.go), [profile](../../internal/emulator/profile.go), [frame contract](../../internal/vdp/frame.go), [VDP timing](../../internal/vdp/timing.go), [audio batch](../../internal/audio/batch.go), and [controller contract](../../internal/input/controller.go) — current methods, tick/frame dimensions, pixel/audio/input representation, and API gap.
- [ROM loader](../../internal/cartridge/cartridge.go) — raw image validation and error behavior available to command startup.
