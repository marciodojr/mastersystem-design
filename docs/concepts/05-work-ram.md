# Master System work RAM

The Master System’s **8 KiB of work RAM** is where the Z80A keeps information that changes while a game runs. A cartridge’s ROM can hold the level layout and the player’s starting position. Work RAM holds the player’s **current** position, enemies’ health, timers, and which objects have already been collected. Work RAM is writable and volatile, so the game initializes the values it needs when it starts. [Sega Master System software reference manual](https://www.smspower.org/Development/SMSOfficialDocs) · [Master System RAM reference](https://www.smspower.org/Development/RAM)

## Size and address range

**8 KiB = 8 × 1,024 = 8,192 bytes.** The Z80A accesses those bytes at `$C000–$DFFF` using ordinary memory instructions. The range `$E000–$FFFF` mirrors the same bytes. For example, `$C020` and `$E020` reach the same location, so the mirror adds addresses without adding storage. The `$` prefix denotes hexadecimal. [Master System memory map](https://www.smspower.org/Development/MemoryMap) · [How RAM mirroring works](04-zilog-za80a-and-cartridge.md#what-a-memory-mirror-is)

## How a game uses work RAM

The game decides which addresses hold its variables. Suppose it chooses `$C020` for the player’s horizontal position. After checking that the player can move right, it could run:

```asm
    ld a, ($C020)    ; Read the current X position into A
    inc a            ; Add one
    ld ($C020), a    ; Store the new X position for later
```

The value in work RAM is the game’s record of where the player is. To move the **visible sprite**, the game also sends updated sprite coordinates to the Video Display Processor (VDP). The VDP uses its own **16 KiB of video RAM** to draw the picture. A game can prepare a list of sprite updates in work RAM and upload it to the VDP when it’s ready. [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf) · [Sega Master System software reference manual](https://www.smspower.org/Development/SMSOfficialDocs)

## The stack shares those 8 KiB

The Z80A also uses work RAM for its **stack**. A `CALL` stores a two-byte return address there, `RET` reads it back, and interrupts use the stack to save where execution should resume. A common layout places variables near `$C000` and initializes the stack pointer with `LD SP, $DFF0`. The stack grows toward lower addresses, so its first two-byte push uses `$DFEF` and `$DFEE`. If it grows far enough to reach the variables, it can overwrite them. The game has to leave enough room for both. [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf) · [Master System stack initialization example](https://www.smspower.org/maxim/HowToProgram/Initialisation)
