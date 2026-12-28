# M14 tooling decision and asset contracts

## Build workflow and ownership

Use the root Go module. Put executables at `cmd/smsbuild`, `cmd/smstile`, and `cmd/smssound`. Place kit code under `internal/romkit` and source-only samples under `romkit/examples`. Keep encoding and build packages independent of Ebitengine. Kit packages and emulator packages should have no imports across this boundary. Run emulator checks separately against the generated images.

- `internal/romkit/rombuild` owns project loading, asset embedding, SDCC invocation, and cartridge packaging. Its external Go tests build sample ROMs and render them through the emulator.
- `internal/romkit/tile` owns the headless tile project format and asset exports.
- `internal/smsengine/gui/editor/tiles` owns the Ebitengine tile editor and uses the headless tile package.
- `internal/romkit/sound` owns the headless PSG project format, export, and PCM preview. `internal/smsengine/gui/editor/sound` connects them to the Ebitengine editor.

The build command takes a versioned JSON project manifest containing ordered source paths and named asset exports relative to the project directory. It generates C byte arrays with stable identifiers and lengths, compiles C for Z80, assembles startup and other assembly sources, links to Intel HEX, and writes a deterministic 32 KiB ROM. Keep generated files in an explicitly ignored build directory. Validate paths, duplicate asset identifiers, input lengths, and image capacity. Use linear asset placement for the first cartridge profile and report overflow. Add bank packing when a banked profile has its own decisions and tests.

| Component | Decision and license |
|---|---|
| [SDCC 4.5.0](https://sourceforge.net/p/sdcc/wiki/SDCC%204.5.0%20Release/) | External Z80 compiler, assembler, and linker. Upstream lists GPL tool components and runtime GPL with linking exceptions. M15 must record the exact installed build and inspect the notices of any runtime objects linked into the sample. |
| [devkitSMS](https://github.com/sverx/devkitSMS/) | Reference for the SDCC pipeline, SMS runtime conventions, ROM packaging, and asset packing. Implement the scoped startup, runtime helpers, and host tooling locally. The upstream tree is a reference only, with no vendored code or binary dependency and therefore no build pin. |
| [Ebitengine v2.9.8](https://github.com/hajimehoshi/ebiten/tree/v2.9.8) | Keep the existing module pin for both editors. Preserve dependency notices as applicable to distributed host binaries. |
| Kit source and examples | Use original code and assets under repository terms. Record separate terms before incorporating third-party material. |

The [devkitSMS inventory](https://github.com/sverx/devkitSMS/blob/master/LICENSES.txt) describes constituent terms. The [SMS startup source](https://github.com/sverx/devkitSMS/blob/master/crt0/src/crt0_sms.s) carries GPL-2.0-or-later with a specific linking exception. SMSlib's bundled routines have their own notices. If a later milestone selects any upstream code, pin the exact revision and review the affected files and output obligations first.

## Asset interfaces

- **Tile project.** Versioned JSON with a 16-entry palette of packed CRAM values, an ordered tile list and a catalog. Each tile is 64 indices in row-major order. Export an ordered concatenation of 32-byte planar tiles and a separate 16-byte palette. The builder accepts these files under distinct asset types and embeds them unchanged.
- **Workspace Map references.** Base and scenery cells saved by smsengine use a positive `tileId` from `tiles.catalog.slots`. A cell may also carry its transform, palette, and priority. Convert [older slot references](project-format-migration.md#tile-catalogs-and-map-cells) before loading. The ROM builder resolves IDs to current slots before encoding Mode 4 artwork and reports the cell coordinates when an ID is missing or beyond the background pattern range.
- **Sound library.** Version 2 JSON with named effects. Each effect contains an ordered list of steps. Each step has a positive integer duration in NTSC frames and a list of complete semantic channel updates. Tone periods use 1–1023, noise uses the PSG's three-bit control value, and attenuation uses 0–15. Unspecified channels hold their current state. Start playback with all channels muted and mute them again at end.
- **Sound export.** Sequence of records, each containing one byte of duration (1–255 frames), one byte of PSG write count, and that many raw PSG bytes. Split longer durations into a first record with writes and continuation records with no writes. A single zero duration byte terminates playback. Apply writes at the start of each record in channel order, using complete latch/data pairs for tone periods. Initialize and mute at termination in the player. Validate record lengths and the terminator before embedding. The preview and target runtime use the same step timing and write order.

## Named rooms

For a single-room project, continue to use the top-level map and assets as before. To opt into multiple rooms, keep the primary map in place and set its top-level `roomId`, for example `"village"`. Add a `rooms` array. Each additional entry has a unique `id`, a 24-row by 32-column `tilemap`, and optional `scenery`, `environment` and `placements` using the primary map’s formats. Each additional room can have its own spawn. IDs are case-sensitive, cannot be blank and must have no leading or trailing whitespace.

The editor can store an optional display name in the primary map’s `roomName` and each additional room’s `name`. Without a name, cards use the room ID or `main` for a legacy unnamed map. Renaming changes only the display name. Bindings, export order and binary data still use the original IDs. Open tabs, searches and camera positions stay in the editor session.

Give **each** named room, including the primary one, exactly one asset of each type below in the top-level `assets` array. The `room` field matches the ID. For example, the forest’s three entries could be

```json
[
  {"name":"Woods","type":"tilemap","room":"forest","path":"build/assets/woods.bin"},
  {"name":"Trees","type":"environment","room":"forest","path":"build/assets/trees.bin"},
  {"name":"ForestObjects","type":"entities","room":"forest","path":"build/assets/forest-objects.bin"}
]
```

For a second view of a named room with the scenery removed, add one optional `base-tilemap` binding. Keep the normal `tilemap` binding. Both yield `sms.Tilemap` handles and share the same patterns. The builder processes bare maps in asset order after the regular maps. [Grimoires](../milestones/130-wind-mural.md#opening-the-curtain) uses this entry to uncover the painting.

```json
{"name":"MuralMap","type":"base-tilemap","room":"chamber","path":"build/assets/mural.bin"}
```

Use distinct asset names and output paths across the project. Omit `room` on shared graphics, palettes, actor libraries and sound assets. For older projects, [split combined room assets](room-asset-migration.md). Regenerate [Go declarations](../guides/smsengine-workspace.md#resolve-manifest-assets-in-your-editor) after changing the asset list.

The exporter processes the primary room first, then additional rooms in array order. It reuses generated patterns across rooms. Only the original library slots and tile IDs can appear in authored cells. The palette 1 prefix is emitted separately for each map that needs it. The [Grimoires project](../../romkit/examples/grimoires/smsengine.json) binds both the village and the forest. [Map’s room selector](../guides/smsengine-workspace.md#switch-or-create-rooms) creates additional bindings and preserves existing export names.

## Named project palettes

The CLI and desktop accept only version 3 project manifests. A project with graphics requires both `tiles` and `palettes`. A project without editable graphics can omit both. The [project loader](../../internal/romkit/rombuild/workspace.go) resolves the selected assets for editing and export.

- `tiles` contains the ordered `tiles` array and a required `catalog`. Each pattern stores 64 indices from 0 through 15.
- `palettes.assets` contains objects with a unique positive project-local `id`, a nonblank `name` and exactly 16 ordered integer `colors` in 0–63. Preserve IDs on reorder. Repeated colors and unused assets are valid.
- `palettes.slots` holds exactly two asset IDs. Palettes owns both assignments. Sheet cells and map cells select slots independently. Sharing an ID makes both slots follow edits. Each Map cell selects a slot by number.

Each entry in `tiles.catalog.sets` stores two local asset IDs in `paletteIds`. The IDs may be equal. The editor captures the current game pair for a new set or on opening an unbound set. Missing assets invalidate an explicit binding. A sheet cell’s slot indexes that set’s pair. Map and ROM use `palettes.slots`. Changing an assignment leaves indexed patterns intact.

The [two-season walkthrough](../guides/smsengine-workspace.md#paint-one-tree-in-two-seasons) demonstrates import. Compare only the indices used by the pattern. When checking two banks, a shared replacement must match both colors at one index. Import copies the original indices. The library and game slots stay unchanged.

### Tile Set sheets

An optional `tiles.catalog.sheets` array stores at most one [sheet](../../internal/romkit/tile/sheet.go) per set. Each record has a positive `set` ID, positive `columns` and `rows`, and one entry in `cells` per occupied position, in row-major order. Optional `padding` counts unoccupied positions at the end of the last row. It defaults to zero and must be smaller than `columns`. The cell count plus padding must equal the rectangular area. The portable layout uses the same convention. A cell stores a stable `tileId` from that set, a `palette` slot (0 or 1) and an optional [transform](../../internal/romkit/tile/transform.go). Omission means identity. Repeated IDs are valid.

An optional `groups` array stores named rectangles on the sheet and in the [portable layout](../../internal/romkit/artwork/layout.go). A group has a positive sheet-local `id`, a `name`, a zero-based top-left tile (`x`, `y`) and positive `width` and `height` in tiles. IDs and names are unique within the sheet. Name comparisons ignore surrounding whitespace and case. **Whole set** is reserved for the complete sheet. Groups may overlap and contain blank cells. They cannot cover trailing padding. Resizing must keep every group within the sheet. Copying a sheet preserves group IDs while allocating independent pattern IDs.

The Grimoires sheet begins with a slot 1 mural. Its portable layout therefore lists slot 1 in `palette` and slot 0 in `otherPalette`. Desktop and CLI library imports preserve both. Combining CLI import with placement checks that the colors at the used indices match the game.

A sheet can have up to 65,536 cells. Optional `stored` entries carry an `id` and 64 palette indices in `pixels`. IDs share the catalog sequence with physical slots. A stored ID belongs to exactly one set and has no slot. A set may have only stored patterns. [Placement](../../internal/romkit/tileset/plan.go) resolves selected positions in a private draft and validates all rooms before committing. A unique cell keeps its ID. Repeated IDs receive independent identities as needed, preserving storage orientation and placement transforms. Resizing discards unreferenced stored patterns and preserves allocated slots.

[PaintSheet](../../internal/romkit/tile/sheet_paint.go) consumes pixels in display order. A unique cell retains its ID and inverse-transforms the changed artwork. Changed occurrences of repeated IDs get private stored artwork. Growth creates stored cells including gaps. No stroke allocates a hardware slot. Existing map and sprite references retain their original target. A historical map ID shared by multiple sheet positions has no source coordinate to recover. Re-place that group once to bind the desired position.

The `sheetOnly` flag permits [build-time reuse](../../internal/romkit/rombuild/sheet_export.go). The editor can address up to 65,536 catalog entries, with only movable sheet entries beyond the 512 hardware patterns. A map can use a logical index beyond 447 only for such movable artwork. Export preserves slot zero and the prefix through the last fixed or sprite slot. It can omit unused movable slots when room references are known, then reuse identical or hardware-flipped patterns. Room and scenery references are remapped only in the private export view. Never use numeric game-code references to movable slots.

[Planning](../../internal/romkit/rombuild/rooms.go) counts generated rotations and composites across all rooms without emitting out-of-range name-table words. An over-budget drawing can be saved and reopened. Strict placement and ROM encoding enforce the 448-pattern background limit. Malformed references, invalid inks and broken asset bindings still fail validation. The existing manifest format remains readable without rewriting example or library files.

A sheet survives reordering and can exist without a room. Duplicating the set assigns new IDs to the copy. Remove a whole set to remove its sheet. Removing individual patterns still referenced by a sheet fails validation. The [artwork converter](../milestones/100-artwork-conversion.md) keeps recipes separate. ROM exports omit sheet and group metadata. Publication of a fully allocated sheet stages its `layout.json` with the pattern snapshot before making either visible. Layouts without groups and pattern-only entries remain valid. Older strict readers may reject files with new fields.

The optional sheet flag `optimize` defaults to false. When enabled, [artwork conversion](../milestones/101-pattern-reuse.md) groups all eight orientations and saves the transform for each occurrence. For cells using that set, the room exporter can also reuse quarter-turns and diagonal reflections through either native flip. Existing projects keep the previous allocation order when the flag is absent.

### Mode 4 export

The [resolved palette pair](../../internal/romkit/tile/project.go) contains 32 CRAM bytes in `00BBGGRR` order. The `palette` and `palette1` assets each expose 16 bytes. Ordinary background pixels use `16 × slot + index`. Sprites use slot 1 and skip index zero. A priority background masks sprites only at nonzero indices.

The [name table](../../internal/romkit/tilemap/tilemap.go) stores a little-endian word per cell. Bits 0–8 select the pattern, bits 9 and 10 flip it horizontally and vertically, bit 11 selects the bank and bit 12 sets priority. Bits 13–15 stay clear. Each pattern occupies 32 bytes, four bitplanes per row. With the name table at `0x3800` and sprite table at `0x3F00`, the background allocator can use slots 0–447. Scenery and rotation share that budget. Changing a cell’s slot alone reuses the pattern.

### Convert a version 2 project

Work on a copy. Set the top-level `version` to 3. Keep the existing sources, paths, asset declarations and sound data. For editable graphics, follow the [shared palette example](../../romkit/examples/gotiles/smsengine.json) or [two independent palettes](../../romkit/examples/gopickuproom/smsengine.json).

1. Move `tiles.palette` to the colors of a named asset with ID 1. Remove the nested `tiles.version`. Preserve all pattern indices and catalog entries.
2. If `tilemapPalette` was present, move its colors to a second named asset with ID 2 and use `"slots": [1, 2]`, even if both arrays match. Otherwise use `"slots": [1, 1]`.
3. [Update older project assets](project-format-migration.md) if necessary. Build the copy and compare the ROM and exported artwork with the original outputs. The tools reject old manifests and never convert files on open.

Published Tile Sets use version 3 indexed `tiles`. The portable `layout.json` includes both ordered palettes. `palette` belongs to the first cell’s slot and `otherPalette` belongs to the opposite slot, even if unused. Import resolves both by exact ordered color equality and allocates local assets for missing matches. The [library guide](../guides/use-asset-library.md) covers installation and import.

## Validation handoff

M15 checks clean-build hashes, header and bounds, and a known display pattern. M16 checks planar encoding with known pixel positions and displays exported graphics. M17 checks PSG register writes, timing, and termination against known sequences, and checks sound preview on the desktop. M18 builds a sample from both exports and checks frame output, logical controller input, and PSG output. Track generated images by hash and source revision in the development records. Use the existing ignored ROM policy for acquired fixtures. A separate map editor or tracker is outside the initial deliverables unless integration demonstrates a concrete gap.
