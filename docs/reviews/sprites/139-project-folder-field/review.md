# M139 · Project folder field

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted retest.

## Process

Correct a path with the keyboard and clipboard without editing the sprite.

## Starting point

Base `17dd65db` with the local [project browser changes](../139-browser-cancel/review.md). Use disposable Pickup Room A and Second Room A/B with a private library and the built-in picker. Start with Gold coin (tile 1 at 0, 0) or Coin spin (Gold coin and Coin edge at eight ticks each). Only a released move or confirmed frame edit should enter history.

## Control

Text input in Open folder. Compare the shared Tiles text selection and clipboard shortcuts.

## Expected behavior

Editing changes only the path. Keep modal ownership of undo, redo, navigation and save shortcuts.

## Validation method

Compare the [Tiles control](../../tiles/114-project-folder-field/review.md) at 848 × 620 and 1160 × 820. Use the [shared recovery checks](../139-inventory/recovery.md) for the disk comparisons, branch after Undo and alternate exit route. The recordings show paced Linux Xvfb window states with a pointer ring.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The shared text cursor, selection fill and caret match Tiles. The path modal consumes shortcuts before the project sees them. |
| Use and usability | Pass | S03–S04. Select All highlights the entire path. Paste replaces the highlight, including after switching windows. |
| Undo | Pass | S03–S04 reverse only the move or append after the field closes. See S03–S04. |
| Redo | Pass | S03–S04 restore X = 8 or frame three. Ctrl+Y inside the field never triggers this. See S03–S04. |
| Save | Pass | [Replacement S01–S02](../139-replacement-discard-changes/review.md) verifies failed writes and retry. Only explicit Save persists the move or append. |
| Discard changes | Pass | [Replacement S01–S02](../139-replacement-discard-changes/review.md) checks A after replacement. [Close S01–S02](../139-close-discard-changes/review.md) checks that quitting retains the same saved data. |
| Runtime calls | Pass | S03–S04 and [`TestProjectFolderClipboardShortcuts`](../../../../internal/smsengine/gui/editor/shell/clipboard_linux_test.go) check the route below. |
| Package imports | Pass | Direct edges verified with `go list`. Storage and history stay display-free. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Select All highlights the entire path. Paste replaces the highlight, including after switching windows. |
| Repeated work | One explicit paste reads one selection. Multiple lines are rejected as a unit. Shift+Insert and Ctrl+V use the same binding. |
| Undo unit | S03–S04 reverse only the move or append after the field closes. |
| Repeated activation | S03–S04 select, replace and paste after refocusing. Neither history shortcut edits the part or frame. |
| Cancellation and focus | Accept one folder per paste and retain the selection on a rejected paste. See S03–S04 and [recovery checks](../139-inventory/recovery.md). |

## Scenarios

### S01 — Handoff after a missed keystroke at 848 × 620

**Steps** Continue Enter path S01. Try to copy and replace the path, switch focus away and back, paste, cancel and use Undo and Redo.

![Handoff after a missed keystroke](S01.gif)

**Result** Partial. The first Escape had returned to D00, so the run did not start a fresh path to B. Paste did not restore a copied selection. Undo and Redo still moved the part.

### S02 — Clipboard shortcut without text at 1160 × 820

**Steps** From frame three open the path to B. Select all, copy, replace with x and try Ctrl+Z, Ctrl+Y and Ctrl+S. Refocus, select x and paste. Cancel and use history.

![Clipboard shortcut without text](S02.gif)

**Result** Fail. The shortcut reached the field without clipboard contents. The x stayed selected. History still removed and restored the appended frame.

### S03 — Copy and paste B at 848 × 620

**Steps** Move the part to X = 8. Repeat the selection, replacement and shortcut sequence in S02. Paste with Ctrl+V. Press Left and Delete, then cancel and use history.

![Copy and paste B](S03.gif)

**Result** Pass. The full path to B replaced x. Delete removed B. A single Undo returned X to zero and Redo restored eight. Neither file changed.

### S04 — Alternate paste after refocus at 1160 × 820

**Steps** Repeat S02, paste with Shift+Insert, remove the final B and press Escape. Undo and redo the append.

![Alternate paste after refocus](S04.gif)

**Result** Pass. The original path returned and accepted a local deletion. The timeline went from 24 to 16 ticks and back to 24. The project remained unsaved.

## Code and packages

Static trace from [workspace input](../../../../internal/smsengine/gui/editor/workspace.go), [dialog dispatch](../../../../internal/smsengine/gui/editor/shell/dialog.go) and the [control owner](../../../../internal/smsengine/gui/editor/shell/clipboard.go). The recordings show the visible outcomes. The [workspace](../../../../internal/smsengine/gui/editor/assets.go) owns opening and saving. [History](../../../../internal/smsengine/gui/editor/history.go) handles later Undo and Redo.

[Clipboard shortcuts](../../../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml) now reach the same window clipboard used by [Log](../../../../internal/smsengine/gui/editor/logs/text.go). [Field tests](../../../../internal/smsengine/gui/editor/shell/dialog_test.go) reject multiline text without clearing the selection. The Linux shortcut test uses isolated command substitutes. S03–S04 use actual X11 selections.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant S as Shell
    participant U as Shared UI
    participant I as Interaction
    W->>S: UpdateDialog calls editFolderPath
    alt Focused paste
     S->>S: readClipboard if input has no text
     alt Single path
      S->>U: EditTextInput
      U->>I: TextInput.Edit replaces selection
      I-->>S: Update Folder only
     else Read error or multiple paths
      S-->>W: Keep selection and show FolderError
     end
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
    W --> L["editor/logs"]
    L --> S
    S --> X["xgb/xproto"]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Share the window clipboard with Log and leave selection and insertion to the common text input. | Workspace | Implemented | [Implementation](../../../../internal/smsengine/gui/editor/shell/clipboard.go) and [`TestProjectFolderClipboardShortcuts`](../../../../internal/smsengine/gui/editor/shell/clipboard_linux_test.go). |
| R02 | Workflow | Accept one folder per paste and retain the selection on a rejected paste. | Shell | Implemented | [S03](S03.gif) and [S04](S04.gif). |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks only. No unaided artist observation or reviewer approval recorded for this control.
