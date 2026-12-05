# Milestone 0: Hardware Scope and Core Interfaces

**Status:** Complete, as recorded in the [roadmap](../roadmap.md).
**Implementation evidence:** Profile/configuration and package interface contracts are implemented in `internal/emulator`, `internal/cpu/z80`, `internal/input`, `internal/vdp`, and `internal/audio`. Headless contract tests and `go test ./...` passed.
**Boundary:** This milestone adds contracts only. It does not implement CPU execution, VDP rendering, audio synthesis, or full emulator support.
**Hardware decision record:** [Milestone 0 hardware decisions](../hardware-decisions/00-hardware-scope-and-core-interfaces.md)

## Purpose

Set the initial Master System hardware scope and define the smallest package contracts needed to implement and test the emulator without coupling hardware behavior to host UI or audio APIs.

## Scope

- Record the target console/model and regional timing/display scope.
- Record the confirmed SMS II / NTSC profile, required initial display mode, and deliberate deferred scope.
- Define package ownership and dependency direction for the existing `internal/` layout.
- Define contracts for CPU memory and I/O access, device reset and clock advancement, machine composition, and host-facing video/audio/input boundaries.
- Keep the contracts usable with in-memory fakes in tests and without a frontend.

## Non-goals

- Implementing CPU instructions, cartridge loading/mappers, memory behavior, VDP rendering, PSG synthesis, or controller hardware.
- Building a window, host audio backend, or complete command-line ROM runner.
- Claiming compatibility with commercial software.

## Dependencies

- No preceding milestone is required. The selected hardware profile and major boundaries are recorded in the linked decision record.
- Existing package layout and `docs/architecture.md` provide the initial architectural context.

## Confirmed initial scope

The hardware decision record confirms a North American NTSC Sega Master System II using the 315-5246 VDP. Mode 4 at 256x192 active pixels is the required initial display. The ordinary two-button digital controllers and SMS PSG are in initial scope. Treat these as project decisions, not implementation evidence.

The following are deferred from initial scope, not permanent limitations: PAL timing; 315-5124-specific behavior; TMS9918-compatible graphics modes; Mark III/SG-1000 compatibility; YM2413/FM audio; light gun and other specialty peripherals; 3D glasses; and nonstandard cartridge mapper behavior. Defer SMS II 224-line mode to a later VDP milestone with timing tests. Do not promise NTSC 240-line output, which the cited VDP reference describes as unstable. The decision record distinguishes sourced hardware facts, selected project scope, and implementation guidance; preserve those distinctions in code and tests.

For timing, `internal/emulator` owns machine time and device advancement. Use integer ticks at the NTSC 10.738635 MHz oscillator rate as canonical machine time; the cited clock relationship is three ticks per Z80 T-state and two ticks per VDP pixel position. PAL, if later approved, uses a separate clock profile rather than redefining a tick. Host rendering, audio callbacks, and host pacing do not advance emulated hardware.

Keep input, video, and audio boundaries host-independent. Input is logical controller state/transitions, never host key codes. Video is a completed native-size frame with deterministic pixel format and explicit ownership/lifetime; the initial target is tightly packed RGB at 256x192, with display-aspect metadata separate from pixel storage. Audio is deterministic mono PCM batches at an explicit sample rate, derived from emulated time; frontends own device negotiation, buffering, playback, scaling, and presentation.

The profile/configuration and interface contracts for this scope are implemented and covered by headless contract tests. These contracts do not implement device behavior, rendering, or audio synthesis.

## Completed work and evidence

### 1. Record the confirmed profile and architectural decisions

- Architecture notes and this plan record the confirmed SMS II / NTSC, 315-5246, Mode 4 / 256x192 target and distinguish deferred scope from permanent non-support.
- Ownership and host-independence guidance is recorded as contracts, not as implemented hardware behavior.
- **Evidence:** scope classifications and architecture boundaries are documented in the decision record and architecture notes.

### 2. Establish package ownership and dependency direction

- Responsibilities are assigned to the existing `internal/` packages, with machine construction and scheduling owned by `internal/emulator`.
- Package contracts preserve the dependency direction and keep host frontend implementations out of hardware packages.
- **Evidence:** package contracts and headless tests are implemented; the roadmap links the relevant contract files and tests.

### 3. Specify time, reset, and CPU access contracts

- `internal/emulator` configuration records the NTSC integer tick profile and CPU/VDP tick relationships; the CPU memory and I/O boundaries are defined without concrete bus dependencies.
- Reset and device-advancement contracts assign coordination to the machine boundary.
- **Evidence:** profile/configuration and interface contracts are implemented. They do not provide CPU execution or cycle-accurate bus scheduling.

### 4. Specify host-independent input and output boundaries

- Host-independent input, frame, and audio-batch contracts are represented in Go types, with host presentation and playback outside the hardware boundary.
- **Evidence:** headless contract tests exercise these boundaries without a window, audio device, or ROM. The types do not implement rendering or synthesis.

### 5. Encode the minimal Go contracts (implementation)

- Configuration types and package interfaces were added at their owning boundaries; fakes exercise contract composition without concrete hardware behavior.
- **Evidence:** headless contract tests passed, and `go test ./...` passed. No placeholder is evidence of working hardware.

### 6. Review against milestone exit criteria

- The hardware scope and interface choices are documented consistently across the decision record, architecture notes, and package contracts.
- Headless tests exercise the contracts, and hardware packages remain independent of host APIs.
- **Evidence:** all Milestone 0 roadmap checklist items and exit criteria have implementation/test evidence; the headless contract tests and `go test ./...` passed.

## Decisions and details for implementation planning

No hardware approval decisions remain open. The Go implementation plan should settle only the interface-level details needed to make the confirmed boundaries precise:

- Exact audio sample rate and PCM representation.
- Concrete pixel packing/channel order, aspect metadata representation, and frame-buffer ownership/lifetime.
- Minimal method signatures, reset semantics, error/unsupported-operation representation, and device advancement granularity as CPU bus timing evolves.
- How the confirmed integer tick relationships are represented in configuration and converted for each device without introducing fractional machine time.

These details must not change the selected hardware scope or make host APIs part of hardware packages without an explicit scope change.

## Risks and boundaries

- Overly broad interfaces can lock later hardware work into abstractions that are not needed; keep contracts minimal and tied to current consumers.
- Mixing host frame pacing with emulated device time can make behavior nondeterministic; the machine must own emulated advancement.
- Interface-only code must not be mistaken for hardware behavior: this milestone is complete because its contract-specific exit criteria are met, not because the emulator can run software.
- The roadmap is authoritative for milestone status; this plan records evidence and does not independently set status.

## Completion criteria

- Hardware/model, regional scope, display modes, and initial exclusions are recorded.
- CPU memory/I/O, clock advancement, reset, and frontend output contracts are documented and represented by minimal Go types/interfaces.
- Contract tests exercise composition without a frontend.
- `go test ./...` passes, and the hardware/frontend dependency boundary is preserved.

These criteria correspond to the Milestone 0 roadmap exit criterion: scope and interface decisions are documented, and the interfaces can be exercised without a frontend. The headless contract tests and `go test ./...` passed, satisfying this milestone's criteria. This completion does not claim CPU execution, VDP rendering, audio synthesis, or full emulator support.