# Implementation Plan: Milestone 3 Machine Lifecycle and Shared Timing

## Repository context and hardware decision references

This plan follows the [machine lifecycle and shared timing hardware decision](../hardware-decisions/03-machine-lifecycle-and-shared-timing.md) and [Milestone 3 scope and acceptance criteria](../milestones/03-machine-lifecycle-and-shared-timing.md). The machine owns CPU stepping, bus/device reset coordination, the shared integer timeline, and instruction-boundary interrupt handoff. Scheduling remains instruction-stepped: each CPU step completes before clocked devices advance, so no bus-cycle timing, CPU/device race accuracy, or sub-instruction interrupt sampling is implied.

Current ownership is split across `internal/emulator/machine.go` (generic config, clocked devices, exact `Advance`, reset), `internal/cpu/z80` (instruction `StepResult`, separate logical IRQ and acknowledge byte, deterministic CPU reset), `internal/cartridge` (`Load` copies and validates raw ROM bytes), and `internal/bus` (`System` implements CPU memory and I/O and resets cartridge mapping/RAM). Existing `NewMachine(config, devices...)` remains the generic clock-only path. The ROM-backed path will be explicit and will return contextual errors without exposing an incomplete machine.

## Ordered implementation sequence with expected files and behavior

1. **Add ROM-backed composition and ownership in `internal/emulator/machine.go`.** Add `NewROMMachine(config Config, rom []byte, devices ...ClockedDevice)`. Validate configuration and device arguments, call `cartridge.Load`, construct `bus.System`, construct `z80.CPU` with that system as both `Memory` and `IO`, and preserve the device slice's caller-specified order. Wrap errors with their construction stage. Initialize through the defined reset sequence. Keep `NewMachine`, `Advance`, `Now`, and `Config` behavior available for clock-only callers.
2. **Add one-step machine scheduling in `internal/emulator/machine.go`.** Provide `InterruptSource` as an optional interface implemented alongside `ClockedDevice`, with a logical `InterruptRequested() bool` level. Combine all source levels with OR. Before each `CPU.Step`, sample levels and update only the CPU IRQ line; do not change its separate `$FF` acknowledge byte. Execute exactly one CPU step, advance every device once by the returned `StepResult.MachineTicks` in registration order, update `Now` by that exact delta, then resample and retain the new IRQ level for the next boundary.
3. **Make overflow handling explicit in `internal/emulator/machine.go`.** Before mutating CPU state, require enough timeline headroom for the largest delta representable by `StepResult.MachineTicks` (`uint32`). If that conservative preflight fails, return an overflow error without stepping the CPU, advancing devices, changing IRQ/acknowledge state, or changing time. This may stop earlier than the exact next instruction requires, but ensures a machine never claims synchronized CPU/device/time after an overflow. Existing generic `Advance` continues to preflight its exact requested delta.
4. **Coordinate deterministic reset in `internal/emulator/machine.go`.** Reset bus-owned cartridge mapping and RAM first, reset clocked devices in stable registration order, reset CPU after request sources are clear (restoring IRQ false and acknowledge `$FF`), and set machine time to zero at the end. Clear any machine failure state if one is needed by implementation; the preflight design should not need a terminal state. Construction and repeated resets use this same order.
5. **Add focused integration coverage in `internal/emulator/contracts_test.go`.** Reuse the current test file and add synthetic accepted-size ROMs and deterministic clocked/IRQ fakes. Cover successful wiring/startup, contextual config and ROM failures with nil machine results, CPU memory and I/O routing through `bus.System`, one-step timing and stable order, IRQ assert/deassert and masking/EI-boundary behavior, reset/re-run determinism, generic exact advancement including overflow, and CPU-step overflow preflight. Do not add a CPU run-to-budget API or test generated frame behavior.

## Unit/integration test matrix, edge cases, and verification commands

| Area | Cases and assertions |
| --- | --- |
| Construction | Default config plus synthetic 8 KiB ROM succeeds; machine time is zero, CPU reset state is deterministic, and the bus fetches the ROM's first opcode. Invalid config and unsupported ROM size return contextual errors and a nil machine. Mutating the caller's ROM slice after construction does not alter the loaded cartridge. |
| Wiring | Assert the CPU's `Memory` and `IO` are the constructed system bus. Execute a tiny synthetic program that reads/writes work RAM and performs an I/O operation; assert memory-mapped RAM behavior and deterministic unhandled-port `$FF` behavior. |
| One-step timing/order | For a known instruction, assert one CPU instruction executes, `StepResult.MachineTicks == StepResult.TStates * 3`, each device receives exactly that delta once, the device event log follows registration order, and `Now` changes by exactly the same delta. |
| IRQ handoff | Fake source levels are OR-combined and sampled before CPU stepping; a request raised during device advancement is retained for the next step, not accepted retroactively. Cover assertion/deassertion, disabled IFF masking, and EI delay using existing CPU semantics. Acknowledge byte remains `$FF` unless independently set by CPU policy; no fake source changes it. |
| Reset | After stepping, changing mapper registers/RAM, asserting IRQ, and advancing fakes, reset restores mapping, zero RAM, CPU reset registers/accounting/IRQ/`$FF` acknowledge, reset devices in registration order, and `Now == 0`. Reset and replay the same ROM/fake sequence and compare step results, device deltas, and final time. |
| Overflow | Generic `Advance` at the tick ceiling remains exact and rejects overflow without device advancement. For ROM-backed stepping, place `Now` inside the conservative `uint32` headroom guard; assert an error with no CPU, device, IRQ, acknowledge, or time mutation. Reset restores a usable machine. |
| Scope boundaries | No VDP/PSG/controller implementation, frontend imports, host pacing, frame output/events, NMI, or CPU-run-to-budget operation is introduced. Existing `NTSCFrameTicks` remains elapsed-time geometry only. |

Run the focused dependency and integration packages first, then the full suite:

```sh
go test ./internal/emulator ./internal/cpu/z80 ./internal/bus ./internal/cartridge ./internal/memory
go test ./...
```

## Acceptance criteria

- `NewROMMachine` validates configuration, loads and copies supported raw ROM bytes through `cartridge.Load`, constructs `bus.System`, and wires the CPU memory and I/O boundaries to that system.
- Construction failures include stage context and return no machine; startup is at tick zero with CPU reset state and default `$FF` acknowledge data.
- Each machine step samples logical IRQ levels at the instruction boundary, executes exactly one `CPU.Step`, advances devices in stable order by that result's `MachineTicks`, updates shared time exactly, and retains post-advance IRQ levels for the next boundary.
- Acknowledge data remains separate from IRQ level and defaults to `$FF`; multiple logical sources combine using OR.
- Reset order is bus, clocked devices, CPU, then timeline zero; repeated reset/replay is deterministic.
- Tick overflow is preflighted before CPU mutation using the representable `StepResult` delta bound; generic exact `Advance` behavior remains intact.
- Headless synthetic-ROM tests cover construction/failure, startup/wiring, exact step/device/time deltas, ordering, IRQ handoff/masking/EI, reset determinism, and overflow.
- No frame, VDP/PSG/controller behavior, bus-cycle timing, frontend, host pacing, or NMI support is claimed. Roadmap, architecture, hardware decisions, milestone plan, and process records are not edited and milestone status is not changed.
- Both verification commands above pass as observed.

## Open questions and risks

- A conservative `uint32`-wide preflight can reject a small next instruction when fewer than `MaxUint32` ticks remain. This is intentionally preferred to mutating CPU state before knowing the exact next step length; the limitation should be documented in the method contract and tested at the boundary.
- Clocked device advancement is currently non-failing. If a future device needs fallible host-resource work, it must not be added to emulated advancement without a separate transaction/error policy.
- Test assertions can inspect private machine components because tests use package `emulator`; avoid public mutable CPU/bus accessors that would weaken machine ownership.
- Instruction-level scheduling cannot represent device changes during an instruction. Interrupts raised by device advancement are eligible only at the following CPU step boundary.