# M139 · Window close

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass in scripted checks.

## Process

Leave clean work and check protection of unfinished or unsaved work.

## Starting point

Base `17dd65db` with the local [project browser changes](../139-browser-cancel/review.md). Use disposable Pickup Room A and Second Room A/B with a private library and the built-in picker. Start with Gold coin (tile 1 at 0, 0) or Coin spin (Gold coin and Coin edge at eight ticks each). Only a released move or confirmed frame edit should enter history.

## Control

Desktop close request routed to the shared workspace window. Compare the Tiles close guard.

## Expected behavior

Clean sessions exit immediately. A draft or committed edit prompts once and stays intact while waiting.

## Validation method

Compare the [Tiles control](../../tiles/114-window-close/review.md) at 848 × 620 and 1160 × 820. Use the [shared recovery checks](../139-inventory/recovery.md) for the disk comparisons, branch after Undo and alternate exit route. The recordings show paced Linux Xvfb window states with a pointer ring.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Desktop close has no in-app hit rectangle. The shared close question, button geometry and hints match Tiles for pending and committed changes. |
| Use and usability | Pass | S01–S02. Clean A exits. A pending field or released move leaves a visible question over A. |
| Undo | Pass | Requesting close leaves the edit available on Cancel. An unfinished field has no step yet. See [Close cancellation](../139-close-cancel/review.md). |
| Redo | Pass | After Cancel the original move or confirmed duration can be applied again. See [Close cancellation](../139-close-cancel/review.md). |
| Save | Pass | [Replacement S01–S02](../139-replacement-discard-changes/review.md) verifies failed writes and retry. Only explicit Save persists the move or append. |
| Discard changes | Pass | [Replacement S01–S02](../139-replacement-discard-changes/review.md) checks A after replacement. [Close S01–S02](../139-close-discard-changes/review.md) checks that quitting retains the same saved data. |
| Runtime calls | Pass | S01–S02 and [`TestSpritesTabResumesDraftWithoutCapturingOtherTabs`](../../../../internal/smsengine/gui/editor/actor_controls_test.go) check the route below. |
| Package imports | Pass | Direct edges verified with `go list`. Storage and history stay display-free. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Clean A exits. A pending field or released move leaves a visible question over A. |
| Repeated work | Two window requests leave one prompt. A second request never confirms it. Neither request invokes Save. |
| Undo unit | Requesting close leaves the edit available on Cancel. An unfinished field has no step yet. |
| Repeated activation | S01–S02 repeat the window request before deciding what to do. |
| Cancellation and focus | Protect an unfinished duration even before the timeline changes. See S01–S02 and [recovery checks](../139-inventory/recovery.md). |

## Scenarios

### S01 — Clean exit and dirty pose at 848 × 620

**Steps** Send a window close on clean Gold coin. Relaunch, move to X = 8, close twice and inspect both button hints.

![Clean exit and dirty pose](S01.gif)

**Result** Pass. The first process exited successfully without a question. The move produced one persistent question. No manifest changed. Continue in Close Cancel S01.

### S02 — Clean exit and pending duration at 1160 × 820

**Steps** Close clean Coin spin and relaunch. Type 12 for frame one without pressing Enter. Send two close requests.

![Clean exit and pending duration](S02.gif)

**Result** Pass. The clean process exited successfully. The field alone was enough to produce one question. The timeline still showed eight ticks on frame one. Continue in Close Cancel S02.

## Code and packages

Static trace from [workspace input](../../../../internal/smsengine/gui/editor/workspace.go), [dialog dispatch](../../../../internal/smsengine/gui/editor/shell/dialog.go) and the [control owner](../../../../internal/smsengine/gui/editor/workspace_dialog.go). The recordings show the visible outcomes. The [workspace](../../../../internal/smsengine/gui/editor/assets.go) owns opening and saving. [History](../../../../internal/smsengine/gui/editor/history.go) handles later Undo and Redo.

```mermaid
sequenceDiagram
    participant Host as Desktop
    participant W as Workspace
    participant S as Shell
    participant U as Shared UI
    W->>W: Update receives window close
    W->>W: requestClose checks hasUnsavedChanges
    alt Clean
     W-->>Host: ebiten.Termination
    else Field or project edit
     W->>S: showDialog sets CloseDialog
     S->>U: DrawDialog
     Note over W,S: Closing guard ignores repeated close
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
    W --> E["Ebitengine"]
    S --> E
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the draft-aware check in requestClose, separate from Save enablement. | Workspace | Implemented | [Implementation](../../../../internal/smsengine/gui/editor/workspace_dialog.go) and [`TestSpritesTabResumesDraftWithoutCapturingOtherTabs`](../../../../internal/smsengine/gui/editor/actor_controls_test.go). |
| R02 | Workflow | Protect an unfinished duration even before the timeline changes. | Shell | Implemented | [S01](S01.gif) and [S02](S02.gif). |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks only. No unaided artist observation or reviewer approval recorded for this control.
