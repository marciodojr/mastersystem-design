# M114 · Folder Cancel

[Checklist](../../../milestones/tiles-control-checklist.md#m114) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All seven checks passed

## Process

Paint a gem, start switching projects, then change your mind. Continue drawing in the original project without losing the stroke or accidentally applying the proposed path.

## Starting point

Revision `3adb58a` with the reviewed working-tree text and Open confirmation changes. Build with `go build -o /tmp/smsengine ./cmd/smsengine`. For each Linux Xvfb session copy the manifest and cmd tree from romkit/examples/gotiles to A and gopickuproom to A/B. Use a fresh home, an empty library and a PATH without Zenity. Launch `/tmp/smsengine project open --library-dir LIB A`. Begin with clean history, Tiles, Pencil and ink 1. Zoom in and paint (2,0).

## Control

**Open folder → Enter path → Cancel**, the left button of the typed folder dialog. Escape uses the same cancel action. The browser and replacement prompt are separate controls.

## Expected behavior

Cancel closes the modal immediately. The proposed path and any error should be gone on the next visit. Keep A active, dirty and unchanged on disk. One Undo removes the stroke and one Redo restores it. Only Save writes it. Discarding a later stroke should preserve the save point.

## Validation method

- S01 at 1160 × 820. Append /B, hover and click Cancel, undo, redo, save and reopen A. Expect only index 2 to change.
- S02 at 848 × 620. Clear the path, submit, escape from the error and check history. Revisit the dialog, check the default path and discard the stroke by opening B. Reopen A unchanged.
- S03 at 1160 × 820. Double-click Cancel over a painted sheet, pause and undo once. Check for a second paint entry or a changed save result.
- Use paced screenshots with pointer rings and compare manifest snapshots against the original and saved states. Keep the library and B unchanged.
- Run `EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor -run 'FolderCancel|DispatchDialogInput|SheetSearchAndPaintShareHistory|TilesSaveFailureRetry|WorkspaceTileSessionLifetime'`. The [Cancel regression](../../../../internal/smsengine/gui/editor/file_browser_test.go#L331) uses real drawing and history with a fail-on-call Open substitute at both sizes. The recordings use real folders.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 click and S02 Escape. S04 and S05 resolve S03. |
| Undo | Pass | A single Undo after normal cancellation removes the original stroke. |
| Redo | Pass | Redo reapplies that stroke before saving or deliberately discarding. |
| Save | Pass | S01 persists only index 2 and reopens A. [Retry coverage](../../../../internal/smsengine/gui/editor/project_history_test.go#L339) exercises failed Save separately. |
| Discard changes | Pass | S02 cancels the path first. Only a later explicit discard replaces A with B. |
| Runtime calls | Pass | Neither click nor Escape calls Open in the regression test. |
| Package imports | Pass | Selected imports checked against go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01 frame 8 shows “Close without applying changes”. Frame 9 returns to the unsaved gem. |
| Repeated work | Cancellation does no project loading, saving or delayed validation. The next visit resets the path. |
| Undo unit | The proposed path adds no history entry. [Search and paint](../../../../internal/smsengine/gui/editor/sheet_test.go#L249) also covers both edit orders and branching. |
| Repeated activation | A held Cancel press stays claimed in the regression test. S04 and S05 show the fix for S03. [Input tests](../../../../internal/frontend/interaction/click_test.go) cover timing, dragging and movement. |
| Cancellation and focus | S02 returns keyboard shortcuts to the drawing despite a validation error. The next visit starts with A and no error. |

## Scenarios

### S01 — Return to the gem by click at 1160 × 820

**Steps** Paint (2,0), type the B path, hover Cancel and click it. Undo, redo, save and reopen A.

![Cancel leaves the gem active through undo, redo and save](S01.gif)

**Result** Pass. The drawing remained unsaved until Save. A reopened with only the expected pixel changed.

### S02 — Escape after a validation error at 848 × 620

**Steps** Paint, clear the path, press Enter and then Escape. Undo and redo, return to Enter path, append /B, confirm the switch and discard. Reopen A.

![Escape from the empty path error and deliberate replacement on a later visit](S02.gif)

**Result** Pass. A reopened unchanged after the later discard. Cancelling the invalid path alone had preserved the stroke.

### S03 — Double-click over the drawing at 1160 × 820

**Steps** Paint (2,0) and propose B. Double-click Cancel where it covers pixel (4,7), pause, undo once, save and reopen A. Expect the original clean gem if both presses belong to Cancel.

![Double-click followed by one undo and a disk check](S03.gif)

**Result** Fail. Two 120 ms presses separated by 110 ms at (438,475) closed the dialog and painted the bottom row. Frame 9 shows the new white pixel under the pointer ring. Undo removed that pixel in frame 10 and left the original stroke. Saving then changed only index 2 from ink 4 to 1. A single Undo after an ordinary Cancel returns to clean A instead. The GIF shows sampled states, not real-time click speed.

B’s manifest, both cmd trees and the empty library matched their starting state across all runs.

### S04 — Double-click after the fix at 848 × 620

**Steps** Repeat S03 on the revised build. Hover Cancel over (4,7), double-click, undo once, save and reopen A.

![Compact Cancel hint, one dismissal and clean undo](S04.gif)

**Result** Pass. Frame 8 shows the revised hint. One Undo removed the original stroke. A stayed byte-identical to the fixture.

### S05 — Double-click after the fix at 1160 × 820

**Steps** Repeat the same timing and coordinates as S03. Check the hint, undo once and verify the saved project after reopening.

![Large window double-click without painting the bottom row](S05.gif)

**Result** Pass. The bottom row stayed clear. One Undo returned to clean A. Both revised runs used Linux Xvfb with EGL_PLATFORM=x11.

## Code and packages

The [browser route](../../../../internal/smsengine/gui/editor/workspace_dialog.go#L74) opens the typed field. [showDialog](../../../../internal/smsengine/gui/editor/workspace_dialog.go#L16) stops unfinished gestures on entry. [dispatch](../../../../internal/smsengine/gui/editor/workspace.go#L141) claims the current press before [UpdateDialog](../../../../internal/smsengine/gui/editor/shell/dialog.go#L35) asks [Dialog.Action](../../../../internal/frontend/ui/dialog.go#L48) to resolve the input. Cancel sets NoDialog. A later [folder visit](../../../../internal/smsengine/gui/editor/workspace_dialog.go#L36) resets the path and error.

The diagram follows the code. The recordings show outcomes. The regression test checks that Cancel never invokes the Open callback. [History restore](../../../../internal/smsengine/gui/editor/history.go#L44) and [Save](../../../../internal/smsengine/gui/editor/assets.go#L149) require subsequent input.

```mermaid
sequenceDiagram
    participant E as Editor
    participant S as Shell
    participant U as UI
    participant H as History
    participant P as Project
    E->>S: Show folder dialog and focus field
    opt Submit blank path
        S-->>E: Keep dialog open with validation message
    end
    opt Pointer click on Folder Cancel
        E->>E: Start dismissal tracking
    end
    E->>S: Dispatch Cancel click or Escape
    S->>U: Resolve dialog action
    U-->>S: DialogCancel
    S-->>E: NoDialog
    Note over E,S: Stop here without opening or saving
    opt Nearby second press within double-click interval
        E->>E: Filter left button through release
    end
    opt Subsequent history shortcuts
        E->>H: Restore drawing on Undo or Redo
    end
    alt Explicit Save
        E->>P: Persist A
    else Revisit and confirm replacement
        E->>S: Start with A path and cleared error
        S->>E: Open B after explicit discard
        E->>P: Load B
        E->>H: Reset after successful switch
    end
```

Selected direct imports checked with `go list -json ./internal/smsengine/gui/editor{,/shell} ./internal/frontend/ui`. The shell reports the choice to the editor through a callback and has no project dependency.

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

S03 exposed the drawing tool on release. Now [dispatch](../../../../internal/smsengine/gui/editor/workspace.go#L142) starts [DismissClick](../../../../internal/frontend/interaction/click.go) only on a pointer click on Folder Cancel. It shares the text field threshold of less than 400 ms and at most four pixels. Moving farther allows immediate drawing. Escape does not start tracking.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Recognize a second press belonging to the Cancel double-click in shared input handling. Have the workspace consume that press through release. Test nearby rapid clicks, a moved pointer and a later intentional click. | frontend/interaction and editor | Implemented | [Input tests](../../../../internal/frontend/interaction/click_test.go) and S04–S05 verify the fix. |
| R02 | Workflow | Treat a double-click on Cancel as one dismissal. Allow immediate drawing after moving away and keep Escape free of pointer restrictions. | Tiles workspace | Implemented | [Workspace regression](../../../../internal/smsengine/gui/editor/file_browser_test.go#L384) verifies immediate painting after movement. See S04 and S05. |
| R03 | Workflow | Use “Return to the current project and keep unsaved edits (Esc)” for the folder Cancel hint. | editor/shell | Implemented | [Dialog hint](../../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml#L8) visible in S04 and S05. |

## File review

Should a double-click on Cancel only close the dialog, as proposed in R01 and R02? Would you use the R03 hint or keep “Close without applying changes”?

**Reviewer notes**

1. double-click on Cancel only close the dialog.
2. Use R03 hint instead of current one.

**Feedback log**

**F01 · Reviewer note 1 · S03 · R01 and R02**

> double-click on Cancel only close the dialog.

Implemented in [workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go#L142). [S04](S04.gif) and [S05](S05.gif) show one dismissal and one Undo.

**F02 · Reviewer note 2 · S01 · R03**

> Use R03 hint instead of current one.

Implemented the [folder-specific hint](../../../../internal/smsengine/gui/editor/shell/dialog.go#L104). Frame 8 of [S04](S04.gif) and [S05](S05.gif) shows “Return to the current project and keep unsaved edits (Esc)”.

**F03 · Chat approval · S04 and S05 · R01–R03**

> approved, please continue

Approved the double-click handling and tooltip. All suggestions are implemented.
