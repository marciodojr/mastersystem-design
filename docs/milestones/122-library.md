# M122 · Tiles Library

[Roadmap](../roadmaps/v1.19.0.md#122-library) · [28 control reviews](tiles-control-checklist.md#m122) · [Library guide](../guides/use-asset-library.md#import-and-publish-tile-sets)

M118 and M121 established the sheet and generator workflows. This milestone checks how artists inspect shared sheets, import local copies and publish independent snapshots. The [full workflow recordings](../reviews/tiles/122-library-confirm/review.md) cover the last 19 controls together. Their individual reports include paced excerpts and the relevant state checks.

## Results

| Task | Observed result |
|---|---|
| [Browse and filter](../reviews/tiles/122-library-search/review.md) | The empty library offered publication. In the bundled library, filtering narrowed 13 entries to five Review sheets. Search applied after a typing pause. Undo restored the query across Editor and Library. Reopen cleared it. |
| [Inspect the sheet](../reviews/tiles/122-library-inspect/review.md) | Furniture positions (6, 0) and (13, 0) both used pattern 5. Each selected its own position and warned about slot 0. Both scrollbars reached the final cell (23, 15). [Tile boundaries](../reviews/tiles/122-library-edges/review.md) became available at 2× and [Pixel grid](../reviews/tiles/122-library-grid/review.md) at 20×. |
| [Compare colors](../reviews/tiles/122-library-game-one/review.md) | Against Pickup Room, Game 0 changed 384 occurrences and Game 1 changed 209. Artwork restored the original colors. A separate two-bank test checked a tile using index 3 with matching colors at 7 and 9, then both at 7. Both copies warned and retained index 3. Only the first case lacked a common replacement. |
| [Import and save](../reviews/tiles/122-library-import/review.md) | A conflicting name left the project unchanged. Interior added one set, reusable palette ID 3 in both slots and all 384 Furniture cells. Undo removed the copy. Redo restored it. A fresh import cleared Redo. Denying writes preserved the previous manifest and dirty state. Retry saved two sets. |
| [Publish and import elsewhere](../reviews/tiles/122-library-confirm/review.md) | The fully allocated Default Tile Set became Allocated. Interior became Parlor. The second project imported Parlor with matching pixels, group IDs, rectangles and palette colors. The two new publications survived project discard. The private library's original files remained byte-identical. |
| [Publish an unplaced drawing](../reviews/tiles/122-library-review/review.md) | A two-cell sheet with no allocated slots opened in Publish with an empty shared library. The two stored patterns, group 7 named Pair and both distinct artwork palettes survived import. The project retained the original stored drawing. |
| [Check the save point](../reviews/tiles/122-library-import/review.md) | Cancelling review preserved an earlier unsaved import. Saving, undoing and redoing produced clean, dirty and clean states in both projects. Project A's saved file stayed byte-identical throughout. Project B kept Archive after closing and discarding a later import. |

The [Furniture round-trip test](../../internal/smsengine/gui/editor/tiles/import_palettes_test.go) checks Bookcase, Clock, Wardrobe, Chest, Fern and Writing desk. It changes one pixel in the local source after publication, imports both snapshots independently and rejects a crop through the groups. The [workspace tests](../../internal/smsengine/gui/editor/tiles/library_workspace_test.go) cover filtered navigation without opening tabs, a fractional zoom anchor, unallocated storage, recovery from invalid names and cancellation when folding the publication panel.

## Ownership and recovery

[Library navigation](../../internal/smsengine/gui/editor/tiles/tile_set_library.go) owns the visible source, draft name and preview. [ImportLibrarySet](../../internal/romkit/tileset/library.go) stages palettes and a sheet before installing them locally. [Project history](../../internal/smsengine/gui/editor/history.go) can restore the local edit. [PublishTileSetWithPalettes](../../internal/romkit/assetlibrary/tile_sets.go) writes the shared snapshot separately. Cancelling confirmation, folding the destination, changing the candidate or leaving Library prevents a pending confirmation from carrying over.

The [arrow-key report](../reviews/tiles/122-library-arrows/review.md) retains the original driver error and corrected runs. The first compact stored-sheet run terminated before encoding because a corner click produced no edit. The repeat used a distinct import for folder replacement and a centered stroke before close. Both discard prompts were observed at both sizes. The recorded frames came from scripted workspace events on Linux Xvfb at 1160 × 820 and 848 × 620. These checks do not measure physical input latency.

## Verification

The 28 rows each have seven linked results. Recordings are shared where several controls participate in the same operation. Run the report checker for each directory, for example `python3 -B .agents/skills/validate-tiles-control/scripts/review.py check docs/reviews/tiles/122-library-confirm/review.md --ready`. The checker validates structure and GIFs. The assertions above also used dispatch logs, direct package imports, decoded manifests, sheet layouts and comparisons of the private library files.

```sh
go run ./internal/uigen -all -check
python3 -B .agents/skills/verify-frontend/scripts/deps.py
go test -count=1 ./internal/uigen ./internal/playback ./internal/frontend/interaction ./internal/smsengine/history ./internal/smsengine/gui/editor/project
go test -count=1 ./internal/romkit ./internal/romkit/artwork ./internal/romkit/assetlibrary ./internal/romkit/tileset ./internal/romkit/tile ./internal/smsengine/cli ./romkit/library
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor
```
