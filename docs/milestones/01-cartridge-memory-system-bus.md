# Milestone 1: Cartridge, Memory, and System Bus

**Status:** Complete, as recorded by the [roadmap](../roadmap.md).
**Hardware decision record:** [Cartridge, memory, and system bus decisions](../hardware-decisions/01-cartridge-memory-system-bus.md)
**Boundary:** The source and tests satisfy this milestone's documented completion criteria for its supported subset. This status does not claim compatibility beyond that subset or full console compatibility.

## Purpose

Load supported raw SMS ROM images, provide the selected cartridge mapping and mirrored system RAM, and route CPU memory cycles through a system bus while preserving the distinct CPU I/O-port boundary. The target remains the SMS II / NTSC profile selected in Milestone 0.

## Scope

- Load raw ROM bytes and return actionable errors for empty, malformed, and unsupported image sizes.
- Support fixed 8, 16, 32, and 48 KiB images and standard Sega 16 KiB ROM banking for supported power-of-two images from 64 KiB through 1 MiB.
- Implement the ROM-only standard Sega mapper with reset bank selections 0, 1, and 2, including the fixed first 1 KiB of slot 0.
- Implement 8 KiB work RAM at `$C000-$DFFF`, mirrored through `$E000-$FFFF`.
- Store writes to mirrored RAM before applying mapper side effects at `$FFFC-$FFFF`; reads from those addresses return the mirrored RAM bytes.
- Keep 16-bit memory transactions separate from 8-bit I/O-port transactions, consistent with the existing `z80.Memory` and `z80.IO` boundaries.
- Test cartridge parsing, address boundaries, mirroring, banking, mapper/RAM overlap, reset mapping, and memory-versus-I/O routing with generated data.

## Non-goals

- Cartridge SRAM, persistence, RAM overlays, alternate mapper families, mapper bank-shift extensions, ROM-write emulation, or mapper-revision-specific extensions.
- BIOS loading, BIOS/header validation, card or expansion arbitration, memory gating via I/O port `$3E`, or cartridge enable/disable control.
- VDP, PSG, controller, or other peripheral I/O implementations. This milestone only preserves the I/O boundary and defines deterministic behavior for unmapped ports as an emulator policy.
- Copier/container detection, prefix stripping, concatenation, padding, filename-based hardware inference, non-power-of-two banked images outside the explicit 48 KiB case, or ROM images larger than 1 MiB.
- Commercial-ROM compatibility claims, electrical bus contention, and open-bus accuracy.

## Dependencies

- Depends on Milestone 0 for the SMS II / NTSC profile, package ownership, and separate CPU memory and I/O contracts.
- Uses the existing `internal/cpu/z80` memory and I/O interfaces. Cartridge and memory behavior must remain testable without CPU execution or a frontend.
- No later milestone or peripheral implementation is required.

## Ordered package-level tasks

1. **`internal/cartridge`: raw image loading and ROM-only mapping.** Define the smallest cartridge API needed by the bus. Reject empty images and sizes outside 8, 16, 32, 48 KiB or power-of-two 64 KiB through 1 MiB with an error that identifies the size and supported format. Treat bytes as a raw image: do not require or strip a `TMR SEGA` header, validate its checksum/region/size fields, normalize malformed input, or infer mapper type from metadata. Map 8/16/32/48 KiB images into the 48 KiB cartridge window as specified by the decision record. For banked images, use three 16 KiB slots, keep `$0000-$03FF` fixed to ROM bank 0, and implement standard Sega bank writes at `$FFFD-$FFFF`. Initialize selected banks to 0/1/2 on reset; use image address-line wrapping only for power-of-two bank counts. This milestone's cartridge has ROM only; `$FFFC` unsupported controls must not expose phantom SRAM or disable work RAM.
2. **`internal/memory`: work RAM and mirroring.** Add 8 KiB system RAM and address it over `$C000-$DFFF`; mirror `$E000-$FFFF` to the same storage using the low 13 address bits. Reset RAM state according to the package's documented initialization policy. Keep cartridge mapping and I/O decoding outside the RAM component.
3. **`internal/bus`: memory decode and CPU boundary adapters.** Route CPU memory reads and writes to cartridge ROM space or system RAM according to the selected map. ROM writes do not modify ROM. For writes in `$FFFC-$FFFF`, update mirrored RAM first and then apply mapper register side effects; reads at those addresses return RAM, not mapper-register state. Implement the existing 16-bit memory contract and keep the 8-bit I/O contract independent: port addresses, including `$3E`, are not memory addresses, and memory-mapped mapper writes never invoke port operations. Do not add peripheral I/O or `$3E` memory gating; make unmapped-port behavior deterministic and explicit without presenting it as a hardware open-bus fact.
4. **Package tests: `internal/cartridge`, `internal/memory`, and `internal/bus`.** Add generated-pattern tests for supported and rejected image lengths, header-agnostic loading, fixed and banked mappings, address boundaries, bank selection, RAM mirroring, mapper/RAM overlap, reset selections, and the separation between memory and I/O transactions. Keep tests independent of commercial ROMs, host devices, and CPU execution.

## Deliverables

- A raw ROM loader with actionable structural errors and documented accepted image sizes.
- A ROM-only standard Sega mapper supporting the selected fixed and banked mappings, including the fixed first 1 KiB and deterministic reset banks.
- An 8 KiB RAM implementation with `$C000-$FFFF` mirroring and the documented mapper-write overlap behavior.
- A system bus that routes memory cycles through cartridge/RAM and preserves a separate 8-bit I/O route.
- Focused generated-data tests for the roadmap's parsing, boundary, mirroring/banking, and malformed-input requirements.

## Verification

Run focused tests for the touched packages, then the full repository suite:

```sh
go test ./internal/cartridge ./internal/memory ./internal/bus
go test ./...
```

The focused tests should establish:

- Accepted direct-window and banked sizes, rejected empty/irregular/over-limit sizes, and successful loading of arbitrary bytes regardless of header presence or field values.
- Reads at `$0000`, `$03FF`, `$0400`, `$3FFF`, `$4000`, `$7FFF`, `$8000`, and `$BFFF`, including bank switching and preservation of the fixed first 1 KiB.
- RAM aliases at `$C000`/`$E000` and `$DFFF`/`$FFFF`; mapper writes both change mapping and persist their written bytes for RAM readback.
- Reset restores bank selections 0/1/2, ROM remains read-only, and memory transactions do not route through the I/O-port contract.

These are deterministic unit tests of the supported project subset, not evidence of full console or commercial-software compatibility.

## Risks and boundaries

- Incorrect decode order can lose RAM writes at `$FFFC-$FFFF` or return mapper state instead of the RAM copy. Test storage and mapping side effects together.
- Applying modulo to irregular bank counts can create undocumented aliases. Restrict banked images to the stated size policy and use address-line wrapping only for power-of-two bank counts.
- Treating header fields as authoritative can reject valid raw dumps or silently map the wrong bytes. Image length is the structural source of truth for this milestone; optional diagnostics must not gate loading.
- Combining CPU memory and I/O decoding can route mapper writes to ports or interpret port `$3E` as memory. Keep the two contracts and address widths explicit.
- `$FFFC` and port `$3E` affect broader hardware behavior on real systems. This ROM-only milestone deliberately defers SRAM and memory gating rather than approximating them.
- The plan and package tests establish a bounded deterministic subset; they do not prove compatibility with every Sega mapper revision, BIOS path, or physical bus behavior.

## Completion criteria

- Supported raw ROM sizes load and unsupported or malformed sizes fail with clear errors; header presence and contents do not gate loading.
- The recommended ROM-only Sega mapper, fixed/banked ROM behavior, reset selections, and documented unsupported mapper behavior are implemented and tested.
- 8 KiB system RAM mirrors throughout `$C000-$FFFF`, including write-storage-before-mapper-side-effect behavior at `$FFFC-$FFFF`.
- The system bus routes memory and I/O separately and has tests for address boundaries, mirroring/banking, malformed input, and that separation.
- Focused package tests and `go test ./...` pass without requiring a commercial ROM.

The roadmap records Milestone 1 as complete. Its linked source and deterministic package tests satisfy the listed criteria without requiring a commercial ROM. This completion claim is limited to the supported raw-ROM sizes, ROM-only standard Sega mapper behavior, mirrored system RAM, and distinct memory/I/O paths described above; it does not establish compatibility with commercial titles, every mapper revision, BIOS behavior, or physical hardware.