# Zilog Z80A CPU overview

The **Zilog Z80A runs the game logic** in the Sega Master System. When you press Right, the CPU reads the controller, decides whether the player can move, updates the player’s position in RAM, and sends new sprite coordinates to the Video Display Processor (VDP). The VDP draws the sprite at those coordinates. The CPU and VDP work in parallel, so the game can calculate its next move while the video hardware is drawing the current picture. [Sega Master System software reference manual](https://www.smspower.org/Development/SMSOfficialDocs)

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

`IN` performs an **I/O read**, so the console routes the request to the controller interface. `BIT` checks the value already in `A` and updates the zero flag. `JR Z` tests that flag and changes `PC` if Right was pressed. The code at `move_right` can then check for a wall and update the player’s position. Those rules live in the game program. [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf) · [Master System I/O port map](https://www.smspower.org/Development/IOPortMap)

That I/O distinction comes up throughout the console. `LD ($C000), A` writes a byte to **work RAM**. `OUT ($BE), A` sends a byte to the **VDP data port**, where a previously configured VDP address determines where it goes. A write to `$7F` using `OUT` goes to the **sound generator**. The Z80 signals whether each bus operation is a memory access or an I/O access, and the console routes it accordingly. [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf) · [Master System I/O port map](https://www.smspower.org/Development/IOPortMap)

## How the CPU stays in sync with the screen

The Z80A runs at about **3.58 MHz on an NTSC Master System**. Each clock period is a **T-state**, and instructions take several T-states. For example, `LD A, $12` takes **7 T-states**, while `OUT ($BE), A` takes **11**. An emulator uses those timings to advance the video and sound hardware by the amount of time the CPU instruction consumed. [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf) · [Master System hardware overview](https://www.copetti.org/projects/consoles/master-system/)

The VDP can request an **interrupt** when the visible part of the frame ends. If the game's interrupt settings allow it, the Z80 finishes its current instruction, saves the return address on the stack, and runs the interrupt handler. A game can use that handler to upload sprite positions, or simply set a flag so the main loop knows it’s time to update the display. The console’s **Pause** button uses a separate **non-maskable interrupt (NMI)**, which can reach the CPU even while regular interrupts are disabled. [Sega software reference manual](https://www.smspower.org/Development/SMSOfficialDocs) · [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf)
