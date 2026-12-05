# Implementation Plan: Milestone 1 Cartridge, Memory, and System Bus

## Repository context and hardware decision references

The Go module is `mastersystem` on Go 1.23. Milestone 0 provides separate `z80.Memory` (16-bit addresses) and `z80.IO` (8-bit ports) interfaces, but `internal/cartridge`, `internal/memory`, and `internal/bus` currently contain package documentation only. This plan follows [the hardware decision record](../hardware-decisions/01-cartridge-memory-system-bus.md), [the Milestone 1 plan](../milestones/01-cartridge-memory-system-bus.md), [the roadmap](../roadmap.md), [the architecture notes](../architecture.md), and the CPU boundary in `internal/cpu/z80/bus.go`. It does not change those governing records or claim full-console behavior.

The selected implementation is a raw ROM-only cartridge using the standard Sega mapper, 8 KiB work RAM mirrored across `$C000-$FFFF`, and a system bus that implements the existing CPU memory and I/O contracts separately. Header fields are not load gates; SRAM, alternate mappers, BIOS behavior, port `$3E` memory gating, and peripheral I/O remain out of scope.

## Ordered implementation sequence

1. **`internal/cartridge`: bounded raw-image parser and mapper.** Add a cartridge type and constructor that copies and validates raw bytes. Accept exactly 8, 16, 32, and 48 KiB, plus power-of-two 64 KiB through 1 MiB images; reject empty, irregular, truncated, and over-limit sizes with an error naming the actual size and supported format. Do not strip prefixes, pad data, or validate/require `TMR SEGA` headers. Images through 48 KiB map their bytes across the 48 KiB cartridge window by mirroring. Larger images expose three 16 KiB slots, banks 0/1/2 initially, and address-line wrapping for power-of-two bank counts. Keep `$0000-$03FF` fixed to bank 0; map `$0400-$3FFF` through slot 0's register. Writes to `$FFFD-$FFFF` update slot banks; `$FFFC` has no cartridge side effect. ROM writes are ignored. Reset restores banks 0/1/2.
2. **`internal/memory`: mirrored work RAM.** Add an 8 KiB RAM type with `Read`, `Write`, and zero-initializing `Reset`. Address it with the low 13 bits so `$E000-$FFFF` aliases `$C000-$DFFF`. Keep mapper behavior and cartridge decode out of this package.
3. **`internal/bus`: memory map and independent port path.** Add a system bus implementing `z80.Memory` and `z80.IO`. Route `$0000-$BFFF` to the cartridge and `$C000-$FFFF` to RAM. Store RAM writes before applying cartridge mapper writes at `$FFFC-$FFFF`, and read those locations from RAM. Add `Reset` to reset cartridge bank selection and RAM. Delegate port methods to an optional injected `z80.IO`; without one, return deterministic `0xFF` and ignore writes. This defines an emulator policy for unmapped ports and does not add peripheral decoding.
4. **Focused package tests.** Add generated-pattern tests beside each package for accepted/rejected image sizes, header-agnostic parsing, fixed-image mirroring, bank/slot boundaries and reset, ROM write protection, RAM mirror pairs, mapper-write storage/readback and mapping, and memory-versus-port routing. Use only synthetic byte arrays; no commercial ROMs or host dependencies.

## Unit/integration test matrix, edge cases, and verification commands

| Package | Cases |
| --- | --- |
| `internal/cartridge` | Empty input; accepted 8/16/32/48 KiB and each power-of-two size from 64 KiB through 1 MiB; one-byte-short and irregular images; greater than 1 MiB; arbitrary data with absent, valid-looking, and mismatching `TMR SEGA` headers; fixed-image mirrors; reads at `$0000`, `$03FF`, `$0400`, `$3FFF`, `$4000`, `$7FFF`, `$8000`, `$BFFF`; all three bank registers; bank wrap at valid power-of-two capacities; fixed 1 KiB preservation; ROM writes ignored; reset to banks 0/1/2. |
| `internal/memory` | `$C000`/`$E000` and `$DFFF`/`$FFFF` share storage in both write/read directions; reset clears RAM; address edges do not escape the 8 KiB array. |
| `internal/bus` | Cartridge/RAM boundary routing; mirrored RAM; writes at `$FFFC-$FFFF` persist in RAM while `$FFFD-$FFFF` change bank mapping; mapper writes do not reach port I/O; injected port fake receives only 8-bit port transactions; absent port device returns `0xFF` and ignores writes; reset restores cartridge banks and RAM. |

Run the focused tests first, then the full repository suite:

```sh
go test ./internal/cartridge ./internal/memory ./internal/bus
go test ./...
```

## Acceptance criteria

- Raw image lengths follow the decision record exactly, with actionable structural errors and no header-based load gate.
- Fixed 8/16/32/48 KiB mappings and standard 16 KiB Sega bank mapping work as specified, including fixed first 1 KiB, reset banks 0/1/2, and ignored ROM writes.
- 8 KiB system RAM mirrors throughout `$C000-$FFFF`; mapper-address writes store RAM first, reads return RAM, and bank-register side effects occur at `$FFFD-$FFFF`.
- The system bus routes CPU memory transactions to cartridge/RAM and keeps 8-bit I/O transactions on the separate port interface with deterministic unmapped behavior.
- Focused synthetic tests and `go test ./...` pass. The roadmap status remains untouched.

## Open questions and risks

- No hardware or scope decision is unresolved; the hardware decision explicitly selects the initial defaults used here.
- Power-of-two bank counts make address-line wrapping well-defined; applying modulo to any irregular banked size would contradict the selected size policy.
- `$FFFC` is stored in mirrored RAM but has no mapper effect in this ROM-only milestone. It must not disable system RAM or expose phantom SRAM.
- The bus's `0xFF` value for absent I/O is deterministic project policy, not an electrical open-bus claim. Later port implementations can be injected without changing memory decoding.
- Synthetic tests establish only the documented subset, not compatibility with every mapper revision, BIOS path, or commercial title.