# Milestone 4: VDP and Video Output

**Roadmap status:** Complete, as recorded by the authoritative [roadmap](../roadmap.md). The user-approved V/H counter follow-on is implemented and covered by focused tests; this plan update does not change roadmap status.
**Hardware decision records:** [VDP and video output decisions](../hardware-decisions/04-vdp-and-video-output.md); [approved V/H counter read addendum](../hardware-decisions/2026-12-06-vh-counter-reads.md)
**Boundary:** SMS II / NTSC with the 315-5246 VDP in Mode 4 at 256x192. M4 owns V-counter raster values and H-counter latch/read state; M5 owns I/O routing and forwards effective TH transitions. Device advancement remains instruction-stepped; no cycle-accurate CPU/VDP races or frontend presentation are in scope.

## Purpose

Implement deterministic Mode 4 video, raster timing, VDP port behavior, interrupt state, and completed native-size frames within the existing machine and frontend contracts. Keep the VDP headlessly testable and let the machine, not host presentation, own emulated-time advancement.

## Scope

- Implement deterministic project reset state for VDP registers, command/address latch, read buffer, status and IRQ state, raster phase, VRAM, and CRAM, as specified in the decision record. Reset VRAM and CRAM to zero, select Mode 4 / 192-line operation, leave display and IRQ enables off, and produce no frame or pending IRQ on reset.
- Implement the 315-5246's 16 KiB VRAM, 32-byte CRAM, registers `$00-$0A`, and data, control, and status port semantics. Support the two-byte command protocol, buffered VRAM reads, all four operation codes, address increments and wrapping, CRAM mirroring, command-latch clearing, and status-read acknowledgement.
- Own V-counter raster values and H-counter latch/read state. For the selected 262-line NTSC raster in 192-line mode, expose `$00-$DA` on lines 0-218, `$D5-$FF` on lines 219-261, then wrap to `$00`; capture `pixel >> 1` into the H latch only when M5 reports an effective TH level transition. Reset the project H latch to `$00`.
- Bind standard mirrored VDP data and control/status ports through the machine's I/O path. Counter read routing across `$40-$7F` is integrated by M5; writes across that entire range remain PSG-owned. Controller/system-port behavior stays with M5, while lightgun optics and peripheral behavior remain out of scope.
- Render the 192-line Mode 4 background from tile patterns and name-table attributes, including flips, palettes, priority, backdrop, horizontal and vertical scroll, scroll locks, vertical wrap, and left-column masking.
- Render sprites with SAT Y+1 placement, 192-line `$D0` termination, register-selected table bases, 8x8/8x16 size and 2x scaling, X shift, transparency, ordering, background priority, collision, and the eight-sprites-per-line limit/overflow status.
- Advance raster state from exact machine ticks, retaining sub-pixel remainder. Model 342 positions per line, 262 lines per frame, the 192 active lines, frame completion after the full raster, line counter reload/underflow, and frame/line interrupt pending and enable state.
- Produce completed frames through the existing `FrameSource` contract: 256x192 pixels, tightly packed RGB24, separate 8:7 aspect metadata, deterministic 2-bit channel expansion (`component * 85`), and caller-owned snapshot pixels. Emit black pixels while display is disabled.
- Preserve machine scheduling: CPU execution and its I/O side effects complete before the VDP advances by the instruction's reported machine ticks. A VDP interrupt level is sampled by the CPU only at the existing instruction boundary.
- Verify behavior with generated VRAM, CRAM, registers, synthetic ROM data, and fakes only; no commercial ROM or frontend is required.

## Exclusions

- 224-line or 240-line output, legacy TMS9918 modes, 315-5124-specific behavior, PAL timing, and any change to the selected SMS II / NTSC profile.
- Cycle-accurate CPU/VDP bus arbitration, contention, intra-instruction I/O timing, exact horizontal IRQ/counter event placement, mid-scanline register races, or sub-instruction interrupt sampling. Port effects are deterministic at the existing instruction-step boundary, not positioned at their physical intra-instruction raster time.
- Border, sync, overscan, composite/RF generation, analog color calibration, interlacing, host scaling, windowing, presentation, or host pacing.
- Lightguns and their optical/peripheral behavior, 3D glasses, PSG implementation, and controller/system-port implementation. M4 does include V/H counter values and H latch state; M5 supplies TH transitions and direction-aware port routing.
- Claims of physical power-on state, undocumented chip quirks, analog fidelity, or commercial-game compatibility based solely on synthetic tests.

## Dependencies

- Depends on Milestone 0 for the SMS II / NTSC 315-5246 target, Mode 4 dimensions, integer machine tick domain, device contracts, and host-independent `FrameSource` output contract.
- Depends on Milestone 1 for the system bus's separate CPU memory and I/O paths and deterministic port boundary.
- Depends on Milestone 2 for instruction-level CPU timing and logical interrupt input; this milestone supplies a VDP interrupt level but does not change CPU timing.
- Depends on Milestone 3 for machine ownership of time, clocked-device advancement, reset coordination, and instruction-boundary interrupt handoff.
- The counter-state work depends on M5's machine integration to forward effective TH transitions; M5's routing in turn depends on the M4 counter read interface. Coordinate the follow-on as one paired integration while keeping state ownership in M4.
- Does not depend on frontend implementation. Headless VDP tests use direct device advancement where exact tick boundaries are needed; machine tests verify instruction-boundary composition without claiming finer scheduling accuracy.

## Original-Scope Completion Evidence

The following evidence records the original M4 scope and the completed V/H counter follow-on.

- The 315-5246 Mode 4 / 192-line VDP implements reset, registers, VRAM/CRAM access, the data/control/status protocol, raster timing, background and sprite rendering, interrupts, and completed frame output. See [VDP state and ports](../../internal/vdp/vdp.go), [renderer](../../internal/vdp/render.go), and [raster timing](../../internal/vdp/timing.go).
- Synthetic tests in [VDP tests](../../internal/vdp/vdp_test.go) cover reset and port protocol, background pixels and scroll behavior, sprite composition/status, exact timing and IRQ boundaries, and frame format/color/snapshot ownership. `TestBackdropUsesSpritePalette` confirms register `$07` selects sprite CRAM palette entry `$10 + (register $07 & $0F)`, including fine-scroll exposed pixels and left-column masking; it distinguishes that value from the corresponding background-palette entry.
- [Machine VDP tests](../../internal/emulator/machine_vdp_test.go) cover mirrored VDP port routing, CPU-step tick accounting, and an IRQ raised during device advancement being sampled at the next instruction boundary.
- `TestVCounterSequenceAndFrameWrap` and `TestHCounterLatchResetCaptureAndStability` in [VDP tests](../../internal/vdp/vdp_test.go) cover the `$00-$DA, $D5-$FF` V sequence, line/frame wrap, deterministic H-latch reset, representative captured values, and stability until another latch operation.
- `TestROMMachineCounterReadsAndTHCaptureUseInstructionStepBoundary` and `TestROMMachineForwardsEitherEffectiveTHTransitionToVDP` in [machine input tests](../../internal/emulator/machine_input_test.go) cover beginning-of-step sampling and forwarding effective TH changes to the VDP. Mirrored read parity and PSG write ownership are verified in the M5 machine tests.
- Verified frame output is deterministic 256x192 RGB24 with 8:7 aspect metadata and caller-owned snapshots. Verification uses generated data and synthetic ROM bytes, not commercial ROMs.
- The completed scope remains limited to SMS II / NTSC 315-5246 Mode 4 at 256x192. It does not include PAL, legacy or extended-height modes, cycle-accurate CPU/VDP races, frontend or analog output, or claims of commercial compatibility.

## Ordered Implementation Steps

1. **Establish VDP state and reset.** Implement VDP-owned registers, VRAM/CRAM, command/address state, read buffer, status flags, IRQ pending/enables, raster counters, and pixel-phase remainder in `internal/vdp`. Apply the documented deterministic reset policy and test reset repeatability, including zeroed memories and no initial frame or IRQ.
2. **Implement port protocol.** Add register writes, both control-command bytes and operation decoding, data reads/writes, buffered VRAM prefetch, CRAM access/mirroring, address increment/wrap, and status reads that clear pending frame/line IRQ and sprite flags and reset the half-command latch. Test command ordering, all operations, latch clearing, and address behavior with generated data.
3. **Implement Mode 4 background composition.** Decode tile bitplanes and name-table entries, palette and priority attributes, backdrop, scroll and lock bits, vertical wrap, and left-column masking into the active pixel area. Use synthetic tiles and table entries to assert exact pixels for each behavior.
4. **Implement sprite evaluation and composition.** Decode SAT entries and register-selected bases, apply Y+1, termination, size/scaling and X shift, and compose transparent/opaque pixels with SAT ordering and background priority. Set collision and overflow according to opaque overlap and scanline selection rules, including matching transparent or off-screen sprites in the eight-sprite limit tests.
5. **Implement raster timing and interrupt state.** Convert exact machine ticks to VDP pixel positions while retaining odd-tick remainder. Advance line/frame boundaries, active rendering, frame completion, line-counter load/decrement/reload/underflow, and enabled frame/line IRQ levels. Verify exact boundaries directly and verify machine integration only at instruction-step granularity.
6. **Implement completed-frame output and machine I/O integration.** Expose completed native-size frame snapshots through `FrameSource`, convert CRAM components deterministically to RGB24, preserve caller ownership across later frames, and route mirrored data/control/status ports through the existing machine I/O boundary. Keep rendering and VDP state independent of frontend APIs.
7. **Complete synthetic and integration verification.** Add focused tests beside `internal/vdp` and a small headless machine integration test using synthetic ROM bytes. Match every roadmap checklist item and acceptance criterion below; document any failure as an implementation blocker rather than broadening the approved hardware scope.

## Approved V/H Counter Follow-On Evidence

The follow-on is implemented within the approved SMS II / NTSC instruction-step boundary. `internal/vdp` owns the raster-derived V value and resettable H latch; M5 forwards effective TH transitions and routes counter reads by parity. `pixel >> 1` remains the selected deterministic approximation, not cycle-accurate timing or optical positioning.

- `TestVCounterSequenceAndFrameWrap` and `TestHCounterLatchResetCaptureAndStability` in [VDP tests](../../internal/vdp/vdp_test.go) cover the full selected V sequence, the line-218/219 transition, frame wrap, H reset/capture values, and latch stability.
- `TestROMMachineCounterReadMirrorsUseAddressParity` and `TestROMMachineCounterReadsAndTHCaptureUseInstructionStepBoundary` in [machine input tests](../../internal/emulator/machine_input_test.go) cover mirrored even/odd reads and sampling before aggregate device advancement.
- `TestPortsReportOnlyEffectiveTHTransitions` in [input tests](../../internal/input/ports_test.go), together with `TestROMMachineForwardsEitherEffectiveTHTransitionToVDP`, covers effective rising/falling transitions from either controller port and excludes latch changes that do not alter the driven TH level.
- `TestROMMachineRoutesEveryPSGWriteMirrorAndCounterReadMirror` in [machine PSG tests](../../internal/emulator/machine_psg_test.go) verifies direction separation: reads return VDP counters by parity, while every `$40-$7F` write remains PSG-owned.

## Deliverables

- A resettable, clocked 315-5246 Mode 4 VDP implementation in `internal/vdp`, including register, VRAM/CRAM, port-command, status, raster, rendering, and IRQ state.
- Deterministic background and sprite rendering for the approved 256x192 active image, including documented scroll, priority, transparency, collision, and per-line sprite-limit behavior.
- Machine-integrated mirrored VDP I/O ports and instruction-boundary logical interrupt output without changing the existing CPU/device scheduling contract.
- Completed `FrameSource` frames with 256x192 RGB24 data, 8:7 aspect metadata, tightly packed bytes, deterministic component conversion, and caller-owned pixel snapshots.
- Synthetic unit and integration tests for port/address behavior, registers, background and sprites, scrolling and left-column behavior, raster/frame timing, IRQ/status acknowledgement, and frame format/ownership.

## Verification

The roadmap records the repository checks as passed. Counter-specific evidence is provided by the focused tests listed above; these deterministic tests do not establish cycle accuracy or broad ROM compatibility.

The [authoritative roadmap](../roadmap.md) records these verification commands as passed:

```sh
go test ./internal/vdp ./internal/emulator ./internal/bus ./internal/cpu/z80
go test ./...
go vet ./...
```

The focused synthetic coverage includes:

- **VRAM, CRAM, registers, and ports:** each control operation and register selection/value; command order; read-buffer prefetch; data read/write behavior; data/status reads clearing the command latch; address increment and `$4000` wrap; CRAM's 32-byte mirroring; register reset and defined ignored writes.
- **Background and palette:** bitplane decoding; tile index and row/column lookup; horizontal/vertical flips; palette select; priority versus opaque background; backdrop and display-disabled black; horizontal coarse/fine scroll; top-two-row horizontal lock; rightmost-eight-column vertical lock; 224-pixel vertical wrap; leftmost-eight-pixel backdrop mask.
- **Sprites:** Y+1 position; 8x8 and 8x16 tile selection; low tile-bit handling in 8x16 mode; 2x scale; table bases; X shift; transparent color zero; SAT ordering; sprite collision and background priority; eight matching sprites per line and overflow; `$D0` terminator; overflow selection including transparent and off-screen matches.
- **Raster and interrupt state:** exact pixel, line, active-display, vblank/frame-pending, and full-frame boundaries; two machine ticks per pixel position with odd-tick remainder; 342 positions per line, 262 lines per frame, 192 active lines, and 179,208 ticks per raster; line-counter load/decrement/reload/underflow; frame and line IRQ enable gating; combined logical IRQ; status-read clearing of both pending IRQs, overflow, and collision.
- **Machine integration boundary:** mirrored VDP I/O accesses reach the device; CPU finishes the instruction before devices advance by `StepResult.MachineTicks`; an IRQ raised during device advancement is eligible at the following CPU instruction boundary. Do not assert intra-instruction port timing or CPU/VDP race behavior.
- **Approved counter follow-on:** V reads follow `$00-$DA` on lines 0-218 and `$D5-$FF` on 219-261, then wrap to `$00`; H latch captures on effective TH transitions from either controller port and remains stable until another transition. Machine tests verify beginning-of-instruction-step sampling for V reads and TH captures, with no sub-instruction timing assertion. M5 tests cover port mirrors and read/write ownership.
- **Frame contract:** dimensions 256x192; RGB24 format and exact `256 * 192 * 3` tightly packed byte count; 8:7 aspect metadata separate from pixel dimensions; exact RGB channel order and `component * 85` conversion; black output while disabled; caller-owned snapshots remain unchanged after later frames; host pacing does not advance the VDP.

All tests use generated data and run without a frontend, host audio/video devices, or commercial ROMs. Passing synthetic checks establishes the selected deterministic project behavior only; it does not prove analog fidelity, undocumented hardware behavior, or commercial-ROM compatibility.

## Risks and Boundaries

- Incorrect control-command sequencing or failure to clear the command latch can make subsequent data operations target the wrong address. Test each operation, read-side latch reset, and address wrap independently.
- VRAM read prefetch is easy to shift by one byte; assert the first buffered result and subsequent address/data sequence explicitly.
- Background priority, sprite transparency, sprite ordering, collision, and overflow depend on separate opaque-pixel and scanline-selection rules. Use small patterns that distinguish those rules, including transparent/off-screen sprites in overflow coverage.
- Integer tick-to-pixel conversion must retain remainder because CPU step deltas are multiples of three while VDP positions consume two ticks. Advance across repeated odd-tick boundaries and compare with a single combined delta.
- Frame and line IRQ pending state is distinct from enable bits, and status reads acknowledge both sources and sprite flags. Verify pending persistence while disabled, output gating, and acknowledgement separately.
- The active output excludes raster borders and sync, while frame completion follows all 262 lines. Assert 192 rendered lines and exactly one frame event per full raster, not per active region.
- Returned pixels must not alias mutable working storage. Retain one frame snapshot across a later render and verify the first snapshot is unchanged.
- CPU instructions complete before VDP advancement; I/O and IRQ effects therefore cannot be assigned physical intra-instruction positions. Keep documentation and tests explicit about this deterministic boundary and make no cycle-accurate race claims.
- H capture uses the addendum's deterministic `pixel >> 1` approximation and beginning-of-step sample point. It is not a cycle-accurate lightgun coordinate or proof of exact SMS II H-counter timing.
- A headless frame contract does not implement host presentation. Keep scaling, aspect correction, display pacing, and window lifecycle outside this milestone.

## Acceptance Criteria

- The 315-5246 VDP is deterministically reset and implements registers `$00-$0A`, the 16 KiB VRAM and 32-byte CRAM, mirrored data/control/status port behavior, buffered reads, address increments/wrap, and status acknowledgement as specified by the decision record.
- Mode 4 background and sprite behavior is implemented for 256x192, including palettes, tile attributes, priority, backdrop, scrolling/locks, left-column masking, sprite size/scaling/positioning, transparency/order, collision, terminator, and eight-sprite line overflow.
- Raster advancement uses exact machine ticks and retained sub-pixel remainder; 342 positions by 262 lines produce a 179,208-tick raster, with only 256x192 active pixels rendered and frame completion at the full-raster boundary.
- Frame and line interrupt pending/enabled state produces the combined logical IRQ level, and status reads clear pending IRQ and sprite status as specified. CPU sampling remains at instruction boundaries.
- Completed frames satisfy the existing 256x192 RGB24 `FrameSource` contract with 8:7 aspect metadata, tightly packed RGB triples, deterministic color expansion, display-disabled black output, and caller-owned snapshots.
- Synthetic headless tests cover VRAM/address increments, registers and ports, rendering, sprites, scrolling/left-column behavior, frame timing, interrupts/status clearing, and RGB/aspect/buffer ownership. A synthetic machine integration test verifies port/device and instruction-step boundaries.
- [x] The M4 follow-on has direct tests for the full NTSC V sequence `$00-$DA, $D5-$FF`, including the 218/219 transition and frame wrap to `$00`.
- [x] The H latch resets deterministically to `$00`, captures the selected `$00-$AA` raster value on effective TH transitions from either controller port, and remains unchanged until another qualifying transition. Tests cover representative H values including `$00`, `$7F`, and `$AA`.
- [x] Machine-level tests establish that V reads and effective TH-transition captures sample the VDP state at the beginning of the CPU instruction step, before that step's aggregate device advancement; no intra-instruction timing is claimed.
- [x] M5 integration tests establish mirrored `$40-$7F` counter reads and direction separation; all writes in `$40-$7F`, including `$7E/$7F`, remain PSG-owned.
- `go test ./internal/vdp ./internal/emulator ./internal/bus ./internal/cpu/z80`, `go test ./...`, and `go vet ./...` pass without frontend or host-device setup.
- **Roadmap exit criterion:** video behavior is tested headlessly and produces stable frame output for synthetic scenes. No frontend presentation, cycle-accurate races, or unsupported display modes are required or claimed.