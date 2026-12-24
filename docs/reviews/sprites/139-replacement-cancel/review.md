# M139 · Replacement Cancel

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass in scripted checks.

## Process

Change your mind about leaving A after selecting B.

## Starting point

Base `17dd65db` with the local [project browser changes](../139-browser-cancel/review.md). Use disposable Pickup Room A and Second Room A/B with a private library and the built-in picker. Start with Gold coin (tile 1 at 0, 0) or Coin spin (Gold coin and Coin edge at eight ticks each). Only a released move or confirmed frame edit should enter history.

## Control

Cancel or Escape in the replacement question. Compare the two entry routes.

## Expected behavior

Typing returns to the editable path. Picking returns directly to the workspace. Neither writes A or B.

## Validation method

Compare the [Tiles control](../../tiles/114-replacement-cancel/review.md) at 848 × 620 and 1160 × 820. Use the [shared recovery checks](../139-inventory/recovery.md) for the disk comparisons, branch after Undo and alternate exit route. The recordings show paced Linux Xvfb window states with a pointer ring.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The same Cancel bounds and Esc binding use the return hint for typing and the project hint for picking. Both fit in the shifted and normal dialogs. |
| Use and usability | Pass | S01 and S02 show both return targets. The typed route shows the caret again. The picked route restores the unobscured editor. |
| Undo | Pass | Cancelling the question retains the preceding project step. See [replacement cancellation test](../../../../internal/smsengine/gui/editor/file_browser_test.go). |
| Redo | Pass | Returning to the path does not replace the redo branch. See [replacement cancellation test](../../../../internal/smsengine/gui/editor/file_browser_test.go). |
| Save | Pass | [Replacement S01–S02](../139-replacement-discard-changes/review.md) verifies failed writes and retry. Only explicit Save persists the move or append. |
| Discard changes | Pass | [Replacement S01–S02](../139-replacement-discard-changes/review.md) checks A after replacement. [Close S01–S02](../139-close-discard-changes/review.md) checks that quitting retains the same saved data. |
| Runtime calls | Pass | S01–S02 and [`TestReplacementCancelRestoresOrigin`](../../../../internal/smsengine/gui/editor/file_browser_test.go) check the route below. |
| Package imports | Pass | Direct edges verified with `go list`. Storage and history stay display-free. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The typed route shows the caret again. The picked route restores the unobscured editor. |
| Repeated work | Two Open clicks leave one question. Two Cancel clicks on a picked destination leave the same unsaved frame. |
| Undo unit | Cancelling the question retains the preceding project step. |
| Repeated activation | S01 and S02 try rapid Open before Cancel. S02 also double-clicks Cancel. |
| Cancellation and focus | Explain the correct return target in each Cancel hint. See S01–S02 and [recovery checks](../139-inventory/recovery.md). |

## Scenarios

### S01 — Typed button and picked Escape at 848 × 620

**Steps** Move the part to X = 8. Double-click Open on the path to B. Click Cancel, append x, escape and pick B in the browser. Press Escape at the question.

![Typed button and picked Escape](S01.gif)

**Result** Pass. The first Cancel restored an editable B and accepted x. The second went directly to Gold coin at X = 8. Neither route saved A.

### S02 — Typed Escape and picked button at 1160 × 820

**Steps** Append frame three. Double-click Open, use Escape, type x, escape again, then pick B. Double-click Cancel.

![Typed Escape and picked button](S02.gif)

**Result** Pass. The question stayed open after the rapid Open. Escape restored the field. Cancelling the picked path returned directly to frame three with 24 ticks.

## Code and packages

Static trace from [workspace input](../../../../internal/smsengine/gui/editor/workspace.go), [dialog dispatch](../../../../internal/smsengine/gui/editor/shell/dialog.go) and the [control owner](../../../../internal/smsengine/gui/editor/shell/dialog.go). The recordings show the visible outcomes. The [workspace](../../../../internal/smsengine/gui/editor/assets.go) owns opening and saving. [History](../../../../internal/smsengine/gui/editor/history.go) handles later Undo and Redo.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant S as Shell
    participant U as Shared UI
    participant I as Interaction
    W->>S: UpdateDialog with ReplaceDialog
    S->>U: Dialog.Action returns Cancel
    alt Typed destination
     S->>I: FolderField.Focus on B
     S-->>W: FolderDialog
    else Picked destination
     S-->>W: NoDialog
    end
    Note over W,S: No Open callback or history change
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
| R01 | Code | Use returnToField to remember which surface launched confirmation. | Workspace | Implemented | [Implementation](../../../../internal/smsengine/gui/editor/shell/dialog.go) and [`TestReplacementCancelRestoresOrigin`](../../../../internal/smsengine/gui/editor/file_browser_test.go). |
| R02 | Workflow | Explain the correct return target in each Cancel hint. | Shell | Implemented | [S01](S01.gif) and [S02](S02.gif). |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks only. No unaided artist observation or reviewer approval recorded for this control.
