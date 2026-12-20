# M118 · Groups · Cancel slice

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Back out of a valid six-frame slice, correct the prefix and confirm. Cancel a different batch while Redo is available and check that Redo still restores the first batch.

## Starting point

Linux X11 EGL under Xvfb at feb2d48f with the local sheet-only editor and Groups follow-ups through Confirm slice. Each window uses private settings, a private library and disposable copies of gotiles (A) and nested gopickuproom (B). A opens clean with no selection or undo entry. Its 3 × 2 sheet repeats one pattern with the middle column mirrored. Run 2 already covers the first tile.

## Control

Tiles → Editor → Groups → Slice sheet → Frame prefix → Enter → Create frame groups? → Cancel. The shared dialog maps a click on Cancel or Escape to DialogCancel. The button exists only while a valid batch awaits confirmation.

## Expected behavior

Cancel should restore the editable prefix, caret and selected rectangle without committing any group or changing history. A second Escape should abandon the draft. Confirming a corrected prefix should create one undoable batch. Save should preserve only that batch, the original group and all unrelated data.

## Validation method

S01 at 1160 × 820 starts with a click on Cancel. S02 at 848 × 620 starts with Escape. Both cancel wa, append lk and confirm walk. Undo, cancel skip using the other route, abandon the draft and redo. Save, undo again, confirm jump and attempt Redo. Cancel and then accept discard via Close or opening B. Reopen A. S01 also denies Save before retry. Compare snapshots against the original and expected saved files. GIFs sample discrete X11 states at 800 ms.

S03 at 848 × 620 checks an interruption. Commit an unsaved batch, preview a second prefix, request Close and cancel the discard dialog. Inspect the remaining draft and the first batch.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S04 and S05 show the updated tooltip and restored prefix after cancelling Close. S03 records the original failure. |
| Undo | Pass | Cancelling wa added no revision. One Undo removed all six walk groups, leaving the original selection. |
| Redo | Pass | Cancelling skip preserved Redo. Confirming jump after Undo replaced the walk branch. |
| Save | Pass | S01 recovered from denied writes. Both saved manifests added only walk 1–6 with IDs 2–7 and row-major positions. |
| Discard changes | Pass | S04 and S05 protect the draft both with and without other edits. Confirming discard leaves the saved project unchanged. |
| Runtime calls | Pass | Temporary input tests verified draft, caret, history, pending state and the different workspace interruption path. |
| Package imports | Pass | Direct imports verified with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | The modal closes and the original prefix returns in the bottom field. The slice-specific hint says “Return to the frame prefix without creating groups”. |
| Repeated work | Four cancellation cycles at each width preserved state. Each cancellation calls reloadSheet, which recalculates slot usage and sheet pixels even though slicing changes only proposed group metadata. |
| Undo unit | No entry for either cancellation. Only confirmation advanced the project. TestSheetSearchAndPaintShareHistory passed for the shared timeline. |
| Repeated activation | A held click and release, click plus Escape and click plus Enter all cancelled once. Cancel wins in the shared dialog. A 350 ms pause left the pending preview intact. |
| Cancellation and focus | Escape again abandons the draft. The regular path keeps text selection and caret. Workspace CancelGesture now returns the same draft to the input. |

## Scenarios

### S01 — Click Cancel and preserve Redo at 1160 × 820

**Steps** Fold Painting, zoom, select the top middle tile, open Groups and slice with wa. Hover Cancel, click and append lk. Preview and confirm. Undo and preview skip. Press Escape twice, redo, deny writes and try Save. Restore access and retry. Undo, slice with jump and try Redo. Cancel Close, check input, close with discard and reopen A.

![Click cancellation, editable prefix, history, failed Save, retry and reopen](S01.gif)

**Result** Pass. The field showed wa and accepted lk. The next cancelled draft showed skip. Neither cancelled prefix reached the saved file. The saved walk batch survived discard of jump.

### S02 — Press Escape and switch projects at 848 × 620

**Steps** Repeat S01 with Escape for wa and the Cancel button for skip. Escape out of the restored field, redo and save. After branching with jump, open B, cancel discard and check keyboard input. Open B again, discard, check B and reopen A.

![Keyboard and mouse cancellation with compact field and project replacement](S02.gif)

**Result** Pass. The selected tile returned to walk 2 after Redo. Cancelling discard retained jump 2. Confirming discard kept both saved files unchanged.

### S03 — Cancel Close during a pending slice at 848 × 620

**Steps** Confirm walk without saving. Preview jump on the same tile. Request Close while the dialog is visible. Press Escape in the discard prompt, inspect the editor and press M.

![Close interrupts jump and cancelling discard loses the pending draft](S03.gif)

**Result** Fail. The editor kept the unsaved walk groups and selected tile but lost both the jump preview and its input. M reached the canvas. A stayed unchanged on disk.

### S04 — Interrupt a draft on a clean project at 1160 × 820

**Steps** Select the mirrored tile, enter jump and move the caret one character left. Preview and hover Cancel. Request Close, dismiss the prompt and type x. Preview again, then close with explicit discard. Reopen A and inspect Groups.

![Clean project Close prompt, restored caret and explicit discard](S04.gif)

**Result** Pass. The draft alone triggered the prompt. The new hint fit. Typing x produced jumxp, verifying the caret stayed before p. Discard and reopening preserved the original manifest.

### S05 — Repeat the original interruption at 848 × 620

**Steps** Confirm walk without saving, then perform S04 on the same selected tile. Compare each project snapshot with the original.

![Compact Close interruption after committing walk and previewing jump](S05.gif)

**Result** Pass. Cancelling Close kept walk and restored the editable jump prefix. Typing x again produced jumxp. The tooltip fit beside the pointer. Discard removed both unsaved changes.

## Code and packages

[Groups](../../../../internal/smsengine/gui/editor/tiles/groups.go) retains the naming draft as pendingPrefix while the project copy is pending. The [shared dialog](../../../../internal/frontend/ui/dialog.go) returns DialogCancel to the [Tiles editor](../../../../internal/smsengine/gui/editor/tiles/editor.go). It restores the draft before [reloadSheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go) clears both pending fields. A second Escape is handled by [updateSetName](../../../../internal/smsengine/gui/editor/tiles/sets.go).

[Close](../../../../internal/smsengine/gui/editor/workspace.go) uses the [workspace unsaved check](../../../../internal/smsengine/gui/editor/workspace_dialog.go). HasUnsavedChanges protects the pending prefix separately from Save eligibility. [CancelGesture](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go) and the ordinary Cancel action both use cancelSheetPreview to restore the existing text field before clearing the proposed project. The [Tiles renderer](../../../../internal/smsengine/gui/editor/tiles/draw.go) overrides the default Cancel hint only while a slice prefix is pending.

```mermaid
sequenceDiagram
    participant A as Artist
    participant W as Workspace
    participant E as Tiles editor
    participant D as ConfirmDialog
    participant S as Sheet
    E->>S: Hold proposed batch and prefix
    alt Click Cancel or press Escape
        A->>D: Cancel slice
        D-->>E: DialogCancel
        E->>E: Restore setName from pendingPrefix
        E->>S: reloadSheet clears pending fields
        A->>E: Edit prefix or abandon with Escape
    else Request Close during preview
        A->>W: Close
        W->>E: HasUnsavedChanges
        W->>E: CancelGesture calls cancelSheetPreview
        E->>E: Restore setName from pendingPrefix
        E->>S: reloadSheet clears pending fields
        alt Cancel discard
            W-->>E: Resume editable draft
        else Confirm discard
            W->>W: Close without saving
        end
    end
```

Relevant direct imports verified with go list follow.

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

### Supporting checks

Temporary TestCancelSliceReview ran at both widths. Each of four cancellations preserved the selected tile, the last character selected in walk, caret at index 3, dirty flag, revision and [history snapshot](../../../../internal/smsengine/gui/editor/tiles/history.go). The pending batch was cleared. Before the fix, TestCancelSliceInterruptionReview logged HasUnsavedChanges changing from true in the field to false in preview on a clean project. S03 recorded the original dirty case. S04 and S05 verify the fix.

TestFramePrefixPreview, TestConfirmSliceBatchHistory, TestFrameSheetAndGroups and TestSheetSearchAndPaintShareHistory passed. A matched the initial bytes until successful Save and the saved bytes afterward. B matched the source example throughout the final comparison. No cancelled names appeared in any saved file.

[TestCloseDuringSlicePreview](../../../../internal/smsengine/gui/editor/sheet_test.go) covers a clean project, an unsaved batch and an undone batch with Redo available. It checks the project snapshot, revision, Undo and Redo availability, caret position, retry, one-step Undo and explicit discard without writing to disk.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Protect pendingPrefix in the unsaved check. Preserve the draft when a workspace prompt interrupts a slice. Add clean and dirty Close regressions covering cancellation, unchanged history and explicit discard. | gui/editor and gui/editor/tiles | Implemented | [Shared cancellation](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go) and [workspace regression](../../../../internal/smsengine/gui/editor/sheet_test.go) verified in S04 and S05. |
| R02 | Workflow | Keep Cancel and give it a slice-specific hint such as “Return to the frame prefix without creating groups”. | gui/editor/tiles | Implemented | [Slice tooltip](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) visible at both sizes in S04 and S05. |

## File review

Compare S03 with S05 for the original failure and the corrected return to editing.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement these” · Protected the pending prefix, restored the editable field on interruption and clarified the Cancel hint. See S04 and S05.
