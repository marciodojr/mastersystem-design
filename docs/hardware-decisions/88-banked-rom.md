# Milestone 88 — Cartridge layout through 1 MiB

[Roadmap](../roadmaps/v1.15.0.md#88-make-room-on-the-cartridge) · [Implementation plan](../implementation-plans/88-cartridge-layout.md) · [Banking explained](../concepts/21-rom-banking.md)

## Decision for Grimoires

Keep the [32 KiB Go target](20-go-rom-target.md). The [encounter probe](../milestones/87-encounter-budget.md) leaves 1,627 bytes after packing environment flags and reserving eight patterns. This change needs no mapper writes. The design below describes an optional future output format. Its console compatibility remains unverified.

## Hardware assumptions

Target an export NTSC Master System II and ROM-only media implementing the standard Sega mapper. [SMS Power's mapper reference](https://www.smspower.org/Development/Mappers?from=Development.Mapper) describes differences in power-up state and bank selection width. A 1 MiB image needs 64 distinct 16 KiB banks and six effective selection bits. A five-bit mapper aliases bank 63 to 31. Record the actual board or flash cartridge and mapper mode used for each test.

The [emulator contract](01-cartridge-memory-system-bus.md) already covers these sizes. The kit would emit banked images of 64, 128, 256, 512 or 1,024 KiB. Keep existing fixed output the default. Exclude SRAM, alternate mappers, bank shifting and executing code from switched banks from the first extension.

## Proposed runtime contract

| CPU range | Contents | Rule |
|---|---|---|
| `$0000–$03FF` | Bank 0 prefix | Hardware keeps reset and interrupt vectors visible. Put mapper initialization here. |
| `$0400–$3FFF` | Rest of bank 0 | Keep mapped after startup. |
| `$4000–$7FEF` | Bank 1 | Keep mapped for code, asset directory and persistent data such as playing PSG tracks. |
| `$7FF0–$7FFF` | Bank 1 header | Reserve exactly 16 bytes at file offset `$7FF0`. |
| `$8000–$BFFF` | One bank from 2 through the last bank | Select via memory write to `$FFFF`. Use for immutable data. |
| `$C000–$FFFF` | Work RAM and mirror | Preserve the existing stack and static allocation. Reserve the mapper write aliases at `$DFFC–$DFFF`. |

On reset disable maskable interrupts, set SP to `$DFF0`, then write 0, 0, 1 and 2 to `$FFFC`, `$FFFD`, `$FFFE` and `$FFFF` respectively before leaving the fixed prefix. Use no stack or data outside the prefix until mapping is known, apart from the stack pointer and mapper writes. Keep the pause NMI handler independent of the selected bank. Initialize a RAM shadow of slot 2 to 2. Reads of mapper addresses return mirrored RAM and cannot reliably identify the active bank.

Keep all code, return addresses into ROM and interrupt handlers in banks 0–1. Use a fixed directory mapping asset IDs to bank, offset within the bank and byte length. A fixed routine saves the shadow, selects the asset bank, consumes the bytes synchronously and restores the old bank and shadow on every return path. Never retain a switched pointer across calls or frames. Keep deferred consumers in fixed ROM until they can reacquire data by ID. The first linker rejects records crossing a bank boundary. A larger image increases asset storage while executable code still shares 32,752 bytes with fixed data.

## Boot header and integrity

[SMS Power's ROM header reference](https://www.smspower.org/Development/ROMHeader) flags the nominal 1 MiB size nibble `$2` as buggy and describes smaller declared checksum ranges. For the first export BIOS test, retain `TMR SEGA` at `$7FF0`, `$4C` at `$7FFF` and the little-endian sum of bytes `$0000–$7FEF` modulo 65,536 at `$7FFA–$7FFB`. Fill gaps with `$FF`. This deliberately declares 32 KiB for the BIOS check even in a larger file. Derive physical capacity from the exact file length. Record SHA-256 over the entire file because the boot checksum excludes all switched banks.

Treat this policy as provisional until cold boot, reset and high-bank reads pass on the intended BIOS and media. A loader that trusts the header size could truncate the file. Test that path explicitly. The project emulator ignores header validity and the default independent replay disables BIOS. Neither proves export BIOS acceptance.
