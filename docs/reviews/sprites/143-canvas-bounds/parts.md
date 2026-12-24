# M143 · Parts and origin

[Roadmap](../../../roadmaps/v1.22.0.md#143-parts-and-origin) · [19 controls](../../../milestones/sprites-control-checklist.md#m143)

All 19 controls passed scripted checks. The artist chose **Delete** for the selection and asked to disable right-click removal. They also specified that **Save sprite** should leave other project edits unsaved. Those decisions informed the checks below. No new unaided artist session or hardware run took place.

## What changed

- [Right-click](../143-right-click-removal/review.md) over empty space used to remove the current part while painting. It now leaves parts alone. During a drag it cancels the preview. [Delete](../143-delete-key/review.md) removes the selection in one edit, with the same last-part guard in paint and selection modes.
- [Canvas instructions](../143-canvas-instructions/review.md) show the live box count, the key for removal and how to finish a rename.
- [Sprite details](../143-sprite-details-header/review.md) keeps the part count visible at compact width. The [pattern estimate](../143-patterns-and-bytes/review.md) uses the same slot resolution as the actor encoder. A high project tile that reuses a low slot adds no pattern cost. An unresolved tile gets a warning. See the [source bank test](../../../../internal/smsengine/gui/editor/sprite_source_test.go).
- The shared [tab strip](../../../../internal/frontend/ui/document_tabs.go) now reveals the active tab on resize. The [overflow test](../../../../internal/smsengine/gui/editor/sprite_tabs_test.go) also checks the animation frame source.

## Composition checks

The [editor tests](../../../../internal/smsengine/gui/editor/sprite_parts_test.go) compare parts, history and saved data in disposable projects. The measurements below describe the occupied rectangle inside the fixed 256 × 256 board.

| Player marker edit | Bounds | Parts | Distinct slots | Pattern bytes |
| --- | --- | ---: | ---: | ---: |
| Start with tile 3 at (0, 0) | 8 × 8 | 1 | 1 | 32 |
| Place another copy at (8, 0) | 16 × 8 | 2 | 1 | 32 |
| Hide Grid, keep Snap on and place tile 1 at x = −1, which snaps to −8 | 24 × 8 | 3 | 2 | 64 |
| Turn Snap off and move the right copy left one pixel to x = 7 | 23 × 8 | 3 | 2 | 64 |

Opening and closing the inspector did not change the pose. Each distinct encoded pattern costs 32 bytes in this estimate. Reusing a pattern still adds a part. The editor accepts a 64th part at x = 120 and rejects x = 121, a 65th part and a one-pixel shift that takes the pose outside. Undo returned to 63 and Redo restored 64 through save and reopen. These per-pose checks cannot guarantee capacity for other sprites on the same screen or scanline. The [stamp tests](../../../../internal/romkit/actor/stamp_test.go) and [canvas review](review.md) cover edges and existing overhangs.

For Blue gem, tile 188 at (0, 0) overlaps tile 189 at (6, −4). At (6, 1) the later part wins the hit test. Moving the pointer over another part before pressing Delete still removes the selection. Undo restores the selection, Redo repeats the removal and deleting the last part is refused. On a new branch, deleting the gem left only the sparkle after saving and reopening.

## Foot alignment

[Animation and entity recordings](../143-origin-marker/review.md) show the same green foot under two different upper tiles. In `TestSpriteFootAlignment`, Player marker starts with its foot at (0, 0) and Gold coin at (1, 0). Move pose shifts the first by (0, −8) with Snap on and the second by (−1, −8) with Snap off. Both saved poses have tile 3 at (0, −8) and an upper tile at (0, −16), either 1 or 188. The origin stays at (0, 0).

After reopening, the two 40-tick frames of `coin-spin` and the `default-player` entity resolve to the expected artwork at ticks 0, 39, 40, 79 and 80. The upper tile changes at tick 40 and changes back at 80. The foot stays put.

## Recovery

- In `TestSpritePartWorkflow`, two Undos returned to the clean starting pose. Two Redos restored the additions. Escape cleared the brush. Releasing over the browser added no edit. Undo and Redo of the pixel move restored x = 8 and x = 7 respectively. Using the manifest file as the project root forced a save error. Retrying with the real root saved the complete actor library. Undo followed by a new move to x = −4 cleared Redo. Cancel preserved pending changes on close and project replacement. Confirming replacement at 848 × 620 or discarding on close at 1160 × 820 left the saved x = 7 intact on reopen.
- The [wide](../143-move-pose/S03.gif) and [compact](../143-move-pose/S04.gif) desktop runs used a separate two-part pose. Shift both left eight pixels, undo, redo, undo again, turn Snap off and shift left one pixel. A read-only project directory blocked saving. After restoring write access, the retry stored tiles 3 and 1 at (−1, 0) and (7, 0). Undo, cancel closing, then discard and reopen to see that saved pose.
- [Save sprite](../143-save-sprite/review.md) persisted Gold coin independently. The pending marker and animation changes remained unsaved. The [tab and save tests](../../../../internal/smsengine/gui/editor/sprite_tabs_test.go) check the on-disk result separately from the active editor state.

## Verification conditions

Linux X11 under Xvfb, disposable Pickup Room projects and an isolated library, at 1160 × 820 and 848 × 620. The GIFs show sampled steps with a pointer indicator. Playback speed does not measure input latency. Tab navigation and scoped save were captured before the final header and hint changes. Automated checks cover resizing on the final build. The original right-click recordings are labeled separately.

Some concurrent desktop runs missed clicks or drags. Repeating those sequences individually and inspecting the frames and saved offsets resolved the misses. The Tiles and Import visual probe also missed its first Import click. The rerun passed with only the allowed 34-pixel caret difference at compact width.

Focused editor and Tiles tests, generated UI verification, five CGO-disabled package checks, dependency inspection, `go vet ./...`, `go build ./...` and the full Xvfb Go test suite passed.
