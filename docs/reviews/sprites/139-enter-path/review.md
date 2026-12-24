# M139 · Enter path

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted retest.

## Process

Switch to typing from a nested folder and recover from a rejected path.

## Starting point

Base `17dd65db` with the local [project browser changes](../139-browser-cancel/review.md). Use disposable Pickup Room A and Second Room A/B with a private library and the built-in picker. Start with Gold coin (tile 1 at 0, 0) or Coin spin (Gold coin and Coin edge at eight ticks each). Only a released move or confirmed frame edit should enter history.

## Control

Built-in project browser footer, by click or Shift+Tab twice from Up and Enter or Space.

## Expected behavior

Seed the focused field with the displayed directory. Keep the project intact on error and allow correction.

## Validation method

Compare the [Tiles control](../../tiles/114-open-folder/review.md) at 848 × 620 and 1160 × 820. Use the [shared recovery checks](../139-inventory/recovery.md) for the disk comparisons, branch after Undo and alternate exit route. The recordings show paced Linux Xvfb window states with a pointer ring.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The 128 × 36 footer button follows the browser outline and hover conventions. It is specific to directory browsing. |
| Use and usability | Pass | S03–S04. The focused field shows the displayed D00, even with Inner listed. |
| Undo | Pass | Field dismissal leaves the original move or append as the next Undo. See [Field S03–S04](../139-project-folder-field/review.md). |
| Redo | Pass | The corrected path does not displace the redo of that edit. See [Field S03–S04](../139-project-folder-field/review.md). |
| Save | Pass | [Replacement S01–S02](../139-replacement-discard-changes/review.md) verifies failed writes and retry. Only explicit Save persists the move or append. |
| Discard changes | Pass | [Replacement S01–S02](../139-replacement-discard-changes/review.md) checks A after replacement. [Close S01–S02](../139-close-discard-changes/review.md) checks that quitting retains the same saved data. |
| Runtime calls | Pass | S03–S04 and [`TestBuiltInFolderPicker`](../../../../internal/smsengine/gui/editor/file_browser_test.go) check the route below. |
| Package imports | Pass | Direct edges verified with `go list`. Storage and history stay display-free. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The focused field shows the displayed D00, even with Inner listed. |
| Repeated work | The shared repeat filter absorbs the second click before the field can blur. Keyboard activation uses the same browser action. |
| Undo unit | Field dismissal leaves the original move or append as the next Undo. |
| Repeated activation | S03 keeps focus on the second click. S04 checks Space with the footer outlined. |
| Cancellation and focus | Keep the browsed directory editable immediately, including after a rapid click. See S03–S04 and [recovery checks](../139-inventory/recovery.md). |

## Scenarios

### S01 — Double-click from D00 at 848 × 620

**Steps** Move Gold coin to X = 8. Browse B/D00, double-click Enter path and type x. Clear the field and submit.

![Double-click from D00](S01.gif)

**Result** Fail. The second click blurred the field. Typing had no effect and Enter asked about replacing A with D00. Escape returned to the field.

### S02 — Keyboard entry at 1160 × 820

**Steps** Append Gold coin to Coin spin. Browse D00, press Shift+Tab twice and Space. Edit, copy the path, submit a blank, paste and cancel.

![Keyboard entry](S02.gif)

**Result** Partial. The outline and caret followed keyboard focus. The blank warning appeared but Ctrl+V left the field empty. Escape kept frame three.

### S03 — Correct a blank after a double-click at 848 × 620

**Steps** Repeat S01. Remove x, select and copy the path, clear it, press Enter, paste, submit again and escape twice.

![Correct a blank after a double-click](S03.gif)

**Result** Pass. The character appeared at the end of D00. The blank warning cleared on paste. The question named D00 and the part remained at (8, 0).

### S04 — Correct a blank from the keyboard at 1160 × 820

**Steps** Repeat S02. Submit the pasted directory, then cancel the question and the field.

![Correct a blank from the keyboard](S04.gif)

**Result** Pass. The typed suffix, warning, correction and destination were visible. The third eight-tick frame stayed selected. Neither manifest changed.

## Code and packages

Static trace from [workspace input](../../../../internal/smsengine/gui/editor/workspace.go), [dialog dispatch](../../../../internal/smsengine/gui/editor/shell/dialog.go) and the [control owner](../../../../internal/smsengine/gui/editor/file_browser.go). The recordings show the visible outcomes. The [workspace](../../../../internal/smsengine/gui/editor/assets.go) owns opening and saving. [History](../../../../internal/smsengine/gui/editor/history.go) handles later Undo and Redo.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant S as Shell
    participant U as Shared UI
    participant I as Interaction
    W->>W: browserTypePath
    W->>S: showDialog sets FolderDialog
    S->>I: FolderField.Focus at end of directory
    Note over W,I: DismissClick filters the repeated click
    S->>U: EditTextInput
    alt Blank on Enter
     S-->>W: Keep field and show error
    else Escape
     S-->>W: Resume A with its history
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
| R01 | Code | Guard the transfer to the new field in updateBrowser. | Workspace | Implemented | [Implementation](../../../../internal/smsengine/gui/editor/file_browser.go) and [`TestBuiltInFolderPicker`](../../../../internal/smsengine/gui/editor/file_browser_test.go). |
| R02 | Workflow | Keep the browsed directory editable immediately, including after a rapid click. | Shell | Implemented | [S03](S03.gif) and [S04](S04.gif). |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks only. No unaided artist observation or reviewer approval recorded for this control.
