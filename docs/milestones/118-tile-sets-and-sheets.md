# M118 · Tile sets and sheets

**Complete.** [M116](116-pixel-editing.md) and [M117](117-colors-and-previews.md) are complete. The [control checklist](tiles-control-checklist.md#m118) has 40 distinct reviews, all seven checks passing in every row and no open suggestions. The two retired Room controls are documented in the [roadmap](../roadmaps/v1.19.0.md#118-tile-sets-and-sheets).

## Validation scope

Validated feb2d48f plus the local changes through Remove Cancel on Linux X11 under Xvfb. The combined checks used disposable copies and temporary Go test overlays. The linked control reviews contain the desktop recordings. No game source, library asset or original project was edited. The [Zoom to review](../reviews/tiles/118-groups-zoom-to/review.md) still invites feedback on the return arrow. Both suggestions are implemented and the production checks and group zoom tests passed.

## Drawings and group identity

[Workspace tests](../../internal/smsengine/gui/editor/sheet_test.go) reopened a 1 × 1 sheet with one painted position and a 3 × 2 sheet with two painted positions through two save cycles. The entire catalog and tile data matched. The [layout review](../reviews/tiles/118-saved-set-layout/review.md) covers padding, transformed copies and existing slot-only projects.

The combined input check ran at 848 × 620 and 1160 × 820. Start with gotiles, create Draft at 1 × 1, rename it Pair and resize to 3 × 2. Paint index 2 at offset 1 of the first tile and index 3 at offset 2 of the second. Duplicate the set, verify fresh cell IDs in the copy and remove the copy. Serialize the project, reopen and compare all six cells.

Name the top-left 2 × 1 rectangle Badge. Expand left by one column, rename Badge to Crest and reopen the saved manifest. Clicking the Crest thumbnail selected columns 1 and 2 in row 0 using zero-based coordinates. Both ink marks, the group ID and all six original cell identities followed the shift. The [group browser checks](../../internal/smsengine/gui/editor/tiles/group_browser_test.go) also cover selecting a filtered group after growth.

## Editing and references

In the same run, copy Crest, paste into columns 1 and 2 of row 1, cut the pasted rectangle and press Escape. The destination matched the source after Paste, both destination tiles were blank after Cut and Escape cleared the selection. The original two tiles and slot table were unchanged.

- [Removal tests](../../internal/smsengine/gui/editor/tile_removal_test.go) verified atomic rejection for base, scenery and sprite references. Removing an unused first slot moved all three surviving references from slot 1 to 0. Undo and Redo restored them together. [Confirmation](../reviews/tiles/118-remove-confirmation/review.md) and [Cancel](../reviews/tiles/118-remove-cancel/review.md) cover both allocation paths and the double-click regression.
- [TestGroupPlacementsFollowPosition](../../internal/romkit/tilemap/stamp_test.go) verified that repeated placements use the same isolated source position, follow its edits and preserve the older independent reference. The workspace tests also covered placement cancellation, rejected capacity, history and reopening.

## Allocation, order and cleanup

Use a copy of the [stored elm fixture](../reviews/tiles/118-remove-cancel/review.md) from S02 with the project closed. Follow the [hardware pattern procedure](../guides/smstile.md#review-hardware-patterns) with the same flags for preview and apply.

```sh
smsengine-cli tilesets patterns smsengine.json --allocate elm --order --cleanup
```

Preview left the manifest byte-identical. The fixed prefix contained ID 1. The reviewed plan added IDs 3, 5 and 4 in sheet order. Applying the returned token and previewing again produced identical before and after lists of [1, 3, 5, 4]. All three allocated patterns matched their stored pixel data. All 768 Map references, palettes, groups and source cells survived unchanged. Export slots were [0, -1, -1, -1] because the three new slots were unplaced. The fixture had no cleanup candidates.

[Reviewed pattern changes](../../internal/romkit/rombuild/patterns_test.go) exercised actual cleanup separately. It preserved the fixed prefix and a Map-referenced movable slot, removed an unused slot and checked reordered sheet references. [CLI tests](../../internal/smsengine/cli/patterns_test.go) rejected changed flags and stale tokens.

## Repeated drawing and export

The temporary repeated-stroke check painted offsets 27 and 28 in the middle of three shared occurrences across all eight orientations. The first edit isolated the cell. The second retained its private ID. Ten retraces produced no extra revision. Cancelling a held stroke outside the sheet preserved the snapshot. Repeating and releasing grew the sheet while preserving existing pixels, IDs and hardware slots.

The [repeated stroke](../reviews/tiles/118-repeated-stroke/review.md), [cross-tile stroke](../reviews/tiles/118-cross-tile-stroke/review.md) and [cancellation](../reviews/tiles/118-cancel-stroke/review.md) recordings cover history and recovery. The [automatic save summary](../reviews/tiles/118-save-pattern-summary/review.md) and TestSaveReportsOnlyChangedTileSets verified that six shared cells logged one unique pattern, five reused cells and two flips. An unchanged save added no new summary.

Two fresh Grimoires builds from separate copies of the original manifest and cmd directory produced identical 65,536-byte cartridges and 23 identical asset files. They also matched the existing local cartridge and exports. Cartridge SHA-256 was `0aad07d41216a0b8d368f21b6eae4ba3901fb7b9af5e680a8dbbd5973056ead5`. Source checksums stayed unchanged. [Banked game checks](../../romkit/examples/grimoires/game_test.go) passed. The separate [in-memory paint test](../../internal/romkit/rombuild/sheet_export_test.go) preserved the background budget after two unplaced edits.

## Repeatable checks

The package runs below passed 397 top-level tests. The two temporary overlay checks described above are additional. Run the desktop packages with the [host display setup](../../.agents/skills/verify-frontend/SKILL.md#desktop).

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor
CGO_ENABLED=0 go test -count=1 ./internal/romkit/tile ./internal/romkit/projectassets ./internal/romkit/tilemap ./internal/smsengine/cli
go test -count=1 ./internal/romkit/rombuild ./romkit/examples/grimoires -run 'Test(Grimoires|ReviewedPatternChanges|SheetExport|RoomExport|SharedRoomPatterns|RoomPlacement)'
go run ./internal/uigen -all -check
python3 .agents/skills/verify-frontend/scripts/deps.py
```
