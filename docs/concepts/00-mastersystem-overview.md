# Sega Master System overview

The Sega Master System is an 8-bit console built around a Zilog Z80A CPU. The CPU runs the game, reads the controllers, and tells the video and sound hardware what to display and play. The video hardware turns tiles and sprites into a TV picture, while the sound hardware generates tones and noise from settings written by the CPU.

```mermaid
flowchart LR
    ROM["Cartridge ROM and bank mapper"] --> CPU["Z80 CPU"]
    CPU <--> RAM["8 KiB work RAM"]
    PAD["Controllers"] --> CPU
    CPU <-->|I/O ports| VDP["Video Display Processor"]
    VDP <-->|Video memory bus| VRAM["16 KiB video RAM"]
    VDP -->|Interrupts| CPU
    VDP --> TV["TV picture"]
    CPU -->|I/O writes| PSG["Sound generator"]
    PSG --> AUDIO["Audio"]
```

## CPU and memory

The Z80A runs at roughly 3.58 MHz on NTSC systems and 3.55 MHz on PAL systems. Its 16-bit address bus gives it a 64 KiB memory address space. In the usual cartridge configuration, the lower 48 KiB contains three 16 KiB cartridge windows. A **bank mapper** lets software change which portions of a larger ROM appear in those windows. The upper 16 KiB contains 8 KiB of work RAM and a mirror of that same RAM. The CPU uses a separate I/O port space to communicate with peripherals. [Sega software reference manual](https://www.smspower.org/Development/SMSOfficialDocs) · [Z80 and memory map](https://blink.copetti.org/writings/consoles/master-system/cpu/)

## Graphics

Sega’s **Video Display Processor (VDP)** has its own 16 KiB of video RAM. The CPU uploads graphics and updates display settings through VDP ports, conventionally `0xBE` for data and `0xBF` for control and status. In the usual **256 × 192 Mode 4** display, the VDP builds the picture one scanline at a time from three kinds of data. [VDP technical reference](https://github.com/franckverrot/EmulationResources/blob/master/consoles/sms-gg/Sega%20Master%20System%20VDP%20documentation.txt)

- **Tile patterns** are reusable 8 × 8 pixel images. Each pixel stores a 4-bit palette index.
- **The background tilemap** tells the VDP which pattern to draw at each position, which palette to use, whether to flip it, and whether its opaque pixels have priority over sprites. Hardware scroll registers let the game move the background a pixel at a time.
- **The sprite table** gives the VDP the positions and patterns of moving objects. It holds up to 64 sprites, with a limit of **eight on any one scanline**. That limit can make parts of characters disappear or flicker when several objects line up horizontally.

The VDP stores two 16-entry palettes drawn from **64 possible RGB colors**. Background tiles can use either palette, while sprites use the second palette and reserve index zero for transparency. [VDP technical reference](https://github.com/franckverrot/EmulationResources/blob/master/consoles/sms-gg/Sega%20Master%20System%20VDP%20documentation.txt)

## Sound, input, and timing

The standard **SN76489-family programmable sound generator** produces three square-wave tone channels and one noise channel. The Z80 changes their settings to play music and effects. The Japanese Master System also includes a **Yamaha YM2413** for FM synthesis. Games poll controller ports for button states, while the console’s **Pause** button triggers a non-maskable interrupt on the Z80. [Sound and input hardware overview](https://www.copetti.org/projects/consoles/master-system/) · [Sega software reference manual](https://www.smspower.org/Development/SMSOfficialDocs)

A scrolling game shows how the pieces work together. The Z80 reads the controller, updates the player’s position in work RAM, and writes new sprite coordinates and a scroll offset to the VDP. As new scenery comes into view, it can update just the tiles entering at the edge. Games often schedule display updates around the VDP’s **vertical blank interrupt**, which marks the end of the visible picture. The VDP then uses the updated data to draw the next frame. [VDP scrolling and interrupt reference](https://github.com/franckverrot/EmulationResources/blob/master/consoles/sms-gg/Sega%20Master%20System%20VDP%20documentation.txt)
