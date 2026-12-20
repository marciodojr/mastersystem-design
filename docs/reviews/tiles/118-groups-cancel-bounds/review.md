# M118 · Groups · Cancel bounds

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Try a smaller sheet, back out without losing work, then deliberately crop and save.

## Starting point

Revision feb2d48f with local sheet editor and Confirm bounds fixes. Run Linux X11 under Xvfb with isolated settings, library and disposable gotiles A and gopickuproom B. A starts clean with empty history and no selection. Its 3 × 2 sheet repeats an asymmetric pattern with a mirrored middle column. Gem occupies (1, 1).

## Control

Tiles → Editor → Groups → Set bounds → Change saved bounds? (confirmFrame) → Cancel by pointer or Escape. A valid rectangle must retain Gem.

## Expected behavior

Cancel dismisses the proposal while preserving the selection, all six cells, Gem, dirty state, history and files. Only accepting the bottom pair should move Gem to (0, 0) and add one edit.

## Validation method

S01 at 1160 × 820 uses Cancel and Close. S02 at 848 × 620 uses Escape and replacement with B. Reject a crop excluding Gem, select the bottom pair, hover, cancel, retry and confirm. Undo, propose a different crop and cancel before Redo. Verify the original redo, save (including denied write and retry in S01), branch, cancel discard, discard and reopen. Compare captured files with expected JSON. Record discrete X11 states at 800 ms.

S03 and S04 repeat the history check at wide and compact sizes. After Undo, target Set bounds at its new position, cancel a one-cell proposal, redo the pair, then undo again and accept the one-cell crop. Verify Redo cannot restore the pair. S05 repeats the wide run with longer shortcut holds.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S06–S07 clear the error and preserve scroll. Originally, S01–S02 preserve the selection but leave the previous rejection visible after cancelling a valid proposal. |
| Undo | Pass | One Undo restores six cells after retry. The temporary test compares every cell and pixel on cancellation. |
| Redo | Pass | S04–S05 exercise cancellation before Redo and a deliberate branch. |
| Save | Pass | S01 denied write and retry. S01–S02 reopen with the exact pair, mirrored cell and translated Gem. |
| Discard changes | Pass | S01 closes and S02 opens B after cancelling discard once. The unsaved fill disappears. |
| Runtime calls | Pass | Desktop observations and temporary editor assertions below. |
| Package imports | Pass | Direct edges verified with go list. |

### Interaction checks

Initial observations follow. S06–S07 supersede the error and scroll findings.

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The dialog closes and the pair stays selected. The old Gem error is still visible in both windows. |
| Repeated work | Hover leaves the proposal intact. The cancellation path reloads sheet pixels once per cancelled proposal. |
| Undo unit | Cancellation leaves the revision and snapshot intact. Only accepting the retry adds a revision. TestSheetSearchAndPaintShareHistory also passed. |
| Repeated activation | After a 350 ms pause, simultaneous Escape and Cancel, hold and release cleared the draft once. A fresh click plus Enter committed once in the temporary test. |
| Cancellation and focus | Retry works without reselecting. After Undo, the panel scroll position resets and Set bounds moves down 102 pixels. |

## Scenarios

### S01 — Cancel by pointer at 1160 × 820

**Steps** Reject the top middle tile, select the bottom pair, hover Cancel and click it. Retry, confirm and undo. Select Gem, click the former button position, press Escape and redo. Deny Save and retry. Undo, select Gem, click the former position again and press Enter. Try Redo, cancel Close, then discard and reopen.

![Pointer cancellation, retry, denied save and close](S01.gif)

**Result** Partial. The six cells and selection survived. The previous error persisted. The later click hit the preview, so Escape deselected and Enter on the next attempt filled Gem. Discard restored the saved pair. S03 repeats the missed crop check.

### S02 — Cancel with Escape at 848 × 620

**Steps** Repeat with Escape, retry with Enter, undo and attempt another crop. Redo and save. Undo and fill Gem, try Redo, cancel opening B, then open B with discard and reopen A.

![Keyboard cancellation and project replacement](S02.gif)

**Result** Partial. The selection survived with the same stale error. The second proposal also missed the moved button. Save retained only cells 4 and 5 and translated Gem from (1, 1) to (0, 0). B stayed unchanged. S04 repeats the missed check.

### S03 — Retry after Undo at 1160 × 820

**Steps** Confirm the pair, undo, select Gem and attempt a second proposal. Escape, redo, undo again and commit the smaller crop.

![Wide attempt with missed Undo and subsequent branch](S03.gif)

**Result** Partial. The first simulated Undo left two cells visible. The selection excluded Gem and was rejected. The later Undo and one-cell crop worked. S05 isolates the first cancellation.

### S04 — Protect Redo at 848 × 620

**Steps** Confirm the pair, undo and propose Gem alone. Click Cancel. Redo, undo, then confirm Gem alone and try Redo again.

![Compact cancellation preserves Redo until a new crop commits](S04.gif)

**Result** Pass. Cancel returned to six cells. Redo restored the pair. Accepting the alternate crop kept one cell after Redo. Disk stayed unchanged.

### S05 — Retry Escape at 1160 × 820

**Steps** Repeat S04 with Escape in a separate run with longer shortcut holds.

![Wide Escape cancellation and alternate crop](S05.gif)

**Result** Pass. Escape preserved the selection and Redo restored the pair. The new one-cell crop survived Redo. All 132 captured file snapshots across S01–S05 matched the expected save state.

### S06 — Retry and preserve scroll at 848 × 620

**Steps** Reject the top tile, select the bottom pair and use Escape. Accept the retry, undo, select Gem and use Cancel. Redo, undo and accept Gem alone. Try Redo.

![Corrected feedback and fixed button position at 848 × 620](S06.gif)

**Result** Pass. The error cleared on valid retry. Cancellation reported “Bounds unchanged.” Set bounds stayed at y=330. Redo restored the pair until accepting the one-cell branch. Files stayed unchanged.

### S07 — Retry and preserve scroll at 1160 × 820

**Steps** Reject the top tile, select the bottom pair and use Cancel. Accept the retry, undo, select Gem and use Escape. Redo, undo and accept Gem alone. Try Redo.

![Corrected feedback and fixed button position at 1160 × 820](S07.gif)

**Result** Pass. The error cleared on valid retry. Cancellation reported “Bounds unchanged.” Set bounds stayed at y=330. Redo restored the pair until accepting the one-cell branch. Files stayed unchanged.

## Code and packages

The recordings show the visible transitions. The sequence follows [groupAction and confirmGroup](../../../../internal/smsengine/gui/editor/tiles/groups.go), [ConfirmDialog.Update](../../../../internal/frontend/ui/dialog.go), the [modal input branch](../../../../internal/smsengine/gui/editor/tiles/editor.go), [cancelSheetPreview](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go) and [reloadSheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go). Only committed edits reach [workspace history](../../../../internal/smsengine/gui/editor/history.go). [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard prompts](../../../../internal/smsengine/gui/editor/workspace_dialog.go) remain separate.

```mermaid
sequenceDiagram
    participant A as Artist
    participant T as Tiles
    participant R as ROMKit tile
    participant D as ConfirmDialog
    A->>T: Set bounds
    T->>R: FrameSheet
    alt Excludes Gem
        R-->>T: Error
        T-->>A: Report missing group
    else Valid
        R-->>T: Candidate project
        T->>D: Request confirmation
        A->>D: Cancel or Escape
        D-->>T: DialogCancel
        T->>T: cancelSheetPreview and reloadSheet
        T-->>A: Original cells and selection, no history edit
        opt Retry and accept
            A->>T: Set bounds and confirm
            T->>T: Commit one revision
            T-->>A: Crop available to Undo and Save
        end
    end
```

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> U[frontend/ui]
    U --> I[frontend/interaction]
    T --> I
    T --> R[romkit/tile]
    W --> P[romkit/projectassets]
    T --> P
```

A temporary Go overlay exercised both widths through UpdateAt. It compared selection, revision, history snapshot, sheet layout and every pixel before and after cancellation. It also checked the accepted pair and ROMKit round trip. TestGroupFillAndBounds and [TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) passed.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep a regression for cancellation between Undo and Redo, including unchanged cells, selection and revision. Exercise Cancel and Escape. | gui/editor | Implemented | [TestCancelBoundsPreservesRedo](../../../../internal/smsengine/gui/editor/sheet_test.go) passed. |
| R02 | Workflow | Clear the previous bounds rejection on a valid retry and report “Bounds unchanged” on cancellation. | gui/editor/tiles | Implemented | [Valid retry](../../../../internal/smsengine/gui/editor/tiles/groups.go) and [Cancel](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go) verified in S06–S07. |
| R03 | Workflow | Preserve the Groups panel scroll position across crop Undo and Redo when the same sheet stays open. | gui/editor/tiles | Implemented | [Reload](../../../../internal/smsengine/gui/editor/tiles/sheet.go) retains y=330 in S06–S07. |

## File review

The follow-up uses “Bounds unchanged.” and preserves the panel position.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01–R03 · “yes” · Implemented all three recommendations. See S06–S07 and TestCancelBoundsPreservesRedo.
