# M114 · Replacement Discard changes

[Checklist](../../../milestones/tiles-control-checklist.md#m114) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All seven checks passed

## Process

Save one change to a gem in A. Make another change and open B without saving it. Reopen A to distinguish the saved edit from the discarded one.

## Starting point

Revision `3adb58a` plus the reviewed text input and folder dialog changes. Build with `go build -o /tmp/smsengine ./cmd/smsengine`. Use a private Linux Xvfb display, fresh home, empty library and PATH without Zenity per run. Copy the manifest and cmd tree from romkit/examples/gotiles into A and gopickuproom into A/B. Launch `/tmp/smsengine project open --library-dir LIB A`. Start in Tiles with clean history, Pencil and ink 1. Zoom in on the gem.

## Control

**Discard changes**, the right action in **Open folder and discard changes?** (ReplaceDialog). Confirm by click or Enter after selecting another project while A has unsaved work. Closing the window uses a different prompt.

## Expected behavior

Do not write the unsaved edit. Replace A and clear history only when B opens successfully. If loading fails, retain the drawing, history and saved file and allow another attempt. Undo and Redo in B must never restore A. Reopening A must show exactly the last save.

## Validation method

- S01 at 1160 × 820. Paint (2,0), undo, redo and save. Paint (7,7), browse to B, hover and click Discard changes. Try Undo and Redo in B. Restart A. Expect only index 2 set to ink 1.
- S02 at 848 × 620. Save (2,0), paint (7,7) and type A/Bad containing a malformed manifest. Confirm by Enter. Escape from the error and undo and redo the pending edit. Retry with A/B and hold Enter on Discard changes. Reopen A. Check the same save point.
- Use paced X11 snapshots with pointer rings. Compare manifest copies per frame, both cmd trees, B and the isolated library.
- Run `EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor -run 'ReplacementDiscard|ReplacementCancel|FolderDialog|TilesSaveFailureRetry|SheetSearchAndPaintShareHistory|WorkspaceTileSessionLifetime'`. The [replacement regression](../../../../internal/smsengine/gui/editor/project_history_test.go#L399) uses real temporary projects and history with synthetic input. It compares the complete drawing before and after failure, retry and reopen.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S03 and S04 resolve the error overlap from S02. Both routes show the destination and the new action hint. |
| Undo | Pass | S02 returns to the save point after failed Open. B has no undo entry from A. |
| Redo | Pass | The pending stroke returns after failure. B cannot redo it. |
| Save | Pass | Only index 2 changed from ink 4 to 1, starting at S01 frame 6 and S02 frame 4. [Save failure and retry](../../../../internal/smsengine/gui/editor/project_history_test.go#L339) passed separately. |
| Discard changes | Pass | Both runs reopen A with the saved pixel only. Failed Open preserves both pixels. |
| Runtime calls | Pass | Real project regression verifies error recovery, view identity and history reset. |
| Package imports | Pass | Checked the direct edges below with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01 frame 13 shows “Confirm · Discard changes”. The next frame shows B. S02 restores the editable path on failure. |
| Repeated work | After failure S02 requires a new confirmation for B. No changes to the original saved manifest during either attempt. |
| Undo unit | S02 restores the save point with one Undo. [Shared history coverage](../../../../internal/smsengine/gui/editor/sheet_test.go#L249) checks search and painting in both orders. |
| Repeated activation | S02 holds Enter for 1.1 seconds and pauses. B stays clean. [ReadInput](../../../../internal/frontend/ui/input.go#L29) samples new key presses. [Double-clicking Open](../114-open-confirmation/S06.gif) leaves the question open. |
| Cancellation and focus | S02 Escape resumes editing after failure. [Replacement Cancel](../114-replacement-cancel/review.md) covers cancellation before the switch. |

## Scenarios

### S01 — Discard just the second stroke at 1160 × 820

**Steps** Undo and redo the first stroke, save, add the corner pixel and choose B in the browser. Click Discard changes, try both history shortcuts in B and restart A.

![Picker confirmation, B with fresh history and reopened A](S01.gif)

**Result** Pass. No history crossed projects. The reopened manifest exactly matched the first save, including the original value at (7,7).

### S02 — Recover from a broken destination at 848 × 620

**Steps** Save the first stroke, paint the corner and submit A/Bad with a manifest containing only an opening brace. Confirm with Enter. Escape from the error, undo and redo, then enter B and hold Enter on the new prompt. Check history in B and reopen A.

![Failed open returns to the field, preserves the stroke and allows a successful retry](S02.gif)

**Result** Partial. The log reported “read project manifest: unexpected EOF”. In frame 12 the field hint covers the end of the message. Recovery and discard passed. The invalid file stayed unchanged. In both runs B’s manifest and both cmd trees matched the fixtures and the library remained empty.

### S03 — Long destination and picker retry at 1160 × 820

**Steps** Repeat the failed-open setup under a long parent directory. Keep the pointer over the field. Escape, undo, redo and browse to B. Inspect the destination and hint, click Discard changes and reopen A after trying history in B.

![Long path ending in the selected folder, unobscured error and picker retry](S03.gif)

**Result** Pass. Frame 13 shows the error with the hint above the dialog. Frame 21 retains the end of the path including A/B. The buttons stayed in place. Only the first stroke persisted.

### S04 — Keyboard retry at 848 × 620

**Steps** Repeat S02 without moving the pointer off the invalid field. Check the restored drawing, then type B, inspect the question and hover hint and hold Enter to confirm.

![Compact field error and hint above the dialog followed by the destination and Discard changes hint](S04.gif)

**Result** Pass. Frame 13 shows the full error and frame 22 shows the full destination and tooltip. Reopening A retained only index 2. Both revised Linux Xvfb runs preserved the invalid manifest, B, source trees and the library.

## Code and packages

The [shell](../../../../internal/smsengine/gui/editor/shell/dialog.go#L109) requests [shared hint placement](../../../../internal/frontend/ui/hint.go#L27) when an error is visible. The hint sits above the dialog to keep both the field and its title readable. The shell measures a suffix for long paths without changing the destination passed to Open. See the [hint regression](../../../../internal/frontend/ui/cursor_test.go#L115) and [path regression](../../../../internal/smsengine/gui/editor/shell/dialog_test.go).

[ConfirmFolder](../../../../internal/smsengine/gui/editor/shell/dialog.go#L62) asks about unsaved edits. [Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go#L142) gives the modal priority over the canvas. [Action](../../../../internal/frontend/ui/dialog.go#L48) maps click and Enter to the same confirmation. [UpdateDialog](../../../../internal/smsengine/gui/editor/shell/dialog.go#L35) then calls [openDialogFolder](../../../../internal/smsengine/gui/editor/shell/dialog.go#L87). The [Open callback](../../../../internal/smsengine/gui/editor/workspace.go#L387) belongs to the editor.

The diagram follows the source. Recordings show outcomes and the regression test checks session identity and history. [Project.Open](../../../../internal/smsengine/gui/editor/project/project.go#L27) can reject a malformed manifest before [workspace.open](../../../../internal/smsengine/gui/editor/assets.go#L24) replaces any views. A successful switch [installs the new views](../../../../internal/smsengine/gui/editor/assets.go#L72) and [resets history](../../../../internal/smsengine/gui/editor/assets.go#L125). The earlier [Save](../../../../internal/smsengine/gui/editor/assets.go#L149) is a separate operation.

```mermaid
sequenceDiagram
    participant E as Editor
    participant S as Shell
    participant U as UI
    participant P as Project
    participant H as History
    E->>P: Save first stroke in A
    E->>H: Record second stroke
    E->>S: ConfirmFolder while dirty
    S->>S: Show replacement question
    E->>S: Dispatch input
    S->>U: Resolve click or Enter
    U-->>S: Confirm
    S->>E: Open destination via callback
    E->>P: Read destination
    alt Invalid manifest
        P-->>E: Error
        E-->>S: Restore folder field and show error
        Note over E,H: Keep A and its history for retry
    else Valid B
        P-->>E: Return project
        E->>E: Prepare and install B
        E->>H: Reset history
        Note over E,P: A stays at its last save
    end
```

Selected direct imports checked with `go list -json ./internal/smsengine/gui/editor{,/shell} ./internal/frontend/ui`. The callback keeps project storage out of the shell.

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
| R01 | Code | Let a field with an active error request a hint above it. Keep placement in shared UI and the error state in the shell. | frontend/ui and editor/shell | Implemented | [Shared placement](../../../../internal/frontend/ui/hint.go#L27) verified in S03 and S04 frame 13. |
| R02 | Workflow | Use “Open the selected project without saving current edits (Enter)” for the Discard changes hint. | editor/shell | Implemented | [Manifest](../../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml) verified in S03 frame 21 and S04 frame 22. |
| R03 | Workflow | Show the destination folder in the question so the user can verify it before discarding edits. Keep the end of long paths visible. | editor/shell | Implemented | [Destination label](../../../../internal/smsengine/gui/editor/shell/dialog.go#L128) verified with long and short paths in S03 and S04. |

## File review

Review the revised tooltip placement and destination in S03 and S04.

**Reviewer notes**

Just go with the suggestions, everything else looks fine.

**Feedback log**

**F01 · Reviewer notes · S01 and S02 · R01–R03**

> Just go with the suggestions, everything else looks fine.

Implemented all three suggestions in the [shared UI](../../../../internal/frontend/ui/hint.go#L27) and [folder dialog](../../../../internal/smsengine/gui/editor/shell/dialog.go#L109). See [long destination and picker](S03.gif) and [compact keyboard retry](S04.gif).

**F02 · Chat approval · S03 and S04 · R01–R03**

> approved, let's continue

Approved the revised error hint, discard hint and destination display.
