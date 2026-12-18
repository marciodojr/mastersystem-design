# M116 · Pixel editing and canvas

**Complete.** [M115](../roadmaps/v1.19.0.md#115-navigation-and-tile-browser) is complete. The [M116 checklist](tiles-control-checklist.md#m116) contains 33 control records with seven passing results each. The integration audit checked their local links, diagram types, 187 recording references and 67 implemented suggestions. The recordings include initial failures and follow-ups. Earlier captures were reused for unchanged behavior.

## Exit checks

| Workflow | Evidence |
|---|---|
| Preview and Delete | [Background and Sprite](../reviews/tiles/116-editor-background-sprite/review.md) compared actual-size colors and independent tab state. [Delete](../reviews/tiles/116-editor-delete/review.md) and [Select all](../reviews/tiles/116-editor-select-all/review.md) cover rejection without a selection, clearing the sheet and restoring the previous pixels. |
| Drawing and history | [Pencil](../reviews/tiles/116-editor-pencil/review.md), [Line](../reviews/tiles/116-editor-line/review.md), [Pick](../reviews/tiles/116-editor-pick/review.md), [Eraser](../reviews/tiles/116-editor-eraser/review.md) and [Wand](../reviews/tiles/116-editor-wand/review.md) cover both inks, seams and bounded regions. TestDisconnectedFill compares the button, G, Enter and Shift+click on disconnected pixels and tiles. Undo and Redo retain the selection mask. |
| Cancellation | [Cancel gesture](../reviews/tiles/116-editor-cancel-gesture/review.md) checks clean and dirty drawings, proposed growth and both Shift release orders. The [workspace regression](../../internal/smsengine/gui/editor/sheet_test.go) verifies that releasing after Escape preserves Redo. The [Import regression](../../internal/smsengine/gui/editor/import_test.go) checks the previous pixel, next click, correction history and successful tile selection. |
| Clipboard | [Cut](../reviews/tiles/115-menu-cut/review.md), [Copy](../reviews/tiles/116-editor-pixel-copy/review.md) and [Paste](../reviews/tiles/116-editor-pixel-paste/review.md) cover overlap, gaps and growth. TestSheetClipboardRoutes compares pixel and tile rectangles by menu and shortcut across a mirrored seam. A small destination grows. [TestPasteSheetZeroExtent](../../internal/romkit/tile/sheet_paint_test.go) rejects an oversized extent without mutating the input. |
| Transforms | The [sheet tests](../../internal/smsengine/gui/editor/tiles/sheet_test.go) verify both flip axes, both rotation directions and wrapped shift against exact indices and unchanged neighbors. |
| Canvas | [Pan](../reviews/tiles/116-editor-canvas-pan/review.md), [wheel zoom](../reviews/tiles/116-editor-wheel-zoom/review.md), [Fit](../reviews/tiles/116-editor-fit/review.md), [grid](../reviews/tiles/116-editor-grid/review.md), [boundaries](../reviews/tiles/116-editor-edges/review.md) and both scrollbars verify targeting through zoom and clipping. The [last column](../reviews/tiles/116-editor-horizontal-scrollbar/review.md) and [last row](../reviews/tiles/116-editor-vertical-scrollbar/review.md) runs each saved exactly one changed pixel on a 40 × 30 sheet. |

## Integration finding

Import cleared a pixel selection when a Shift drag began. Escape either retained the new tile range or lost the original pixel, depending on when Shift was released. The failing test reproduced both paths. [Import input](../../internal/smsengine/gui/editor/import_input.go) now starts a preview. The [draft](../../internal/smsengine/gui/editor/import_draft.go) switches tools and replaces the selection only on release. Cancellation preserves the project and draft history. See the [compact](../reviews/tiles/116-editor-cancel-gesture/S08.gif) and [wide](../reviews/tiles/116-editor-cancel-gesture/S09.gif) reruns.

## Verification

Linux Xvfb with X11 EGL, revision `703806e3` plus local M116 changes. Desktop follow-ups used isolated copies at 1160 × 820 and 848 × 620. The audit checked recording references and GIF headers across the milestone and ran the full recording checker on the changed cancellation report. Earlier control records retain their own platform limitations.

The following checks passed from the repository root.

```sh
go run ./internal/uigen -all -check
python3 .agents/skills/verify-frontend/scripts/deps.py
CGO_ENABLED=0 go test -count=1 ./internal/edit ./internal/command ./internal/frontend/interaction ./internal/uigen ./internal/romkit/tile ./internal/romkit/tileui ./internal/romkit/artwork ./internal/romkit/projectassets ./internal/smsengine/history
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/... ./internal/frontend/ui
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor
python3 -B .agents/skills/validate-tiles-control/scripts/review.py check docs/reviews/tiles/116-editor-cancel-gesture/review.md --ready
git diff --check
```
