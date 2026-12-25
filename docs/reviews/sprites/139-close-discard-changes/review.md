# M139 · Close Discard changes

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass in scripted checks.

## Process

Quit without saving the last change and check the project after restart.

## Starting point

Base `17dd65db` with the local [project browser changes](../139-browser-cancel/review.md). Use disposable Pickup Room A and Second Room A/B with a private library and the built-in picker. Start with Gold coin (tile 1 at 0, 0) or Coin spin (Gold coin and Coin edge at eight ticks each). Only a released move or confirmed frame edit should enter history.

## Control

Discard changes or Enter on the shared close question. Compare replacement discard.

## Expected behavior

Exit without writing either project. Restart on the saved part and sequence with no unsaved history.

## Validation method

Compare the [Tiles control](../../tiles/114-close-discard-changes/review.md) at 848 × 620 and 1160 × 820. Use the [shared recovery checks](../139-inventory/recovery.md) for the disk comparisons, branch after Undo and alternate exit route. The recordings show paced Linux Xvfb window states with a pointer ring.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The same confirmation geometry and exit hint as Tiles distinguish quitting from opening another folder. Enter and the button both exit. |
| Use and usability | Pass | S01–S02. The window closes. Restart shows the saved pose or animation with no pending step. |
| Undo | Pass | Undo is unavailable after restart. The earlier move and timing change cannot cross sessions. See [Close cancellation](../139-close-cancel/review.md). |
| Redo | Pass | The restarted project has fresh history. Before quitting the frame append replaced the undone duration. See [Close cancellation](../139-close-cancel/review.md). |
| Save | Pass | [Replacement S01–S02](../139-replacement-discard-changes/review.md) verifies failed writes and retry. Only explicit Save persists the move or append. |
| Discard changes | Pass | [Replacement S01–S02](../139-replacement-discard-changes/review.md) checks A after replacement. S01–S02 check that quitting retains the same saved data. |
| Runtime calls | Pass | S01–S02 and [`TestCloseDiscardChangesExitsWithoutSaving`](../../../../internal/smsengine/gui/editor/import_discard_test.go) check the route below. |
| Package imports | Pass | Direct edges verified with `go list`. Storage and history stay display-free. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The window closes. Restart shows the saved pose or animation with no pending step. |
| Repeated work | Termination ends the input loop. The clean restart closes directly. The persisted manifests are byte-identical after each exit. |
| Undo unit | Undo is unavailable after restart. The earlier move and timing change cannot cross sessions. |
| Repeated activation | S01–S02 verify a single process exit followed by a clean restart and a second clean exit. |
| Cancellation and focus | Keep Discard changes explicit and restore the last save on restart. See S01–S02 and [recovery checks](../139-inventory/recovery.md). |

## Scenarios

### S01 — Discard a second move at 848 × 620

**Steps** Save at X = 8, move to 16, request close and click Discard changes. Wait for exit, restart A, try Undo and close again.

![Discard a second move](S01.gif)

**Result** Pass. The process exited cleanly. Gold coin reopened at (8, 0). Undo could not recover 16. A and B still matched the bytes recorded at Save.

### S02 — Discard a timing change at 1160 × 820

**Steps** Undo the first-frame duration and append a third frame instead. Save, change frame three to 12 ticks and confirm. Close and press Enter. Wait for exit, relaunch A, try Undo and close.

![Discard a timing change](S02.gif)

**Result** Pass. Restart restored three eight-tick frames and a clean history. The 28-tick version was absent. The saved bytes of A and original bytes of B matched after both exits.

## Code and packages

Static trace from [workspace input](../../../../internal/smsengine/gui/editor/workspace.go), [dialog dispatch](../../../../internal/smsengine/gui/editor/shell/dialog.go) and the [control owner](../../../../internal/smsengine/gui/editor/shell/dialog.go). The recordings show the visible outcomes. The [workspace](../../../../internal/smsengine/gui/editor/assets.go) owns opening and saving. [History](../../../../internal/smsengine/gui/editor/history.go) handles later Undo and Redo.

```mermaid
sequenceDiagram
    participant Host as Desktop
    participant W as Workspace
    participant S as Shell
    participant U as Shared UI
    participant P as Project
    participant H as History
    W->>S: UpdateDialog with CloseDialog
    S->>U: Dialog.Action
    alt Confirm
     S-->>W: ebiten.Termination
     W-->>Host: Exit without saving
     Host->>W: Relaunch A
     W->>P: Open and ReadConfig
     W->>H: Reset
    else Escape
     S-->>W: Resume A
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
    W --> P["editor/project"]
    P --> A["romkit/actor"]
    H --> A
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Return the termination signal without calling project storage. | Workspace | Implemented | [Implementation](../../../../internal/smsengine/gui/editor/shell/dialog.go) and [`TestCloseDiscardChangesExitsWithoutSaving`](../../../../internal/smsengine/gui/editor/import_discard_test.go). |
| R02 | Workflow | Keep Discard changes explicit and restore the last save on restart. | Shell | Implemented | [S01](S01.gif) and [S02](S02.gif). |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks only. No unaided artist observation or reviewer approval recorded for this control.
