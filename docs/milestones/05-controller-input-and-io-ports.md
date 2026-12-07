# Milestone 5: Controller Input and I/O Ports

**Roadmap status:** Complete, as recorded by the [roadmap](../roadmap.md). The approved V/H routing and TH-forwarding follow-on is implemented and covered by focused tests; this plan update does not change roadmap status.
**Hardware decision records:** [Controller input and I/O port decisions](../hardware-decisions/05-controller-input-and-io-ports.md); [approved V/H counter read addendum](../hardware-decisions/2026-12-06-vh-counter-reads.md)
**Outcome:** Machine tests cover logical controller state, effective TH transition forwarding, and direction-aware V/H counter reads using synthetic data, without a frontend or host device.

## Purpose

Milestone 5 implements the standard SMS II / NTSC two-controller input path and `$3F` system I/O control, with machine-level routing that preserves the existing VDP behavior and CPU/bus I/O boundary.

## Current Logical Input Contract

- `internal/input` defines `Port1` and `Port2`, the logical buttons `ButtonUp`, `ButtonDown`, `ButtonLeft`, `ButtonRight`, `Button1`, and `Button2`, and `ControllerState{Buttons}`.
- `ControllerSink.SetState(port, state)` accepts logical held-button state without host key codes or frontend types. The frontend is responsible for mapping host input to these logical values; `internal/input` and `internal/emulator` remain host-independent.
- Map `Port1` to controller connector A and `Port2` to connector B. Map `Button1` to TL (also labeled Start on a standard SMS pad) and `Button2` to TR. There is no separate Start signal.
- A submitted state is the complete current state for that controller, independent of the other port. Applying an update affects the next controller-port read; no frame sampling, debounce, or queued transition timing is introduced.

## Sourced Hardware Facts

These describe the standard controller interface and SMS I/O map, not project reset or open-bus policy.

- Each standard controller exposes Up, Down, Left, Right, TL/Button 1, and TR/Button 2. Controller inputs are active-low: an unpressed line is high and a pressed line is low.
- `$DC` bits 0-5 are controller A Up, Down, Left, Right, Button 1, and Button 2 respectively. Bits 6-7 are controller B Up and Down.
- `$DD` bits 0-3 are controller B Left, Right, Button 1, and Button 2. Bits 6-7 report controller A and B TH respectively. On SMS II, bit 4 has no polled reset button; bit 5 is the cartridge CONT signal, not a standard controller button.
- `$3F` controls the TR/TH direction and output-level bits. Direction bits 0-3 correspond to A TR, A TH, B TR, and B TH (`1` input, `0` output). Output-level bits 4-7 correspond to those same lines (`1` high, `0` low).
- Reads of controller ports mirror `$DC` across even addresses `$C0-$FE` and `$DD` across odd addresses `$C1-$FF`. Writes to `$3F` mirror across odd addresses `$01-$3F`.
- `$80-$BF` is the mirrored VDP data/control/status region. Across `$40-$7F`, even reads select the V counter, odd reads select the H counter, and every write is PSG-owned, including `$7E/$7F`. Port assignment therefore depends on both address and transaction direction.
- TH can be driven and read back; specialized peripherals use TH transitions for behavior such as lightgun counter latching. That peripheral behavior is not part of this milestone.

## Project Policies

These are deterministic emulator choices from the [hardware decision record](../hardware-decisions/05-controller-input-and-io-ports.md), not claims about physical power-on state or analog bus behavior.

- Initialize both controller states as released. Build each controller byte from `$FF`, clearing only the documented bit for each held logical button. Keep `$DD` bits 4 and 5 high for the SMS II baseline.
- Initialize `$3F` to `$FF`, which selects input direction for all four lines and high output latches. `$3F` is write-only in this scope: reads of it and its mirrors return the machine's deterministic unclaimed-read value `$FF`.
- For controller reads, resolve TR from the active-low `Button2` state when configured as input. When configured as output, report the corresponding `$3F` output latch at `$DC` bit 5 for A or `$DD` bit 3 for B.
- On `$DD`, resolve each TH bit high when configured as input and no TH-capable peripheral is attached. When configured as output, report the corresponding `$3F` output latch in bit 6 (A) or bit 7 (B). Forward effective TH level transitions to the VDP for H-latch capture; lightgun behavior remains excluded.
- Compare the effective TH line levels before and after each `$3F` write and forward each actual level transition to the VDP for H-counter capture. A change to an output latch while TH is configured as input is not a driven transition; switching direction only causes capture if the effective line level changes. This is instruction-boundary sampling under the existing scheduler.
- Keep controller state and `$3F` register state independent. A controller update does not alter direction/output bits, and a `$3F` write does not alter held buttons.
- Reset returns controller states to released and `$3F` to `$FF`. This is repeatable machine-reset policy, not a claim about physical register or switch power-on state.
- Unclaimed reads return `$FF` and unimplemented writes are ignored. These are deterministic project defaults, not universal electrical open-bus claims.

## Scope

- The original completed scope is two standard digital controllers, host-independent logical button state, active-low `$DC/$DD` reads and mirrors, `$3F` TR/TH direction and output-latch behavior, deterministic machine routing, and reset. The approved follow-on adds effective TH transition forwarding and direction-aware `$40-$7F` reads; writes across that range remain PSG-owned.
- The selected `$FF` behavior for unclaimed reads and ignored unimplemented writes is an emulator policy, not a general electrical open-bus claim.

## Non-goals

- Host key mapping, host gamepad APIs, frontend input collection, windowing, or host-specific types in hardware packages.
- PSG implementation or audio output. M5 routes `$40-$7F` writes to the M6 PSG owner but does not implement sound generation.
- Lightgun or other optional peripherals, optical detection, external electrical contention, and sub-instruction TH timing. V/H counter reads and basic H-latch capture on effective TH transitions are included in this approved follow-on.
- Pause input, NMI generation/acceptance, Pause as a controller button, or `$DD` Pause polling.
- Original Master System reset-button behavior, other console models, controller expansion devices, or separate Start input.
- `$3E` memory/media gating, full memory decode changes, cycle-accurate or sub-instruction I/O timing, debounce, commercial-ROM compatibility claims, and analog open-bus emulation.

## Dependencies

- Depends on Milestone 1 for the distinct 8-bit CPU I/O boundary and deterministic unhandled-port behavior.
- Depends on Milestone 3 for ROM-backed machine ownership, reset coordination, and instruction-step integration.
- Uses the completed Milestone 4 VDP port behavior as an existing route to preserve. Routing must not change its `$80-$BF` aliases or VDP protocol.
- The approved follow-on depends on the M4 VDP counter read/latch interface. M5 owns direction-aware machine routing and `$3F` effective TH transition detection/forwarding; coordinate its verification with M4.
- Milestones 0 and 2 provide the transitive SMS II / NTSC profile, host-independent contracts, CPU I/O instructions, and instruction-level timing. No CPU timing changes are required.
- Does not depend on frontend or PSG implementation. Tests use direct logical input updates, system-port access, and synthetic ROM programs.

## Ordered Package Integration Steps
1. **Controller state and mapping delivered.** `internal/input` implements independent controller states, active-low `$DC/$DD` composition, fixed SMS II `$DD` bits 4-5, mirrored reads, `$3F` mirrored writes, TR/TH direction and output-latch resolution, and reset-to-released/`$FF`. See the [port implementation](../../internal/input/ports.go) and [input tests](../../internal/input/ports_test.go).
2. **Machine input and routing delivered.** `Machine` implements `input.ControllerSink`; its direction-aware dispatcher preserves `$80-$BF` VDP behavior and delegates other accesses to controller/system-port decoding. Reset releases both controllers and restores `$3F`. See [machine integration](../../internal/emulator/machine.go).
3. **Synthetic integration coverage delivered.** Tests cover mirrored controller reads, `$3F` writes, wrong-direction and unimplemented accesses, VDP preservation, CPU `IN`/`OUT`, input changes visible on the next `IN`, and reset. See [machine input tests](../../internal/emulator/machine_input_test.go).
4. **Roadmap verification recorded.** The focused test command, uncached full test suite, and `go vet` passed as recorded in the [roadmap](../roadmap.md).

## Approved V/H Counter Follow-On Evidence

The follow-on preserves `$3F` ownership in `internal/input` and V/H state ownership in `internal/vdp`. Machine I/O routes reads across `$40-$7F` by parity and keeps every write in that range PSG-owned, including `$7E/$7F`.

- `TestROMMachineCounterReadMirrorsUseAddressParity` in [machine input tests](../../internal/emulator/machine_input_test.go) and `TestROMMachineRoutesEveryPSGWriteMirrorAndCounterReadMirror` in [machine PSG tests](../../internal/emulator/machine_psg_test.go) cover mirrored even/odd read ownership and PSG write direction.
- `TestPortsReportOnlyEffectiveTHTransitions` in [input tests](../../internal/input/ports_test.go) covers input/output direction, unchanged levels, and rising/falling transitions on either TH line. `TestROMMachineForwardsEitherEffectiveTHTransitionToVDP` in [machine input tests](../../internal/emulator/machine_input_test.go) verifies forwarding to the VDP latch.
- `TestROMMachineCounterReadsAndTHCaptureUseInstructionStepBoundary` in [machine input tests](../../internal/emulator/machine_input_test.go) verifies that reads and captures use the VDP state before that instruction's aggregate device advancement. No intra-instruction timing is claimed.
- `TestVCounterSequenceAndFrameWrap` and `TestHCounterLatchResetCaptureAndStability` in [VDP tests](../../internal/vdp/vdp_test.go) cover V/H state behavior; the [V/H hardware decision](../hardware-decisions/2026-12-06-vh-counter-reads.md) records the approved sequence and timing boundary.

## Deliverables

Delivered behavior and test evidence are summarized above. Hardware facts, deterministic project policies, and scope exclusions remain documented in the linked [hardware decision record](../hardware-decisions/05-controller-input-and-io-ports.md).

## Verification

The roadmap records these checks as passed:

```sh
go test -count=1 ./internal/input ./internal/emulator ./internal/bus ./internal/cpu/z80
go test -count=1 ./...
go vet ./...
```

Tests use generated ROM bytes and synthetic logical input. They verify the selected SMS II / NTSC project contract; they do not establish commercial-ROM compatibility, optional-device support, or finer-than-instruction timing.

## Risks and Boundaries

- Routing remains direction-aware: VDP owns even/odd `$40-$7F` reads, PSG owns all writes in that range, and `$3F` remains input/I/O-owned.
- `$3F` startup/reset value `$FF`, released controller defaults, and `$FF` unclaimed reads are deterministic project policies, not claims about physical power-on or universal bus behavior.
- Logical input changes take effect on subsequent reads. Machine scheduling is instruction-stepped; no frame sampling, debounce, queued event timing, or intra-instruction timing is claimed.
- Counter-read/write direction mistakes could steal PSG writes or leave reads on the `$FF` fallback. Assert every mirror's direction-specific owner; all `$40-$7F` writes remain PSG-owned.
- `$3F` transition detection must use effective pin level, not merely output-latch changes. TH edges and H capture are sampled at the instruction boundary, not at an inferred sub-instruction bus phase.

## Acceptance Criteria
- [x] The machine accepts host-independent logical state for two standard SMS II controllers and exposes the documented active-low `$DC/$DD` mapping.
- [x] `$DC/$DD` and `$3F` mirrors behave as specified; `$3F` direction/output bits control TR/TH readback, and reset releases inputs with `$3F` initialized to `$FF`.
- [x] Machine I/O routing preserves existing VDP `$80-$BF` behavior, routes controller/system accesses by address and direction, and applies deterministic fallback behavior to unimplemented directions.
- [x] Synthetic tests cover mapping and transitions, mirrors, `$3F` and TR/TH behavior, mixed routing, reset, and machine input updates using generated ROM/data only.
- [x] The follow-on tests cover even/odd mirrored reads throughout `$40-$7F`, confirm every write in the range remains PSG-owned, and distinguish direction-specific ownership.
- [x] Effective TH rising/falling transitions from either controller port update the VDP H latch; no effective transition leaves it stable. `$3F` remains I/O-owned and the VDP owns the latch.
- [x] Machine instruction-boundary tests confirm counter reads and TH-triggered captures sample before aggregate device advancement, without claiming sub-instruction timing.
- [x] Explicitly deferred scope remains host key mapping, PSG audio implementation, Pause/NMI, lightgun optics/peripherals, `$3E` memory gating, and cycle-accurate timing. Basic V/H reads and TH-triggered H latching are no longer deferred.
- [x] **Roadmap exit criterion:** machine tests set controller state and observe the expected emulated port values without frontend or host-device dependencies.