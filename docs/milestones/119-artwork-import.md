# M119 · Artwork import

[Roadmap](../roadmaps/v1.19.0.md#119-artwork-import) · [Control reviews](tiles-control-checklist.md#m119) · [Validation procedure](114-tiles-review.md#lifecycle-procedure)

## Scope

Follow an image from the Tiles rail to an editable, saved sheet. M114 supplies the shared project lifecycle, M117 the palette rules and M118 the sheet model. The individual checklist links include the recordings, control-specific assertions, code paths, recommendations and a place for review notes. Recommendations were handled under the user's standing instruction to proceed without a decision on each one.

## Results

All 70 [control records](tiles-control-checklist.md#m119) passed the seven lifecycle checks. The 171 GIFs include the original failures, partial runs and successful repeats. All 140 suggestions have a recorded disposition. The first six picker records use direct desktop evidence. The 62 controls with an accepted result after the picker also passed 124 supplemental replays at two sizes. The other two controls exercise discard without a new saved result.

[Discard confirmation](../reviews/tiles/119-discard-import-confirm/review.md) preserved an earlier unsaved import and its project history. [Apply](../reviews/tiles/119-apply/review.md) rejected an image made unreadable after preview. Restoring the source and choosing Preview recovered the correction. The next Apply succeeded as one undoable project edit.

## Reproduce the review

Start from a clean disposable copy of [gotiles](../../romkit/examples/gotiles) and a private library. Use [gopickuproom](../../romkit/examples/gopickuproom) for distinct palette banks and for a real base and scenery layer. Repeat at 1160 × 820 and 848 × 620. The [picker review](../reviews/tiles/119-up/review.md) describes the nested project used to exercise navigation. No changes to the bundled projects are needed.

The source is a 17 × 17 RGBA PNG named Study.png. For each pixel, take the remainder of its x and y coordinates modulo eight. Leave the pixel transparent if either remainder is 0 or 7. Otherwise use opaque white for matching remainders and opaque blue for the rest. Save an identical copy as Trial.png for replacement. The repeated artwork exposes edits to shared patterns. The partial final row and column distinguish source transparency from tile padding. A separate test image includes partially transparent pixels and opaque black.

1. Choose **Import** and select Study. Start each control with a fresh project and no previous selection. For a correction, use Indexed. For comparison, switch to Original and return. For a pending crop, verify the current recipe stays unchanged until Use crop.
2. Check immediate feedback and press, drag, release or keyboard effects against the control record. Before Apply, check that the project and its history are unchanged. Cancel the draft and repeat. For a replacement also check cancellation at the warning and at the picker.
3. At Apply, compare the accepted conversion with the project. Undo should recover the previous graphics and room layers in one step. Redo should restore the accepted state. Deny a save on the disposable copy, restore write access and retry. Move across the save point in both directions. Undo and apply another image to check that the abandoned future is no longer reachable.
4. Reopen the saved copy. Compare the imported layout with the conversion, including displayed orientation, pixel indices and colors. For placement compare both room layers and unrelated assets. Use the [Close and Open recordings](../reviews/tiles/119-file-row/review.md) for the two project discard paths. The import warning and the project discard warning have separate responsibilities.

## Evidence and limits

The first six reports use desktop input in isolated X11 sessions. The subsequent paired recordings use a temporary Go build overlay to dispatch input to the running editor and capture actual rendered frames on Xvfb. These are paced demonstrations. They show the application response to the listed inputs, without measuring interaction latency or human discoverability. A key or scroll step can occur between frames. The desktop checks compare the two resulting decoded manifests, verify the source bytes and use snapshot checksums to locate transitions. The renderer and temporary automation are outside the product.

The supplemental Go replay uses the same control sequences with the editor test fixtures. It compares the actual sheet layouts, tile state, exported pattern budgets and room checkpoints, including cancellation, failure and retry, branching and reopening. Cancellation-only tasks instead require unchanged saved data. The individual tests linked from each report are the retained regression coverage. The temporary replay and recordings use separate project copies. For a visible timing failure, keep the original recording even when later runs succeed.

## Findings

- **Picker**. Rapid clicks could cross a screen transition. The existing click guard now covers opening the built-in picker, entering a child directory and clicking Cancel. [Picker Cancel](../reviews/tiles/119-picker-cancel/review.md) retains the intermittent wide-window failure as well as the follow-up recordings. Scrolling keeps a focused file visible. An unreadable image header leaves the picker available for retry.
- **Keyboard**. Arrow movement between swatch rows reveals the new target. Tab moves focus without selecting a comparison view. [Keyboard operation](../user-manual.md#import-artwork-into-tiles) explains how to activate Indexed and enter the pixel grid.
- **Sizing**. Numeric step 6 gave the same result from both fields and both sliders. A percentage of the track is not an invariant across layouts. At 24 × 24 the fixture used 57 new patterns and 519 reused positions. At native size the same source used 2 new patterns and 7 reused positions in a 3 × 3 matrix.
- **Corrections**. A drag selects a region. The draft owns the correction history until Apply. The [outline review](../reviews/tiles/119-import-outline/review.md) also checks a hole across four tiles. Cancellation of an active gesture, clearing a finished selection and discarding the draft are separate operations.
- **Crop and comparison**. The same source coordinates worked at both sizes for all eight handles. Cancel kept the existing corrections. Accepting different bounds cleared coordinate-dependent history. The [four-origin recordings](../reviews/tiles/119-show-transparency-and-padding/review.md) distinguish source transparency, padding, partial coverage and opaque pixels.
- **Destination**. The 33 × 3 example was rejected for room placement and reopened as a 99-cell Set only sheet. Compare [numeric bounds](../reviews/tiles/119-column/review.md) and [scene placement](../reviews/tiles/119-scene-1/review.md). The palette, sound, effects, placements and environment comparisons use parsed project data. Saving gopickuproom makes some omitted actor rectangle coordinates explicit as zero. The comparison accounted for those defaults and found no change in actor values.

## Checks

The regular rendering test crashed in native graphics initialization on the host display. The isolated X11 run passed the complete set below, including TestSheetPreviewRendering. The retained tests cover picker focus and rapid clicks, invalid-file recovery, keyboard comparison and swatch accessibility, and outer and inner edges of a selection.

```sh
EGL_PLATFORM=x11 xvfb-run -a -s '-screen 0 1400x960x24' go test -p 1 -count=1 ./internal/smsengine/gui/editor/... ./internal/frontend/interaction ./internal/edit ./internal/romkit/artwork ./internal/romkit/tileset
EGL_PLATFORM=x11 xvfb-run -a go test -p 1 -count=1 ./internal/romkit/artwork ./internal/smsengine/cli ./internal/romkit
go vet ./...
go run ./internal/uigen -all -check
git diff --check
```
