# M116 · Delete (`clear`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Remove part of a drawing, undo a mistake and save just the cleared area. Try clearing the whole sheet, then discard that experiment.

## Starting point

Revision `79a99beb` plus local Editor fixes including Select all. Use the [three-gem example](../116-editor-select-all/review.md) with disposable gotiles A, nested gopickuproom B, isolated home and library on Linux Xvfb with X11 EGL. Start clean in Pencil with no history or selection. The same tile appears three times, mirrored in the middle. Zoom five steps.

## Control

Tiles → Editor → Delete (`tile.editor.clear`) is a keyboard action. The Selection panel explains the key. Compare with [Eraser](../116-editor-eraser/review.md).

## Expected behavior

Write ink 0 to selected positions only, preserving holes, unselected copies, palette assignments and the map. A repeated Delete or Delete without a selection adds no history. One Undo restores the drawing. Only Save should persist edits. Search owns Delete while focused.

## Validation method

S07 and S08 verify the updated Selection hint at both widths. Select all, delete, undo and deselect. Expect a readable hint and intact pixels on Escape.

S09 repeats the wide check with a pause after Undo to capture the final deselected state.

Record paced X11 frames at 1160 × 820 and 848 × 620. S01–02 cover no selection, focused Search, a rectangle and a one-pixel-high selection, then a whole tile. Line now draws directly, so also try Delete after drawing a line without selecting it. S03–04 check Wand plus a disconnected pixel, repeated Delete, Undo, Redo, branching, Save (including denied write and retry at full width), Ctrl+A and Delete, cancel, discard via close or replacement, and reopen. Compare manifests and verify exact ink indices.

S05 repeats the wide selection checks and denied Save retry with longer input holds and a separate display after S01 and S03 missed actions. Check redo invalidation separately with a temporary workspace test that paints after undoing a full clear.

S06 targets the wide Select tiles button explicitly. S01 and S05 used the compact toolbar position, which points to Eraser at wide width.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S02 and S05–06 cover both widths. S01 and S03 retain the incomplete attempts. User observations pending. |
| Undo | Pass | S04–06 restored the prior drawing and clean state after one edit. |
| Redo | Pass | S04–06 reapplied the clear. A temporary workspace test also confirmed a Pencil edit after Undo invalidated Redo. |
| Save | Pass | S04 and S05 saved identical changes. S05 recovered after a denied write. |
| Discard changes | Pass | S04 replaced A with B and S05 closed A. Both cancelled first and reopened the saved result. |
| Runtime calls | Pass | Focused tests and recorded actions agree with the trace below. |
| Package imports | Pass | Direct dependencies verified for both packages. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S02 and S05–06 show the ink 0 color inside the retained selection on both sizes. |
| Repeated work | Each Delete scans the selection. Already-zero pixels produce no additional sheet commit. |
| Undo unit | One clear across two cells is one edit. A temporary Go overlay exercised the workspace with a full clear, repeated Delete, typing and deleting def, then two query undos and one drawing undo. |
| Repeated activation | S04–05 show a second Delete followed by one Undo restoring all seven pixels. The overlay confirmed unchanged revision on repeat. |
| Cancellation and focus | Search consumed Delete. Escape removed the selection while keeping artwork. Cancelling discard retained the full clear. |
## Scenarios

### S01 — Selection boundaries at 1160 × 820

**Steps** Delete without selecting. Select the query def with Ctrl+A and delete it. Leave Search, draw a line from (1,1) to (5,1), press Delete and undo. Use M for a rectangle across the seam and then a single row. Delete and undo each. Attempt a middle tile selection.

![Wide query and Line checks followed by incomplete selection checks](S01.gif)

**Result** Partial. Search cleared def. The painted line survived Delete and disappeared on Undo. The rectangle did not visibly clear in this run. The final toolbar click hit Eraser. A and B stayed unchanged. See S05–06.

### S02 — Selection boundaries at 848 × 620

**Steps** Repeat S01. Drag from (6,2) to (9,4), then (1,4) to (6,4), then use Select tiles on the middle cell. Undo each deletion and press Escape between selections.

![Compact editor deletes the query, rectangle, narrow row and middle tile independently](S02.gif)

**Result** Pass. The line survived unselected Delete. The selected 4 × 3 area, six-pixel row and mirrored cell each cleared independently. A single Undo restored each and the other copies stayed intact. No disk edits.

### S03 — Mask and close at 1160 × 820

**Steps** Press W and select the red seam at (6,3). Ctrl-click (4,4) to include a disconnected pixel. Delete twice, undo, redo, undo, delete and try redo. Deny writes for Save, restore permissions and try Ctrl+S. Clear everything with Ctrl+A and Delete. Undo and redo. Cancel Close, then confirm discard and reopen.

![Sparse deletion, failed Save, full clear and return to the initial artwork](S03.gif)

**Result** Partial. Seven pixels cleared and one Undo restored them. The denied Save preserved A. The retry did not persist in this recording. Discard returned to the original project. See S05.

### S04 — Mask and replacement at 848 × 620

**Steps** Repeat the sparse selection and history sequence from S03. Save normally. Clear the full sheet, undo and redo. Open B, cancel, repeat and confirm discard. Return to A.

![Seven cleared pixels persist after cancelling and then confirming project replacement](S04.gif)

**Result** Pass. B opened and accepted M. A reopened with only the seven cleared pixels. The first sheet-only pattern has zero at offsets 29–31 and 36, the mirrored second at 29–31. The third still references the original. The entire manifest matched those two new patterns, their cell references and nextTileId 4. B was unchanged.

### S05 — Wide retry at 1160 × 820

**Steps** Repeat the rectangle and row checks with longer input holds. Undo the mistaken Eraser edit, then repeat S03 including the denied Save, retry, full clear and close.

![Wide rectangle and row clears followed by sparse deletion and Save retry](S05.gif)

**Result** Partial. Rectangle and row checks passed. The tile-tool click was misplaced, covered separately in S06. Save denial left A intact and retry persisted exactly the S04 changes. Cancelling Close kept the full clear. Confirming discard recovered the saved seven-pixel edit on reopen.

### S06 — Whole tile at 1160 × 820

**Steps** Hover and click Select tiles in the wide toolbar. Select (10,3), press Delete, undo, redo and undo again.

![Only the middle tile clears and returns through Undo and Redo](S06.gif)

**Result** Pass. Only the middle cell cleared. Both neighbors stayed intact and neither manifest changed.

### S07 — Selection hint at 1160 × 820

**Steps** Collapse Painting, expand Selection, press Ctrl+A, Delete, Ctrl+Z and Escape. Check both the hint and the selection count.

![Wide Selection panel with the new Escape wording and delayed redraw](S07.gif)

**Result** Partial. The full hint fits. The last frame shows restored pixels with 24 × 8 still selected. S09 repeats the check with a pause.

### S08 — Selection hint at 848 × 620

**Steps** Repeat S07 at compact width and check the right edge of the hint.

![The compact hint fits and Escape leaves the restored drawing intact](S08.gif)

**Result** Pass. “Ctrl toggles · Delete erases · Esc deselects” fits. The panel returned to “No selection” with all artwork intact. Neither manifest changed.

### S09 — Wide deselection after Undo at 1160 × 820

**Steps** Repeat S07 with a pause after Undo and Escape. Compare the selection count and pixels at each pause.

![Wide Selection panel before and after Escape](S09.gif)

**Result** Pass. Undo restored the art with 24 × 8 pixels selected. Escape changed the count to “No selection” and left the pixels intact. The entire hint fits.

## Code and packages

[Delete binding](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) → [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) → [browser input](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) → [toolbarShortcut](../../../../internal/smsengine/gui/editor/tiles/toolbar.go). The [command](../../../../internal/smsengine/gui/editor/tiles/commands.go) requires a ready Editor, no text focus or room preview and a nonempty selection. [applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) captures the selection, writes zero only for included occupied positions whose value changes, then calls [finishPixels and finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) once. [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go) resolves displayed positions into project edits. The workspace handles [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard confirmation](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

The sequence follows source inspection. Screen and file comparisons check outcomes. [TestSheetEraseShortcuts](../../../../internal/smsengine/gui/editor/tiles/sheet_preview_test.go) checks empty selection, Wand, Search and the whole sheet. [TestSparsePixelMoveAcrossMirroredSeam](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) checks an excluded pixel and one revision. Direct imports verified with go list.

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'SheetDeleteAndSearchShareHistory|SheetEraseShortcuts|ClipboardSparsePixelsAndWand|Selection|SheetSearchAndPaintShareHistory|SearchSaveOnlyPersistsArtwork|Sparse'
```

```mermaid
sequenceDiagram
    actor Artist
    participant Editor as Tiles Editor
    participant Command as Clear command
    participant Sheet as ROMKit sheet
    participant Workspace
    Artist->>Editor: Delete
    alt Search focused
        Editor-->>Artist: Edit query only
    else Canvas input
        Editor->>Command: Check availability
        alt No selection or busy
            Command-->>Editor: Disabled
        else Selection exists
            Command->>Command: Check included positions
            alt All already zero
                Command-->>Editor: No revision
            else Pixels changed
                Command->>Sheet: PaintSheet
                Sheet-->>Editor: Updated drawing
                Editor-->>Workspace: Changed revision
                Artist->>Workspace: Undo or Redo
                Workspace-->>Artist: Restore drawing
                alt Save
                    Workspace->>Workspace: Mark clean only on success
                else Close or replace with edits
                    Workspace-->>Artist: Confirm discard or cancel
                end
            end
        end
    end
```

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> I[frontend/interaction]
    W --> H[smsengine/history]
    W --> P[romkit/tile]
    T --> I
    T --> H
    T --> P
    T --> C[internal/command]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the temporary workspace check as a regression test for repeated Delete, Search with an active sheet selection and branching after Undo. | gui/editor | Implemented | [TestSheetDeleteAndSearchShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) passed. S04–05 and the overlay passed. TestSheetEraseShortcuts now also checks focused Delete with a live Wand selection over nonzero ink. |
| R02 | Workflow | Change “Esc clears” to “Esc deselects” in the [Selection panel](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) to match the [canvas](../../../../internal/smsengine/gui/editor/tiles/canvas.go). | Tiles Editor | Implemented | Regenerated the control and verified the full hint in [S08](S08.gif) and [S09](S09.gif). |

## File review

Does keeping the selection after Delete work for your drawing process? See S08–09 for the updated hint.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement that” — Added the permanent shared-history test and matched the Selection hint to the canvas. See S07–09 and the linked regression test.
