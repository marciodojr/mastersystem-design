# Master System video modes and Mode 4

A **video mode** tells the video display processor (VDP) how to interpret the graphics data in its memory. The program selects a mode through VDP registers. That choice determines how the chip reads tile patterns, where it gets their colors, and which features it uses to draw the screen. The same bytes in video RAM can produce a different picture if the program changes modes. [VDP register reference](https://www.smspower.org/Development/VDPRegisters) · [Video and the VDP](08-video-and-vdp.md)

## The five named modes

Modes 0 through 3 come from the earlier Texas Instruments TMS9918 family. Sega added Mode 4 for the Master System and also used it on the Game Gear. Older references sometimes number Text and Graphics I differently. The table follows the SMS Power convention and includes the mode names for comparison. [SMS Power mode reference](https://www.smspower.org/Development/Modes) · [TMS9918 and SMS VDP comparison](https://map.grauw.nl/resources/sound/franky-9.pdf#page=19)

| Mode | Name | How it draws the background |
|---|---|---|
| 0 | Text | Displays 40×24 characters using 6×8 pixel patterns. The screen shares one foreground and one background color. This mode has no sprites. |
| 1 | Graphics I | Displays a 32×24 grid of 8×8 patterns. Pixels choose between two colors, and groups of eight pattern numbers share a color pair. Sprite support is separate. |
| 2 | Graphics II | Uses the same 8×8 tile size, with a foreground and background color pair for each row of a tile. That makes more detailed artwork possible. |
| 3 | Multicolor | Displays a 64×48 grid of color blocks. Each block covers 4×4 pixels at the scale of the other graphics modes, producing a coarse picture. |
| 4 | SMS graphics | Displays a standard 256×192 picture with 8×8 patterns, 16 palette indices per pattern, hardware scrolling, and enhanced sprites. |

The legacy modes use the VDP’s fixed colors. Mode 4 uses programmable colors in color RAM. Some later VDP revisions also support 224- and 240-line Mode 4 variants. The name **Mode 4** describes the graphics format, and **192-line Mode 4** identifies the variant used by this project. [Mode combinations and display heights](https://www.smspower.org/Development/Modes) · [Palette reference](https://www.smspower.org/Development/Palette)

## Why Mode 4 matters for games

- **More color in each pattern.** A tile uses four bits per pixel, so its pixels can select any of 16 entries in a palette. The Master System VDP has two programmable 16-entry palettes, with colors drawn from a set of 64. The pickup demo turns the gem green by updating two palette entries while reusing the same tile.
- **Reusable, scrolling backgrounds.** The tilemap selects which pattern goes in each background cell. It can also flip it horizontally or vertically, select a palette, and mark parts of the background to appear in front of sprites. The VDP can scroll the background in hardware, so a game can move the viewpoint without redrawing every pixel.
- **Moving objects layered over the background.** Sprite graphics use the same pattern format, with transparent pixels letting the background show through. For example, a scrolling platform game can draw terrain as background tiles and move a character as a sprite. The pickup demo moves its gem by changing background cells, which is another way to draw motion in Mode 4.

These features made Mode 4 the standard choice for Master System games and the first target for this emulator and kit. [Tilemap attributes](https://www.smspower.org/Development/Tilemap) · [Project VDP decision](../hardware-decisions/04-vdp-and-video-output.md) · [Pickup demo code walkthrough](14-developing-the-go-pickup-demo.md)

## What Mode 4 means in this kit

The emulator targets the North American NTSC Master System II with the 315-5246 VDP in 256×192 Mode 4. `smstile` exports 8×8 patterns in the 32-byte Mode 4 format, along with a programmable palette. In a Go ROM, `sms.FillScreen` initializes Mode 4, and calls such as `sms.UploadTile` and `sms.SetBackgroundTile` put the graphics on screen. The legacy modes and extended Mode 4 heights are outside the current target. [Tile editor deep dive](16-tiles-palettes-and-the-smstile-editor.md) · [Go VDP initialization](../../internal/romkit/rombuild/gocompile/runtime.go) · [Known accuracy limits](../compatibility/known-issues.md)

![The red-and-green Mode 4 starter pattern repeated in a grid beside the original and recolored pickup gem](../images/sms-tile-examples.png)

The starter ROM uploads a single pattern into slot 0. Its background cells all reference that slot, so the VDP repeats the pattern across the screen. The gem examples show that the same pattern can also change appearance when its palette changes. To see a Mode 4 ROM run, follow the [starter ROM instructions](../user-manual.md#build-and-run-the-starter-rom).
