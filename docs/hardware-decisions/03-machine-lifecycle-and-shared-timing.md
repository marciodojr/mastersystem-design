# Milestone 3: Machine Lifecycle and Shared Timing

**Status:** Recommended architecture decisions for Milestone 3; implementation is not implied.
**Scope:** Construct, reset, step, and headlessly test one SMS II / NTSC machine using the completed Milestone 1 bus and Milestone 2 instruction-stepped CPU.
**Roadmap status:** This record does not change the roadmap status.

## Decision Summary

Make `internal/emulator.Machine` the sole owner of machine time and the coordinator of the CPU, system bus, and clocked devices. Construct the hardware graph from validated `Config` plus raw ROM bytes; fail construction with contextual errors and return no partially usable machine. A machine step executes exactly one `z80.CPU.Step`, then advances every clocked device by that result's `MachineTicks` in a stable order. Device interrupt levels are sampled and handed to the CPU before its next step.

Scheduling remains instruction-stepped. CPU semantic bus effects happen during `CPU.Step`; the machine cannot interleave devices at individual T-states or bus accesses. This milestone must not claim bus-cycle timing, CPU/device race accuracy, or sub-instruction interrupt sampling.

The existing profile's `NTSCFrameTicks` is a deterministic elapsed-time quantum derived from 342 pixel positions x 262 scanlines x two ticks per position (179,208 ticks). Before a VDP exists this is only a nominal frame-duration interval: no frame boundary event, completed frame, scanline state, or pixels are generated. Preserve exact arbitrary tick advancement for clock-only use; CPU-driven runs to a tick target stop at the first instruction boundary at or beyond that target and report actual elapsed ticks, including deterministic instruction overshoot.

No additional user decision is blocking. Use the existing SMS II / NTSC profile, three machine ticks per CPU T-state, `$FF` default interrupt acknowledge byte, synthetic ROMs, and headless tests as the defaults already established by prior decisions.

## Repository Evidence and Boundaries

- [Architecture](../architecture.md) assigns machine composition, reset, device wiring, and shared timing to `internal/emulator`; the machine owns the integer 10.738635 MHz tick timeline. Host rendering, audio callbacks, and pacing do not advance hardware.
- [Milestone 0 record](../milestones/00-hardware-scope-and-core-interfaces.md) establishes the profile and generic reset/advance, CPU memory/I/O, and host-independent contracts, while explicitly not implementing CPU or devices.
- [Milestone 1 record](../milestones/01-cartridge-memory-system-bus.md) establishes raw ROM loading, deterministic mapping/RAM reset, and separate CPU memory and I/O routing.
- [Milestone 2 record](../milestones/02-z80-cpu-core.md) establishes instruction-stepped execution, exact `StepResult.TStates` and `MachineTicks`, boundary-sampled `/INT`, and excludes per-bus-cycle scheduling.
- `internal/emulator/machine.go` currently provides `ClockedDevice.Reset/Advance`, a copied device slice, `Now`, generic `Advance`, and reset. It does not own a CPU or bus, construct a cartridge, or offer CPU stepping. Device slice copying is shallow: the machine owns scheduling, not deep copies of device objects.
- `internal/emulator/profile.go` validates only the selected SMS II / NTSC profile and defines `NTSCFrameTicks` from the 342 x 262 x 2 geometry. `contracts_test.go` verifies the 179,208-tick value, profile, generic advancement, overflow behavior, and headless interfaces.
- `internal/cpu/z80/cpu.go` exposes `CPU.Step() StepResult`, increments cumulative T-states, and converts each step to three ticks. `StepResult` covers one instruction, interrupt entry, or repeated HALT cycle. The CPU owns neither the shared timeline nor device advancement. `SetInterrupt` and `SetInterruptLine` provide the current interrupt inputs; `$FF` is the reset/default acknowledge byte.
- `internal/bus/system.go` implements the CPU memory and I/O contracts and has a `Reset` method, but is not a `ClockedDevice`. It resets cartridge mapping and clears RAM. The system bus routes I/O only if an I/O handler is supplied.
- `internal/cartridge.Load` validates and copies supported raw ROM bytes and returns errors; `bus.NewSystem` rejects a nil cartridge. The CPU constructor requires memory and accepts an optional I/O implementation.

These are contracts and partial implementations, not evidence that a complete machine currently runs.

## Construction and Ownership

- Validate `Config` before constructing components. Use the approved profile and its integer clock relationships; do not infer region/model from host settings or ROM filename. The current config's audio sample rate is configuration only and does not mean PSG/audio exists.
- Accept raw ROM bytes at the machine boundary and route them through `cartridge.Load`, which copies the image. Then construct the system bus, connect the CPU's `Memory` and `IO` to the bus, and attach the clocked devices available in this milestone. A ROM or unsupported-profile error should identify its construction stage and be returned rather than deferred until stepping.
- The returned machine owns the lifecycle and scheduling of its constructed component instances. Callers must not reset or advance machine-owned devices, CPU, or bus independently. Preserve a clear distinction between machine ownership and the current `NewMachine(config, devices...)` shallow copy of the device slice.
- Retain the generic clock-only constructor/use case if useful for existing contract tests, but do not mistake it for complete ROM-backed machine construction. The machine needs explicit references to the CPU and bus, because neither currently implements `ClockedDevice` and the bus's `Reset` is separate.
- A successful construction starts at machine tick zero with CPU PC at `$0000`, deterministic project CPU reset state, cartridge mapping 0/1/2, and zeroed work RAM according to the existing component policies. The synthetic ROM's first opcode can then be fetched through the system bus.

Exact public constructor names and whether raw ROM bytes or a parsed cartridge are accepted are implementation details, not hardware decisions. Prefer raw bytes at the top-level boundary so validation and component ownership stay inside machine construction.

## Stepping and Shared Time

1. Before each CPU step, update the CPU's logical `/INT` input from the current device interrupt level(s). Keep the acknowledge byte a separate input; retain the CPU's established `$FF` default if no source supplies it.
2. Call `CPU.Step()` exactly once. Its ordered memory/I/O effects occur as part of this call, before any device receives the elapsed interval. Do not recalculate ticks in the machine: use the result's `MachineTicks`, and preserve the invariant `MachineTicks == TStates * Profile.TicksPerZ80TState` for the supported profile.
3. Advance each registered `ClockedDevice` by that same positive tick delta, in a stable machine-owned order, then update `Machine.Now` by the same amount. A device must not independently advance the machine or another device.
4. After all devices have consumed the interval, resample their logical interrupt request levels before the next CPU instruction. This allows device state changes in one interval to affect the next instruction boundary, never a point within the instruction just executed.

Keep device registration order explicit and stable across construction and reset. Independent devices advance over the same elapsed interval; the order is a deterministic project policy, not a claim about a physical sequence among chips. Any later device-to-device/event coupling must define its boundary explicitly rather than relying on incidental slice order. In this milestone, simple clocked test devices are sufficient; VDP/PSG/input implementations do not belong here.

The existing `Machine.Advance(ticks)` remains a useful exact clock-only operation and already rejects timeline overflow before advancing devices. CPU-driven stepping must likewise avoid a partially advanced machine at overflow: preflight sufficient tick headroom for the next CPU step before mutating CPU state, or report a terminal failure without claiming that CPU and machine time remain synchronized. Since current device advancement cannot return errors, do not add speculative rollback machinery. If a future device needs fallible host-resource work, keep that outside emulated `Advance` or define a transactional/error policy before adding it.

## Interrupt Request Handoff

The SMS-relevant maskable request is the Z80's active-low, level-sensitive `/INT`, represented by the CPU API as a logical asserted boolean. The CPU samples it at instruction boundaries. For future device integration, expose/poll a logical request level at the machine/device boundary and pass that level to `CPU.SetInterruptLine` or the existing setter; do not have the CPU inspect VDP state or synthesize an interrupt itself.

When multiple sources are eventually present, the machine should combine asserted level requests with logical OR and keep a source asserted until that device's own pending/enabled conditions clear. The selected VDP is the standard SMS interrupt source; its status and enable behavior belongs to the VDP milestone. `$FF` remains the deterministic acknowledge value absent an explicitly modeled source. The precise electrical data-bus value on acknowledge is not established by the reviewed evidence, so this is policy rather than an SMS II hardware assertion.

Milestone 3 can verify handoff using an injected fake request source and CPU IM 1 behavior; it cannot claim VDP-generated interrupts or VDP status clearing before Milestone 4.

## Reset, Failure, and Shutdown

Define one repeatable project reset sequence, without presenting it as simultaneous physical chip reset timing:

1. Reset the bus-owned cartridge mapping and RAM through `System.Reset`.
2. Reset clocked devices in the same fixed order used at construction, clearing their internal counters and any pending interrupt state.
3. Reset the CPU after memory and interrupt sources are in their reset state; ensure `/INT` is deasserted and its acknowledge input has the established default.
4. Set the machine timeline to zero only as part of the completed reset. Repeated resets must yield the same state and deterministic subsequent stepping.

This order puts memory and request sources into a known state before CPU startup. It is an emulator reset policy. Existing `Machine.Reset` only resets its `ClockedDevice` slice and sets `now` to zero; it does not yet reset a CPU or bus, so this guidance describes required integration work, not current behavior.

Construction errors should be returned and should not expose a partially usable machine. Runtime timing overflow must be explicit and must not silently wrap. `Step` itself currently has no execution error result; do not invent hardware execution errors where CPU operations are deterministic and non-failing. No hardware component currently owns host resources, so a machine shutdown/`Close` API is not required for this milestone. The frontend remains responsible for host windows and audio resources; add machine close semantics only if a future machine-owned component actually acquires resources.

## Deterministic Tick and Frame-Duration Semantics Without a VDP

For the selected profile, the current constants imply:

- One CPU T-state is three machine ticks; one VDP pixel position is two ticks.
- One full NTSC raster-duration quantum is `342 * 262 * 2 = 179,208` machine ticks.
- The active output size is 256 x 192, but active dimensions are not the full raster timing geometry.

Before VDP implementation, tests and callers may deterministically request a tick delta from the clock-only machine or use 179,208 ticks as a repeatable frame-duration-sized budget. This is not a generated frame: there is no scanline/blanking state, VDP interrupt event, frame buffer, or hardware frame-completion callback. Name/document such an operation as elapsed-tick or frame-duration stepping, not as producing a video frame.

CPU execution is indivisible at this scheduling granularity. For a requested CPU-run target, execute whole CPU steps until elapsed time reaches or exceeds the target; return/report the actual elapsed tick count and any overshoot. Do not split a `StepResult` or advance only part of its ticks. Repeated runs from identical machine state and the same ROM/input sequence must produce identical CPU state, device advancement deltas, and tick totals.

The 342-position/262-line geometry and tick relationship are grounded in the selected NTSC profile and the VDP timing reference; exact visual timing and when frame IRQ occurs require the VDP implementation and are not established by elapsed-tick counting alone.

## Headless Verification Guidance

Use generated ROM bytes of a supported size, in-memory devices, and no commercial ROM, window, or audio device. Tests should cover:

- Successful construction from `DefaultConfig` and a synthetic accepted ROM; errors for invalid config and unsupported ROM size; no partially returned machine on failure.
- Correct CPU-to-bus wiring with a tiny synthetic program and deterministic initial PC, ROM mapping, RAM, and machine tick state.
- One CPU `StepResult` per machine step; exact equality of device advancement deltas, `Machine.Now` delta, and `StepResult.MachineTicks`; invariant that ticks equal three times T-states.
- Stable device advancement order, no device advancement on overflow, and reset restoring CPU, cartridge, RAM, device counters, interrupt inputs, and time. Repeating reset/run should reproduce the same results.
- Interrupt handoff at step boundaries with a fake asserted/deasserted source, including CPU masking/EI behavior already covered by CPU tests. Avoid claims about VDP request generation.
- Exact clock-only advancement by arbitrary deltas and 179,208 ticks. For CPU-run-to-budget behavior, assert the deterministic first instruction boundary at/after the budget and report any overshoot; do not assert frame pixels or a VDP event.
- Headless independence: no imports or setup from `internal/frontend`, host window system, host audio API, or wall-clock pacing.

Use existing package tests where possible. Milestone 3 integration tests should complement, not duplicate, the CPU opcode/timing oracle and cartridge/bus unit tests.

## Later-Milestone Integration Boundaries

- **Milestone 4 VDP:** instantiate/reset/advance VDP state from the machine; implement scanlines, actual frame completion/output, VDP registers and ports, and VDP pending/enabled interrupt level. Pixel-accurate races remain beyond Milestone 3 instruction stepping unless a later decision changes the CPU boundary.
- **Milestone 5 input:** connect logical controller state to the machine and implement controller/system I/O port behavior. Host key mapping stays in the frontend.
- **Milestone 6 PSG/audio:** advance PSG from shared emulated time and drain deterministic sample batches; host audio callbacks must not drive emulation.
- **Milestone 7 frontend:** present completed VDP frames, collect input, and play audio without owning or altering the machine clock.

Milestone 3 may leave extension points or use fakes for these contracts, but it must not claim real VDP frames/interrupts, controller reads, PSG samples, or frontend launch.

## Sourced Hardware Facts and Project Policies

Hardware facts used here:

- SMS NTSC system/CPU clock is approximately 3.579545 MHz, conventionally related to a 10.738635 MHz master oscillator by a factor of three. The project selects the integer oscillator-rate tick domain.
- The SMS VDP timing reference describes 342 pixel positions per line and 262 scanlines per NTSC frame. At two machine ticks per pixel position, the project profile's frame-duration quantum is 179,208 ticks. The reference reports nominal NTSC 60 Hz; a full raster duration is not exactly one sixtieth of a second.
- Z80 `/INT` is active-low and level-sensitive; IM 0/1/2 handling is CPU behavior. SMS device request generation and clearing remain device responsibilities.
- The VDP can generate frame and line interrupt requests under its own enable/pending-state rules; that behavior is not present in the current repository's VDP package contract.

Project policies, not claims about physical hardware, are: machine-owned device ordering; CPU-first instruction-boundary scheduling followed by aggregate device advancement; reset ordering above; `$FF` acknowledge default; stopping CPU-driven tick budgets only at instruction boundaries; and treating frame duration as elapsed ticks until a VDP can generate actual frames.

## References

### Hardware references

- [SMS Power: Clock Rate](https://www.smspower.org/Development/ClockRate) — NTSC/PAL system clock derivation and the conventional 3.579545 MHz NTSC rate.
- [Sega Master System VDP documentation by Charles MacDonald](https://www.smspower.org/uploads/Development/msvdp-20021112.txt) — reverse-engineered VDP line/frame timing and frame/line interrupt conditions; not an official Sega specification, and the author notes uncertainty around some timing events.
- [SMS Power: Interrupt Mechanism](https://www.smspower.org/Development/InterruptMechanism) — Z80 interrupt modes, active-low level-sensitive `/INT`, and acknowledge-bus uncertainty.
- [Zilog Z80 CPU User Manual, UM0080](https://www.zilog.com/docs/z80/um0080.pdf) — processor instruction, interrupt, and timing reference.

### Project references reviewed

- [Roadmap](../roadmap.md) — Milestone 3 scope, status, and exit criteria.
- [Architecture](../architecture.md) — package responsibilities and the approved machine timebase.
- [Milestone 0 record](../milestones/00-hardware-scope-and-core-interfaces.md) and [hardware decisions](00-hardware-scope-and-core-interfaces.md) — profile, ownership, and headless boundaries.
- [Milestone 1 record](../milestones/01-cartridge-memory-system-bus.md) and [hardware decisions](01-cartridge-memory-system-bus.md) — ROM, bus, RAM, and reset policies.
- [Milestone 2 record](../milestones/02-z80-cpu-core.md) and [hardware decisions](02-z80-cpu-core.md) — CPU step results, T-state conversion, interrupt input, and timing exclusions.
- [Machine lifecycle contracts](../../internal/emulator/machine.go), [profile and frame-duration constants](../../internal/emulator/profile.go), [headless contract tests](../../internal/emulator/contracts_test.go), [CPU step API](../../internal/cpu/z80/cpu.go), [CPU memory/I/O contracts](../../internal/cpu/z80/bus.go), and [system bus](../../internal/bus/system.go).