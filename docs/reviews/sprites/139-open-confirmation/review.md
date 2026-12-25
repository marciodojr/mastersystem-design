# M139 · Open confirmation

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted retest.

## Process

Check the destination and recover from a broken manifest. Use the [dirty route](../139-replacement-cancel/review.md) to check the discard guard.

## Starting point

Base `17dd65db` with the local [project browser changes](../139-browser-cancel/review.md). Use disposable Pickup Room A and Second Room A/B with a private library and the built-in picker. Start with Gold coin (tile 1 at 0, 0) or Coin spin (Gold coin and Coin edge at eight ticks each). Only a released move or confirmed frame edit should enter history.

## Control

Open in the path dialog or Enter. Compare the browser’s Open folder button.

## Expected behavior

Reject blank input before discard, show an editable error on failure and protect the next view from repeats.

## Validation method

Compare the [Tiles control](../../tiles/114-open-confirmation/review.md) at 848 × 620 and 1160 × 820. Use the [shared recovery checks](../139-inventory/recovery.md) for the disk comparisons, branch after Undo and alternate exit route. The recordings show paced Linux Xvfb window states with a pointer ring.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The shared dialog uses the same Open target and Enter binding. The next confirmation moves down one button height plus padding. |
| Use and usability | Pass | S01–S02. A malformed manifest leaves its read error below the path. The corrected project opens in Tiles. |
| Undo | Pass | The error keeps A. A successful open clears the old undo stack. See [replacement failure test](../../../../internal/smsengine/gui/editor/project_history_test.go). |
| Redo | Pass | Failed replacement preserves Redo. Success clears both stacks. See [replacement failure test](../../../../internal/smsengine/gui/editor/project_history_test.go). |
| Save | Pass | [Replacement S01–S02](../139-replacement-discard-changes/review.md) verifies failed writes and retry. Only explicit Save persists the move or append. |
| Discard changes | Pass | [Replacement S01–S02](../139-replacement-discard-changes/review.md) checks A after replacement. [Close S01–S02](../139-close-discard-changes/review.md) checks that quitting retains the same saved data. |
| Runtime calls | Pass | S01–S02 and [`TestOpenConfirmationRejectsBlankBeforeDiscard`](../../../../internal/smsengine/gui/editor/file_browser_test.go) check the route below. |
| Package imports | Pass | Direct edges verified with `go list`. Storage and history stay display-free. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | A malformed manifest leaves its read error below the path. The corrected project opens in Tiles. |
| Repeated work | Blank input makes zero open calls. The repeat filter starts when the dialog changes, after loading. A later click can still paint. |
| Undo unit | The error keeps A. A successful open clears the old undo stack. |
| Repeated activation | S01 tests the repeat and a later stroke. The dispatch test covers all six overlapping targets. |
| Cancellation and focus | Keep the failed destination editable and require a fresh action to discard. See S01–S02 and [recovery checks](../139-inventory/recovery.md). |

## Scenarios

### S01 — Retry Open by pointer at 848 × 620

**Steps** From clean Gold coin browse B and enter its path. Temporarily replace the disposable B manifest with an opening brace. Click Open, restore B and double-click Open near its left edge. Pause and click there once more.

![Retry Open by pointer](S01.gif)

**Result** Pass. The read error retained A and the editable destination. Second Room opened clean. Only the later independent click painted a pixel. Neither manifest changed.

### S02 — Retry with Enter at 1160 × 820

**Steps** Start on clean Coin spin and use Enter for both attempts with the same malformed and repaired B.

![Retry with Enter](S02.gif)

**Result** Pass. The error stayed visible in the field until retry. The second Enter opened Second Room in Tiles with a clean status.

### S03 — Earlier desktop baseline at 848 × 620

**Steps** Before the fix, double-click Open over the incoming Tiles canvas, then click again after a pause.

![Earlier desktop baseline](S03.gif)

**Result** Pass for this sample. The desktop showed clean B before the independent click. The controlled dispatch test below exposed the problem reliably at both sizes. This capture predates S01.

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
    W->>S: UpdateDialog on Open or Enter
    S->>S: ConfirmFolder
    alt Blank
     S-->>W: Keep FolderDialog with error
    else Unsaved A
     S-->>W: Show shifted ReplaceDialog
    else Clean A
     S->>W: Open callback
     W->>P: Open and ReadConfig
     alt Load failed
      S->>I: Refocus path with error
     else Ready
      W->>H: Reset for B
      W->>I: Start repeat guard after click
     end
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
| R01 | Code | Start repeat protection after a successful transition so loading time cannot consume the interval. | Workspace | Implemented | [Implementation](../../../../internal/smsengine/gui/editor/workspace.go) and [`TestOpenConfirmationRejectsBlankBeforeDiscard`](../../../../internal/smsengine/gui/editor/file_browser_test.go). |
| R02 | Workflow | Keep the failed destination editable and require a fresh action to discard. | Shell | Implemented | [S01](S01.gif) and [S02](S02.gif). |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks only. No unaided artist observation or reviewer approval recorded for this control.
