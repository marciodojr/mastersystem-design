# M114 · Replacement Cancel

[Checklist](../../../milestones/tiles-control-checklist.md#m114) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All seven checks passed

## Process

Begin opening B, then back out when asked to discard a drawing in A. Check where Cancel returns and whether the original edit can still be undone, redone and saved.

## Starting point

Build revision `3adb58a` plus the reviewed folder and text input changes with `go build -o /tmp/smsengine ./cmd/smsengine`. On Linux Xvfb use a fresh home and empty library per run. Copy the manifest and cmd tree from romkit/examples/gotiles to A and gopickuproom to A/B. Hide Zenity from the app PATH. Run `/tmp/smsengine project open --library-dir LIB A`. Start in Tiles with clean history, Pencil and ink 1. Zoom the gem and paint (2,0).

## Control

**Cancel** on **Open folder and discard changes?** (ReplaceDialog). Click the left button or press Escape. The earlier folder dialog has its own Cancel.

## Expected behavior

After Enter path, restore the typed B path and focus. A second cancellation returns to the drawing. After choosing B from the folder browser, return directly to A. Neither route should add a stroke, open B or save. One Undo removes the stroke and Redo restores it. Only a separate discard decision should lose the edit.

## Validation method

- S01 at 1160 × 820. Type the B path, click Open, hover and click Cancel, edit the restored path and escape. Undo, redo, save and reopen A. Expect only index 2 to change.
- S02 at 848 × 620. Use Enter and Escape, check the restored path and return to A. Undo and redo, then switch to B with explicit discard. Reopen A unchanged.
- S03 at 1160 × 820. Choose B from the built-in browser. Double-click Cancel over the gem, pause, undo once and save. Expect clean A.
- Record paced X11 frames with pointer rings and manifest snapshots. Compare A, B, source trees and the library against the fixtures.
- Run `EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor -run 'ReplacementCancel|Folder|DispatchDialogInput|SheetSearchAndPaintShareHistory|TilesSaveFailureRetry|WorkspaceTileSessionLifetime'`. The [origin regression](../../../../internal/smsengine/gui/editor/file_browser_test.go#L427) tests both sizes and both input routes with a fail-on-call Open callback and real tile edits. Recordings use real projects.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S06 and S07 verify the corrected behavior on both routes. S05 records the original failure. |
| Undo | Pass | S01 and S02 undo the original stroke in one step after leaving the field. |
| Redo | Pass | Both restore the stroke before Save or a new replacement attempt. |
| Save | Pass | S01 reopens A with only index 2 changed. [Retry test](../../../../internal/smsengine/gui/editor/project_history_test.go#L339) covers failure separately. |
| Discard changes | Pass | S02 keeps the drawing on cancellation. Only deliberate discard on a later attempt opens B. |
| Runtime calls | Pass | The origin test sees no Open callback on cancellation. |
| Package imports | Pass | Direct edges checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01 frames 9–11 show “Close without applying changes”, the restored B path and Backspace removing its last letter. |
| Repeated work | No load or save on Cancel. The next Open request rechecks unsaved changes. |
| Undo unit | Path editing adds no drawing entry. [Shared history test](../../../../internal/smsengine/gui/editor/sheet_test.go#L249) covers interleaved search and painting and branching. |
| Repeated activation | S03 uses two 120 ms presses with a 110 ms gap. The GIF shows sampled states, not real-time playback. |
| Cancellation and focus | S01 verifies the caret at the end. S02 uses Escape twice, then project shortcuts. The origin regression checks both inputs on both paths. |

## Scenarios

### S01 — Edit the restored path at 1160 × 820

**Steps** Paint, append /B, click Open and cancel replacement. Press Backspace without clicking the field. Escape to A, undo, redo, save and reopen.

![Cancel returns to an editable path and preserves the original stroke](S01.gif)

**Result** Pass. Backspace removed B. The original stroke was still unsaved. Save changed only index 2 from ink 4 to 1.

### S02 — Cancel by keyboard at 848 × 620

**Steps** Paint, type the destination, press Enter, then Escape twice. Undo and redo. Enter the destination again and deliberately accept discard. Reopen A.

![Escape restores the path before returning to the drawing and later switching to B](S02.gif)

**Result** Pass. The first Escape kept the destination and the second restored Tiles. A reopened with the original manifest.

### S03 — Double-click after browsing at 1160 × 820

**Steps** Paint (2,0), browse into B, choose Open folder and double-click Cancel over (4,7). Pause, undo once, save and reopen A. Expect no edits left.

![Browser replacement question followed by double-click, undo and save](S03.gif)

**Result** Pass on this run. The picker route returned directly to A. Frame 10 shows a clean gem after Undo. A stayed unchanged on disk. The recording cannot confirm whether the editor sampled both presses.

### S04 — Retry setup at 1160 × 820

**Steps** Restart A and zoom over the gem before repeating S03.

![Setup stopped after zooming away from the gem](S04.gif)

**Result** Partial. The capture script used the compact window’s zoom coordinates. It stopped before painting or opening a dialog because the gem had moved out of view. S05 corrects the coordinates.

### S05 — Repeat the browser double-click at 1160 × 820

**Steps** Run S03 in isolation with two 140 ms presses separated by 110 ms. Undo once and save. Expect the original clean project.

![Isolated browser cancellation and one Undo before saving](S05.gif)

**Result** Fail. Frame 9 shows an extra white pixel at (4,7) under the pointer. Frame 10 shows Undo removing it while the original (2,0) stroke remains. Save then persisted index 2 instead of leaving A clean. The problem was intermittent across the two runs. B’s manifest, both source trees and the isolated library stayed unchanged.

### S06 — Return to a typed path at 848 × 620

**Steps** Paint, type B, click Open and hover Cancel. Double-click Cancel, press Backspace, escape, undo, redo, save and reopen A.

![Folder path hint, focused destination and preserved drawing](S06.gif)

**Result** Pass. Frame 9 shows the path hint. Backspace removed only B. The saved project contained only the original edit at index 2.

### S07 — Return directly to Tiles at 1160 × 820

**Steps** Repeat S03 with the revised build. Hover Cancel, double-click over the gem, undo once, save and reopen.

![Project hint and clean gem after one Undo](S07.gif)

**Result** Pass. Frame 8 shows the project hint. One Undo removed the original stroke and A stayed byte-identical to the fixture. Both Linux Xvfb runs preserved B, source trees and the library.

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go#L150) now uses the same [DismissClick](../../../../internal/frontend/interaction/click.go) for both Cancel buttons. A second press within four pixels and less than 400 ms is consumed through release. Moving farther allows immediate drawing. The [regression](../../../../internal/smsengine/gui/editor/file_browser_test.go#L384) exercises both sizes. The [shell](../../../../internal/smsengine/gui/editor/shell/dialog.go#L112) uses the same origin flag for the tooltip and return route.

[Browser selection](../../../../internal/smsengine/gui/editor/workspace_dialog.go#L74) and typed Open converge in [ConfirmFolder](../../../../internal/smsengine/gui/editor/shell/dialog.go#L62). The shell records whether it was called from FolderDialog. [Dispatch](../../../../internal/smsengine/gui/editor/workspace.go#L142) claims the current pointer press. [Dialog.Action](../../../../internal/frontend/ui/dialog.go#L48) maps Escape and Cancel to the same action. [UpdateDialog](../../../../internal/smsengine/gui/editor/shell/dialog.go#L35) restores the field with [Focus](../../../../internal/frontend/interaction/text_input.go#L20) or closes the modal.

This trace follows source and dispatch tests. The GIFs show outcomes, not instrumented calls. [History](../../../../internal/smsengine/gui/editor/history.go#L44), [Save](../../../../internal/smsengine/gui/editor/assets.go#L149) and [opening B](../../../../internal/smsengine/gui/editor/assets.go#L24) require separate inputs.

```mermaid
sequenceDiagram
    participant E as Editor
    participant S as Shell
    participant U as UI
    participant H as History
    participant P as Project
    E->>S: ConfirmFolder with pending edits
    S->>S: Remember origin and ask about discard
    E->>S: UpdateDialog
    S->>U: Resolve Cancel or Escape
    U-->>S: DialogCancel
    alt Typed path
        S->>S: Restore folder dialog and focus path
        E->>S: Separate Escape
    else Picked folder
        S->>S: Close replacement question
    end
    S-->>E: Resume A without Open or Save
    E->>H: Undo and redo on request
    alt Explicit Save
        E->>P: Write A
    else Later explicit discard
        S->>E: Open callback
        E->>P: Load B
        E->>H: Reset on successful switch
    end
```

Selected direct imports verified with `go list -json ./internal/smsengine/gui/editor{,/shell} ./internal/frontend/ui`. The editor supplies the Open callback. The shell has no direct project import.

```mermaid
flowchart LR
    E[gui/editor] --> S[editor/shell]
    E --> P[editor/project]
    E --> H[smsengine/history]
    E --> I[frontend/interaction]
    S --> U[frontend/ui]
    S --> I
    U --> I
```
## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Reuse DismissClick for Replacement Cancel when the picker route exposes the canvas. Test a second click at the same location and an immediate moved click at both sizes. | editor | Implemented | [Shared filter](../../../../internal/smsengine/gui/editor/workspace.go#L150) and [regression](../../../../internal/smsengine/gui/editor/file_browser_test.go#L384). See S07. |
| R02 | Workflow | Treat a double-click as one cancellation. Preserve the typed path on the manual route and return to the untouched drawing on the picker route. | Tiles workspace | Implemented | S06 preserves the path and S07 returns directly to the drawing. |
| R03 | Workflow | Use “Return to the folder path and keep unsaved edits (Esc)” for typed paths and “Return to the current project and keep unsaved edits (Esc)” for the picker. | editor/shell | Implemented | [Hint selection](../../../../internal/smsengine/gui/editor/shell/dialog.go#L112) verified in S06 and S07. |

## File review

Check the revised return paths and tooltip wording in S06 and S07.

**Reviewer notes**

Everything looks fine.

**Feedback log**

**F01 · Chat · S05 · R01–R03**

> let's reuse and contnue

Reused the [Folder Cancel protection](../../../../internal/smsengine/gui/editor/workspace.go#L150). Applied the proposed context-specific hints with the existing project hint for the picker. See [typed path](S06.gif) and [picker](S07.gif).

**F02 · Chat approval · S06 and S07 · R01–R03**

> approved let's continue

Approved the shared double-click handling and both return hints. No open suggestions.
