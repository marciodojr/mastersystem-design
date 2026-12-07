# Implementation Plan: Milestone 7 User-Facing Frontend and ROM Launch

## Repository Context and Hardware Decision References

Milestone 7 follows [hardware decision 07](../hardware-decisions/07-frontend-and-rom-launch.md) and [milestone 07](../milestones/07-user-facing-frontend-and-rom-launch.md). The selected target is Go 1.24 and `github.com/hajimehoshi/ebiten/v2` v2.9.8. Ebitengine v2.10.6 was abandoned after a historical Linux launch attempt reproducibly crashed in GLFW `initEGL`/`eglGetDisplay` on the then-tested environment; v2.10.6 is not the current dependency or target. The one-positional-ROM-path contract and construction through `emulator.NewROMMachine` before host startup are unchanged. Host APIs remain in `internal/frontend`, with the machine as the sole emulation clock owner.

`go.mod` and README declare Go 1.24 and Ebitengine v2.9.8, and the frontend/CLI implementation is present. Linux native prerequisites are installed. Uncached full tests, the frontend race test, vet, and CLI build pass. On this Wayland/NVIDIA host the default EGL path crashes in the NVIDIA Wayland bridge; setting `EGL_PLATFORM=x11` allows the synthetic-ROM frontend to create its window. Interaction remains unverified. `Machine` provides whole-instruction `Step`, `CompletedFrame`, `DrainAudio`, `SetState`, and `Now`; `input.ControllerSink` accepts complete logical states, audio batches are mono signed PCM16 at configured 44,100 Hz, and the selected raster is 179,208 ticks at 10,738,635 ticks/second. No ROM is bundled.

## Ordered Implementation Sequence with Expected Files and Behavior

1. **Align dependency/toolchain and README (present).** `go.mod` declares Go 1.24.0 and pins Ebitengine v2.9.8; README reflects those versions, the one-ROM command, Linux prerequisites, and absence of bundled ROMs. Preserve this alignment.
2. **Expose completed-frame sequence.** In `internal/vdp/vdp.go` and `internal/vdp/timing.go`, add a reset-to-zero `uint64` sequence and read-only accessor, incremented once when the full 262-line raster wraps. In `internal/emulator/machine.go`, expose the counter without exposing the VDP pointer. Extend `internal/vdp/vdp_test.go` and `internal/emulator/machine_vdp_test.go` for startup/no-frame, exact boundary increment, subsequent frames, reset, and snapshot behavior. Keep the existing frame payload and device rendering semantics unchanged.
3. **Implement headless frontend contracts and orchestration.** Add only `internal/frontend` files for a narrow fakeable machine boundary, controller-state provider, presentation sink, audio sink, integer frame-credit pacing, fresh-frame consumption, and PCM queue/conversion. Use 60 fixed host updates: add 10,738,635 credit each update against a `179,208*60` threshold; a due update executes whole `Step` calls until frame sequence changes, then consumes exactly one snapshot and drains generated audio. Retain the latest presentation between due frames. Focus suspension performs no stepping; resume polls complete controller states first, rebases pacing credit, and clears stale queued PCM. Since per-update NTSC credit is below one frame, schedule at most one raster per host update; retaining credit/backlog across delayed update callbacks preserves all machine time without an unbounded catch-up loop.
4. **Implement reusable video conversion/layout and Ebitengine host adapters.** Keep Ebitengine-specific types and calls in `internal/frontend`. Validate native 256x192 RGB24 frames, 8:7 aspect, and exact byte length; convert RGB triples to reusable opaque RGBA storage and upload only fresh sequences into one reusable image with `WritePixels`. Fit 32:21 geometry with nearest filtering. Map arrows/Z/X and WASD/F/G plus the first two connected standard-layout gamepads, ORing each assigned gamepad with its keyboard and applying a documented left-stick dead zone. Submit complete states before every possible step. Set `SetRunnableOnUnfocused(false)` and do not depend on focus callbacks while updates are stopped.
5. **Implement bounded host audio queue.** Use a synchronized bounded FIFO of interleaved stereo PCM16LE bytes. Validate signed PCM16 and 44,100 Hz batches, duplicate each mono sample into left/right channels, drop oldest queued samples on overrun, and return silence on underrun. The Ebitengine `io.Reader` has no machine reference and cannot step or drain it. Initialize context/player during frontend startup and surface errors; queue reads may drain to silence while updates are stopped. On focus loss call `Player.Pause()` and then `Player.Close()`; on focus regain create a fresh player with `Context.NewPlayer`, configure it, and play it. Do not use the v2.10-only `PauseAndStopReading` API.
6. **Wire and test CLI startup.** Replace `cmd/mastersystem/main.go` scaffold with exactly-one-path argument handling, concise help, file read, and `NewROMMachine(DefaultConfig(), rom)` before frontend startup. Wrap argument, file, machine, and frontend failures with context, write errors to stderr, and return nonzero status. Add lightweight CLI tests using temporary ROM files and an injected frontend launch function to verify argument validation, malformed input handling, error propagation, and that frontend startup is not reached for earlier failures.
7. **Verify the milestone scope on the selected target.** Linux native prerequisites have been installed. `GOTOOLCHAIN=go1.24.0 go test -count=1 ./...`, `GOTOOLCHAIN=go1.24.0 go test -race -count=1 ./internal/frontend`, `GOTOOLCHAIN=go1.24.0 go vet ./...`, and `GOTOOLCHAIN=go1.24.0 go build -o /tmp/mastersystem-final-check ./cmd/mastersystem` pass. A bounded launch with a temporary 8 KiB zero-filled synthetic ROM creates the configured X11 window and remains alive with `EGL_PLATFORM=x11`; default Wayland/NVIDIA EGL startup fails as documented in the [runtime verification blocker](../milestones/07-user-facing-frontend-and-rom-launch.md#runtime-verification-blocker). Synthetic-ROM startup does not verify interaction with a legally obtained ROM. Keep roadmap status unchanged.

## Unit/Integration Test Matrix, Edge Cases, and Verification Commands

| Area | Cases | Location |
| --- | --- | --- |
| Frame freshness | Initial zero sequence/no frame; increment at exactly one full raster; second raster increments once; reset returns zero; machine forwards sequence read-only | `internal/vdp/vdp_test.go`, `internal/emulator/machine_vdp_test.go` |
| Orchestration | Fake machine requires known whole steps per frame; no snapshot reconsumption without sequence change; snapshot contract errors stop update; machine errors stop update; cached presentation remains | `internal/frontend/*_test.go` |
| Rational pacing/focus | Large synthetic 60-TPS count approaches 10,738,635/179,208; no early frame; focus suspends stepping; resume submits complete states before stepping, rebases credit, and clears stale audio; no unbounded catch-up | `internal/frontend/*_test.go` |
| Frame conversion/layout | Table-driven `ValidateFrame` rejection for wrong dimensions, `PixelFormat`, display aspect, and RGB byte length; RGB order and alpha 255; RGBA buffer reuse; derive 32:21 from 8:7; nearest filter and stable image | `internal/frontend/*_test.go` |
| Input | Keyboard defaults; standard gamepad directions/face buttons; axis dead zone; keyboard/gamepad OR; independent ports; complete releases submitted | `internal/frontend/*_test.go` with fake host state |
| Audio | Metadata rejection; signed PCM16LE conversion; stereo duplication/interleave; bounded ordering/drop-oldest; underrun silence; concurrent producer/reader operations on a small bounded queue under race detection, asserting no errors or panics and capacity invariants without assuming exact interleaving; read path cannot step machine | `internal/frontend/*_test.go` |
| CLI | Missing/extra arguments, help, temporary valid/invalid ROM, unreadable file where portable, wrapped startup error, frontend not invoked for read/ROM errors | `cmd/mastersystem/main_test.go` |
| Repository gates | Headless tests, uncached all-package tests, vet, build | Commands below |

Current verification state: Linux native prerequisites are installed. Go 1.24 uncached repository tests, the frontend race test, vet, and CLI build pass. The default Wayland/NVIDIA launch crashes in the NVIDIA EGL Wayland bridge, but a synthetic-ROM launch with `EGL_PLATFORM=x11` creates the app window. Desktop interaction remains unverified. No further native dependency installation is needed for the automated gates below:

```sh
go mod tidy
go test -count=1 ./internal/vdp ./internal/emulator ./internal/frontend ./cmd/mastersystem ./internal/cartridge
go test -count=1 ./...
go test -race -count=1 ./internal/frontend
go vet ./...
go build ./cmd/mastersystem
```

Headless tests must not invoke Ebitengine `RunGame`, initialize a display, or require physical audio. After these gates, when the desktop services are available, perform the bounded synthetic-ROM launch on the current X11 display and remove its temporary ROM whether startup succeeds or fails:

```sh
tmp_rom=$(mktemp)
trap 'rm -f "$tmp_rom"' EXIT
truncate -s 8192 "$tmp_rom"
timeout 12s go run ./cmd/mastersystem "$tmp_rom"
```

A successful build or an Ebitengine example smoke run does not establish that this application launches successfully. Desktop launch and interaction are currently unverified.

## Acceptance Criteria Matching the Milestone Plan

- Go minimum is 1.24, Ebitengine is pinned at v2.9.8, and README describes current emulator capabilities, Linux runtime prerequisites, and one-ROM launch accurately. These version/documentation updates are already present.
- CLI accepts exactly one user ROM, reports contextual failures to stderr/nonzero, and constructs the machine before frontend/window/audio startup.
- VDP frame sequence resets to zero and advances exactly once per complete raster; Machine exposes it read-only; the frontend only consumes fresh snapshots.
- Reusable RGB24-to-opaque-RGBA upload is validated and preserves 32:21 displayed aspect using nearest filtering.
- Keyboard and standard gamepads produce complete independent logical controller states with the specified mappings, OR behavior, and dead zone.
- Fixed 60-TPS rational pacing produces the selected NTSC rate using whole `Machine.Step` calls only; draw and audio callbacks never advance the machine; delayed/resumed work does not discard hardware ticks or create unbounded catch-up.
- Audio is validated mono PCM16 at 44,100 Hz, converted to bounded stereo PCM16LE with deterministic drop-oldest overrun and silence underrun; the reader has no machine-stepping dependency.
- Updates stop while unfocused; focus loss pauses and closes the current audio player, and the next resumed update refreshes both controller states before stepping, rebases frame credit, discards stale queued audio without resetting hardware, and creates a fresh player.
- Fake-driven headless tests and all requested Go test/vet/build gates pass on Go 1.24 with Ebitengine v2.9.8. Desktop launch currently crashes at GLFW window creation, and interaction remains unverified.
- No ROM is bundled; no expanded ROM formats or game-compatibility claims are introduced. Roadmap, architecture, hardware decisions, milestone plans, and process records remain unmodified and the roadmap milestone is not marked complete.

## Open Questions and Risks

- No hardware or scope question remains unresolved in the controlling decision. This plan uses the documented defaults: arrows/Z/X and WASD/F/G, first two standard-layout gamepads, a small left-stick dead zone, and dropping oldest audio samples on overrun.
- Ebitengine v2.9.8 APIs must compile for the existing gamepad and audio adapters; host imports remain isolated from headless orchestration. Linux startup also depends on Cgo, a C compiler, X11/XWayland, GLX/Mesa, and a working audio backend.
- `Step` can cross the raster boundary by whole-instruction granularity. Preserve all reported machine ticks and accept the decision-recorded boundary overshoot.
- Ebitengine's reader may continue consuming while updates are suspended. Bounded silence-on-underrun and clearing residual samples on resume prevent host audio demand from becoming a timing source.
- Platform startup depends on display/graphics/audio services. The historical v2.10.6 `initEGL` crash explains why that release was abandoned. On this host the default Wayland/NVIDIA EGL path crashes, while `EGL_PLATFORM=x11` allows the v2.9.8 app to create its X11 window. This host-specific workaround does not replace interaction testing with a legally obtained ROM.

## Focus and Audio Lifecycle Audit: Ordered Fix/Test Plan

The audit found a host lifecycle mismatch: the adapter currently uses `SetRunnableOnUnfocused(true)` and polls focus from `Update`, but Ebitengine v2.9.8 reports `IsFocused()` as true in that mode. The corrected decision is to set `SetRunnableOnUnfocused(false)`, which makes focus meaningful and suspends `Update` while unfocused. The audio callback is therefore the best-effort observation path that signals the coordinator without performing lifecycle work itself. This scoped correction does not change hardware timing or the broader frontend contract.

1. **Restore focus-aware audio reads.** In `internal/frontend/ebiten.go`, call `ebiten.SetRunnableOnUnfocused(false)` and wrap the existing `pcmQueue` in a `focusAwareReader` for the player's source. Its `Read` polls concurrent-safe `ebiten.IsFocused()`. When false, it zero-fills the full destination, atomically marks focus loss observed, returns its full length, and does not read or consume the queue. Add an internal helper that takes an explicit focused bool so silence, queue preservation, marker transitions, and no-machine-advancement behavior can be tested without initializing Ebitengine.
2. **Consume the marker on resumed updates.** In `ebitenGame.Update`, atomically consume the reader's observed-unfocused marker. If set, call `coordinator.update(false)` first so both logical controller states are released, queued PCM is cleared, stepping/frame credit is suspended, and the current player is paused and closed. Then call `coordinator.update(ebiten.IsFocused())`; on regain this polls/submits complete states, rebases pacing, clears stale queued samples, and creates a fresh player before any machine step. Propagate either transition error. Keep `Update` and the reader as the only bridge; do not perform coordinator/player lifecycle operations on the callback goroutine.
3. **Keep the player lifecycle on v2.9.8 APIs.** Preserve the existing single audio context and replaceable-player lifecycle. Loss calls `Player.Pause()` followed by `Player.Close()`; regain creates a fresh player from the same context and queue reader, configures its buffer, then plays it. Keep shutdown cleanup and contextual errors. Do not use `PauseAndStopReading`.
4. **Add deterministic headless regression tests.** In `internal/frontend/frontend_test.go`, test the bool-injected reader helper with a prefilled queue: an unfocused read returns full-length silence, marks observation, and leaves queued bytes untouched; a focused read delegates normally and does not mark loss. Test marker consumption/transition across repeated updates, ensure a marked loss runs `update(false)` before the subsequent focused update, and verify no emulated machine advancement occurs from reads or while suspended. Existing coordinator tests cover release, queue clearing, player close/recreation, complete-state resampling, rebase, and ordering before stepping; extend only where needed to connect marker behavior.
5. **Document and preserve the best-effort limitation.** If the audio backend does not request reads while unfocused, the atomic marker may not be set. Ebitengine still suspends `Update`, but the application cannot guarantee the internal player buffer is flushed until an unfocused read is observed. Do not claim perfect stale-buffer handling or change the selected focus policy to keep updates runnable.
6. **Verify the scoped change and repository gates.** Focused frontend tests, uncached full tests, frontend race test, vet, and CLI build pass on Go 1.24. A bounded synthetic-ROM launch still crashes at GLFW window creation. Do not change roadmap status until supported desktop launch and interaction are verified.

| Audit area | Regression cases | Verification |
| --- | --- | --- |
| Focus-aware reader | Explicit focused/unfocused helper; unfocused read fills all bytes with silence, returns full length, atomically sets marker, preserves queued PCM, and does not advance the machine; focused read delegates without marking | `go test -count=1 ./internal/frontend` |
| Focus marker/update | Marker is consumed once; resumed `Update` processes `coordinator.update(false)` before `coordinator.update(IsFocused())`; coordinator releases both ports, clears queue, closes player, then submits complete resumed states and recreates player before stepping | `go test -count=1 ./internal/frontend`; `go test -race -count=1 ./internal/frontend` |
| Backend limitation | Document that if the audio backend suspends reads while unfocused, no marker is guaranteed and internal-player buffering cannot be guaranteed flushed before an unfocused read is observed | Decision and milestone text; plan acceptance |
| Required gates | Focused frontend tests, frontend race test, uncached full tests, vet, and CLI build pass; desktop launch remains blocked by GLFW window creation | `GOTOOLCHAIN=go1.24.0 go test -count=1 ./internal/frontend`; `GOTOOLCHAIN=go1.24.0 go test -race -count=1 ./internal/frontend`; `GOTOOLCHAIN=go1.24.0 go test -count=1 ./...`; `GOTOOLCHAIN=go1.24.0 go vet ./...`; `GOTOOLCHAIN=go1.24.0 go build ./cmd/mastersystem` |

Acceptance for this audit: Ebitengine uses `SetRunnableOnUnfocused(false)`; focus loss is observed only when the audio reader runs and marks it; an observed marker causes the unfocused coordinator transition before the current focus state is processed; focus regain refreshes both controllers, rebases, and recreates the player before stepping; headless helper tests verify silence, marker behavior, queue preservation, and no machine advancement. The no-audio-read case remains explicitly best-effort: do not promise an internal player-buffer flush until an unfocused read is observed. The hardware decision selects these semantics, so no unresolved hardware or scope question blocks implementation.
