# Implementation Plan: Milestone 0 Hardware Scope and Core Interfaces

## Repository context and hardware decision references

The Go module is `mastersystem` on Go 1.23. Existing `internal/` packages are documentation-only stubs; there are no concrete devices, CPU, frontend, or existing tests. The approved target is North American SMS II with the 315-5246 VDP, Mode 4 at 256x192, standard two-button controllers, and SMS PSG. PAL, other VDP modes/revisions, optional peripherals, and host integrations remain deferred.

This plan follows [the hardware decision record](../hardware-decisions/00-hardware-scope-and-core-interfaces.md), [the Milestone 0 plan](../milestones/00-hardware-scope-and-core-interfaces.md), [the roadmap](../roadmap.md), and [the architecture notes](../architecture.md). It does not change those documents or assert hardware behavior is implemented.

## Ordered implementation sequence

1. Add `internal/emulator/profile.go` with explicit model, region, VDP, and display-mode identifiers; an SMS II / NTSC / Mode 4 / 256x192 profile; and validated machine configuration. Define `Tick` as an unsigned integer count at 10,738,635 ticks per second. Encode three ticks per Z80 T-state, two ticks per VDP pixel position, 342 positions per line, and 262 lines per NTSC frame as integer constants. Configure audio sample rate as an explicit nonzero value (default 44,100 Hz); no host audio API enters this package.
2. Add `internal/cpu/z80/bus.go` with independent memory and I/O read/write interfaces using 16-bit memory addresses and 8-bit ports/data. The CPU package does not import the system bus or concrete devices.
3. Add `internal/emulator/machine.go` with a minimal `ClockedDevice` contract (`Reset`, `Advance(Tick)`) and machine lifecycle methods. The machine owns elapsed ticks, resets devices and its timeline, and forwards each requested integer delta to devices. Reject invalid configuration and tick overflow; this is coordination scaffolding, not instruction scheduling or cycle-accurate bus timing.
4. Add `internal/input/controller.go` for logical controller ports and button state, with no host key or frontend types.
5. Add `internal/vdp/frame.go` for native-size completed-frame data: tightly packed RGB24 bytes, 8:7 display-aspect metadata, and documented caller-owned snapshot lifetime. It defines a boundary only; no rendering is added.
6. Add `internal/audio/batch.go` for deterministic mono PCM batches with an explicit sample rate and signed 16-bit samples. The sample rate is configuration, and sample representation remains an interface-level choice that can be revised/configured in a later audio milestone; no synthesis or playback is added.
7. Add `internal/emulator/contracts_test.go` with fake clocked devices and headless logical input/frame/audio values. Verify profile/tick relationships, configuration rejection, exact delta forwarding, reset behavior, and use of the host-independent data boundaries.

## Unit/integration test matrix and verification

| Area | Focus | Cases |
| --- | --- | --- |
| Profile/config | `internal/emulator` | Default is SMS II / NTSC / 315-5246 / Mode 4 / 256x192; 10,738,635 ticks/sec; 3 ticks/Z80 T-state; 2 ticks/VDP position; frame ticks equal 342 x 262 x 2; reject unsupported or incomplete values and zero sample rate. |
| Machine lifecycle | `internal/emulator` with fakes | Forward a chosen tick delta exactly once to each device; `Reset` resets each fake and returns machine time to zero; reject overflow without changing machine time or advancing devices. |
| CPU boundary | `internal/cpu/z80` | Compile-time fake implements memory and I/O contracts with the declared widths; no concrete CPU behavior is asserted. |
| Host-independent boundaries | `internal/input`, `internal/vdp`, `internal/audio`, exercised from headless contract test | Logical button state contains no host codes; frame dimensions, RGB24 storage, and aspect metadata are representable; mono PCM batch carries configured rate and signed samples. No window, audio device, or ROM is required. |

Run the focused contract tests first with `go test ./internal/emulator ./internal/cpu/z80 ./internal/input ./internal/vdp ./internal/audio`, then run `go test ./...`.

## Acceptance criteria

- The selected profile/config and exact integer NTSC timing relationships are explicit in Go types.
- The CPU can depend on separate memory and I/O contracts without importing concrete bus/device packages.
- The machine owns tick advancement and reset coordination through a typed integer device boundary.
- Logical input, completed-frame data, and audio-batch data are host-independent and documented, with no frontend behavior.
- Headless fakes exercise the contracts and lifecycle without a ROM or host device.
- Focused tests and `go test ./...` pass. This plan and implementation do not update roadmap status.

## Open questions and risks

- No hardware approval question remains open. Tick advancement is deliberately at a device boundary; later CPU work must refine scheduling at bus/timing boundaries without changing the tick unit.
- The initial PCM representation is signed 16-bit mono with an explicit configurable sample rate. Other sample formats can be selected in the audio milestone if needed; this does not block Milestone 0.
- Frame bytes use tightly packed RGB24. The contract documents snapshot ownership so later renderers can choose allocation/copy strategies without exposing host surfaces.
- Interface-only scaffolding can be mistaken for implemented hardware. Tests will verify coordination and data contracts only, not CPU execution, cartridge behavior, rendering, synthesis, or frontend operation.
