# M115 · Independent drawing in Tiles

**Every drawing tool edits the pixels under the gesture or selection.** Two positions can look identical, use the same palette or share a ROM pattern and still be edited separately. This is a [design rule for every Tiles milestone](../frontend-guide.md#independent-drawing-in-tiles).

## What to try

Start with a tile set containing three copies of one drawing. Change one pixel in the middle copy. Check both neighbors, undo once, redo once, save, reopen and select the same set. The middle copy alone keeps the change. No prompt asks how to handle the shared pattern. Painting the pixel back to its original ink makes the drawings eligible for reuse again.

Review pattern reuse in **Log** after saving. The Map brush shows project-wide usage during placement. Save keeps the drawing and stable references and logs reuse for changed sets. The builder matches identical and flipped ink indices in a separate export view. It preserves fixed slots and sprite references. Changing an unplaced drawing can leave the ROM total unchanged.

A named group marks a region of the drawing. Multiple placements of that group follow its source positions. Overlapping groups see the same edit where their regions intersect. Some older maps recorded only a pattern ID shared by multiple positions. The editor keeps that reference. Place the intended group again on those map cells if a particular copy should drive future edits.

## Desktop evidence

These recordings predate the removal of the Usage button. Both runs used disposable copies of the pickup gem example. In **Gem 2**, all three positions initially referenced the same pattern. The middle one used a horizontal flip and palette 1. The test used Pencil at 6× zoom to change displayed pixel (10, 3), then compared the centers of all 192 displayed pixels in the original captures.

| Check | Result at both sizes |
| --- | --- |
| Before painting | 3 positions, 1 unique pattern, 1 flipped match |
| After painting | Only (10, 3) changed. Usage showed 2 unique patterns, 0 flipped matches and 10 of 512 ROM slots. |
| Undo and redo | Undo restored all 192 pixels. Redo restored the single changed pixel. The project file was unchanged through both actions. |
| Save and reopen | The same single pixel differed. The center retained its flip and palette, the two neighbors retained their original ID and the allocated tile array was unchanged. |

### S01 · Standard window, 1160 × 820

![Paint the flipped middle gem, undo, redo, save and reopen at standard size](../reviews/tiles/115-independent-drawing/S01.gif)

### S02 · Compact window, 848 × 620

![Repeat the same edit and check the Usage report at compact size](../reviews/tiles/115-independent-drawing/S02.gif)

## Code and verification

```mermaid
flowchart LR
    Canvas["Tiles tools and selection"] --> Pixels["Displayed pixels per position"]
    Pixels -->|commit once| Edit["tile.Project.EditSheet"]
    Edit --> Project["Project artwork and history"]
    Project -->|place| Draft["tile.Project.PlacementDraft"]
    Draft --> Map["Map references"]
    Project -->|save| File["smsengine.json"]
    Map --> File
    Project --> Usage["SheetUsage"]
    File --> Export["ROMKit export view"]
    Export --> Budget["BackgroundUsage"]
    Export --> ROM["ROM patterns and room data"]
```

- [Gesture tests](../../internal/smsengine/gui/editor/tiles/sheet_test.go) exercise cancellation, crossing tile boundaries, paste, growth and history. [Edit tests](../../internal/romkit/tile/sheet_edit_test.go) compare every displayed position for all eight orientations.
- [Map tests](../../internal/romkit/tilemap/stamp_test.go) cover multiple placements, transforms and old references. [Export tests](../../internal/romkit/rombuild/sheet_export_test.go) cover fixed slots, sprite references and the rendered result after remapping.
- [Budget test](../../internal/smsengine/gui/editor/project/artwork_budget_test.go) places a 32 × 24 sheet with 768 independent positions. The blank sheet and a fixed gem use two slots. After drawing 768 distinct patterns, the project saves, reopens, reports usage and accepts a set-only import. Map placement and ROM build both reject 769 slots against the 448-slot room budget. Invalid references still fail. Clearing the sheet restores the two-slot result with the same IDs.
- [Publication tests](../../internal/romkit/tileset/group_test.go) check unplaced artwork, groups and independent edits after import. Publishing a mirrored pair and reimporting it into its original project recognizes identical artwork even if the library uses one pattern plus a flip. The [bundled library audit](../../internal/romkit/rombuild/example_tile_sets_test.go) checked 13 library entries, eight example projects with graphics and five review sheets. No bundled art or example files were rewritten.

## ROM evidence

Working tree based on `b33e83b`, including local editor and ROMKit changes. Each unmodified example built byte-for-byte identically before and after the change. For the saved three-gem fixture, **Build & Play** after reopening and the CLI produced identical bytes. Desktop playback in the editor and via `smsengine rom play` showed the original blue gems. The new drawing was unplaced.

| Disposable project | KiB | Kit checksum | SHA-256 |
| --- | ---: | --- | --- |
| gotiles | 32 | 6f7f | `a8191ca2e965a96cf6e526c4c57193bb52cf34658a1597da7ebea642e06f72f4` |
| gopickuproom | 32 | 1d0c | `057a9168a5836371fc1969e4eec60ea48e79fa5e4cd5130ff7ca779f3df8168a` |
| grimoires | 64 | 670b | `0aad07d41216a0b8d368f21b6eae4ba3901fb7b9af5e680a8dbbd5973056ead5` |
| Edited fixture | 32 | 8f7b | `675a35a2a30645f89eaa7885a2e8d99b2ba4a87ec1b40fb8a4509911f3e3454a` |

Independent playback used Genesis Plus GX v1.7.4 20221128, NTSC, Master System II, BIOS and overscan disabled. The 32 KiB runs showed the gems or pickup room at frames 100 and 200. The Grimoires route showed the village, forest and return to the village. In all four runs the reset capture matched frame 100 byte for byte. Desktop checks used Xvfb and a null audio device. Physical hardware and audible output were outside this check.

```sh
# Run from the repository root with disposable project and output paths.
go run ./cmd/smsengine-cli rom build -o "$rom" "$project/smsengine.json"
go run ./cmd/smsengine-cli tilesets patterns "$project/smsengine.json"
check=.agents/skills/validate-rom/scripts/check.py
python3 "$check" --kit "$rom" --out "$captures"
# For the 64 KiB Grimoires image use this route instead of the default run.
python3 "$check" --banked --expect-kib 64 "$grimoires" --out "$crossing" \
  --route 'wait:100 up:32 wait:6 right:128 wait:6 right:24 wait:28 left:24 wait:28 reset:100' \
  --capture 100 272 273 274 275 276 324 376 476
```

## Review

This change applies across the [Tiles roadmap](../roadmaps/v1.19.0.md). Individual control reviews remain separate. When reviewing a new tool, include a repeated or transformed neighbor in its fixture and verify that cancellation and discarding unsaved changes restore the original artwork.

**Feedback** — Does drawing feel independent when working with repeated tiles? Is the distinction between sheet reuse and ROM usage clear?
