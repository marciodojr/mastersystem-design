# M139 · Replacement Discard changes

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted retest.

## Process

Switch to B and check which version of A survives.

## Starting point

Base `17dd65db` with the local [project browser changes](../139-browser-cancel/review.md). Use disposable Pickup Room A and Second Room A/B with a private library and the built-in picker. Start with Gold coin (tile 1 at 0, 0) or Coin spin (Gold coin and Coin edge at eight ticks each). Only a released move or confirmed frame edit should enter history.

## Control

Discard changes or Enter in the replacement question. Compare Open on a clean project.

## Expected behavior

Commit replacement only after successful loading. Reset history for B and preserve the last save of A.

## Validation method

Compare the [Tiles control](../../tiles/114-replacement-discard-changes/review.md) at 848 × 620 and 1160 × 820. Use the [shared recovery checks](../139-inventory/recovery.md) for the disk comparisons, branch after Undo and alternate exit route. The recordings show paced Linux Xvfb window states with a pointer ring.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The same destructive caption, destination label and hover hint cover typed and picked paths. A fresh confirmation is required. |
| Use and usability | Pass | S01–S02. The name changes to Second Room and Tiles opens clean. Restarting A recovers the saved selection data. |
| Undo | Pass | Undo reverses X = 16 in S01 and the 12-tick duration in S02 before branching. B inherits neither. See S01–S02. |
| Redo | Pass | New moves and appends retire the old redo. Reopening A starts fresh. See S01–S02. |
| Save | Pass | S01–S02 verify failed writes and retry. Only explicit Save persists the move or append. |
| Discard changes | Pass | S01–S02 check A after replacement. [Close S01–S02](../139-close-discard-changes/review.md) checks that quitting retains the same saved data. |
| Runtime calls | Pass | S01–S02 and [`TestReplacementDiscardCommitsOnlyAfterOpen`](../../../../internal/smsengine/gui/editor/project_history_test.go) check the route below. |
| Package imports | Pass | Direct edges verified with `go list`. Storage and history stay display-free. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The name changes to Second Room and Tiles opens clean. Restarting A recovers the saved selection data. |
| Repeated work | Rapid confirmation must leave B clean. The dispatch test repeats at the first pixel inside Confirm and then checks an independent stroke. |
| Undo unit | Undo reverses X = 16 in S01 and the 12-tick duration in S02 before branching. B inherits neither. |
| Repeated activation | S01–S02 double-click Discard changes, then try Undo on B. |
| Cancellation and focus | Show the destination and retain A on a failed replacement. See S01–S02 and [recovery checks](../139-inventory/recovery.md). |

## Scenarios

### S01 — Keep only the saved position at 848 × 620

**Steps** Deny directory writes on A, try Save, restore access and retry. Restart A at X = 8. Move to 16, undo, move to zero and try Redo. Pick B and double-click Discard changes. Try Undo in B and restart A.

![Keep only the saved position](S01.gif)

**Result** Pass. Permission denial left A dirty. Retry persisted tile 1 at (8, 0). A new move removed the old redo. B opened clean with no inherited move. A restarted at eight. The capture resumed after correcting the harness to accept explicit y = 0 in the saved file.

### S02 — Keep only the saved frames at 1160 × 820

**Steps** Repeat the denied save and retry with frame three. Change its duration to 12, undo, append frame four and try Redo. Use the path dialog and double-click Discard changes. Try Undo in B and restart A.

![Keep only the saved frames](S02.gif)

**Result** Pass. The branch retained four eight-tick frames. B opened clean. A reloaded Gold coin, Coin edge and Gold coin at eight ticks each. Neither the fourth frame nor the abandoned duration survived.

## Code and packages

Static trace from [workspace input](../../../../internal/smsengine/gui/editor/workspace.go), [dialog dispatch](../../../../internal/smsengine/gui/editor/shell/dialog.go) and the [control owner](../../../../internal/smsengine/gui/editor/workspace.go). The recordings show the visible outcomes. The [workspace](../../../../internal/smsengine/gui/editor/assets.go) owns opening and saving. [History](../../../../internal/smsengine/gui/editor/history.go) handles later Undo and Redo.

Before the fix, [`TestProjectConfirmationDoubleClickKeepsNewProjectClean`](../../../../internal/smsengine/gui/editor/file_browser_test.go) painted through Open and both replacement routes at both sizes. All six cases now keep B clean on the repeat and allow the next independent stroke. [Replacement failure](../../../../internal/smsengine/gui/editor/project_history_test.go) separately checks that a bad B preserves both history directions.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant S as Shell
    participant I as Interaction
    participant P as Project
    participant H as History
    W->>S: Discard changes in ReplaceDialog
    S->>W: Open callback
    W->>P: Open and ReadConfig
    alt Invalid destination
     S->>I: Refocus path with error
     Note over W,H: Retain A and history
    else Ready
     W->>W: Install prepared views
     W->>H: Reset for B
     W->>I: Guard the repeated click
    end
    Note over W,P: No SaveConfig for A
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
| R01 | Code | Keep the old views until loading succeeds and guard the newly exposed canvas. | Workspace | Implemented | [Implementation](../../../../internal/smsengine/gui/editor/workspace.go) and [`TestReplacementDiscardCommitsOnlyAfterOpen`](../../../../internal/smsengine/gui/editor/project_history_test.go). |
| R02 | Workflow | Show the destination and retain A on a failed replacement. | Shell | Implemented | [S01](S01.gif) and [S02](S02.gif). |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks only. No unaided artist observation or reviewer approval recorded for this control.
