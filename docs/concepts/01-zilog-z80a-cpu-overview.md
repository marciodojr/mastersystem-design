# Zilog Z80A CPU overview

The **Zilog Z80A runs the game logic** in the Sega Master System. When you press Right, the CPU reads the controller, decides whether the player can move, updates the player’s position in RAM, and sends new sprite coordinates to the Video Display Processor (VDP). The VDP draws the sprite at those coordinates. The CPU and VDP work in parallel, so the game can calculate its next move while the video hardware is drawing the current picture. [Sega Master System software reference manual](https://www.smspower.org/Development/SMSOfficialDocs)

## What the Z80A chip looks like

![An early ceramic Zilog Z80A CPU, with the Zilog marking in the center and two rows of metal pins](../images/zilog-z80a-package.jpg)

This Z80A comes in a **40-pin dual in-line package (DIP)**, with 20 pins along each side. The notch at the left end of the photo helps orient the chip. On the [Master System II motherboard](00-mastersystem-overview.md#inside-the-master-system-ii), look for **IC1** to see a Z80 mounted on the board. [Chip photo by Christian Bassow, CC BY-SA 4.0](../images/README.md#zilog-z80a-cpu)

![Top-view Z80A pin diagram with the notch at the pin 1 end and color-coded address, data, control, power, and clock pins](../images/zilog-z80a-pinout.svg)

Turn the package so the notch is at the top. Pin 1 is at the upper left, and the numbers run down the left side and back up the right. The slash in labels such as `/RD` means **active low**. The signal is asserted when the line is low. [Zilog Z8400 data book, Figure 2](https://ftpmirror.your.org/pub/misc/bitsavers/components/zilog/_dataBooks/1983_84_Components_Data_Book.pdf#page=17)

| Pins | What to look for |
|---|---|
| `A0–A15` | The CPU puts an address on these 16 lines. |
| `D0–D7` | One byte travels on these eight lines. The CPU reads from them or drives them during a write. |
| `/MREQ` and `/IORQ` | These distinguish memory requests from I/O requests. |
| `/RD` and `/WR` | These indicate whether the CPU needs to read or write. |
| `CLK` | The clock sets the pace for CPU operations. |

For example, when the CPU reads a controller port, it puts the port address on the address lines, asserts `/IORQ` and `/RD`, and receives the controller bits on `D0–D7`. See the [Z80 bus overview](03-zilog-z80a-bus.md) for the full signal flow.

## How the Z80A executes a program

A program is a sequence of bytes in memory. The **program counter** (`PC`) holds the address of the next instruction. After reset it starts at `0x0000`, where the console’s memory mapping can expose built-in boot ROM or cartridge code. The CPU fetches an instruction byte, decodes what it means, and performs the operation. Some instructions fetch additional bytes for a number or address. Jumps change `PC`, which lets the program repeat a loop or choose a different path. [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf) · [Sega software reference manual](https://www.smspower.org/Development/SMSOfficialDocs)

```mermaid
flowchart LR
    PC["PC holds the next address"] --> Fetch["Fetch the opcode from memory"]
    Fetch --> Decode["Decode the instruction"]
    Decode --> Execute["Execute the operation"]
    Execute --> PC
```

The Z80 uses **registers** to hold values it is working with. `A` is the 8-bit accumulator used by many arithmetic and I/O instructions. `F` holds flags, including **zero** and **carry**, that later instructions can test. `HL` is a register pair often used as a 16-bit memory pointer. `SP` points to the stack in RAM, where instructions such as `CALL` save a return address. The CPU has an **8-bit data bus** and a **16-bit address bus**, so it can transfer a byte at a time and address 64 KiB of memory. [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf)

## Reading the Right button

This fragment shows how three Z80 instructions turn a controller signal into a decision. On a standard Master System controller, bit 3 of port `$DC` is **zero when Right is pressed**. `$` denotes hexadecimal. [Master System peripheral port reference](https://www.smspower.org/Development/PeripheralPorts)

```asm
    in   a, ($DC)         ; Read the controller bits into A
    bit  3, a             ; Set the zero flag if bit 3 is zero
    jr   z, move_right    ; Jump if the zero flag is set
```

In the assembly, `a` names **register A**, the 8-bit accumulator inside the Z80. In the [pin diagram](#what-the-z80a-chip-looks-like), `A0–A15` label the 16 external address pins, and `D0–D7` label the eight external data pins.

1. **`IN A, ($DC)` reads the controller byte.** The Z80 puts `$DC` on address pins `A0–A7` and drives `/IORQ` and `/RD` low to request an I/O read. This instruction also puts the old contents of register A on `A8–A15`. The Master System uses the low byte to select the controller port. The controller interface supplies a byte on `D0–D7`, and the Z80 copies it into A.
2. **`BIT 3, A` checks the stored byte.** If Right is pressed and all other bits are high, the byte is `$F7` (`11110111` in binary). Bit 3 is zero, so the instruction sets the **Z flag** in register `F`. Register A keeps its value, and the controller port is read only by the first instruction.
3. **`JR Z, move_right` uses the flag.** When the Z flag is set, the instruction changes the program counter `PC` so the next instruction comes from `move_right`. Otherwise, execution proceeds to the following instruction.

[Zilog Z80A Technical Manual](https://manualzz.com/doc/19853947/zilog-z80-cpu--z80a-cpu-technical-manual) · [Master System I/O port map](https://www.smspower.org/Development/IOPortMap)

That I/O distinction comes up throughout the console. `LD ($C000), A` writes a byte to **work RAM**. `OUT ($BE), A` sends a byte to the **VDP data port**, where a previously configured VDP address determines where it goes. A write to `$7F` using `OUT` goes to the **sound generator**. The Z80 signals whether each bus operation is a memory access or an I/O access, and the console routes it accordingly. [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf) · [Master System I/O port map](https://www.smspower.org/Development/IOPortMap)

## How the CPU stays in sync with the screen

The Z80A runs at about **3.58 MHz on an NTSC Master System**. Each clock period is a **T-state**, and instructions take several T-states. For example, `LD A, $12` takes **7 T-states**, while `OUT ($BE), A` takes **11**. An emulator uses those timings to advance the video and sound hardware by the amount of time the CPU instruction consumed. [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf) · [Master System hardware overview](https://www.copetti.org/projects/consoles/master-system/)

The VDP can request an **interrupt** when the visible part of the frame ends. If the game's interrupt settings allow it, the Z80 finishes its current instruction, saves the return address on the stack, and runs the interrupt handler. A game can use that handler to upload sprite positions, or simply set a flag so the main loop knows it’s time to update the display. The console’s **Pause** button uses a separate **non-maskable interrupt (NMI)**, which can reach the CPU even while regular interrupts are disabled. [Sega software reference manual](https://www.smspower.org/Development/SMSOfficialDocs) · [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf)
