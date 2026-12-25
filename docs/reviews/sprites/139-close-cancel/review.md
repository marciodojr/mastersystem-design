# M139 · Close Cancel

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass in scripted checks.

## Process

Back out of quitting and resume the exact edit.

## Starting point

Base `17dd65db` with the local [project browser changes](../139-browser-cancel/review.md). Use disposable Pickup Room A and Second Room A/B with a private library and the built-in picker. Start with Gold coin (tile 1 at 0, 0) or Coin spin (Gold coin and Coin edge at eight ticks each). Only a released move or confirmed frame edit should enter history.

## Control

Cancel or Escape on the shared close question. Compare replacement Cancel.

## Expected behavior

Return directly to the same selection. Keep drafts editable and allow a single Undo of the last committed edit.

## Validation method

Compare the [Tiles control](../../tiles/114-close-cancel/review.md) at 848 × 620 and 1160 × 820. Use the [shared recovery checks](../139-inventory/recovery.md) for the disk comparisons, branch after Undo and alternate exit route. The recordings show paced Linux Xvfb window states with a pointer ring.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The shared Cancel target and Esc hint stay visible at both sizes. Cancelling close resumes the workspace directly. |
| Use and usability | Pass | S01–S02. The original part is still selected. A pending duration retains its text and accepts Enter. |
| Undo | Pass | One Undo restores the saved offset or eight ticks. See S01–S02. |
| Redo | Pass | One Redo restores the move or 12 ticks. See S01–S02. |
| Save | Pass | [Replacement S01–S02](../139-replacement-discard-changes/review.md) verifies failed writes and retry. Only explicit Save persists the move or append. |
| Discard changes | Pass | [Replacement S01–S02](../139-replacement-discard-changes/review.md) checks A after replacement. [Close S01–S02](../139-close-discard-changes/review.md) checks that quitting retains the same saved data. |
| Runtime calls | Pass | S01–S02 and [`TestCloseCancelKeepsUndoAndRedo`](../../../../internal/smsengine/gui/editor/project_history_test.go) check the route below. |
| Package imports | Pass | Direct edges verified with `go list`. Storage and history stay display-free. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The original part is still selected. A pending duration retains its text and accepts Enter. |
| Repeated work | Double-clicking Cancel does not paint. After a focus round trip, a second close can still be cancelled. |
| Undo unit | One Undo restores the saved offset or eight ticks. |
| Repeated activation | S01 and S02 alternate Escape and a double-click with a second close request. |
| Cancellation and focus | Resume editing at the current part or field without an extra confirmation. See S01–S02 and [recovery checks](../139-inventory/recovery.md). |

## Scenarios

### S01 — Return to the selected part at 848 × 620

**Steps** Double-click Cancel on the dirty close question. Undo and redo. Close again, switch window focus away and back, and press Escape.

![Return to the selected part](S01.gif)

**Result** Pass. The part remained at eight. Undo restored zero and Redo restored eight. Escape returned to the same dirty pose.

### S02 — Resume typing then reverse one edit at 1160 × 820

**Steps** Escape from the pending close question. Confirm the duration with Enter, undo and redo. Close again, refocus and double-click Cancel.

![Resume typing then reverse one edit](S02.gif)

**Result** Pass. The draft survived until Enter. Frame one then showed 12, eight and 12 ticks. The second cancellation preserved the 20-tick sequence.

## Code and packages

Static trace from [workspace input](../../../../internal/smsengine/gui/editor/workspace.go), [dialog dispatch](../../../../internal/smsengine/gui/editor/shell/dialog.go) and the [control owner](../../../../internal/smsengine/gui/editor/workspace.go). The recordings show the visible outcomes. The [workspace](../../../../internal/smsengine/gui/editor/assets.go) owns opening and saving. [History](../../../../internal/smsengine/gui/editor/history.go) handles later Undo and Redo.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant S as Shell
    participant U as Shared UI
    participant I as Interaction
    participant H as History
    W->>S: UpdateDialog with CloseDialog
    S->>U: Dialog.Action returns Cancel
    S-->>W: NoDialog
    W->>I: Filter repeated pointer input
    Note over W,S: Existing draft survives
    W->>H: Later restore on explicit Undo or Redo
```

Selected direct imports. The shell calls back into the workspace through functions on [State](../../../../internal/smsengine/gui/editor/shell/state.go).

```mermaid
flowchart LR
    W["gui/editor"] --> S["editor/shell"]
    S --> U["frontend/ui"]
    S --> I["frontend/interaction"]
    U --> I
    W --> H["smsengine/history"]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Leave the draft and undo stacks in the active editor on dismissal. | Workspace | Implemented | [Implementation](../../../../internal/smsengine/gui/editor/workspace.go) and [`TestCloseCancelKeepsUndoAndRedo`](../../../../internal/smsengine/gui/editor/project_history_test.go). |
| R02 | Workflow | Resume editing at the current part or field without an extra confirmation. | Shell | Implemented | [S01](S01.gif) and [S02](S02.gif). |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks only. No unaided artist observation or reviewer approval recorded for this control.
