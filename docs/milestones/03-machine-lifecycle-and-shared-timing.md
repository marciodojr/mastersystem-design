# Milestone 3: Machine Lifecycle and Shared Timing

**Status:** Complete, as recorded by the authoritative [roadmap](../roadmap.md). This document remains the milestone plan and acceptance record; it does not set roadmap status.
**Hardware decision record:** [Machine lifecycle and shared timing decisions](../hardware-decisions/03-machine-lifecycle-and-shared-timing.md)
**Boundary:** Existing generic timing/lifecycle contracts do not yet constitute a ROM-backed, CPU-stepped machine. This milestone remains instruction-stepped and does not implement VDP frames or bus-cycle timing.

## Completion Evidence

- [ROM-backed construction](../../internal/emulator/machine.go) validates configuration and devices, loads copied ROM bytes, constructs the system bus, wires it to the CPU for memory and I/O, and resets the owned machine graph. The generic clock-only `NewMachine` path remains available.
- Each machine `Step` executes one CPU step and advances devices in registration order using the returned `StepResult.MachineTicks`, then updates machine time by that same delta. Logical IRQ levels are sampled at the instruction boundary; a request raised during device advancement is eligible at the next step boundary.
- Reset restores bus-owned cartridge mapping and RAM, resets devices in stable order, resets CPU interrupt/acknowledge state, and returns machine time to zero. Step overflow is preflighted against the maximum representable `uint32` result before CPU or device state changes.
- [Headless machine tests](../../internal/emulator/contracts_test.go) cover synthetic-ROM construction and wiring, instruction-step timing and device order, IRQ handoff, reset/replay, and overflow preflight without a frontend or host devices. The roadmap records 3,585 passing focused integration/dependency tests, plus passing `go test ./...` and `go vet ./...`.

No VDP or other peripheral devices are implemented in this milestone, no VDP frames or frame events are generated, and scheduling remains instruction-stepped rather than bus-cycle accurate.

## Purpose

Compose the completed cartridge, memory/system bus, and Z80 CPU into one headless machine that owns reset and the shared integer timeline. Each machine CPU step executes one complete `CPU.Step`, then advances every registered clocked device by exactly the returned `StepResult.MachineTicks`.

## Scope

- Construct a validated SMS II / NTSC machine from configuration and raw ROM bytes, with contextual errors and no partially usable result on failure.
- Wire a loaded cartridge through `bus.System` as both CPU memory and I/O boundary, and attach the CPU and clocked devices to the machine.
- Give the machine sole ownership of CPU stepping, bus/device reset coordination, interrupt handoff, and machine time.
- Preserve exact generic tick advancement. For CPU-driven tick budgets, stop only at a complete instruction boundary and report actual elapsed ticks, including any overshoot.
- Sample logical device interrupt requests at CPU instruction boundaries, with deterministic combination and acknowledge-byte policy.
- Keep machine construction, reset, stepping, and CPU/device interaction testable with synthetic ROMs and in-memory fakes, without frontend, host audio, wall-clock pacing, or commercial ROMs.

## Non-goals

- VDP, PSG, or controller implementation; real device I/O; video rendering; and audio synthesis or playback.
- VDP-generated interrupts, VDP status behavior, scanline state, completed frames, frame callbacks, or pixel output. `NTSCFrameTicks` may be used as a deterministic elapsed-time/frame-duration budget only; it does not produce a frame.
- Per-T-state or per-bus-cycle scheduling, timestamped bus accesses, wait states, contention, CPU/device race accuracy, or sub-instruction interrupt sampling.
- Frontend launch, host pacing, shutdown/resource ownership, BIOS behavior, or claims of commercial-ROM compatibility.

## Integrated Contract Context

- `internal/emulator/profile.go` defines the selected profile's integer tick relationships, including three machine ticks per Z80 T-state and `NTSCFrameTicks == 179208`. The frame-duration value is elapsed time, not a generated frame.
- `internal/emulator/machine.go` retains generic clock-only advancement and provides ROM-backed construction, CPU/bus ownership, instruction stepping, reset coordination, IRQ handoff, and overflow preflight. Device objects are machine-owned for scheduling; the device slice itself is copied.
- `internal/cpu/z80` supplies exact instruction `StepResult` timing and the separate IRQ and acknowledge-byte inputs. `internal/bus/system.go` supplies CPU memory and I/O routing and resets cartridge mapping and RAM; `internal/cartridge` loads and copies supported raw ROM data.
- `internal/emulator/contracts_test.go` covers ROM-backed startup, step timing/order, reset/replay, IRQ handoff, and overflow alongside the headless contracts.

## Dependencies

- Depends on Milestone 0 for configuration/profile, the integer machine timebase, `ClockedDevice`, and separate CPU memory and I/O interfaces.
- Depends on Milestone 1 for raw ROM loading, deterministic cartridge reset, mirrored RAM, and `bus.System` routing/reset.
- Depends on Milestone 2 for deterministic CPU reset, instruction-level `StepResult` timing, and logical `/INT` input.
- Does not depend on a VDP, PSG, input implementation, frontend, host clock, or audio device. Fake clocked/interrupt sources are sufficient to verify integration.

## Ordered Integration Steps

1. **Construct the owned hardware graph.** Validate `Config`, load/copy the raw ROM with `cartridge.Load`, create `bus.System`, and construct the CPU with the system bus as its memory and I/O boundary. Attach clocked devices in an explicit, stable order. Return contextual construction errors and no usable machine on failure. A successful machine starts with machine time zero, CPU at its documented reset state, cartridge banks 0/1/2, and cleared RAM. Exact public constructor names are implementation details.
2. **Implement one deterministic machine step.** Before stepping, sample the combined logical interrupt request and update the CPU input. Preflight timeline capacity so an overflow cannot leave CPU state advanced while machine time and devices remain behind. Call `CPU.Step()` exactly once. Use its `MachineTicks` without recalculating the conversion, advance each clocked device once by that same delta in stable registration order, then update `Machine.Now` by the same delta. Maintain `MachineTicks == TStates * Profile.TicksPerZ80TState` for the supported profile.
3. **Define the interrupt handoff.** Keep interrupt request state separate from acknowledge data. Device-facing request sources expose or provide a logical asserted level for the machine to poll; combine multiple asserted sources with logical OR and pass the result to the CPU before its next step. A request raised while advancing devices can affect the next instruction boundary, never the instruction just executed. Leave the acknowledge value at `$FF` unless an explicitly modeled source supplies another value. Use fake request sources in this milestone; do not imply VDP request generation.
4. **Coordinate repeatable reset.** Reset bus-owned cartridge mapping and RAM first, reset clocked devices in stable construction order, then reset CPU with interrupt request deasserted and acknowledge byte `$FF`. Set machine time to zero as part of the completed reset. Repeated resets and subsequent runs from identical inputs must reproduce state, device deltas, and tick totals. This is emulator reset policy, not a claim about simultaneous physical chip reset.
5. **Preserve elapsed-tick semantics.** Keep exact arbitrary `Advance(ticks)` for clock-only use and verify the 179,208-tick nominal NTSC raster-duration budget as elapsed time. If a CPU-run-to-budget operation is provided, execute whole steps until the target is met or exceeded, then report actual elapsed ticks/overshoot. Do not split a step or label the budget a generated video frame.

## Deliverables

- A machine composition path that validates configuration and ROM input, wires CPU/cartridge/bus/memory, and returns contextual errors.
- Machine-owned deterministic CPU stepping and shared clocked-device advancement driven by `StepResult.MachineTicks`.
- A documented logical interrupt handoff and deterministic reset order, with acknowledge data kept separate and `$FF` retained as the default.
- Headless integration tests for construction, failure cases, reset, deterministic stepping, tick-budget overshoot where supported, and CPU/device/interrupt interaction.
- Roadmap evidence limited to these contracts and tests; no frame, VDP interrupt, or hardware-cycle-accuracy claims.

## Verification

Run focused integration and dependency tests, then the full suite:

```sh
go test ./internal/emulator ./internal/cpu/z80 ./internal/bus ./internal/cartridge ./internal/memory
go test ./...
```

The focused tests should verify:

- Successful default-profile construction with a generated supported ROM; invalid configuration and unsupported ROM size return contextual errors without a usable machine.
- Initial PC, machine tick zero, cartridge mapping, and RAM state; CPU fetches a synthetic program through the system bus.
- Exactly one CPU step per machine step; the exact returned `MachineTicks` delta reaches every device and `Machine.Now`, with the three-ticks-per-T-state invariant.
- Stable advancement order; a tick overflow does not advance devices or leave CPU/time inconsistent.
- Reset clears CPU state/accounting and interrupt input, restores cartridge/RAM/device state, and returns the timeline to zero; reset-and-run repetition is deterministic.
- A fake interrupt source is handed to the CPU at instruction boundaries, including assert/deassert behavior and CPU masking/EI behavior; no VDP behavior is asserted.
- Exact clock-only advancement by arbitrary deltas and 179,208 ticks. Any CPU-driven target stops at an instruction boundary and reports deterministic overshoot; tests assert no frame output or event.
- No frontend, host window/audio API, or wall-clock pacing is required.

## Risks and Boundaries

- Advancing devices before the CPU, or recalculating ticks instead of using `StepResult.MachineTicks`, can desynchronize CPU and machine time. Assert exact deltas and event order.
- Overflow discovered only after mutating CPU state can leave a partially advanced machine. Preflight the next-step headroom or define a failure path that does not claim synchronized state; do not add rollback machinery for current non-failing device advancement.
- Sampling interrupts during device advancement or inside CPU execution would imply sub-instruction accuracy that the current core does not provide. Restrict handoff to instruction boundaries.
- Unstable device ordering can make behavior hard to reproduce. Keep registration and reset order explicit; ordering is a deterministic project policy, not a physical chip sequence.
- `NTSCFrameTicks` may be mistaken for VDP functionality. Describe it only as a frame-duration timing unit until a later VDP milestone implements actual raster state and frame output.
- CPU execution remains indivisible at instruction granularity. This milestone cannot establish bus-cycle timing, wait states, or CPU/device race accuracy.

## Acceptance Criteria

- CPU, cartridge, memory/system bus, and clocked devices are wired into an owned machine instance from validated configuration and supported raw ROM bytes.
- Machine stepping executes one CPU step, advances devices by that result's `MachineTicks`, and updates the shared timeline deterministically; reset restores CPU, bus-owned cartridge/RAM, devices, interrupts, and time.
- Logical interrupt requests are handed to the CPU at instruction boundaries with deterministic multi-source combination and a separate `$FF` default acknowledge value.
- Headless integration tests cover construction/failure, startup state, reset, deterministic stepping, overflow behavior, and CPU/device/interrupt interaction using synthetic data and fakes.
- `NTSCFrameTicks` is treated as elapsed-time budget only; no VDP-generated frame or interrupt is claimed. Execution remains instruction-stepped with bus-cycle scheduling deferred.
- `go test ./internal/emulator ./internal/cpu/z80 ./internal/bus ./internal/cartridge ./internal/memory` and `go test ./...` pass without frontend or host-device setup.
- **Roadmap exit criterion:** a machine can be constructed and stepped deterministically in tests without host UI or audio.