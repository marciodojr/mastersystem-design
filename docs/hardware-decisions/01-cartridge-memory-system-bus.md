# Milestone 1: Cartridge, Memory, and System Bus

**Status:** Recommended implementation decisions for Milestone 1; no emulator behavior is implied as implemented.
**Scope:** Cartridge ROM loading, the standard Sega cartridge mapper, 8 KiB system RAM, and memory-bus routing for the SMS II / NTSC profile selected in [Milestone 0](00-hardware-scope-and-core-interfaces.md).
**Roadmap status:** This record does not change the Milestone 1 status.

## Decision Summary

Implement raw SMS ROM images with a ROM-only cartridge using the standard Sega mapper, plus 8 KiB of system RAM mirrored through `$C000-$FFFF`. Keep CPU memory access and 8-bit I/O-port access separate. Model Sega mapper writes as memory-write side effects while preserving their normal mirrored-RAM storage/readback behavior. Do not require a Sega header or checksum for loading.

This is the smallest useful baseline for cartridge code larger than the direct 48 KiB cartridge window, without adding SRAM persistence, alternate mapper families, BIOS/media selection, or the I/O devices assigned to later milestones.

## Sourced Hardware Facts

The following are source-backed hardware descriptions, not project-specific implementation promises:

- The SMS CPU has a 16-bit memory address space. The cartridge-facing area is `$0000-$BFFF`; the built-in 8 KiB RAM appears at `$C000-$DFFF` and mirrors at `$E000-$FFFF`.
- The standard Sega mapper presents three 16 KiB ROM slots at `$0000-$3FFF`, `$4000-$7FFF`, and `$8000-$BFFF`. The first 1 KiB at `$0000-$03FF` remains fixed to the first ROM bank; the rest of slot 0 follows its bank register. Writes to `$FFFD`, `$FFFE`, and `$FFFF` select the respective ROM banks.
- `$FFFC` controls Sega mapper RAM and miscellaneous functions. Its bits include cartridge-RAM enables/bank selection and bank shifting. Mapper revisions differ in supported ROM capacity and features. The largest documented Sega mapper supports 1 MiB; some revisions support less. The mapper description reports the standard Sega mapper as used by the vast majority of software, while also documenting other mapper families.
- `$FFFC-$FFFF` lies inside the mirrored system-RAM range. Mapper writes take effect and are also stored in RAM; reads return the RAM copy, not mapper-register state. The mapper registers are write-only from the mapper's perspective.
- The common Sega mapper RAM path can place cartridge RAM in slot 2 or over the system-RAM window. The latter requires disabling built-in RAM through I/O port `$3E`. Many cartridges with RAM have 8 KiB, commonly mirrored to fill 16 KiB slots.
- Z80 memory and I/O requests are distinct bus operations. SMS I/O ports include memory-control port `$3E`, PSG ports, VDP ports, and controller ports. The fact that mapper registers are located in memory space does not make them I/O ports.
- SMS ROM dumps may contain a 16-byte `TMR SEGA` header at offsets `$1FF0`, `$3FF0`, or `$7FF0`. Headers are not universal; values can be wrong, checksum validity varies by region/system, and the declared size may be smaller than the actual image. The export SMS BIOS checks some header fields, but this project milestone does not implement that BIOS path.

## Initial Memory Map

| CPU address | Hardware region | Milestone 1 behavior |
| --- | --- | --- |
| `$0000-$03FF` | Fixed first 1 KiB of cartridge ROM | Read from ROM bank 0; writes do not alter ROM. |
| `$0400-$3FFF` | Sega mapper slot 0 | Read from selected 16 KiB bank, offset by `$0400`; mapper writes at `$FFFD` do not affect the fixed first 1 KiB. |
| `$4000-$7FFF` | Sega mapper slot 1 | Read from selected 16 KiB bank. |
| `$8000-$BFFF` | Sega mapper slot 2 | Read from selected 16 KiB bank. Cartridge SRAM is not enabled in this milestone. |
| `$C000-$DFFF` | 8 KiB system RAM | Read/write the 8 KiB RAM array. |
| `$E000-$FFFF` | System RAM mirror | Read/write the same RAM array at `address & $1FFF`. Writes at `$FFFC-$FFFF` also update mapper state. |

The selected reset mapping is bank 0 in slot 0, bank 1 in slot 1, and bank 2 in slot 2. This gives a deterministic initial machine state. Hardware documentation distinguishes mapper-chip reset behavior across revisions, so this is a project initialization contract, not a claim that every physical mapper revision powers up identically.

For ROM images up to 48 KiB, use a fixed, mapper-independent mapping from the image's first bytes into the lower cartridge window. A 16 KiB or 32 KiB image mirrors its bytes through the 48 KiB window; a 48 KiB image fills it directly. For banked images, use 16 KiB banks and select them with the standard Sega registers. For power-of-two ROM bank counts, bank selection wraps by the address lines implemented by the image size. Do not invent modulo wrapping for unsupported non-power-of-two banked sizes.

## Mapper Behavior In Scope

- Implement the three standard Sega ROM-bank registers at memory addresses `$FFFD-$FFFF`.
- Keep `$0000-$03FF` fixed to ROM bank 0 while mapping the remainder of slot 0 from its selected bank.
- Initialize the selected bank registers to `0, 1, 2` on cartridge/machine reset.
- On writes to `$FFFC-$FFFF`, first perform normal mirrored-RAM write storage, then apply mapper side effects for `$FFFC-$FFFF`. Reads always return the corresponding RAM byte.
- The supported cartridge has ROM only. `$FFFC` SRAM-enable/bank-select behavior is not implemented. Its unsupported control bits must not accidentally make system RAM disappear or expose phantom SRAM.
- `$FFFC` bank-shift and ROM-write-enable behavior are deferred. ROM remains read-only. Bank shift is documented as uncommon/mapper-revision-specific and is not required for the initial target.

## Memory and I/O Boundary

The Z80-facing memory and I/O contracts remain separate, consistent with [the existing CPU boundary](../../internal/cpu/z80/bus.go). The system bus routes `Read`/`Write` memory cycles to cartridge or RAM according to the map above. I/O instructions route independently to 8-bit ports; `$3E`, `$7E/$7F`, `$80/$81`, and `$C0/$C1` are port addresses, never memory-map addresses.

Milestone 1 should not fold VDP, PSG, or controller ports into memory decode. Those devices and full I/O port behavior belong to their later milestones. In particular, port `$3E` can enable/disable memory regions on real hardware, but BIOS/media arbitration and that control register are not part of this minimal milestone. Until the I/O implementation exists, unmapped port behavior must be explicit and deterministic in the project contract; a stable test value is an emulator policy, not a claim about physical open-bus values.

## ROM Image and Header Policy

Treat the input as a raw ROM byte image. Reject empty images and structurally unsupported sizes with an error that identifies the size and supported format. The recommended initial accepted sizes are 8 KiB, 16 KiB, 32 KiB, 48 KiB, and power-of-two sizes from 64 KiB through 1 MiB. This accepts the simple direct-window cases and banked images that the documented full Sega mapper can address, while avoiding undefined bank aliasing for irregular images. Do not silently strip copier prefixes, concatenate files, pad malformed input, or infer hardware from a filename.

Do not require a `TMR SEGA` header, matching checksum, region nibble, or size nibble to load a raw ROM. Header presence and fields are not reliable enough to be the structural source of truth; the byte length governs the supported mapping. For this milestone, header parsing and checksum diagnostics are optional metadata work, not load gates. A future BIOS implementation may need BIOS-compatible header validation as a separate behavior.

The recommended size list and no-prefix rule are project policy, not hardware necessities. If implementation evidence later identifies a commonly used raw dump variant outside this list, add it with an explicit mapping rule and tests rather than silently normalizing it.

## Unsupported Cases

Return a clear unsupported-image/configuration error, or explicitly leave the behavior deferred, for:

- Codemasters, Korean, MSX/Nemesis, Janggun, and other non-Sega mappers.
- Cartridge SRAM, SRAM persistence/save files, and mapper-driven RAM overlays.
- Sega mapper bank-shift extensions, ROM-write emulation, and mapper-revision-specific details beyond ordinary 16 KiB bank selection.
- SMS BIOS, card-slot/expansion arbitration, port `$3E` memory gating, and cartridge disable/enable control.
- Non-power-of-two banked images outside the explicit 48 KiB fixed case, images larger than 1 MiB, copier headers/containers, and malformed or truncated files.
- Electrical bus contention, floating-bus/open-bus accuracy, and cartridge peripherals that respond outside the supported ROM mapping.

The list is a Milestone 1 boundary, not a permanent compatibility claim. SMS II / NTSC remains the selected machine profile; no additional product approval is needed to proceed with these bounded defaults.

## Deterministic Test Implications

Use generated byte patterns, not commercial ROMs. Give each 16 KiB bank a distinct identifying byte pattern and verify reads at `$0000`, `$03FF`, `$0400`, `$3FFF`, `$4000`, `$7FFF`, `$8000`, and `$BFFF`, including writes that select each slot. Verify that slot-0 bank changes leave the fixed 1 KiB unchanged.

Use paired addresses to prove RAM mirroring (`$C000`/`$E000`, `$DFFF`/`$FFFF`) and mapper overlap behavior: writes to `$FFFD-$FFFF` alter mapping and RAM readback, while the mapper's stored control value is not returned in place of RAM. Verify reset restores the documented project bank selection, and test the 16/32/48 KiB fixed-image cases plus supported and rejected size boundaries.

Parser tests should cover empty input, each accepted length class, a one-byte-short/truncated image, unsupported irregular lengths, over-limit images, and arbitrary data without a header. Include valid-looking and mismatching `TMR SEGA` headers to establish that they do not gate loading. Bus tests should separately prove that memory addresses and 8-bit I/O ports reach their respective contracts; memory-mapped mapper writes must not be routed as I/O operations.

These tests establish deterministic project behavior and the documented subset. They do not prove compatibility with commercial titles, every Sega mapper revision, BIOS boot checks, analog electrical behavior, or a full SMS II machine.

## Recommended Smallest Usable Scope

For Milestone 1, implement: a raw ROM loader with actionable structural errors; fixed mapping for 8/16/32/48 KiB images; standard Sega 16 KiB bank mapping for supported power-of-two images up to 1 MiB; reset banks 0/1/2; 8 KiB work RAM and its mirror; mapper/RAM write overlap; and a bus that keeps memory and I/O paths distinct. Defer SRAM, alternate mappers, BIOS/port-`$3E` arbitration, optional header validation, and all peripheral I/O implementations. This scope directly satisfies the roadmap's cartridge, memory, bus, and deterministic boundary-test goals without claiming a complete console.

## References

### Hardware references

- [SMS Power: Memory Map](https://www.smspower.org/Development/MemoryMap) — system memory ranges and Sega mapper register locations.
- [SMS Power: RAM](https://www.smspower.org/Development/RAM) — 8 KiB work RAM, mirroring, mapper overlap, and port `$3E` interaction.
- [SMS Power: Mappers](https://www.smspower.org/Development/Mappers) — Sega mapper registers, slot behavior, RAM, mapper revisions, and alternate mapper families. Reverse-engineered technical reference, not an official Sega specification.
- [SMS Power: ROM Header](https://www.smspower.org/Development/ROMHeader) — header locations, fields, BIOS checks, and known inaccuracies in header values.
- [SMS Power: Port `$3E`](https://www.smspower.org/Development/Port3E) — SMS memory/media enable control.
- [SMS Power: I/O Port Map](https://www.smspower.org/Development/IOPortMap) — SMS I/O port ranges and device assignments.
- [Sega Master System Service Manual](https://www.smspower.org/Development/SegaMasterSystemServiceManual) — reproduction of original Sega documentation; the host page cautions that OCR may contain errors. Used as general primary-source context, not as the source for mapper behavior.

### Project references

- [Roadmap](../roadmap.md) — Milestone 1 requirements and exit criteria.
- [Architecture](../architecture.md) — package ownership, memory/I/O bus role, and initial SMS II / NTSC profile.
- [Milestone 0 hardware decision](00-hardware-scope-and-core-interfaces.md) — approved machine profile and host-independent boundaries.
- [Milestone 0 plan](../milestones/00-hardware-scope-and-core-interfaces.md) and [implementation plan](../implementation-plans/00-hardware-scope-and-core-interfaces.md) — completed contracts and their limitations.
- [CPU memory and I/O contracts](../../internal/cpu/z80/bus.go) — separate 16-bit memory and 8-bit port boundaries.