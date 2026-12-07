# V/H Counter Reads: SMS II / NTSC Addendum

**Date:** 2026-12-06<br>
**Status:** Approved hardware decision; implementation and ROM compatibility are not implied.<br>
**Profile:** North American SMS II, NTSC, 315-5246 VDP, Mode 4 / 192-line display.

## Decision

Implement direction-aware reads of the VDP counters at `$40-$7F`: even ports return the V counter and odd ports return the H counter. This includes `$7E` (V) and `$7F` (H), while writes to every port in the range remain PSG writes. The VDP owns both read values and the H-counter latch; the PSG owns writes only. `$3F` state and effective TH pin transitions remain controller/I/O responsibilities, with transitions forwarded to the VDP for H-counter capture.

This addendum deliberately reopens the deferred counter-read work in the [M4 VDP decision](04-vdp-and-video-output.md) and [M5 I/O decision](05-controller-input-and-io-ports.md). It clarifies, rather than changes, the [M6 PSG decision](06-psg-and-audio-pipeline.md): PSG writes include `$7E/$7F`, but PSG reads do not exist. It does not change roadmap status.

## Counter Semantics

### V counter (`$7E` and even mirrors)

- The V counter is free-running and reports the current scanline value. For the selected 262-line NTSC raster in 192-line mode, lines 0 through 218 read `$00-$DA`; lines 219 through 261 read `$D5-$FF`. At the frame boundary it returns to `$00`.
- Equivalently, for the current raster line `line`, return `line` when `line <= 218`, otherwise return `line - 6`. This matches the established NTSC sequence `$00-$DA, $D5-$FF`; it is not the simple low byte of a 262-line line index.
- The active display starts at V=`$00`. The displayed value is independent of whether the display-enable bit is set, so software can poll it before enabling video.

### H counter (`$7F` and odd mirrors)

- The H counter is not a free-running readable beam-position register. It is latched when the electrical TH signal on either controller port changes level; reads return the most recently latched H value and that value remains frozen until another qualifying TH transition.
- The documented H counter is a 9-bit dot position whose upper eight bits are exposed. With 342 raster positions per line, this gives values `$00-$AA`; each exposed value spans two dot positions, and the counter restarts at `$00` on the next line. In the published timing model, the 256 active positions correspond to H values `$00-$7F`.
- For this project, a TH edge captures `pixel >> 1` from the VDP's current line position (range `$00-$AA`). The VDP stores that byte as the H latch and returns it on odd-port reads. A deterministic reset initializes the project latch to `$00`; this reset value is not asserted as a physical power-on guarantee.
- Port reads do not themselves capture H. Without a modeled TH transition, H reads continue returning the last latched value, including the deterministic reset value.

The V/H values are available through mirrored port decoding across `$40-$7F`, not just the conventional `$7E/$7F` addresses. Decode by transaction direction: an even or odd read selects the corresponding VDP counter; a write anywhere in this range is forwarded to the PSG.

## Sampling at the Project Boundary

The machine executes CPU instruction I/O side effects during `CPU.Step`, then advances the VDP by the complete instruction's reported ticks. Therefore:

- A V read samples the VDP line state at the beginning of that CPU step, before that step's aggregate device advancement.
- An effective TH level transition caused by a `$3F` write in that step captures H from the VDP line/pixel state at that same beginning-of-step boundary. A subsequent H read observes that latch.
- VDP raster state advances only after the CPU step, and every reported machine tick is preserved. No read or TH edge is retrospectively moved to an inferred bus-cycle position inside the instruction.

The current VDP timeline tracks 342 positions per line at two machine ticks per position, plus a sub-position tick remainder. That is sufficient to derive a useful H value and coarse TH-edge capture position; the H value changes only every two raster positions. It is not sufficient to reproduce the actual intra-instruction TH transition or I/O-read phase. H-counter reads are therefore meaningful as instruction-boundary, raster-position samples under this model, but are not cycle-accurate lightgun coordinates or proof of sub-instruction beam timing.

## Ownership and Scope

- `internal/vdp` owns the current V-counter value, H-counter latch, and counter read results because both are VDP raster state.
- `internal/input` / the machine I/O composition owns `$3F` direction and output-latch state, computes effective TH levels, and reports effective transitions to the VDP. Merely changing a TH output latch while TH is configured as an input does not constitute a driven output edge. No lightgun, optical pulse, external TH source, or electrical contention is added here.
- `internal/psg` owns writes across `$40-$7F`, including `$7E/$7F`; it has no readback path. Counter reads must not fall through to a PSG read or the generic `$FF` fallback once wired.
- The existing instruction-stepped scheduler remains unchanged. This decision adds no CPU bus-cycle timing, fine-grained interrupt sampling, or raster register-race guarantee.

## Assumptions and Evidence Limits

- The selected V-counter sequence is directly documented for NTSC 256x192 and is consistent with the VDP raster length and profile. SMS Power's scanline-counter page and Charles MacDonald's VDP notes are technical/reverse-engineered references, not an official Sega specification for every 315-5246 revision.
- H latch-on-TH-transition behavior is described by Charles MacDonald's SMS/GG VDP notes and the Sega Mark III Software Reference Manual's lightgun operation. The manual describes the earlier Mark III family, not the SMS II specifically.
- The H-counter derivation from a 9-bit dot position, upper-eight-bit read, and 342 positions per line is described in the VDP notes, which explicitly say this part draws on the TMS9918 manual and NTSC Genesis testing and warn that a real SMS may differ. Consequently `$00-$AA`, two positions per exposed count, and `pixel >> 1` are the selected deterministic approximation for the 315-5246 profile, pending stronger SMS II-specific measurement or documentation.
- The H latch's reset/power-on value is not established by these references. `$00` is only the emulator reset policy. TH events while configured as inputs, line changes caused by absent peripherals, and exact pin-resolution behavior remain outside this decision.
- The authorized SMS Test Suite v0.38 observation explains why this scope was reopened: it polls `$7E` for `$B0` and `$C8` before enabling display. Adding defined reads removes that particular known blocker in principle; it does not demonstrate that the suite now passes, make arbitrary dumped ROMs compatible, or establish broad compatibility.

## Implementation Consequences

- Keep the VDP raster position as the single source for V-counter reads and H latch captures; do not introduce a second clock or host-time sampling path.
- Route even/odd reads in `$40-$7F` to V/H respectively, while preserving all writes in the same range to the PSG.
- Connect effective `$3F` TH transitions to the VDP H-latch operation without moving `$3F` ownership out of the input/I/O layer.
- Validate V wrap at lines 218/219, frame wrap, H progression/capture across representative positions including `$00`, `$7F`, and `$AA`, latch stability absent an edge, updates on either qualifying TH edge, reset determinism, read/write direction separation, and instruction-boundary sampling. Treat these as deterministic project semantics, not transistor-level timing tests.

## References

- [SMS Power: Scanline Counter](https://www.smspower.org/Development/ScanlineCounter) — V-counter sequences, including NTSC 192-line `$00-$DA, $D5-$FF`.
- [Sega Master System VDP documentation by Charles MacDonald](https://www.smspower.org/uploads/Development/msvdp-20021112.txt), sections 2 and 11 — port directions, H/V counter behavior, H's 9-bit/upper-eight-bit description, 342-position line, and explicit evidence caveat for H timing on real SMS hardware.
- [Sega Software Reference Manual for the Mark III Console, hosted by SMS Power](https://www.smspower.org/Development/SMSOfficialDocs%26num%3D5), Input/Output section — lightgun beam-position latching and reads at `$7E/$7F`; cited as earlier-family corroboration, not SMS II-specific proof.
- [SMS Power: I/O Port Map](https://www.smspower.org/Development/IOPortMap) — even/odd counter reads and PSG writes over `$40-$7F`.
- [SMS Power: Peripheral Ports](https://www.smspower.org/Development/PeripheralPorts) — `$3F` TH directions/output levels and model-specific behavior.
- [M3 machine timing decision](03-machine-lifecycle-and-shared-timing.md), [VDP timing](../../internal/vdp/timing.go), [VDP state](../../internal/vdp/vdp.go), and [machine I/O/step path](../../internal/emulator/machine.go) — current aggregate-tick raster and CPU-before-device-advance contract.
- [SMS Test Suite v0.38 ROM decision](../rom-decisions/2026-12-06-sms-test-suite-v0.38.md) — observed `$7E` polling behavior motivating this scoped decision.