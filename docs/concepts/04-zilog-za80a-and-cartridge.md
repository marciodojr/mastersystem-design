# The Zilog Z80A and the Master System cartridge

A **cartridge** is the physical game you plug into the Master System. Inside its shell is a circuit board with a ROM chip that stores the game’s instructions, graphics, and other data. Depending on the game, the board may also have a mapper chip and RAM for saves. A file used by an emulator is a **ROM image**, a digital copy of cartridge data; see [ROM images and Master System cartridges](07-rom-images.md) for the user-level distinction. [Master System cartridge reference](https://www.smspower.org/Development/SMSCartridge)

## Inside a cartridge

![Closed black Master System cartridge with a Space Harrier label](../images/sms-cartridge-closed.jpg)

*The plastic shell protects the circuit board. The bottom edge goes into the console’s cartridge slot.*

![Opened Master System cartridge showing a green circuit board with two chips and a row of gold contacts along the bottom](../images/sms-cartridge-open.jpg)

*With the shell open, you can see the ROM chip at the top and the Sega 315-5235 mapper chip below it. The ROM stores the game data, and the mapper selects which part of that data the CPU can read through each cartridge window.* [Sega mapper reference](https://www.smspower.org/Development/Mappers)

The gold contacts along the bottom of the board plug into the console’s cartridge connector. They carry address, data, and control signals between the cartridge and the console. Look for connector 7 (CN1) in the motherboard photo. [Master System II motherboard](00-mastersystem-overview.md#inside-the-master-system-ii) · [Photo credits](../images/README.md#master-system-cartridge)

## The three cartridge windows

A **ROM bank** is a numbered chunk of the data on the ROM chip. The standard Sega mapper uses 16 KiB banks, so a 128 KiB ROM contains eight banks, numbered 0 through 7. A **cartridge window**, also called a slot, is a fixed range of Z80A addresses. The **bank mapper** is the hardware that selects which ROM bank appears in each window. Bank switching changes which part of the ROM responds to CPU reads without copying data. [Sega mapper reference](https://www.smspower.org/Development/Mappers)

With the cartridge selected and the boot ROM disabled, the lower 48 KiB of the Z80A’s 64 KiB memory address space is available to the cartridge. The standard Sega mapper divides that area into three 16 KiB windows. The upper 16 KiB contains the console’s 8 KiB of work RAM and its mirror. The `$` prefix denotes hexadecimal. [Master System memory map](https://www.smspower.org/Development/MemoryMap)

| Window | Z80A address range | Write here to select the bank |
|---|---|---|
| Slot 0 | `$0000–$3FFF` | `$FFFD` |
| Slot 1 | `$4000–$7FFF` | `$FFFE` |
| Slot 2 | `$8000–$BFFF` | `$FFFF` |

The standard Sega mapper typically starts with banks 0, 1, and 2 in the three slots. The first 1 KiB of slot 0, `$0000–$03FF`, stays mapped to the first 1 KiB of ROM while the cartridge is selected. Writing to `$FFFD` changes the mapping from `$0400` onward. This keeps the cartridge’s entry point and interrupt vectors accessible when the rest of slot 0 changes banks. [Sega mapper reference](https://www.smspower.org/Development/Mappers) · [Cartridge paging documentation](https://www.smspower.org/uploads/Development/smsarch.html)

## Reading a level from bank 5

Suppose the game code runs from slot 0 and the next level’s data is in bank 5. The game can map bank 5 into slot 1, then read the level data through that window. [Sega mapper reference](https://www.smspower.org/Development/Mappers)

```asm
    ld a, 5
    ld ($FFFE), a    ; Select bank 5 for slot 1
    ld a, ($4123)    ; Read offset $0123 within bank 5
```

```mermaid
flowchart LR
    CPU["Z80A reads $4123"] --> Window["Slot 1 ($4000–$7FFF)"]
    Register["Slot 1 bank register contains 5"] --> Mapper["Cartridge mapper"]
    Window -->|Offset $0123| Mapper
    Mapper --> ROM["ROM bank 5, offset $0123"]
```

```text
Offset within slot 1 = $4123 − $4000 = $0123
Offset within ROM    = 5 × $4000 + $0123 = $14123
```

The Z80A issues an ordinary read at `$4123`. The mapper translates it to offset `$14123` inside the cartridge ROM. If the game selects bank 6, the same CPU address reaches a different byte. Instruction fetches follow the same mapping, so game code usually changes banks from a window that remains mapped. [Cartridge paging documentation](https://www.smspower.org/uploads/Development/smsarch.html)

## Cartridge RAM and the configuration register

On cartridges equipped with RAM, the standard Sega mapper’s configuration register at `$FFFC` can map cartridge RAM into slot 2. The game can then read and write it using ordinary memory instructions. If the RAM is battery-backed, it can retain saved progress after the console is turned off. The mapper registers are accessed by memory writes and overlap the work RAM mirror, so a mapper write can also update the mirrored RAM byte. Other mapper designs can use different addresses and rules. [Sega mapper reference](https://www.smspower.org/Development/Mappers) · [Master System memory map](https://www.smspower.org/Development/MemoryMap)

## What a memory mirror is

A **memory mirror** is a second address range that reaches the same physical memory. The Master System’s 8 KiB of work RAM appears at `$C000–$DFFF` and again at `$E000–$FFFF`. The mirror takes effect automatically whenever the Z80A accesses work RAM through the upper range. Games can keep their variables in the lower range and access them there. [Master System RAM mapping](https://www.smspower.org/Development/RAM)

The mirror comes from simple address decoding. When the top two address bits, `A15` and `A14`, are both 1, the console selects work RAM. The RAM uses the lowest 13 bits to select one of its 8,192 bytes. Addresses `$C123` and `$E123` differ only in bit `A13`, so both select offset `$0123`. Either address can be used for a read or a write. [Master System RAM mapping](https://www.smspower.org/Development/RAM)

```asm
    ld a, 42
    ld ($C123), a    ; Store 42 in work RAM
    ld a, ($E123)    ; Read 42 through the mirror
```

| Situation | What the CPU sees |
|---|---|
| Bank switching | The same address, `$4123`, can reach different ROM bytes when the selected bank changes. |
| Memory mirroring | Different addresses, `$C123` and `$E123`, reach the same RAM byte. |

### When the mirror matters

On a standard Sega-mapper cartridge, writing `5` to `$FFFE` selects ROM bank 5 for slot 1 and writes `5` to the same work RAM byte exposed at `$DFFE`. Writing to `$DFFE` only updates that RAM byte because the mapper responds specifically to `$FFFE`. A game can therefore affect work RAM during a bank switch even if it uses the lower range for all its variables. [Master System memory map](https://www.smspower.org/Development/MemoryMap)

An emulator can represent both RAM ranges with one 8 KiB array. After identifying an address in `$C000–$FFFF` as work RAM, it can use `address & 0x1FFF` to select the byte. Mapper write decoding uses the original CPU address so that `$FFFE` and `$DFFE` share a RAM byte while only the write to `$FFFE` changes the bank.
