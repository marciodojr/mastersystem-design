# M114 · Close Cancel

[Checklist](../../../milestones/tiles-control-checklist.md#m114) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All seven checks passed

## Process

Start closing a project with an unsaved stroke, change your mind, and continue editing. Verify that Cancel neither discards the stroke nor adds an unintended edit.

## Starting point

Revision `3adb58a` with the reviewed folder, text input and draft confirmation changes. Build with `go build -o /tmp/smsengine ./cmd/smsengine`. Copy the manifest and cmd tree from romkit/examples/gotiles to A. Use a fresh home and empty library per Linux Xvfb run. Launch `/tmp/smsengine project open --library-dir LIB A`. Start clean in Tiles with Pencil, ink 1 and the gem. Zoom and paint (2,0).

## Control

**Cancel** on the left of **Close and discard changes?** after a window close request. Click or press Escape. This review targets the project prompt. The [Window close review](../114-window-close/review.md) covers artwork drafts.

## Expected behavior

Return to the active sheet, same zoom and tool, with the stroke still dirty and no disk write. A double-click must not paint through the dialog. One Undo removes the pending stroke. Redo restores it. Continue drawing, save and reopen. A later explicit discard should remove only edits made since Save.

## Validation method

- S01 at 1160 × 820. Send WM_DELETE_WINDOW, hover Cancel over (4,7), double-click, pause, undo and redo. Paint (7,7) and save. Add (0,7), close, confirm discard and restart. Expect only indexes 2 and 63 changed.
- S02 at 848 × 620. Cancel with Escape. Undo and redo the stroke, undo again and paint (7,7). Try Redo, save, close cleanly and reopen. Expect only index 63 changed.
- Use paced X11 screenshots with pointer rings, per-frame manifest snapshots and exit codes. Compare source trees and library. The native title bar is outside this virtual display test.
- Run `EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor ./internal/frontend/interaction -run 'CloseCancel|FolderCancelDoubleClick|CloseWithProjectAndImport|TilesSaveFailureRetry|SheetSearchAndPaintShareHistory|DismissClick'`. Tests use synthetic inputs with real temporary projects. Both recordings use the desktop app and actual close events.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 click and S02 Escape both return to the active drawing. S03 and S04 verify the revised Cancel hint. |
| Undo | Pass | S01 frame 7 and S02 frame 6 remove the original stroke in one step. |
| Redo | Pass | Both restore the stroke. S02 frames 8–10 verify a new stroke clears the old redo branch. |
| Save | Pass | S01 first changes disk at frame 10 and S02 at frame 11. Both reopened at their exact saved versions. [Save failure and retry](../../../../internal/smsengine/gui/editor/project_history_test.go#L339) also passed. |
| Discard changes | Pass | S01 cancels once, saves two edits and explicitly drops just the third on a later close. |
| Runtime calls | Pass | Desktop outcomes and the history regression agree with the source trace. |
| Package imports | Pass | Verified selected direct imports with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01 frame 5 records the original hint. S03 and S04 frame 4 show the revised hint before returning to the drawing. |
| Repeated work | No disk changes on dismissal. A later close checks the new pending edit in S01. |
| Undo unit | Cancel adds no entry. [Search and paint tests](../../../../internal/smsengine/gui/editor/sheet_test.go#L249) cover both orders in the shared history. |
| Repeated activation | S01 used two 140 ms presses separated by 110 ms at (438,475). No extra pixel appeared. The GIF shows sampled states. |
| Cancellation and focus | S02 immediately accepts Ctrl+Z after Escape. The [history regression](../../../../internal/smsengine/gui/editor/project_history_test.go#L475) verifies a pre-existing redo entry survives both routes. |

## Scenarios

### S01 — Double-click over the gem at 1160 × 820

**Steps** Paint (2,0), request close and double-click Cancel. Undo and redo, add (7,7) and save. Paint (0,7), close again, confirm with Enter and reopen.

![Double-click resumes editing without painting through the dialog, then deliberate discard](S01.gif)

**Result** Pass. One Undo restored the clean gem. The saved and reopened file changed only indexes 2 and 63 to ink 1. Neither the double-click location nor the last unsaved corner changed on disk.

### S02 — Escape and start a new history branch at 848 × 620

**Steps** Paint (2,0), request close and press Escape. Undo, redo and undo again. Paint (7,7), try Redo, save, close and restart.

![Escape returns to Tiles and a new stroke replaces the undone edit](S02.gif)

**Result** Pass. Only index 63 changed from ink 0 to 1. Both runs exited with status 0. Source trees and isolated libraries stayed unchanged.

### S03 — Revised tooltip and click at 1160 × 820

**Steps** On the revised build, paint at the default zoom, request close, hover Cancel, then click it. Undo, redo, undo again and close.

![Full keep-edits hint followed by mouse cancellation and history checks](S03.gif)

**Result** Pass. The whole hint fit below Cancel. The stroke remained editable. After the final Undo the window closed cleanly and A stayed byte-identical.

### S04 — Revised tooltip and Escape at 848 × 620

**Steps** Repeat S03 at compact size and use Escape while hovering Cancel. Check the same history sequence and clean exit.

![Compact keep-edits hint followed by keyboard cancellation and history checks](S04.gif)

**Result** Pass. The hint and Esc shortcut fit in the window. Escape returned to the unsaved drawing. Undo and Redo worked and the manifest stayed unchanged.

## Code and packages

The [close request](../../../../internal/smsengine/gui/editor/workspace.go#L120) checks unsaved work before [showing the dialog](../../../../internal/smsengine/gui/editor/workspace_dialog.go#L16). [Dispatch](../../../../internal/smsengine/gui/editor/workspace.go#L156) gives the prompt priority. [Dialog.Action](../../../../internal/frontend/ui/dialog.go#L48) maps Escape and the left button to DialogCancel. [UpdateDialog](../../../../internal/smsengine/gui/editor/shell/dialog.go#L44) clears the dialog and returns. The [shared filter](../../../../internal/frontend/interaction/click.go) consumes the second press through release. No save, history reset or shutdown occurs on this path.

The recordings show outcomes. This source trace separates dismissal from later [Undo or Redo](../../../../internal/smsengine/gui/editor/history.go#L44) and [Save](../../../../internal/smsengine/gui/editor/assets.go#L149).

```mermaid
sequenceDiagram
    participant E as Editor
    participant S as Shell
    participant U as UI
    participant H as History
    participant P as Project
    E->>S: Show CloseDialog for dirty drawing
    E->>S: Dispatch click or Escape
    S->>U: Resolve dialog action
    U-->>S: DialogCancel
    S-->>E: Resume sheet with NoDialog
    opt Nearby second click
        E->>E: Filter through release
    end
    Note over E,H: Cancel ends here with history intact
    E->>H: Undo and redo on request
    E->>H: Record new stroke
    E->>P: Save on request
    opt Later close with a new edit
        E->>S: Show new confirmation
        S-->>E: Terminate on explicit discard
    end
```

Selected direct imports verified with `go list -json ./internal/smsengine/gui/editor{,/shell} ./internal/frontend/ui`. The shell resolves the action and the editor owns project history and storage.

```mermaid
flowchart LR
    E[gui/editor] --> S[editor/shell]
    E --> H[smsengine/history]
    E --> P[editor/project]
    E --> I[frontend/interaction]
    S --> U[frontend/ui]
    S --> I
    U --> I
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep dismissal in the shared dialog handler and cover both the redo stack and the double-click guard. | editor | Implemented | [History regression](../../../../internal/smsengine/gui/editor/project_history_test.go#L475) and [double-click regression](../../../../internal/smsengine/gui/editor/file_browser_test.go#L384) passed alongside S01 and S02. |
| R02 | Workflow | Reuse “Return to the current project and keep unsaved edits (Esc)” from Folder Cancel for this project close prompt. | editor/shell | Implemented | [Shared folder hint](../../../../internal/smsengine/gui/editor/shell/dialog.go#L114) verified in S03 and S04 frame 4. |

## File review

Check the new hint in frame 4 of S03 and S04.

**Reviewer notes**

**Feedback log**

**F01 · Chat · S01 · R02**

> yes, let's implement that

Reused the [Folder Cancel hint](../../../../internal/smsengine/gui/editor/shell/dialog.go#L114) on the project close prompt. See [click](S03.gif) and [Escape](S04.gif).

**F02 · Chat approval · S03 and S04 · R02**

> approved, let's continue

Approved the shared tooltip. Both suggestions are implemented.
