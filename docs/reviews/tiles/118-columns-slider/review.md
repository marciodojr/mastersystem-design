# M118 · Columns slider

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Extend a tile set to the right, keeping its height, artwork and named regions unchanged. Check whether the slider still controls width when the pointer drifts during a drag.

## Starting point

Revision feb2d48f with local changes through Set name. Private Linux Xvfb, settings, library and disposable gotiles A and nested gopickuproom B. Start clean with empty history and selection. A uses the Resize fixture. Its 3 × 2 drawing contains an asymmetric pattern, a blank and a flip above a rotation, a blank named Step and a repeated pattern named Idle at (2, 1).

## Control

Tiles → Editor → Project tile sets → Resize tile set → Columns. The upper slider adjusts width. Hover, click, drag or press Left and Right. Enter applies both dimensions and Escape cancels.

## Expected behavior

Resize the sheet width and check retained cells.

A width gesture should change only columns until release, including when crossing Rows. Reject a shrink that clips Idle. Keep original coordinates, transforms, palette assignments and groups on growth. Only confirmation adds an edit. One Undo and Redo should restore the complete states.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 use paced X11 frames for the 64-column endpoint, cancellation, blocked shrink to 2, correction to 5, Undo, Redo and Save. S01 checks denied Save, retry and discard on Close. S02 checks replacement by B. Reopen A and compare every manifest. S03 and S04 record a continuous pointer path across the two tracks, a pause and release followed by cancellation. Check draft and history boundaries separately.

S05 and S06 repeat the crossing at both sizes. Check Columns stays active through release at 13 × 2, then cross back from Rows and expect 13 × 8. Inspect both hints and test Right at the 64-column endpoint, Left and Escape.

S07 isolates the wide keyboard check with a longer pause after each key because S05 missed the intermediate 65-column state.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S05–S07 show both drag directions, hover guidance and keyboard extension beyond 64. |
| Undo | Pass | A confirmed 5 × 2 proposal undoes in one step to the clean 3 × 2 drawing. Cancelling a draft leaves the project unchanged. |
| Redo | Pass | Redo restores 5 × 2. The later 4 × 2 edit replaces that branch. |
| Save | Pass | S01 covers denied write and retry. S02 covers normal Save. Reopened projects match the expected five-column drawing. |
| Discard changes | Pass | Cancelled Close and Open retain 4 × 2. Discard and reopen recover the saved 5 × 2 layout. |
| Runtime calls | Pass | A temporary editor probe checked all 64 initial positions, cached previews and revision counts. |
| Package imports | Pass | Verified direct edges with go list for editor, editor/tiles and frontend/tilepreview. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The caption, thumb and artwork preview follow the proposed width. S01 and S02 reject two columns because Idle would be lost. Five columns clear the error before confirmation. |
| Repeated work | The probe swept all 64 steps and committed one revision. Twenty repeated updates and draws at one position reused the same preview image. Changed dimensions invalidate the preview. S03 and S04 pause before release. |
| Undo unit | Draft movement creates no revision. Enter commits once. TestSheetSearchAndPaintShareHistory checks search and drawing in both orders. TestUnchangedResizePreservesHistory covers unchanged confirmation. |
| Repeated activation | TestResizeSliderCapture verifies that a press outside both tracks cannot start a slider drag. There is no separate activation shortcut. Left and Right adjust the proposal. S01 and S02 retry after rejection. |
| Cancellation and focus | The dialog captures input. Escape abandons the 64-column preview and the cross-track drafts. Deactivation and Escape release the drag in TestResizeSliderCapture. TestCancelBoundsPreservesRedo checks the shared dialog. |

## Scenarios

### S01 — Resize and retry Save at 1160 × 820

**Steps** Open Resize, hover Columns, click the far right and cancel. Reopen, click 2 and confirm. Click 5, confirm, undo and redo. Deny directory writes for Save, restore access and retry. Undo, reopen, press Right, confirm and try Redo. Cancel Close, press M, then close with discard and reopen the dialog.

![Wide width preview, protection, Save retry and close](S01.gif)

**Result** Pass. The endpoint displayed 64 × 2. Cancellation recovered 3 × 2. Idle blocked the invalid cut. Five columns preserved the two rows. The failed write retained the baseline. Retry saved 5 × 2 and the subsequent 4 × 2 change was discarded.

### S02 — Resize and replace the project at 848 × 620

**Steps** Repeat through Redo, save normally and branch to 4 × 2. Open B, cancel discard and check editor input. Repeat and confirm discard. Inspect B, reopen A and check the sliders.

![Compact width preview, history and project replacement](S02.gif)

**Result** Pass. The saved sheet retained its original six cells and four new blanks. B was unchanged. A reopened at 5 × 2.

### S03 — Cross the adjacent track at 1160 × 820

**Steps** Press the Columns thumb at 3. Hold the button while moving right, then down across Rows, ending at the horizontal position for 13. Pause, release and press Escape.

![Wide Columns drag crosses into Rows](S03.gif)

**Result** Fail. Expected 13 × 2. Columns stopped at 9 and Rows climbed to 13. The proposal stayed at 9 × 13 after release. Escape left the original file intact.

### S04 — Cross the adjacent track at 848 × 620

**Steps** Repeat the held drag and pause in the compact window. Check the dimensions after release and cancel.

![Compact Columns drag changes height](S04.gif)

**Result** Fail. The same 9 × 13 proposal appeared. The pointer never released between the two tracks. The recorded drag frames use measured intervals. The yellow ring marks the sampled pointer. Opening and cancellation are paced.

### S05 — Keep the pressed slider at 1160 × 820

**Steps** Hover Columns, repeat S03, release, hover Rows and drag it back across Columns to position 8. Click the right endpoint, press Right then Left and cancel.

![Wide drags with each slider retaining control](S05.gif)

**Result** Partial. The two drags ended at 13 × 2 and 13 × 8. Hints appeared above the dialog and disappeared during dragging. The recording missed the intermediate 65-column value, checked separately in S07.

### S06 — Keep the pressed slider at 848 × 620

**Steps** Repeat S05 in the compact window. Inspect both captions during each pause and after release.

![Compact drags and keyboard extension](S06.gif)

**Result** Pass. Only the pressed axis changed. The preview reached 13 × 2, then 13 × 8. The arrow keys moved width from 64 to 65 and back. Escape left the project file unchanged.

### S07 — Verify the keyboard endpoint at 1160 × 820

**Steps** Hover Columns, select the far right and pause after Right and Left. Cancel the draft.

![Wide endpoint with pauses after each key](S07.gif)

**Result** Pass. Width moved from 64 to 65 and back to 64 while height stayed at 2. Escape left the original file unchanged.

## Code and packages

[setAction](../../../../internal/smsengine/gui/editor/tiles/browser.go) opens a layout proposal. [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) routes events to [arrangeInput](../../../../internal/smsengine/gui/editor/tiles/arrange.go). The initial press selects one axis and retains its range. [StepAt](../../../../internal/frontend/ui/controls.go) clamps horizontal positions even outside that track. Release clears the capture. [Lifecycle cancellation](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go) also clears it. [Cursor capture](../../../../internal/frontend/ui/cursor.go) suppresses hints during the gesture. [Hint placement](../../../../internal/frontend/ui/hint.go) keeps both descriptions above the dialog.

The same file renders the proposed sheet with [Raster](../../../../internal/frontend/tilepreview/preview.go). [SizeSheet](../../../../internal/romkit/tile/sheet_storage.go) checks [group bounds](../../../../internal/romkit/tile/sheet.go) and retains cells by coordinate. [commitSheetWithStatus](../../../../internal/smsengine/gui/editor/tiles/sheet.go) publishes one edit. [History](../../../../internal/smsengine/gui/editor/history.go) and [Save](../../../../internal/smsengine/gui/editor/assets.go) operate on confirmed state. The diagrams trace source code. The recordings and probe establish the observed outcomes.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles editor
    participant S as StepSlider
    participant P as Tile project
    W->>T: Open Resize for active sheet
    T->>T: Capture axis and range on track press
    loop Captured button held
        alt Columns captured
            T->>S: StepAt(x) for width
        else Rows captured
            T->>S: StepAt(x) for height
        end
        opt Dimensions changed
            T->>T: Update draft and invalidate preview
        end
    end
    T->>T: Release capture
    alt Cancel or unchanged
        T->>T: Dispose preview without an edit
    else Confirm
        T->>P: Clone and SizeSheet
        alt Group outside bounds
            P-->>T: Reject and keep proposal open
        else Valid
            P-->>T: Layout with retained cells
            T-->>W: Publish one change through callback
            opt Undo or Redo
                W->>T: Restore checkpoint
            end
            alt Save
                W->>T: Snapshot confirmed project
                W->>W: Write or report failure
            else Discard
                W->>W: Replace or close without saving
            end
        end
    end
```

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> U[frontend/ui]
    T --> R[frontend/tilepreview]
    T --> P[romkit/tile]
    R --> P
    R --> U
```

### Supporting checks

- [TestResizeSliderCapture and TestResizeSliderRange](../../../../internal/smsengine/gui/editor/tiles/arrange_test.go) cover both directions, clamped endpoints, outside presses, cancellation, deactivation, all initial steps, extended range and one revision on confirmation.

- Before the fix, a temporary probe at both sizes reproduced both the transfer to Rows and a press starting below both tracks changing width on entry. The lower bound held at 1. Right at 64 produced 65 and expanded the range. The previous hover hint omitted this route.
- [Workspace resize and history](../../../../internal/smsengine/gui/editor/sheet_test.go), [partial rows and sparse layouts](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [group preservation](../../../../internal/romkit/tile/group_test.go), [Save retry and replacement](../../../../internal/smsengine/gui/editor/project_history_test.go) and [Close](../../../../internal/smsengine/gui/editor/import_discard_test.go) passed.
- Compared all captured manifests against initial and saved bytes. Reconstructed each saved project by retaining all original cells at the same coordinates, inserting blank sheet-only IDs 3–6 at the right and advancing the next ID to 7. The complete projects matched. Palette assignments, both groups and hardware slots stayed unchanged. B and the private library were unchanged.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Capture the track where the press begins until release. Use its clamped horizontal position even outside the track. Ignore drags that started elsewhere. Reset capture on cancellation and deactivation. Cover both directions in regression tests. | editor/tiles | Implemented | [Resize input](../../../../internal/smsengine/gui/editor/tiles/arrange.go), S05 and S06 verify 13 × 2 then 13 × 8. |
| R02 | Workflow | Explain the arrow keys in the slider hints, including how to extend beyond the initial range. Keep the hint clear of the controls during a drag. | editor/tiles | Implemented | [Slider hints](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) and [manual](../../../user-manual.md) verified in S05–S07. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement” approved R01 and R02. Both implemented and verified.
