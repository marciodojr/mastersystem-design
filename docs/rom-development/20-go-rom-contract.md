# M20 Go ROM compiler contract

## Project input

Use `smsengine rom build` and the versioned JSON manifest. Version 3 is the supported format, with an ordered Go source list and named asset records. Each source is a project-relative `.go` file in one explicitly listed `package main`. Require one parameterless, resultless `main`. The ROM compiler supports one import, the kit-provided `sms` package at `github.com/marciodojr/mastersystem-design/romkit/sms`, with compiler-supported hardware operations. M21 establishes the package and screen-fill operation. M22 adds the remaining operations and asset bindings. M24 retired the v1.2 C and assembly entry points.

Use Go's parser and type checker, with the language version pinned to the repository's Go 1.24 baseline. Validate the subset separately before emitting Z80 code. Use the [Go language specification](https://go.dev/ref/spec) for accepted language semantics.

The Go builder’s `BuildWithUsage` reports ROM and RAM separately. `RemainingBytes()` counts free ROM before the cartridge header. `StaticRAMBytes` includes globals, the mapper shadow, PSG runtime storage and any reserved status bar cache. `StackBudgetBytes` is the largest compiler-checked call path including NMI headroom. See the [RAM layout](../hardware-decisions/20-go-rom-target.md#cartridge-and-startup) and [Grimoires budget example](../milestones/80-round-trip.md#cartridge-and-dungeon-budget).

## Cartridge selection

Omit `cartridge` for a fixed 32 KiB image. The CLI and workspace accept the same experimental version 3 settings. For example, `"cartridge": "sega-1024k"` selects 1 MiB.

| Setting | Image bytes | Switched banks |
|---|---:|---|
| `sega-64k` | 65,536 | 2–3 |
| `sega-128k` | 131,072 | 2–7 |
| `sega-256k` | 262,144 | 2–15 |
| `sega-512k` | 524,288 | 2–31 |
| `sega-1024k` | 1,048,576 | 2–63 |

Code, resident assets and five directory bytes per switched record share 32,752 bytes. For fixed overflow reduce those costs. The linker places whole tile and map records in manifest order using first fit. Split records over 16,384 bytes including prefixes. If no gap is large enough, reorder records or increase the target. Invalid targets and failed placement preserve the previous ROM.

The [boot policy](../hardware-decisions/88-banked-rom.md#boot-header-and-integrity) retains the 32 KiB size declaration and fixed checksum. A loader using that declaration can truncate the image. Verify the exact file length and full SHA-256. The [size tests](../milestones/96-cartridge-sizes.md) cover two emulators.

On a banked build, `AssetBytes` counts resident records, `DirectoryBytes` counts the fixed directory, and `BankFreeBytes` lists unused bytes starting at bank 2. `ImageBytes()` includes the header and all padding. The [generated readers](../milestones/95-switched-room-reads.md) resolve tiles and tilemaps through resident directory entries. Keep using named assets in the same SMS calls. Each read restores slot 2 before returning. On banked cartridges, rooms with identical environment grids share one read-only copy in the fixed region. Each room keeps its own named handle and exported file. The runtime reserves one static RAM byte for the current bank and two temporary stack bytes per active switched reader.

After placing required records, the banked compiler can store a complete initial RAM image in one remaining gap. It does so only if the image plus a 21-byte copy routine costs less than the 15-byte zero-fill loop and inline stores. Startup copies the image, including zeros, then restores bank 2 and its RAM shadow. The image reduces `BankFreeBytes` without adding a directory entry. Fixed builds, sparse initializers and banks without a large enough gap keep inline initialization. See the [startup and reset checks](../milestones/134-scribe.md).

## Accepted language

| Area | Supported in the initial contract |
|---|---|
| Scalars | `bool`, `uint8`, and `uint16`. Untyped literal and constant expressions use normal Go rules. Require an explicit supported type where a declaration would otherwise default to `int`. |
| Variables | Local scalars, zero-initialized local arrays, and package scalars and arrays with zero or constant initialization. Multi-file declarations share a namespace. Use direct array indexing and assignment on named arrays of supported scalars. Check nonconstant indices at runtime. An out-of-bounds access enters the deterministic halt trap. Reject out-of-bounds constants during compilation. |
| Expressions | Scalar assignment, conversions among the supported unsigned integer widths, comparisons, short-circuit boolean expressions, bitwise operators, and addition and subtraction. Use ordinary Go constant evaluation for representable constant expressions. Variable unsigned arithmetic wraps at its width. Reject a constant that cannot be represented by its target type. |
| Functions and statements | Direct calls to named functions, scalar parameters, at most one scalar result, scalar local declarations and assignment, `return`, `if/else`, and three-clause, condition-only, or unconditional `for`. Support unlabeled `break` and `continue` inside loops. Restrict package initialization to data; reject `init` and call-based global initialization. |

For this release, the subset excludes slices, `string` values, pointers, user-defined types, structs, maps, interfaces, methods, function values, generics, closures, goroutines, channels, recursion, `defer`, `panic`, and general standard-library imports. Dynamic multiplication, division, remainder, and shifts are outside the initial backend. Report unsupported source with file, line, and column. Diagnose layout overflow with the affected region and size. Never write a partial ROM on failure.

M21 supports single scalar `=` and `:=` assignments, scalar increment and decrement, and single-variable local declarations. Use `var` for zero-initialized local arrays. Use unkeyed constant initializers for global arrays and an unnamed scalar result for returning a value.

## SMS operations and assets

- M21 supplies `sms.FillScreen(color uint8)` using the [target hardware decision](../hardware-decisions/20-go-rom-target.md). Its color is an SMS six-bit CRAM value.
- After `FillScreen`, call `sms.SetHorizontalScroll(pixels, lockTop, maskLeft)` during VBlank. The background moves right by `pixels` modulo 256. For a camera moving right, pass `0 - uint8(cameraX)`. The Boolean flags stop horizontal movement in the top 16 lines and cover the left eight pixels with the backdrop, respectively. This writes the kit's Mode 4 settings in register 0 and the offset in register 8. Sprites stay in screen coordinates. A new `FillScreen` clears both flags and the offset. See [Mode 4 scrolling](../hardware-decisions/04-vdp-and-video-output.md).
- `sms.SetVerticalScroll(pixels)` selects the first background line in Mode 4 register 9. Use 0–223 during VBlank. The 192-line view wraps at 224 lines. For a camera moving up eight pixels from the origin, use 216. Vertical scroll affects the top 16 lines too. Sprites keep their screen positions. `FillScreen` resets both offsets.
- `sms.SetNameTile(row, column, pattern)` addresses all 28 rows of the Mode 4 name table. Columns range from 0 to 31 and patterns from 0 to 447. The four extra rows are outside the 24-row map. Initialize any that will scroll into view. `SetBackgroundTile`, `RestoreMapTile` and `LowerMapTile` still use rows 0–23.
- For a two-row status bar, call `sms.ScrollHeader(from, to)` in place of `WaitVBlank`. Supply the current top row and an adjacent row in the range 0–27, including a wrap between 0 and 27. Before VBlank it reads the two status rows and the first scenery row into 192 temporary stack bytes. During VBlank it copies the status rows to their new position, repeats the first scenery row when panning up, and sets vertical scroll to `to * 8`. Each new row at the bottom on a downward pan must already contain the desired tiles. Use `SetNameTile` at the new row indices for later score and hint changes.
- For smaller steps, follow the [jump camera](../../romkit/examples/bernadete/cmd/camera.go). Call `sms.ResetHeader()` when setting up a new scene. Draw two status rows and one row of scenery using plain pattern numbers from a single tile asset. Lock the top 16 lines horizontally when scrolling sideways.
- The compact cache uses 768 bytes at `$D000–$D2FF`. It supports offsets 0, 3, 5 and 8 within a tile. For even two-pixel steps, link `sms.AddHeaderTiles(first, count)`. This selects an expanded cache of 1,120 bytes at `$D000–$D45F` and offsets 0, 2, 4, 6 and 8. The compiler deducts the cache from the checked stack limit. After every reset of the expanded cache, reserve exactly 96 unused pattern slots in the range 0–255 by calling `AddHeaderTiles` once per contiguous range.
- Call `sms.PrepareHeader(tiles, first, rest)` before vertical blank. Reserve 36 and 156 unused patterns starting at `first` and `rest` respectively, all within 0–447. All ranges must be disjoint. Keep the same asset and ranges until reset. The first call reads the three rows. Each later call updates up to two changed columns in compact mode or one in expanded mode. Preparation writes pattern memory during active display. Allow several frames for the initial setup.
- Call `sms.PanHeader(lift)` in place of `WaitVBlank`. Keep the offset at zero until preparation first returns true. Step through the supported offsets in order, repeating every eight pixels up to 24 and reversing on descent. The top two rows stay fixed as the scenery moves down. Add the same lift to world sprite Y coordinates. During VBlank update a score or hint with `sms.SetHeaderTile(row, column, pattern)` using row 0 or 1. Tile-aligned updates are immediate. A shifted row shows the change when preparation refreshes that column.
- To reuse the art in the 96 extra slots, call `sms.RestoreHeaderTiles(tiles, false)` and `sms.RestoreHeaderTiles(tiles, true)` on successive frames while the screen is blank. The calls restore the first and second halves of the last slot list from matching indices in the tile asset. Do this before registering new ranges. `ResetHeader` clears the count and leaves the list in memory.
- `sms.SetSpriteRowY(first, count, y)` updates the screen height of consecutive sprite slots in one transfer. Keep the nonempty range within slots 0–63 and Y within 0–191. The X coordinates and patterns stay intact. Include only active sprites because the operation replaces hidden Y values and list terminators in the range.
- `sms.Restart()` jumps to the cartridge entry at `$0000`. Startup resets the stack, initializes globals and calls `main` again. The call never returns. The VDP, PSG and controller state persist, so initialize the display and sound in `main` and detect fresh button presses when needed.
- M22 adds `WaitVBlank`, `UploadTile`, `UploadPalette`, `SetBackgroundTile`, `StartEffect`, and `StepEffect`. The [M22 hardware decision](../hardware-decisions/22-go-sms-apis.md) defines the video, input, and timing limits. `Button1Pressed` and `Button2Pressed` read Player 1. `Player2Button1Pressed` and `Player2Button2Pressed` read Player 2. These functions report the current state. The program detects a press edge. The program calls `StepEffect` once per VBlank and the player mutes at the effect terminator.
- The interactive Go pickup demo also uses `UpPressed`, `DownPressed`, `LeftPressed`, and `RightPressed` to read Player 1 directions. `SetBackgroundColor(index, color)` writes a six-bit SMS color to one background palette entry. Call it during VBlank, with an index from 0 to 15. An invalid index traps, and only the low six bits of the color are written.
- The builder defines an immutable typed constant for each manifest asset name. Use that name directly in the corresponding SMS operation. The linker resolves it to ROM data and adds a tile count for the bounds check without altering the export on disk. The builder rejects unknown handles, incompatible asset types, and incompatible size or layout. The ROM traps on invalid tile indices or screen coordinates.
- `TileCount(tiles)` returns the number of patterns in a built tile asset, including generated map patterns. `UploadTilemap(room)` writes a 32 × 24 name table to the Mode 4 background initialized by `FillScreen`. It blanks the display for the transfer and then enables it. Upload Palette 0 and the referenced tiles to their matching slots before calling it. The exported `tilemap` asset contains 1,536 bytes of row-major, little-endian words. Bits 0–8 hold the pattern index from 0 through 447. Bits 9 and 10 encode horizontal and vertical flips, bit 11 selects the second CRAM bank, and bit 12 gives nonzero background pixels priority over sprites. When a workspace map uses Palette 1, the compiler links its colors and `UploadTilemap` loads them into the shared sprite color bank. Standalone binary map exports contain the name-table words alone. [Tilemap attributes](../guides/smsengine-workspace.md#transform-a-map-cell)
- For an in-game room change, call `StageTilemap(room)` near the start of VBlank. It uses the same map and optional palette data as `UploadTilemap` and leaves the display blank. Keep ticking audio each frame. At the next `WaitVBlank()`, update the destination sprites and call `ShowDisplay()` before active display resumes. The transfer uses six 256-byte Z80 block outputs while the display is disabled. Budget the rest of the frame around the transfer. [Grimoires timing and replay](../milestones/78-forest-crossing.md)
- The Visual layer stores 24 × 32 base entries in `tilemap` and optional scenery in a parallel `scenery` grid. Only this layer produces tile patterns, Name Table entries, and palette selection. The builder can reuse native flips or generate composite and rotated patterns. Bits 13–15 of Name Table entries are unused.
- A named room can have one optional `base-tilemap` asset in addition to its required `tilemap`. Give it a distinct name and output path and the same `room` ID. It exports the 1,536-byte background without scenery as an ordinary `sms.Tilemap`. The builder appends any extra rotated patterns after all regular maps. Use `RestoreMapTile` to uncover individual cells or `StageTilemap` to load the bare room with the display off. [Grimoires](../milestones/130-wind-mural.md#opening-the-curtain) uses both.
- The `environment` grid stores a `properties` bitset per cell. Bits 0–11 are Solid, One-way, Hazard, Death zone, Ladder, Water, Slippery, Slow, Conveyor left, Conveyor right, Bounce, and Destructible. Compatible properties combine with bitwise OR. Opposite conveyor directions conflict. Each `environment` export contains 768 little-endian words. If every cell in every environment fits in a byte, the linker stores 768 bytes per grid. A single flag above bit 7 makes all grids use 1,536 bytes each. `EnvironmentFlags` returns a 16-bit value in either layout. Pickup Room acts on Solid. The remaining bits are reserved for gameplay code. See the [storage and timing checks](../milestones/88-cartridge-layout.md).
- The Entity layer stores `placements` records with an `id`, `type`, `row`, `column` and explicit `definition`. The `entities` asset holds a two-byte count and four bytes per placement. Each record starts with the little-endian row-major cell index, followed by a type byte (1 for spawn, 2 for pickup) and a one-based actor definition index or zero without an actor library. Use `EntityCount`, `EntityPosition`, and `EntityType`. IDs identify authored records and stay in project data. The sample starts with one spawn and stores active pickup slots in work RAM. Sprite visibility has no bearing on collection.
- Before opening older maps, [separate the layers and assign definitions](project-format-migration.md#separate-map-layers). For combined assets, [migrate the project and Go source](room-asset-migration.md) before building. SMS sprite occlusion follows the authored background priority at every overlapping nonzero pixel. [Editing map layers](../guides/smsengine-workspace.md#work-with-map-layers)
- `SetSprite(slot, x, y, pattern)` writes an 8 × 8 sprite to the Mode 4 sprite table. Provide slot 0–63, visible Y coordinate 0–191, and pattern 0–255. Initialize slots before making them visible with `SetSpriteCount` (0–64). `HideSprite` hides a slot without ending the list. Update the table during VBlank. `UploadSpritePalette` writes CRAM colors 16–31, which sprites share with Palette 1 backgrounds. Use a workspace `palette1` asset to bind the alternate palette as an `sms.Palette`.

## Sample migration and fixtures

| Example | Go implementation | Proof |
|---|---|---|
| Screen fill | Fill Mode 4 with a known color | Every pixel in the completed frame matches the expected RGB color. |
| Mode 4 starter | Upload the bundled palette and a red and green pattern to slot 0 | Every pixel matches the original starter pattern. |
| Tile export example | Upload the first tile and background palette and repeat it across the screen | A full frame agrees with the saved tile and palette, including color indices and row order. |
| PSG export example | Play the exported effect from a VBlank loop | Known duration, pitch changes, and final silence match the effect. |
| Integrated pickup demo | Read the D-pad once per VBlank and track each action button’s previous state. Switch the gem’s palette and play a chime when its form changes. | Check all four directions and screen bounds, both colors, both chimes, and no retrigger while held or from an action that leaves the current form unchanged. |

Verify encoder bytes for representative instruction forms and vector entries against the Zilog reference. Test nested calls, uint8 and uint16 overflow, short-circuit conditions, array bounds, initialized and zero storage, and branch resolution with independent expected values. Reject unsupported syntax, imports and types, unresolved symbols, recursive calls, and ROM, RAM, and stack overflow. A failed compile must not publish output. Match existing demo behavior through frames, input, and PCM observations, independent of the byte layout of the v1.2 binary.

Use these initial fixtures when building the backend:

- Reset emits `F3 31 F0 DF C3 00 01` for DI, LD SP,$DFF0, and JP $0100. A call to address $1234 encodes as `CD 34 12`. An out-of-range relative branch must resolve with an absolute branch rather than truncate its displacement.
- Add one to a runtime `uint8` of 255 and a runtime `uint16` of 65535. Both wrap to zero. Reject the typed constant `uint8(256)`. A short-circuited operand that would mutate a global must leave the global at its initial value.
- Test an array of two bytes at indices 0, 1, and 2. The first two return their initialized values. A constant index 2 produces a compile-time diagnostic and a runtime index 2 enters the halt trap.
- Run the minimal ROM with CRAM color `$0C` and compare a completed 256×192 frame with solid RGB (0, 255, 0). Repeat the build with SDCC absent.

Verify the maintained samples from a fresh source directory with an isolated tool search path. See the [M24 verification plan](../implementation-plans/24-go-only-migration.md).

### Actor library asset

An `actorlib` manifest asset emits a typed `sms.Actors` reference. Use `sms.EntityDefinition` to read the 1-based definition index from a map placement. Zero indicates that the record has no actor definition. Use `sms.ActorByte` for bounded reads from the associated actor table.

| Record | Encoding |
| --- | --- |
| Header | Entity count, combined sprite and animation count, static sprite count. One byte each. |
| Entity | Graphics index, effect index, little-endian value, signed X and Y hitbox offsets, unsigned width and height. Eight bytes. Effects are 0 for none, 1 for score, and 2 for coins. |
| Graphics directory | Little-endian 16-bit asset offset for each 1-based graphics index. Static sprites precede animations. |
| Static sprite | Part count followed by triples of signed X and Y offsets from the origin and an 8-bit sprite pattern index. |
| Animation | Frame count with bit 7 set, maximum part count of any frame, loop flag, little-endian total duration, then the 1-based sprite index and little-endian duration for each frame. |

Pattern indices use the sample's lower sprite pattern bank. When a logical sprite pattern is outside that bank, the compiler can reuse an identical pattern already in it. It reports an error if the author needs to move a pattern into the lower bank. The library stores at most 64 animation definitions and leaves active-instance state and sprite scheduling to game code. Builds without an actor asset write zero for each definition index. [Pickup Room implementation](../../romkit/examples/gopickuproom/cmd/main.go)

## Concurrent PSG tracks

Start a looping score with `sms.StartMusic(effect)`. Use `sms.StartAmbience(effect)` and `sms.StopAmbience()` for a second loop. A call to `sms.PlayCue(effect)` replaces the current one-shot. Call `sms.StepAudio()` once after each VBlank. For fades, change the additional attenuation with `sms.SetMusicAttenuation(amount)` or `sms.SetAmbienceAttenuation(amount)` once per frame from 0 (authored level) to 15 (silent). Starting a loop resets its fade.

Use separate channels where possible. Each track claims a channel from its first update through the end of that pass, even during rests. A cue wins over ambience, which wins over music. Hidden tracks advance and resume at the current note. Noise clocked by tone 2 requires that track to supply tone 2 and goes silent while another track owns the divider.

The compiler expands Sound steps into 13-byte records plus a terminator per stream. If the fixed region overflows on a banked build, the linker tries to put the expanded tracks together at the start of bank 2, before placing graphics. All tracks and cues must fit in that single 16 KiB bank. The mixer can use direct pointers because startup and the graphics readers restore bank 2 before returning to the game. Projects that fit with resident tracks keep their layout. See the [warehouse roof measurements](../milestones/147-153-bernadete.md#warehouse-roof).

Keep single-effect `StartEffect` and `StepEffect` programs separate from track programs. The compiler rejects mixing both drivers. See the [village implementation](../../romkit/examples/grimoires/cmd/main.go) and [timing measurements](../milestones/71-village-audio.md).
