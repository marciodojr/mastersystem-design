# M118 · Resize confirmation

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Preview a taller tile set, correct a rejected trim and confirm the drawing. Verify the saved result after discarding a later resize.

## Starting point

Revision feb2d48f with local changes through Rows slider. Linux with isolated Xvfb, private settings and library. Copy gotiles to A and gopickuproom to A/B. Open A clean in Tiles with empty history and no selection. Its 3 × 2 sheet contains a pattern, blank and horizontal flip above a rotation, blank Step and repeated Idle. Record the initial manifest bytes.

## Control

Tiles → Project tile sets → Resize tile set (resize_sheet) → Resize, bottom right. Click or press Enter while the dialog is active. Escape cancels.

## Expected behavior

Check the result against the preview. An unchanged confirmation closes without history. One row would clip Step and Idle and must leave the draft editable. Four rows should append six blank cells in a single edit and keep every original reference, group, transform and palette. Save alone writes the project.

## Validation method

S01 at 1160 × 820 tests hover, unchanged confirmation, cancellation, rejected click and corrected click, Save failure and retry, then Close. S02 at 848 × 620 uses Enter to apply and Open to discard. Both verify Undo, Redo, branching, reopening and complete manifests. Use paced X11 frames with pointer rings. Probe simultaneous inputs and focus separately.

S03 repeats the S01 plan with the pointer centered on Resize after the original click landed above it.

S04 at 848 × 620 and S05 at 1160 × 820 check the unchanged hint, proposed size, rejection, corrected hint, application and Undo.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S02 and S03 match the preview pixel for pixel. S01 missed the hit area and was repeated in S03. |
| Undo | Pass | One Undo restored the original two rows and clean state before Save. |
| Redo | Pass | Redo restored four rows. After Save, Undo and a new three-row resize left Redo unavailable. |
| Save | Pass | S03 denied the first write, retained Unsaved and succeeded on retry. Both projects reopened at 3 × 4. |
| Discard changes | Pass | Cancelling Open or Close kept the three-row edit and accepted M. Discarding it preserved four rows on disk. |
| Runtime calls | Pass | The input probe verified draft disposal and revision counts. The sequence below follows the source. |
| Package imports | Pass | Checked the direct edges with go list. The workspace receives edits by callback. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S04 and S05 replace the original S03 hint with the current action. Both routes reported Step on rejection, then showed the new dimensions and Unsaved on success. |
| Repeated work | Twenty idle updates and draws reused one preview. SizeSheet now validates the changed project once. |
| Undo unit | S02 and S03 required one Undo. TestSheetSearchAndPaintShareHistory checks both focus orders. |
| Repeated activation | A temporary probe sent click and Enter together, then Enter again. One revision resulted. Reopening unchanged added none. A second intentional increase added one. |
| Cancellation and focus | Escape discarded the preview. The probe checked that cancellation wins over simultaneous confirmation and deactivation releases the draft and image. |

## Scenarios

### S01 — Check the hit area at 1160 × 820

**Steps** Open Resize and attempt an unchanged confirmation. Cancel the draft and reopen.

![Pointer above the Resize button](S01.gif)

**Result** Partial. The pointer landed just above Resize. The dialog stayed open and the file stayed unchanged. This recording ends at the next trim proposal. S03 repeats the task with the pointer centered.

### S02 — Apply with Enter and replace the project at 848 × 620

**Steps** Confirm unchanged. Reopen, preview four rows and press Escape. Reopen and try one row. Correct to four and press Enter. Undo, Redo and save. Undo again, confirm three rows and try Redo. Open B, cancel and press M. Repeat Open, discard, check input in B and reopen A.

![Keyboard confirmation, history, replacement and reopening](S02.gif)

**Result** Pass. The one-row attempt named Step and left the proposal open. The corrected sheet matched all 768 preview pixels. Undo restored 384 original pixels. Redo restored all 768. B opened unchanged. Reopening A restored the saved four rows.

### S03 — Click Resize and retry Save at 1160 × 820

**Steps** Hover the button and click through the same unchanged, cancelled, rejected and corrected drafts. Undo and Redo. Remove write permission from the disposable folder, try Save, restore permission and retry. Branch to three rows as in S02. Close, cancel and press M. Close again, discard and reopen A.

![Mouse confirmation, failed Save, retry and Close](S03.gif)

**Result** Pass. The pixel comparison matched S02. The denied write left the baseline intact. Retry saved six new blank cells. After discard, Resize reopened at 3 × 4.

### S04 — Check confirmation hints at 848 × 620

**Steps** Hover Resize on the initial 3 × 2 sheet. Choose one row, hover and try to apply. Correct to four rows, hover and press Enter. Undo and reopen Resize.

![Resize hints, group rejection, correction and Undo at 848 × 620](S04.gif)

**Result** Pass. The unchanged hint read “Close without changes”. The proposed dimensions changed from 3 × 1 to 3 × 4 with Enter shown as the shortcut. Step blocked the trim. The corrected edit applied once and Undo restored the original dimensions. The file stayed unchanged.

### S05 — Check confirmation hints at 1160 × 820

**Steps** Hover Resize on the initial 3 × 2 sheet. Choose one row, hover and try to apply. Correct to four rows, hover and click Resize. Undo and reopen Resize.

![Resize hints, group rejection, correction and Undo at 1160 × 820](S05.gif)

**Result** Pass. The unchanged hint read “Close without changes”. The proposed dimensions changed from 3 × 1 to 3 × 4 with Enter shown as the shortcut. Step blocked the trim. The corrected edit applied once and Undo restored the original dimensions. The file stayed unchanged.

## Code and packages

[UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) gives [arrangeInput](../../../../internal/smsengine/gui/editor/tiles/arrange.go) exclusive input while the dialog is open. [Dialog.Action](../../../../internal/frontend/ui/dialog.go) resolves cancellation before confirmation. [SizeSheet](../../../../internal/romkit/tile/sheet_storage.go) checks group bounds, preserves cells by coordinate, allocates blanks and calls [Project.Validate](../../../../internal/romkit/tile/project.go). On success, [commitSheetWithStatus](../../../../internal/smsengine/gui/editor/tiles/sheet.go) reloads the drawing and marks it dirty. [Workspace history](../../../../internal/smsengine/gui/editor/history.go) handles restore. [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant D as Dialog
    participant P as Project clone
    W->>T: UpdateAt
    T->>D: Action for click or keyboard
    D-->>T: Cancel, confirm or pending
    alt Pending
        T->>T: Maintain preview and show the proposed size on hover
    else Cancel or unchanged
        T->>T: Release draft without history
    else Changed confirmation
        T->>P: Clone and SizeSheet
        alt Group clipped or invalid project
            P-->>T: Error
            T->>T: Keep draft for correction
        else Valid
            P-->>T: Resized and validated sheet
            T->>T: Release preview and commit sheet
            T-->>W: Publish edit through callback
            opt Undo or Redo
                W->>T: Restore snapshot
            end
            alt Save
                W->>W: Write snapshot or retain dirty state on failure
            else Discard
                W->>W: Replace or close without writing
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
    T --> P[romkit/tile]
    T --> R[frontend/tilepreview]
    R --> P
    R --> U
```

### Supporting checks

- Sampled each logical pixel from the PNG captures before GIF encoding, avoiding grid lines. Compared frames 11–14 in S02 and S03 for preview, commit, Undo and Redo.
- Compared the manifest at each captured step in both complete runs. Only Save changed disk. The full saved object matched the baseline with two added rows, blank sheet-only IDs 3–8 and next ID 9. Transformations, groups, palettes and hardware slots stayed intact. B and both private libraries were unchanged.
- The temporary Go overlay exercised simultaneous inputs and preview reuse. Focused [resize and history tests](../../../../internal/smsengine/gui/editor/sheet_test.go), [draft tests](../../../../internal/smsengine/gui/editor/tiles/arrange_test.go) and [group tests](../../../../internal/romkit/tile/group_test.go) passed.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Remove the second Validate call after SizeSheet. Keep validation in the tile package. | editor/tiles | Implemented | [arrangeInput](../../../../internal/smsengine/gui/editor/tiles/arrange.go) relies on SizeSheet validation. S04 and S05 verify rejection and correction. |
| R02 | Workflow | Make the Resize hint describe the outcome, such as “Apply 3 × 4 tiles · Enter”. For unchanged dimensions show “Close without changes”. | editor/tiles | Implemented | [Hint labels](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) verified in [S04](S04.gif) and [S05](S05.gif). |
| R03 | Code | Keep the simultaneous click and Enter probe as a permanent regression test. | editor/tiles | Implemented | [TestResizeConfirmationOverlappingInputs](../../../../internal/smsengine/gui/editor/tiles/arrange_test.go) passed for combined input, cancellation, repeat and a separate edit. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01–R03 · “implement” · Removed duplicate validation, added contextual confirmation hints and retained the overlapping input test. Verified with the editor and tile suites and S04–S05 on Linux Xvfb using EGL_PLATFORM=x11.
