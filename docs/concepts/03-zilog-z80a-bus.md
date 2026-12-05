# Zilog Z80A buses and the Master System memory map

The Z80A has **one 16-bit address bus** (`A0–A15`) and **one 8-bit data bus** (`D0–D7`). The address bus identifies the location, and the data bus transfers one byte at a time. On a read, the selected hardware sends the byte to the CPU. On a write, the CPU sends the byte to the selected hardware. Both memory and I/O operations use these physical buses. Separate control signals tell the console which kind of operation the CPU is performing. [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf)

For example, `LD ($C123), A` puts `$C123` on the address bus and the value of register `A` on the data bus. The CPU signals a memory write, so the Master System stores that byte in work RAM. The `$` prefix denotes hexadecimal. [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf) · [Master System memory map](https://www.smspower.org/Development/MemoryMap)

## Why 16 address bits give 64 KiB

Each of the 16 address lines can carry a zero or a one. The Z80’s memory is byte-addressable, so each of those address combinations selects one byte.

```text
Number of addresses = 2^16 = 65,536
Address range       = $0000 through $FFFF (0 through 65,535)
Address space       = 65,536 bytes ÷ 1,024 bytes per KiB = 64 KiB
```

Counting starts at zero, so the highest address is 65,535. The 64 KiB figure describes how many byte locations the CPU can name. The console’s memory map determines which addresses reach cartridge ROM, work RAM, or other hardware. [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf)

## Master System memory map

With a standard Sega-mapper cartridge active and the boot ROM disabled, the two highest address bits divide the space into four regions. Each region has 14 bits left to select a byte within it. That gives `2^14 = 16,384` addresses, or **16 KiB per region**. [Master System memory map](https://www.smspower.org/Development/MemoryMap)

| `A15 A14` | CPU address range | What the range selects |
|---|---|---|
| `00` | `$0000–$3FFF` | Cartridge slot 0. The first 1 KiB stays mapped to the start of ROM. |
| `01` | `$4000–$7FFF` | Cartridge slot 1 |
| `10` | `$8000–$BFFF` | Cartridge slot 2, which can also map cartridge RAM when supported |
| `11` | `$C000–$FFFF` | 8 KiB of work RAM and its 8 KiB mirror. Some writes at the top also control the cartridge mapper. |

Slot 1 illustrates how to count an inclusive range. Its size is `$7FFF − $4000 + 1 = $4000 = 16,384` bytes. The three cartridge slots together occupy **48 KiB of CPU address space**. [Master System memory map](https://www.smspower.org/Development/MemoryMap)

## Storing a player’s position in work RAM

Suppose a game stores the player’s horizontal position at `$C123`. The work RAM starts at `$C000`, so the offset is `$C123 − $C000 = $0123`, or **291 bytes** from the start. The mirror starts at `$E000`, so `$E123` reaches the same physical byte. [Master System RAM mapping](https://www.smspower.org/Development/RAM)

```asm
    ld a, $2A
    ld ($C123), a    ; Store 42 in work RAM
    ld a, ($E123)    ; Read 42 back through the mirror
```

The RAM uses 13 address bits to select a byte because `2^13 = 8,192`. Within the work RAM region, `$C123` and `$E123` differ only in bit `A13`, so both select offset `$0123` inside the RAM. [Master System RAM mapping](https://www.smspower.org/Development/RAM)

## Reading level data from a 128 KiB cartridge

A 128 KiB ROM contains `128 ÷ 16 = 8` banks of 16 KiB each. Suppose level data is in bank 5, counting from zero, at offset `$0123` within that bank. Writing `5` to `$FFFE` on a standard Sega mapper makes bank 5 visible in cartridge slot 1. The example assumes the code runs from another slot, so the bank switch leaves the next instruction accessible. [Sega cartridge mapper reference](https://www.smspower.org/Development/Mappers)

```asm
    ld a, 5
    ld ($FFFE), a    ; Map ROM bank 5 into $4000–$7FFF
    ld a, ($4123)    ; Read the byte at offset $0123 in that bank
```

```text
CPU address = slot start + offset     = $4000 + $0123     = $4123
ROM offset  = bank × bank size + offset = 5 × $4000 + $0123 = $14123
```

The ROM offset `$14123` is beyond the CPU’s highest address, `$FFFF`. The CPU places `$4123` on the bus, and the mapper selects the byte at `$14123` inside the ROM. Selecting a different bank changes which ROM byte that same CPU address reads. [Sega cartridge mapper reference](https://www.smspower.org/Development/Mappers)

## Sending a graphics byte to the VDP

The Video Display Processor (VDP) has its own 16 KiB of video RAM. To write a byte to VDP address `$0000`, the program sets the VDP’s internal address through control port `$BF` and sends the byte to data port `$BE` with `OUT`. A memory instruction such as `LD A, ($0000)` reads from CPU memory address `$0000`, which selects ROM in the cartridge configuration above. The CPU signals an I/O operation for `OUT` and a memory operation for that `LD`, so the console routes them to different hardware. [Master System I/O port map](https://www.smspower.org/Development/IOPortMap) · [VDP technical reference](https://github.com/franckverrot/EmulationResources/blob/master/consoles/sms-gg/Sega%20Master%20System%20VDP%20documentation.txt)
