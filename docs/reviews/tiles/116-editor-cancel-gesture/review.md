# M116 · Cancel gesture

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Undo a small Pencil mark, cancel a larger stroke across a mirrored tile boundary, then redo and save the original mark. Repeat cancellation with an unsaved edit present.

## Starting point

Revision `703806e3` plus local changes through Wheel zoom. Linux Xvfb, X11 EGL, private settings and library. Reuse the [Wheel zoom fixture](../116-editor-wheel-zoom/review.md), a disposable gotiles A with nested gopickuproom B and a 3 × 1 sheet with a mirrored middle tile. Start clean in Pencil with ink 1, no selection or history. Zoom five steps.

## Control

Tiles → Editor → Escape with the left mouse button still held. Move again before releasing. Compare with the next normal Pencil click.

## Expected behavior

Escape should immediately remove all preview pixels, including proposed sheet growth, without adding a history entry or consuming Redo. Keeping the mouse held must not restart painting. The original dirty or clean state must survive. Only a new press should start a stroke.

## Validation method

S03 (wide) and S04 (compact) start in Select pixels with one pixel selected. Shift-drag across two other tiles. Compare Escape with Shift still held against releasing Shift before Escape, then release the mouse. Expect the original single pixel and no edit.

S01 at 1160 × 820 and S02 at 848 × 620 use paced X11 recordings. Mark (20,4), undo, then drag from (4,2) through (12,2). Press Escape, move and release. Redo and save, first denying a write in S01. Paint a draft at (18,5), drag into the right margin and cancel. Undo and redo the draft. Cancel then confirm discard via Close in S01 or opening B in S02. Reopen A and compare each manifest snapshot. Expect only a sheet-only pattern for the third cell with offset 36 changed from 2 to 1.

S05 (wide) and S06 (compact) repeat S03 and S04 after R01 and R02. Confirm Escape immediately restores the pixel tool and prior selection in either release order. After each cancellation click (17,5) without modifiers and verify a single selected pixel.

S07 (wide) and S08 (compact) check the same Shift cancellation in Import during milestone integration. In an isolated library open a generated 24 × 8 blue and red PNG at native dimensions. Select one pixel, Shift-drag two tiles and cancel with Shift held or released. Check the next click and verify Delete, Undo and Redo preserve the selection without writing A.

S09 repeats the wide Import sequence with an extra pause after the last Undo to confirm the restored red pixel.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01–02 cancelled Pencil. S05–06 fixed the S03–04 failures for both Shift release orders and verified the next pixel click. |
| Undo | Pass | The draft disappeared in one Undo after cancelling growth. A permanent workspace test also verified an empty Undo stack after cancelling on a clean sheet. |
| Redo | Pass | Frame 9 restored the original mark after cancelling the seam stroke. The workspace test compared the restored project. |
| Save | Pass | S01 write denial kept A intact. Retry and normal S02 Save persisted just the mark at (20,4) in the third cell. |
| Discard changes | Pass | Both cancellations kept the draft. Confirming Close or replacement and reopening A restored just the saved mark. |
| Runtime calls | Pass | Input checks reproduced the divergent modifier paths. Source and observed behavior agree. |
| Package imports | Pass | Direct imports verified with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Frames 5–6 in S01–02 show the stroke disappearing. S05–06 show the one-pixel selection returning before mouse release. |
| Repeated work | Movement after cancellation and before mouse release added no paint. Repeating the gesture over the margin left the dimensions intact. |
| Undo unit | Cancelling preserved the previous edit revision, clean state and Redo branch in the workspace check. |
| Repeated activation | Moving while still held did not begin a new Pencil stroke. A fresh press painted the draft. |
| Cancellation and focus | S03–04 isolate Shift release order. Existing tests cover Ctrl toggle and host cancellation. OS focus loss was not tested. |

## Scenarios

### S01 — Cancel across a seam and retry Save at 1160 × 820

**Steps** Undo the initial mark, drag across the seam and press Escape before mouse release. Keep moving, release and redo. Deny Save then retry. Add a draft, cancel growth, undo and redo the draft, cancel Close and finally discard and reopen.

![Wide cancellation with normal and growing strokes](S01.gif)

**Result** Pass. The seam reverted immediately. Frames 13–16 show the margin preview disappearing while the draft remained. Only the saved mark survived reopen.

### S02 — Preserve a draft and replace the project at 848 × 620

**Steps** Repeat both cancellations with normal Save. Cancel opening B, verify the draft, confirm replacement and reopen A.

![Compact cancellation and project replacement](S02.gif)

**Result** Pass. Neither cancelled stroke entered the saved pattern. The draft survived cancelling replacement. B opened with its own artwork.

### S03 — Shift release order at 1160 × 820

**Steps** Press M and select (2,3). Hold Shift and drag from (10,3) to (19,4). Press Escape with Shift held, then release Shift and the mouse. Reset the one-pixel selection. Repeat, releasing Shift before Escape.

![Wide comparison of held and released Shift](S03.gif)

**Result** Fail. Frames 6–7 retain two tiles. Frames 12–13 restore one pixel but show “Select tiles” alongside “1 × 1 px”.

### S04 — Shift release order at 848 × 620

**Steps** Repeat S03 in the compact window. Compare selection dimensions and the active toolbar tool.

![Compact comparison of held and released Shift](S04.gif)

**Result** Fail. The first attempt retained two tiles and the second restored one pixel. The compact status omits the tool name. The automated check confirmed the tool remained select_tiles. Neither selection attempt wrote artwork.

### S05 — Return to Select pixels at 1160 × 820

**Steps** Repeat S03. After each cancellation, release the mouse and click (17,5) without modifiers.

![Wide Shift drag cancellation and next pixel click](S05.gif)

**Result** Pass. Frames 6 and 13 restore Select pixels and the original pixel at (2,3). Frames 8 and 15 select only (17,5).

### S06 — Compact cancellation at 848 × 620

**Steps** Repeat S05 at compact width. Check the selection size immediately after Escape, on release and after each fresh click.

![Compact Shift drag cancellation and next pixel click](S06.gif)

**Result** Pass. Both two-tile previews reverted to one pixel. The next click remained a one-pixel selection. All 30 snapshots across S05–06 matched A and B stayed unchanged.

### S07 — Import cancellation at 1160 × 820

**Steps** Open the 24 × 8 image at native size. Select pixel (2,3), Shift-drag a two-tile range and press Escape before releasing Shift. Click (17,3), repeat with Shift released before Escape, then click (5,3). Delete, undo, redo and undo again.

![Wide Import range cancellation and correction history](S07.gif)

**Result** Partial. Both cancellations restored the single pixel. Delete, Undo and Redo kept it selected. The last frame still showed the cleared pixel. S09 repeats the sequence.

### S08 — Import cancellation at 848 × 620

**Steps** Repeat S07 at compact width and compare the selection and correction after each history action.

![Compact Import drag cancellation and history](S08.gif)

**Result** Pass. Frames 8–10 and 12–14 show two preview tiles reverting to one selected pixel. Frames 16–19 alternate between cleared and red while retaining the selection.

### S09 — Wide Import recovery at 1160 × 820

**Steps** Repeat S07 and wait after the final Undo before checking the selected pixel.

![Wide Import recovery with a final pause](S09.gif)

**Result** Pass. Both Shift release orders restored the prior pixel. Frames 19–20 show red with the same selection. All 58 snapshots across the three Import recordings matched the original on-disk project. B stayed unchanged.

## Code and packages

The milestone audit reproduced the Shift cancellation failure in Import with a separate regression. [Import input](../../../../internal/smsengine/gui/editor/import_input.go) now captures the range modifier. [Draft selection](../../../../internal/smsengine/gui/editor/import_draft.go) keeps the pixel selection until release and [Import drawing](../../../../internal/smsengine/gui/editor/import_draw.go) highlights the preview tool. Escape drops only the preview. Normal release commits the tile range. [TestImportCancelShiftRange](../../../../internal/smsengine/gui/editor/import_test.go) checks both release orders, the next click, draft history and normal commit. The Editor trace follows below.

[Shell shortcuts](../../../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml) bind Escape. [Tiles gestures](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) bind Shift for range and Ctrl for toggle. [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) checks the range modifier for a Shift drag started in Select pixels and the toggle modifier for other selections. [CancelGesture](../../../../internal/frontend/interaction/shortcuts.go) ignores only the supplied modifier. [startStroke](../../../../internal/smsengine/gui/editor/tiles/pixels.go) records the switch from pixels to tiles and restores the tool and selection mode alongside the prior selection on cancellation.

```mermaid
sequenceDiagram
    participant T as Tiles editor
    participant I as interaction.Input
    participant G as edit.Gesture
    T->>G: Begin with drag and finish callbacks
    G->>T: Preview first point
    T->>I: Check Escape with the active gesture modifier
    alt Cancel recognized
        T->>G: Cancel
        G->>T: finish(false)
        Note over T: Restore pixels, selection, tool, dirty state and revision
    else Normal release without Escape
        I-->>T: No cancellation
        T->>G: Route held pointer
        T->>G: Route later release
        G->>T: finish(true)
        Note over T: Commit the new selection
    end
```

[Gesture](../../../../internal/edit/gesture.go) invokes the callback supplied by Tiles. The package dependency points from Tiles to edit.

```mermaid
flowchart LR
    W[gui/editor] --> T[gui/editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> I[frontend/interaction]
    T --> G[edit]
```

Existing [selection rollback](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [commit notification](../../../../internal/smsengine/gui/editor/tiles/changes_test.go), [modifier matching](../../../../internal/frontend/interaction/input_test.go) and folder cancellation tests passed. The temporary selection test originally reproduced both failures. The permanent regressions below passed after the fix.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Recognize Escape with the modifier used to start a range drag. Preserve exact matching for unrelated shortcuts and keep the Ctrl toggle tests. Add both Shift release orders to regression coverage. | gui/editor/tiles | Implemented | [Modifier handling](../../../../internal/smsengine/gui/editor/tiles/editor.go) and [TestCancelShiftRangeSelection](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed both orders in [S05](S05.gif) and [S06](S06.gif). |
| R02 | Workflow | Restore the original selection tool and pixel or tile mode along with the selection when cancelling a Shift drag. Verify the next unmodified click selects one pixel. | Tiles Editor | Implemented | [Stroke rollback](../../../../internal/smsengine/gui/editor/tiles/pixels.go) restored Select pixels and the next click in [S05](S05.gif) and [S06](S06.gif). |
| R03 | Code | Keep the workspace regression for cancelling Pencil after Undo, moving while held and restoring the original edit with Redo. | gui/editor | Implemented | [TestSheetEscapePreservesRedo](../../../../internal/smsengine/gui/editor/sheet_test.go) passed, including motion after Escape and before release. |

## File review

Compare S03–04 with S05–06 to review both release orders and the next click.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01–R03 · “implement everything” — Fixed Escape handling and tool restoration for Editor range drags. Added permanent Shift and Pencil history tests. See S05–06 and the [Tiles guide](../../../guides/smstile.md).
