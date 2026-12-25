# M139 · Path dialog Cancel

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass in scripted checks.

## Process

Abandon a typed destination and resume the edit.

## Starting point

Base `17dd65db` with the local [project browser changes](../139-browser-cancel/review.md). Use disposable Pickup Room A and Second Room A/B with a private library and the built-in picker. Start with Gold coin (tile 1 at 0, 0) or Coin spin (Gold coin and Coin edge at eight ticks each). Only a released move or confirmed frame edit should enter history.

## Control

Cancel in the path dialog or Escape. Compare browser Cancel.

## Expected behavior

Drop the path draft. Preserve selection and both directions of project history.

## Validation method

Compare the [Tiles control](../../tiles/114-folder-cancel/review.md) at 848 × 620 and 1160 × 820. Use the [shared recovery checks](../139-inventory/recovery.md) for the disk comparisons, branch after Undo and alternate exit route. The recordings show paced Linux Xvfb window states with a pointer ring.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The shared Cancel button has the same bounds, retention hint and Escape binding. A second click over the canvas is consumed. |
| Use and usability | Pass | S01–S02. The dialog disappears and the original part or frame stays selected. |
| Undo | Pass | One step returns X to zero or removes frame three. See S01–S02. |
| Redo | Pass | One step restores X = 8 or the third frame. See S01–S02. |
| Save | Pass | [Replacement S01–S02](../139-replacement-discard-changes/review.md) verifies failed writes and retry. Only explicit Save persists the move or append. |
| Discard changes | Pass | [Replacement S01–S02](../139-replacement-discard-changes/review.md) checks A after replacement. [Close S01–S02](../139-close-discard-changes/review.md) checks that quitting retains the same saved data. |
| Runtime calls | Pass | S01–S02 and [`TestFolderCancelPreservesDrawingHistory`](../../../../internal/smsengine/gui/editor/file_browser_test.go) check the route below. |
| Package imports | Pass | Direct edges verified with `go list`. Storage and history stay display-free. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The dialog disappears and the original part or frame stays selected. |
| Repeated work | Cancel invokes no Open callback. The compact repeat ends in the same selection. Escape also resumes the workspace. |
| Undo unit | One step returns X to zero or removes frame three. |
| Repeated activation | S01 double-clicks Cancel over the canvas. S02 uses a single Escape. |
| Cancellation and focus | Leave Bx uncommitted and return directly to A. See S01–S02 and [recovery checks](../139-inventory/recovery.md). |

## Scenarios

### S01 — Cancel over the pose at 848 × 620

**Steps** Move the part to X = 8, enter the path to B, append x, hover Cancel and double-click it. Undo and redo.

![Cancel over the pose](S01.gif)

**Result** Pass. Cancel restored the selected coin. Undo returned to zero and Redo restored eight. No file changed.

### S02 — Escape over the timeline at 1160 × 820

**Steps** Append frame three, change the path to Bx and use Escape. Undo and redo.

![Escape over the timeline](S02.gif)

**Result** Pass. Frame three stayed selected. Undo removed just that frame and Redo returned to 24 ticks. Both manifests stayed unchanged.

## Code and packages

Static trace from [workspace input](../../../../internal/smsengine/gui/editor/workspace.go), [dialog dispatch](../../../../internal/smsengine/gui/editor/shell/dialog.go) and the [control owner](../../../../internal/smsengine/gui/editor/workspace.go). The recordings show the visible outcomes. The [workspace](../../../../internal/smsengine/gui/editor/assets.go) owns opening and saving. [History](../../../../internal/smsengine/gui/editor/history.go) handles later Undo and Redo.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant S as Shell
    participant U as Shared UI
    participant I as Interaction
    W->>S: UpdateDialog with FolderDialog
    S->>U: Dialog.Action
    alt Cancel or Escape
     S-->>W: NoDialog
     W->>I: Guard pointer dismissal
     Note over W,S: No call to Open or save
    else Text input
     S->>U: EditTextInput keeps path local
    end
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
| R01 | Code | Keep modal dismissal ahead of canvas input in dispatch. | Workspace | Implemented | [Implementation](../../../../internal/smsengine/gui/editor/workspace.go) and [`TestFolderCancelPreservesDrawingHistory`](../../../../internal/smsengine/gui/editor/file_browser_test.go). |
| R02 | Workflow | Leave Bx uncommitted and return directly to A. | Shell | Implemented | [S01](S01.gif) and [S02](S02.gif). |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks only. No unaided artist observation or reviewer approval recorded for this control.
