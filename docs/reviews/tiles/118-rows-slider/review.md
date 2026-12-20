# M118 · Rows slider

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Add room below existing artwork without changing its width. Protect named regions when trimming the bottom and verify that a height-only edit survives Save and reopening.

## Starting point

Revision feb2d48f with local changes through Columns slider. Private Linux Xvfb, settings, library and disposable gotiles A and nested gopickuproom B. Start clean with empty history and selection. The 3 × 2 Resize fixture contains an asymmetric pattern, blank and flip above a rotation, a blank named Step and a repeated pattern named Idle. Save a byte copy before launch.

## Control

Tiles → Editor → Project tile sets → Resize tile set → Rows. The lower track adjusts height. Hover, click, drag or use Up and Down. Enter applies the dimensions and Escape cancels.

## Expected behavior

Resize the height independently.

Keep all three columns fixed, even while crossing the upper slider. Reject one row because it clips both groups. Growing to four rows should append six blank cells without changing any original references or hardware slots. One confirmation should create one history entry.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 use paced X11 frames for hover, the upper endpoint, keyboard extension, cancellation, rejection, correction, history and Save. Check denied Save and Close on S01 and replacement by B on S02. Compare complete saved manifests and reopen. S03 and S04 drag Rows over Columns, pause, release and cancel. Probe step rounding, preview caching, limits and a valid shrink separately.

S03 and S04 start from a 3 × 3 variant with the same groups and an extra painted bottom row. After checking the drag and cancelling, trim to two rows. Inspect what the dialog says before artwork is dropped, then undo and compare with the initial layout.

S05 and S06 check live counts, group rejection, singular labels and correction at both sizes. S07 and S08 check an increase from 256 × 256, recovery and cancellation.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S05–S08 show singular labels, accurate removal counts and recovery at the area limit. S01–S04 record the original findings. |
| Undo | Pass | One Undo restores 3 × 2 after growth and the painted third row after trimming. |
| Redo | Pass | Redo restores 3 × 4. A new 3 × 3 edit after Undo replaces that branch. |
| Save | Pass | S01 checks failure and retry. Both saved projects match the expected 3 × 4 sheet. |
| Discard changes | Pass | Cancelling Close or Open retains the later edit. Discard and reopen restore the saved four rows. |
| Runtime calls | Pass | The temporary probe checked steps, revision count, cache reuse, boundaries and trimming. |
| Package imports | Pass | Direct edges checked with go list for editor, editor/tiles and frontend/tilepreview. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Both captions and the preview show the proposal. S01 and S02 keep three columns throughout. The warning names Step after the rejected cut and clears on correction. |
| Repeated work | The probe swept 64 steps. Twenty held updates and draws at one value reused the image. S03 and S04 pause before release. The hover hint disappears during capture. |
| Undo unit | Changing height never committed before Enter. The probe measured one revision per accepted resize. TestSheetSearchAndPaintShareHistory checks both focus orders. |
| Repeated activation | A press outside the track could not start a drag by moving onto it. The captured Rows gesture stayed active over Columns. Up and Down change the draft. Retry after rejection produced one edit. |
| Cancellation and focus | Escape closes the draft without changing the file. TestResizeSliderCapture covers deactivation and cancellation. TestCancelBoundsPreservesRedo checks history. |

## Scenarios

### S01 — Grow downward and retry Save at 1160 × 820

**Steps** Open Resize, hover Rows and click the maximum. Press Down then Up and cancel. Reopen, select one row and confirm. Change to four rows and confirm. Undo and redo. Deny writes for Save, restore access and retry. Undo and branch by increasing height once. Try Redo, cancel Close and press M. Close with discard, reopen A and inspect Resize.

![Wide height changes, group rejection, Save retry and Close](S01.gif)

**Result** Partial. The endpoint moved from 64 to 65 and back. The minimum displayed “1 rows”. The attempted cut was rejected. Growth preserved all six cells and both groups. The failed Save preserved the baseline. Retry saved four rows and discard dropped the later three-row branch.

### S02 — Grow and replace the project at 848 × 620

**Steps** Repeat through Redo, save normally, undo and branch to three rows. Try Redo. Open B, cancel discard and verify editor input. Repeat with discard, inspect B, reopen A and check the height.

![Compact height controls, Save and project replacement](S02.gif)

**Result** Partial. The same singular label issue appeared. Width stayed at three. The stored height was four, B stayed intact and the later draft did not replace the saved layout.

### S03 — Cross the upper track and trim painted artwork at 1160 × 820

**Steps** Start at 3 × 3. Press Rows at 3 and hold while moving right and up across Columns. Pause at 13 and release. Cancel. Reopen, choose two rows and inspect the preview. Confirm, undo and open Resize again.

![Wide captured height drag and removal of a painted row](S03.gif)

**Result** Partial. The proposal remained 3 × 13 after release. The two-row preview refitted the remaining artwork. No message identified the three painted cells being removed. Undo restored the entire bottom row. Nothing was written.

### S04 — Repeat the trim at 848 × 620

**Steps** Repeat S03 and compare frames 13, 14 and 17. The drag frames use measured intervals at both sizes. The ring follows the sampled pointer. Discrete actions are paced.

![Compact height drag, trim and restored third row](S04.gif)

**Result** Partial. Width stayed fixed. The trim was valid because Step and Idle both fit. The preview gave no removal count. The third row returned after Undo and the file stayed unchanged.

### S05 — Trim and recover at 1160 × 820

**Steps** Start from the painted 3 × 3 sheet. Try one row and confirm. Restore two rows, narrow to one column, grow to four rows and restore three columns. Confirm two rows, undo and reopen Resize.

![Trim and recover at 1160 × 820](S05.gif)

**Result** Pass. The count changed from six to three, seven and six, then disappeared for pure growth. Both singular captions fit. Group protection held and Undo restored all three rows.

### S06 — Trim and recover at 848 × 620

**Steps** Start from the painted 3 × 3 sheet. Try one row and confirm. Restore two rows, narrow to one column, grow to four rows and restore three columns. Confirm two rows, undo and reopen Resize.

![Trim and recover at 848 × 620](S06.gif)

**Result** Pass. The count changed from six to three, seven and six, then disappeared for pure growth. Both singular captions fit. Group protection held and Undo restored all three rows.

### S07 — Recover at the area limit at 1160 × 820

**Steps** Open Resize on a 256 × 256 sheet. Press Down, Left, Down and Escape.

![Recover at the area limit at 1160 × 820](S07.gif)

**Result** Pass. Down kept the size and explained the limit. Left cleared that warning. At 255 × 257 the preview still counted the 256 tiles lost from the right edge. Escape left the file unchanged.

### S08 — Recover at the area limit at 848 × 620

**Steps** Open Resize on a 256 × 256 sheet. Press Down, Left, Down and Escape.

![Recover at the area limit at 848 × 620](S08.gif)

**Result** Pass. Down kept the size and explained the limit. Left cleared that warning. At 255 × 257 the preview still counted the 256 tiles lost from the right edge. Escape left the file unchanged.

## Code and packages

[Resize](../../../../internal/smsengine/gui/editor/tiles/arrange.go) uses the [shared sheet limit](../../../../internal/romkit/tile/sheet.go) and counts original cells outside the retained rectangle. The [regressions](../../../../internal/smsengine/gui/editor/tiles/arrange_test.go) cover trailing padding, mixed resizing, captions, all 64 row steps, keyboard extension, the exact limit and cancellation.

[setAction](../../../../internal/smsengine/gui/editor/tiles/browser.go) opens the proposal. [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) routes it to [arrangeInput](../../../../internal/smsengine/gui/editor/tiles/arrange.go). The lower track is offset by 32 pixels. It captures the pressed axis and range until release. [StepAt](../../../../internal/frontend/ui/controls.go) clamps horizontal movement. Changed dimensions invalidate the cached [preview](../../../../internal/frontend/tilepreview/preview.go).

[SizeSheet](../../../../internal/romkit/tile/sheet_storage.go) validates [group bounds](../../../../internal/romkit/tile/sheet.go), retains cells by coordinate and fills new positions with blank cells. [commitSheetWithStatus](../../../../internal/smsengine/gui/editor/tiles/sheet.go) publishes the validated drawing. [Workspace history](../../../../internal/smsengine/gui/editor/history.go) and [Save](../../../../internal/smsengine/gui/editor/assets.go) operate on confirmed state. The diagrams trace source calls. Recordings and tests establish visible behavior and project deltas.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles editor
    participant S as StepSlider
    participant P as Tile project
    W->>T: Open Resize for active drawing
    T->>T: Capture Rows on press
    loop Held, including over Columns
        T->>S: StepAt horizontal position
        S-->>T: Clamped step
        alt Area exceeds limit
            T->>T: Keep draft and explain limit
        else Legal height changed
            T->>T: Set rows, count removed tiles and invalidate preview
        end
    end
    T->>T: Release capture
    alt Cancel or unchanged
        T->>T: Dispose preview without an edit
    else Confirm
        T->>P: Clone and SizeSheet
        alt Group clipped
            P-->>T: Reject and retain draft
        else Valid
            P-->>T: Retained cells and new blanks
            T-->>W: Publish one edit through callback
            opt Undo or Redo
                W->>T: Restore checkpoint
            end
            alt Save
                W->>T: Snapshot confirmed project
                W->>W: Write or report failure
            else Discard
                W->>W: Close or replace without writing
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
    R --> U
    R --> P
```

### Supporting checks

- Before the changes, the temporary editor probe swept 1–64 rows, extended to 65, dragged outside the track, cancelled and checked a five-row commit followed by a two-row shrink. Two stored cells remained. A synthetic draft at 1024 × 64 ignored Down without changing the status. S07 and S08 now exercise the same limit in the dialog.
- [Slider capture and range](../../../../internal/smsengine/gui/editor/tiles/arrange_test.go), [second-set resize and shared history](../../../../internal/smsengine/gui/editor/sheet_test.go), [partial rows and sparse layouts](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [group preservation](../../../../internal/romkit/tile/group_test.go), [Save retry and replacement](../../../../internal/smsengine/gui/editor/project_history_test.go) and [Close](../../../../internal/smsengine/gui/editor/import_discard_test.go) passed.
- Compared every captured manifest with initial or saved bytes. The complete saved projects matched the baseline plus two new rows of blank sheet-only cells with IDs 3–8 and next ID 9. Original cells, transformations, palettes, named regions and hardware slots were unchanged. B and all private libraries stayed untouched.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Workflow | Show a live removal count in Resize when trimming either dimension. Reuse the [bounds summary](../../../../internal/smsengine/gui/editor/tiles/groups.go) rules to exclude padding. Keep the existing single confirmation. | editor/tiles | Implemented | S05 and S06 verify mixed resizing and recovery. TestResizeRemovalCount covers padding. |
| R02 | Workflow | Use singular labels for one row and one column. | editor/tiles | Implemented | S05 and S06 show both singular captions. TestResizeRemovalCount checks both plural forms. |
| R03 | Code | Share the 65,536-cell limit between the editor and SizeSheet. Explain blocked increases and retain a regression for row endpoints and the area boundary. | romkit/tile and editor/tiles | Implemented | S07 and S08 show recovery. TestResizeRowCapacity checks both axes and unchanged history. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01–R03 · “implement” · Implemented all three suggestions and verified both window sizes in S05–S08.
