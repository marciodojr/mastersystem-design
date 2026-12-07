# Milestone 4: VDP and Video Output

**Status:** Recommended hardware and implementation decisions for Milestone 4; VDP behavior is not implemented or verified by this record.
**Scope:** SMS II / NTSC using the 315-5246 VDP, Mode 4 at 256x192, integrated with the completed instruction-stepped machine timing.
**Roadmap status:** This record does not change the roadmap status.

## Decision Summary

Implement the 315-5246's Mode 4 192-line display, 16 KiB VRAM address space, 32-byte SMS CRAM, data/control/status port behavior, background and sprite composition, line/frame progression, and VDP interrupt level. Produce completed native-size frames through the existing `FrameSource` contract: 256x192, tightly packed RGB24, with 8:7 display-aspect metadata and caller-owned snapshot pixels. Use the existing machine timeline and do not let host presentation pace or advance the VDP.

No additional product decision blocks this milestone. Use deterministic project reset state, linear 2-bit-channel-to-8-bit RGB expansion, and the timing/event boundaries below. These are implementation defaults, not claims about analog output or physical power-on state.

## Approved Scope and Repository Contracts

- [Milestone 0](00-hardware-scope-and-core-interfaces.md) selects the North American SMS II / NTSC profile, 315-5246 VDP, and Mode 4 at 256x192. It defers 224-line mode, NTSC 240-line output, legacy TMS9918 modes, lightgun and other specialty peripherals, and 3D glasses.
- [Architecture](../architecture.md) assigns VDP registers, VRAM, scanline/frame timing, and rendering state to `internal/vdp`; `internal/emulator.Machine` owns time and device advancement. Hardware packages remain independent of the frontend.
- [Roadmap](../roadmap.md) requires video registers/VRAM/timing, tile and sprite behavior including priority/limits, and deterministic frame output with headless tests. This document changes no roadmap status.
- [Frame contract](../../internal/vdp/frame.go) already specifies native dimensions, `PixelFormatRGB24`, separate aspect metadata, tightly packed RGB triples, and a caller-owned snapshot that remains valid across later frames.
- [Machine timing](../hardware-decisions/03-machine-lifecycle-and-shared-timing.md) and [profile](../../internal/emulator/profile.go) define a 10,738,635 Hz integer tick domain, 3 ticks per Z80 T-state, 2 ticks per VDP pixel position, 342 positions per line, 262 lines per frame, and 179,208 ticks per raster frame. A CPU step completes before clocked devices consume its reported ticks; there is no bus-cycle interleaving.

## Sourced Hardware Facts

The following are hardware descriptions supported by the references below. SMS Power's VDP material is reverse-engineered documentation, not an official Sega programming specification; details inferred from test programs or TMS9918 behavior retain that evidence limit.

### VDP access, registers, and memory

- The selected 315-5246 is the SMS II VDP revision. The SMS Power comparison identifies it broadly with SMS II systems and says it supports 224- and 240-line Mode 4 selections; model labels are not a universal proof of chip revision. The original 315-5124 has different legacy-address behavior and does not provide those extended heights.
- The VDP data port is read/write and the control port is write-command/read-status. Standard SMS I/O decoding mirrors the even data port and odd control/status port through `$80-$BF`; the conventional addresses are `$BE` and `$BF`. `$7E/$7F` are V/H counter reads and also PSG write aliases. Their read behavior is specified in the [2026-12-06 counter addendum](2026-12-06-vh-counter-reads.md); optical/lightgun behavior remains outside this milestone.
- VRAM is 16 KiB and addressed modulo `$4000`. SMS CRAM has 32 write-only bytes (two 16-color palettes); addresses beyond the first 32 mirror within CRAM. SMS Mode 4 CRAM bytes use `--BBGGRR`, with two bits per component. The first 16 entries are the background palette and the next 16 are the sprite palette.
- The control port accepts a two-byte command. The first byte supplies the low address byte; the second supplies the upper address bits and operation code. The four operation codes establish VRAM read with prefetch, VRAM write, VDP register write, or CRAM write. Register writes encode the register index in the low four bits of the second byte and the value in the first.
- VRAM reads are buffered: the data-port read returns the current buffer, then loads the next byte from VRAM and increments the address. Data-port accesses clear the half-command latch. The reference reports that data writes also load the read buffer. A status/control-port read returns status and clears the command latch; it acknowledges pending frame, sprite-overflow, sprite-collision, and line-interrupt conditions described below.
- Registers `$00-$0A` control Mode 4 selection/scroll locks/left-column mask/line IRQ, display and frame IRQ/height and sprite size, table bases, backdrop color, horizontal and vertical scroll, and line counter. Writes to `$0B-$0F` have no effect according to the SMS Power register reference. For this SMS II Mode 4 target, keep the 192-line selection; do not adopt SMS1-specific address-mask quirks.
- The available references do not establish a reliable 315-5246 power-on value for every register, VRAM byte, and CRAM byte. Observed/common software conventions in register references are not treated as reset guarantees.

### Mode 4 background, palette, and sprites

- Mode 4 tiles are 8x8 pixels, with 4 bitplanes and 4-bit pixel indices. A pattern occupies 32 bytes; there are 512 possible patterns in VRAM. A 192-line name table is 32 columns by 28 rows, each 16-bit entry selecting a tile and carrying horizontal flip, vertical flip, palette-select, and priority bits.
- A background tile selects one of two 16-color palettes. A sprite selects the sprite palette. Sprite palette entry 0 is transparent; the first palette entry used by a sprite does not cover the background. The backdrop/overscan color in register `$07` selects a color from the sprite palette. Background palette selection, sprite transparency, and register priority are distinct from backdrop fill.
- The sprite attribute table has 64 Y entries followed by X/tile pairs. The Y coordinate is offset by one scanline. In 192-line mode, Y=`$D0` terminates the list. Sprite width is 8 pixels; register `$01` selects 8- or 16-pixel height and optional 2x scaling. In 8x16 mode the tile index's low bit is ignored and the following tile supplies the lower half. Register `$00` bit 3 shifts sprites left by eight pixels.
- At most eight sprites are selected for a scanline; subsequent in-range sprites are omitted and status overflow is set. The scanline selection/overflow is based on sprites matching the line, not whether their pixels are opaque or on-screen. Lower SAT index wins when opaque sprite pixels overlap; overlap of opaque sprite pixels sets collision status. A sprite is drawn over a low-priority background tile; a high-priority background tile covers the sprite where its background pixel is nontransparent.
- Register `$00` bit 5 masks the leftmost eight pixels with the backdrop color, commonly hiding horizontal-scroll artifacts. Bit 6 fixes horizontal scrolling for the top two tile rows. Register `$00` bit 7 fixes vertical scrolling in the rightmost eight columns. Horizontal scroll uses coarse and fine components; fine-scroll pixels at the exposed left edge are not ordinary wrapped background pixels and can show backdrop and, in some cases, sprite-pattern artifacts. Vertical scroll wraps over the 224-pixel name-table height in 192-line mode and is fixed to zero in the rightmost eight columns when bit 7 is enabled. The references describe vertical scroll as sampled for a line rather than freely changed during its rendering.

### Raster timing and interrupts

- NTSC raster timing is 342 VDP pixel positions by 262 scanlines. The active Mode 4 image is 256 pixels wide over 192 active lines; the rest of the raster contains border, blanking, and sync intervals. This project emits only the active 256x192 image, not composite video, border, sync, or overscan pixels.
- In 192-line NTSC mode the VDP reference describes frame interrupt pending on line `$C1` (decimal 193), the line after the 192 active lines. Register `$01` bit 5 enables the frame interrupt output; status bit 7 reports frame pending. The separate line counter is loaded from register `$0A` during non-active lines, decremented over active lines including the line immediately after the active region, reloads on underflow, and raises line-interrupt pending on underflow. Register `$00` bit 4 enables line IRQ output.
- The Z80 `/INT` request is asserted while either pending interrupt is enabled. Reading control/status clears both pending interrupt sources, along with sprite overflow and collision flags; changing enable bits gates the request but is not itself the documented acknowledgement. The CPU samples the logical request according to the project's instruction-boundary contract.
- The VDP reference documents the NTSC 240-line mode as unstable/continuously rolling. Its tables give a 262-line NTSC frame for the selected 192-line mode. It warns that exact event positions within a scanline are not known from the author's tests, so do not claim exact horizontal timing for IRQ, counter changes, or register effects.

## Project Choices and Implementation Consequences

These are recommended emulator policies, deliberately separated from the hardware statements above:

- **Reset:** initialize register/latch/address/read-buffer/status/IRQ/timing state deterministically; clear VRAM and CRAM to zero; begin raster and pixel phase at zero; initialize the control state for Mode 4 / 192-line selection but leave display and IRQ enables off. This is an emulator reset contract for repeatable tests, not evidence that hardware RAM powers up as zero or that the physical chip's reset pin yields this image. Reset must not emit a completed frame or leave an IRQ pending.
- **Frame timing:** retain sub-pixel tick remainder because CPU step deltas are multiples of three ticks while VDP positions consume two. Advance by exact ticks, crossing pixel/line/frame boundaries deterministically. One raster consists of exactly `342 * 262 * 2 = 179,208` machine ticks. Complete a frame at the end of the full 262-line raster, while rendering only active lines 0-191 and active positions 0-255. Frame completion is a device event; it does not pace the machine.
- **Rendering and color:** produce only active-area pixels. Expand each 2-bit CRAM component to 8 bits with `component * 85` and serialize RGB in the existing contract's channel order. This linear expansion is a deterministic digital representation, not a calibrated CRT/composite color claim. With display disabled, use deterministic black pixels. Keep register/VRAM-derived color composition inside the VDP.
- **Ownership:** `CompletedFrame()` returns a caller-owned RGB24 snapshot, independent of the VDP's mutable working buffer and later frames, as specified by `Frame`. Do not expose a reusable internal buffer whose contents change after return. Native pixel dimensions and 8:7 aspect metadata stay separate; the frontend owns scaling, aspect correction, and presentation.
- **CPU/VDP scheduling:** preserve the completed machine's instruction-step boundary. CPU memory/I/O side effects occur during `CPU.Step`, then the VDP advances by the step's aggregate ticks. Thus VDP port writes and reads are deterministic but not positioned at their actual intra-instruction raster time. Do not promise cycle-accurate CPU/VDP races, mid-scanline register effects, or sub-instruction IRQ sampling. This is not a blocker for the approved initial scope.
- **Port composition:** provide VDP data/control/status and V/H counter reads at the device boundary. Bind mirrored port decode through machine I/O; PSG owns `$40-$7F` writes and input/system I/O owns `$3F` state. Effective TH transitions must reach the VDP for H-counter capture as specified by the counter addendum; lightgun optics and peripheral input remain deferred.

## Deferred Scope

Explicitly leave the following out of this milestone unless the product scope is changed:

- 224-line and 240-line display modes, including NTSC 240-line output; legacy TMS9918-compatible modes and 315-5124-specific behavior.
- Lightgun support, optical detection and lightgun-specific peripheral behavior, 3D glasses, and other specialty peripherals. Basic TH-edge H-counter capture is specified by the counter addendum.
- Cycle-accurate CPU/VDP bus arbitration, VRAM access contention, intra-instruction port timing, mid-scanline register races, and exact horizontal IRQ/counter event placement.
- Analog composite/RF generation, CRT color calibration, border/sync capture, interlacing, host scaling, and frontend presentation pacing.

These are scope boundaries, not claims that the hardware lacks the features or that no software uses them. None is needed to meet the roadmap's headless Mode 4 frame-output exit criteria.

## Synthetic Verification Guidance

Use direct VDP tests with generated VRAM/CRAM/register data, plus a small machine integration test with synthetic ROM bytes and no frontend, commercial ROM, window, or audio device. Tests should establish deterministic project behavior without claiming full hardware compatibility.

- Reset repeatability: verify the chosen deterministic state, zeroed VRAM/CRAM, disabled display/IRQs, zero raster phase, no stale frame/IRQ, and identical replay after reset.
- Port protocol: exercise two-byte command ordering, register selection/value, all operation codes, command-latch clearing by data/status reads, address increment/wrap, VRAM read prefetch and subsequent reads, VRAM write/readback, CRAM write/mirroring, and status-read acknowledgement.
- Synthetic background: draw distinct bitplane patterns and name-table entries to check tile index, row/column addressing, flips, palette selection, priority, backdrop, left-column masking, coarse/fine horizontal scroll, top-row horizontal lock, right-column vertical lock, and 224-pixel vertical wrap.
- Synthetic sprites: cover Y+1 placement, 8x8/8x16 selection, doubled size, register table bases, X shift, transparent color 0, SAT ordering, sprite-over-sprite priority/collision, background priority, eight-sprite line limit/overflow, and `$D0` terminator in 192-line mode. Include transparent and off-screen matching sprites in overflow tests.
- Timing and interrupts: advance exact ticks through pixel, line, active-display, vblank/frame-pending, and full-frame boundaries; verify 342 positions per line, 262 lines, 192 rendered lines, 179,208 ticks per raster, frame IRQ enable/pending behavior, line-counter reload/underflow and enable behavior, status acknowledgement, and combined logical IRQ level. Account for instruction-boundary overshoot in machine integration checks; test exact device semantics directly when arbitrary tick advancement is available.
- Frame contract: assert 256x192, RGB24, 8:7 metadata, exactly `256 * 192 * 3` tightly packed bytes, expected deterministic channel conversion, snapshot ownership across later frames, and no frame generation by host pacing.

These tests verify synthetic semantics and deterministic output. They do not prove commercial-game compatibility, analog video fidelity, undocumented chip quirks, or cycle-accurate raster races.

## References

### Hardware references

- [Sega Master System VDP documentation by Charles MacDonald](https://www.smspower.org/uploads/Development/msvdp-20021112.txt) — detailed reverse-engineered reference for ports, command protocol, status flags, CRAM, Mode 4, scrolling, sprites, NTSC timing, and interrupts. Not an official Sega specification; the author notes uncertainty around intra-scanline events.
- [SMS Power: VDP Registers](https://www.smspower.org/Development/VDPRegisters) — register meanings and SMS1/SMS2 differences, drawing on the VDP document and Sega documentation. Common/observed reset-style values are not treated here as guaranteed 315-5246 power-on state.
- [SMS Power: SMS1/SMS2 VDPs](https://www.smspower.org/Development/SMS1SMS2VDPs) — part-number distinction and broad model association, with documented console exceptions.
- [SMS Power: Tilemap](https://www.smspower.org/Development/Tilemap) and [Scrolling](https://www.smspower.org/Development/Scrolling) — Mode 4 name-table fields, dimensions, scroll locks, and edge behavior.
- [SMS Power: Sprites](https://www.smspower.org/Development/Sprites) — SAT structure, sprite size/limit, overflow, collision, and priority.
- [SMS Power: Palette](https://www.smspower.org/Development/Palette) — SMS CRAM format, two palettes, color zero transparency for sprites, and color component encoding.
- [SMS Power: I/O Port Map](https://www.smspower.org/Development/IOPortMap) — standard SMS VDP port addresses and mirrors.
- [SMS Power: Pixel Aspect Ratio](https://www.smspower.org/Development/PixelAspectRatio) — NTSC SMS 8:7 pixel aspect ratio and distinction between generated dimensions and displayed geometry.
- [SMS Power: Clock Rate](https://www.smspower.org/Development/ClockRate) — NTSC clock context; project tick relationships are also recorded in the existing profile and Milestone 0 decision.

### Project references

- [Milestone 0 hardware decision](00-hardware-scope-and-core-interfaces.md) — approved model/region/mode, native frame format, aspect metadata, ownership, and scope exclusions.
- [Architecture](../architecture.md) and [roadmap](../roadmap.md) — subsystem boundaries and Milestone 4 exit criteria.
- [Frame contract](../../internal/vdp/frame.go) — dimensions, RGB24 format, aspect metadata, and snapshot ownership.
- [Machine lifecycle decision](03-machine-lifecycle-and-shared-timing.md), [machine implementation](../../internal/emulator/machine.go), and [profile timing](../../internal/emulator/profile.go) — instruction-stepped device scheduling and exact tick geometry.