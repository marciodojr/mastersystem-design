# Tiles, palettes, and the SMS Tile Editor

A Master System background is a grid of small pictures. In [Mode 4](18-master-system-video-modes.md), each **tile pattern** is 8×8 pixels. The **tilemap**, also called the name table, tells the video display processor (VDP) which pattern to draw in each cell. The kit uses a 256×192 visible screen, so there are 32×24 visible cells. You can fill all 768 cells with the same pattern, reuse a few patterns to make a floor, or place a single gem on an otherwise blank screen. [VDP overview](08-video-and-vdp.md) · [SMS Power tilemap reference](https://www.smspower.org/Development/Tilemap)

## How a tileset becomes a level

A **tileset** is an ordered collection of reusable patterns, such as floor, wall, and gem tiles. A **tilemap** places those patterns in a grid. A wall pattern can appear in a hundred map cells while taking up one pattern slot.

One `smstile` project holds a tileset and a shared 16-color palette. **Add tile** adds a pattern, and **Move left** or **Move right** changes its position in the export. The editor writes the ordered patterns to `tiles.bin` and the colors to `palette.bin`. The ROM uploads the patterns it needs into video RAM and uses their destination slots when drawing the map.

Suppose a room has three kinds of cells. A game can store each cell’s meaning in level data and use it to choose both what to draw and what happens when the player moves there.

| Level cell | Pattern drawn | Rule when the player tries to enter |
|---|---|---|
| Floor | Floor | Allow movement. |
| Wall | Wall | Block movement. |
| Pickup | Gem | Allow movement, award the item, and replace the cell with floor. |

The VDP uses the tilemap to draw the picture. The game checks its level data to apply the rules. Two cells can share the same pattern while having different rules, such as ordinary floor and a hidden trap. Keeping the rules with the level data also lets you reorder or replace artwork without changing what the cells mean, provided you update which patterns the renderer uses.

The pickup demo shows the drawing side of this idea. It tracks the gem’s row and column, writes the blank pattern to the old cell, and draws the gem in the new one. Pressing Z or X changes the palette and plays a chime while reusing the same gem pattern. [Pickup demo code walkthrough](14-developing-the-go-pickup-demo.md#move-once-then-repeat-while-held)

## A pixel picks a palette entry

A Mode 4 pixel stores a four-bit **index** from 0 through 15. A **palette** is the set of 16 colors those indices select. Each Master System palette color uses two bits each for red, green, and blue, giving four levels per component and 64 possible colors. Mode 4 has two 16-entry palettes in color RAM. Background cells can select either palette, and sprites use the second one. The kit's `UploadPalette` operation writes the background palette used by its examples. [SMS Power tile and palette references](https://www.smspower.org/Development/Tiles) · [Mode 4 palette details](https://www.smspower.org/Development/Palette)

Changing a swatch changes every pixel that uses that index in the shared palette. For example, the pickup demo changes entries 4 and 7 to turn its blue-and-cyan gem green. The pattern, position, and white highlight stay the same during the color change. Button 2 restores the palette from the ROM. [Pickup demo code walkthrough](14-developing-the-go-pickup-demo.md#change-form-on-a-new-button-press)

![Three pixel-art examples showing the blue-and-cyan gem, the same gem in green, and the red-and-green Mode 4 starter pattern repeated in a grid](../images/sms-tile-examples.png)

The gem and starter pattern above are original, editable examples covered by the repository's MIT license. You can open either project in `smstile`. The green example uses the gem's existing indices with the demo's replacement colors. [Gem project](../../romkit/examples/mode4/pickup-gem.json) · [Starter pattern project](../../romkit/examples/mode4/starter-pattern.json) · [Image credits and license](../images/README.md#sms-tile-examples)

For a larger open-art example, Kenney's *Tiny Dungeon* includes a CC0 tileset with 16×16 art. To adapt a tile for the Master System, you can use four 8×8 patterns arranged in a 2×2 block. Redraw each quadrant into a shared 16-entry palette using SMS colors. The example also illustrates why a tile from a downloadable art pack can have different dimensions and colors from a hardware pattern. [Kenney’s Tiny Dungeon tileset and CC0 license](https://kenney.nl/assets/tiny-dungeon)

## Work with a tile project

Start with a local copy of the gem project. Run these commands from the repository root.

```sh
mkdir -p romkit/build
cp -i romkit/examples/mode4/pickup-gem.json romkit/build/tile-study.json
go run ./cmd/smstile -project romkit/build/tile-study.json
```

![SMS Tile Editor with the pickup gem displayed in the editing grid, single-tile preview, tiled preview, and palette](../images/pickup-smstile.png)

1. **Paint the tile.** Select a swatch and click or drag on the 8×8 canvas. Right-click a pixel to select its index. The single-tile preview shows the shape at a glance. Use the tiled preview to check how adjacent edges meet when the same tile repeats.
2. **Edit the palette.** Select a swatch and use its R, G, and B controls. Each component offers levels 0 through 3. Try changing the cyan swatch while watching the gem preview. All tiles in the project share the same palette.
3. **Organize the tile set.** Choose **Add tile** for a blank pattern. Select a thumbnail or use the arrow buttons to navigate. **Move left** and **Move right** change the order in which patterns are exported. A tile shown as **Tile 1** in the editor is source index `0` in Go. If a ROM already refers to several indices, check those references after reordering.
4. **Save and export.** **Save** writes the editable JSON. **Reopen** reloads it from disk. **Export** writes a new snapshot from the current editor state and prints its path. Use `-export-dir` to choose the parent directory for the snapshots. [Editor commands and desktop setup](../user-manual.md#draw-and-export-a-tile)

An export contains two files. `tiles.bin` stores the patterns in order, with 32 bytes per tile. Each row uses four bytes, one for each bit of the eight pixel indices. `palette.bin` stores one byte per palette entry, with the low six bits holding the RGB value. The editable JSON holds these same choices as lists of pixel indices and palette values. A standalone PNG is useful as a visual reference. To use it with this editor, redraw it on the canvas or prepare a tile project in the editor's JSON format. [Tile export implementation](../../internal/romkit/tile/project.go)

## How many tiles can a ROM have?

The answer depends on whether you mean **screen cells**, **patterns in video RAM**, or **patterns stored in the cartridge**.

| Where | Limit or budget | What counts |
|---|---:|---|
| Visible background in this kit | 768 cells | A cell is a reference to a pattern. Repeating one tile across the screen still uses one pattern. |
| One `smstile` project | 512 patterns | Up to 16 KiB of pattern data, plus its 16-byte shared palette. |
| Pattern slots in the kit's video memory layout | 448 patterns | The Go API can upload to slots 0–447. VRAM below `$3800` holds patterns, and the name and sprite tables are above that boundary. |
| Current fixed cartridge | 32 KiB total | Program code, startup, asset data, and the Sega header all share this space. |

A pattern occupies `8 × 8 × 4 ÷ 8 = 32` bytes. For example, 64 patterns take **2 KiB**, and 512 patterns take **16 KiB**. The cartridge header begins at `$7FF0`, leaving 32,752 bytes before it. Dividing that entire region by 32 gives an upper bound of 1,023 patterns before accounting for startup, code, per-export tile counts, palettes, sound, and other data. The usable number is lower and depends on the program. One ROM can link multiple tile exports as long as the whole build fits. [Go cartridge target](../hardware-decisions/20-go-rom-target.md) · [Upload bounds in the Go runtime](../../internal/romkit/rombuild/gocompile/peripherals.go)

### Larger bank-switched cartridges

The 32 KiB limit comes from the current Go builder’s fixed cartridge layout. A hardware cartridge mapper can switch 16 KiB ROM banks into the Z80’s address space. Sega’s 315-5235 and 315-5365 chips support up to **512 KiB**, and documented Sega mapper revisions reach **1 MiB**. The maximum depends on the cartridge’s mapper. [Sega paging chips](https://www.smspower.org/Development/SMSPagingChips) · [Mapper revisions](https://www.smspower.org/Development/Mappers) · [How bank switching works](04-zilog-za80a-and-cartridge.md)

| ROM storage | Uncompressed 8×8 patterns at 32 bytes each |
|---|---:|
| One 16 KiB bank | 512 |
| 512 KiB cartridge | 16,384 |
| 1 MiB cartridge | 32,768 |

These figures assume every byte in the listed storage is available to tile data. In a real cartridge, the header, startup code, game logic, palettes, tilemaps, sound, and other assets share the same space. Each of those uses reduces the budget for uncompressed patterns.

The VDP still draws from its 16 KiB of VRAM. A larger ROM can hold separate indoor and outdoor sets, and the program can upload the appropriate set into the same VRAM slots as the player moves between areas.

### A commercial example from Golden Axe

The Master System release of *Golden Axe* uses a **512 KiB ROM**, 16 times the size of the kit’s current 32 KiB cartridge. [SMS Power cartridge data](https://www.smspower.org/Games/GoldenAxe-SMS)

The SMS Editor walkthrough documents **124 patterns** in one Stage 1 background tileset. At 32 bytes per pattern, the set takes **3,968 bytes**. The stage map is **160 × 24 cells** and can reuse those patterns across its 3,840 cells. The walkthrough also identifies a blank tile loaded separately. The 124-pattern figure covers that one tileset. A full-cartridge count would also need to account for other stages, sprites, and shared patterns. [SMS Editor walkthrough](https://github.com/xfixium/SMSEditor#tilesets)

## Try changing the tile a ROM displays

Add a second tile to your local gem project and draw a checker using two swatches. Export both tiles, then follow the [tile export ROM walkthrough](../user-manual.md#build-a-rom-from-the-tile-export). The sample initializes the name table with references to pattern slot 0, uploads your palette, and copies the first exported pattern into that slot.

```go
sms.UploadPalette(Colors)
sms.UploadTile(0, Patterns, 0)
```

The first argument to `UploadTile` is the **destination slot in VRAM**. The last argument is the **source index in the export**. Change the last argument to `1` in your local sample and rebuild. The screen now repeats your second tile. You can also move the second tile into the first position in the editor, export again, and use source index `0` to see how the export order affects the ROM. [Go tile export sample](../../romkit/examples/gotiles/main.go)
