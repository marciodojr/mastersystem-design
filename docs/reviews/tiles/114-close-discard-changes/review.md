# M114 · Close Discard changes

[Checklist](../../../milestones/tiles-control-checklist.md#m114) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All seven checks passed

## Process

Save one pixel in a tile drawing, add work that should be abandoned, then quit and reopen the project. Compare the reopened contents to the exact save point.

## Starting point

Revision `3adb58a` with the reviewed text, folder and close-dialog changes. Build with `go build -o /tmp/smsengine ./cmd/smsengine`. For each Linux Xvfb run copy the manifests and cmd trees from romkit/examples/gotiles into A and gopickuproom into A/B. Use an isolated home and empty library. Launch `/tmp/smsengine project open --library-dir LIB A`. Start with clean history, Tiles, Pencil, ink 1 and the gem. Zoom before drawing.

## Control

**Discard changes**, the right button on the window close confirmation. Activate by click or Enter. Compare the project-only and combined artwork warnings. This action exits the editor, unlike discarding an import alone.

## Expected behavior

A close request should wait for explicit confirmation. Cancel should preserve the drawing and history. Confirming should exit without a new save. After restart only the saved pixel should remain, with no pending draft or history. B, source files and the library should remain untouched.

## Validation method

- S01 at 1160 × 820. Paint (2,0) and save. Paint (7,7), request close and cancel. Undo and redo, request close again, hover and click Discard changes. Reopen A and try both history shortcuts.
- S02 at 848 × 620. Repeat the saved and unsaved strokes, undo and redo. Import the [backdrop pilot](../114-set-backdrop/review.md#starting-point) mark.png through a Zenity stand-in and set backdrop 03 without applying. Request close twice and confirm with Enter. Check the reopened drawing and history.
- Send WM_DELETE_WINDOW on a private X11 display. Record paced screenshots, pointer rings, process exit and snapshots of the manifest. Compare every file under A with the saved tree after exit and restart. Expect only tile index 2 to change from ink 4 to 1 relative to the fixture.
- Run `EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor -run 'CloseDiscardChanges|CloseCancel|ImportDiscardConfirmation|CloseWithProjectAndImport|TilesSaveFailureRetry|SheetSearchAndPaintShareHistory'`. The [new regression](../../../../internal/smsengine/gui/editor/import_discard_test.go#L130) uses temporary projects and synthetic input for all three warning types and both confirmation routes. The recordings use separate desktop processes. The jump to the initial zoom is the restart.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S03–S05 show the exit hint with each specific warning. |
| Undo | Pass | S01 frame 9 and S02 frame 7 undo only the corner stroke. No prior history was available after restart. |
| Redo | Pass | S01 frame 10 and S02 frame 8 restore it before discard. Neither recovered the edit after restart. |
| Save | Pass | In both runs only index 2 changed from ink 4 to 1 at frame 4. [Failure and retry](../../../../internal/smsengine/gui/editor/project_history_test.go#L339) passed separately. |
| Discard changes | Pass | Both processes returned status 0. Every file under A matched the saved tree after exit and restart, including B. Both isolated libraries stayed empty. |
| Runtime calls | Pass | The six regression cases checked the termination signal and compared the saved manifest after cleanup. |
| Package imports | Pass | Direct edges verified with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01 frame 12 and S02 frame 17 show “Confirm · Discard changes”. S03–S05 replace that generic hint with the exit action and Enter shortcut. |
| Repeated work | S02 frames 15–16 show a single stable prompt after two requests. No additional writes occurred. |
| Undo unit | The unsaved pixel remained one step until discard. [Shared history coverage](../../../../internal/smsengine/gui/editor/sheet_test.go#L249) checks branching and interleaved search. |
| Repeated activation | Each test requests close twice before confirming once. Confirmation terminates the loop. [ReadInput](../../../../internal/frontend/ui/input.go#L29) samples newly pressed keys. |
| Cancellation and focus | S01 Escape restores Tiles and its history shortcuts. [Window close S06](../114-window-close/S06.gif) covers returning to the draft. |

## Scenarios

### S01 — Click to discard the second stroke at 1160 × 820

**Steps** Save (2,0), paint (7,7) and cancel the first close request. Undo and redo. Request close again, hover Discard changes and click. Reopen A and try both history shortcuts.

![Cancel, history check, pointer confirmation and a fresh project session](S01.gif)

**Result** Pass. The editor stayed open after Escape. After confirmation the saved pixel survived, the corner was unchanged on disk and neither shortcut restored the discarded edit.

### S02 — Confirm combined discard by keyboard at 848 × 620

**Steps** Repeat both strokes and undo and redo the second. Import mark.png, collapse Tile set and set green backdrop 03. Request close twice. Hover Discard changes, press Enter and reopen A. Check Undo and Redo.

![Combined warning over the green draft and clean restart after Enter](S02.gif)

**Result** Pass. The warning named both project and artwork changes. No draft or unsaved stroke returned. The complete saved tree remained byte-identical.

### S03 — Project-only hint at 1160 × 820

**Steps** Paint at default zoom, request close, hover Discard changes, click and reopen A.

![Project warning and full exit hint](S03.gif)

**Result** Pass. Frame 5 shows the new hint below the project warning. The editor exited with status 0 and the original manifest remained unchanged.

### S04 — Combined hint at 848 × 620

**Steps** Paint a stroke, set green backdrop 03 in the artwork preview, request close and hover Discard changes. Press Enter and restart.

![Compact combined warning with exit hint and keyboard shortcut](S04.gif)

**Result** Pass. Frame 10 shows the full hint within the compact window. Enter closed the editor and neither edit persisted.

### S05 — Artwork-only hint at 1160 × 820

**Steps** Change only the import backdrop, request close, hover Discard changes, click and restart.

![Artwork-only warning with the same exit hint](S05.gif)

**Result** Pass. Frame 8 shows the artwork warning and exit hint. The original project reopened unchanged. All three revised runs preserved B, both source trees and the empty library.

## Code and packages

The [shell](../../../../internal/smsengine/gui/editor/shell/dialog.go#L114) uses the [shared caption](../../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml#L17) only when Dialog.Closing identifies one of the three window close prompts. Project replacement and Import cancellation retain their own hints.

[requestClose](../../../../internal/smsengine/gui/editor/workspace.go#L120) chooses one warning using the [project](../../../../internal/smsengine/gui/editor/workspace_dialog.go#L10) and [draft](../../../../internal/smsengine/gui/editor/import_draft.go#L112) checks. [Dispatch](../../../../internal/smsengine/gui/editor/workspace.go#L156) gives the modal priority. [Dialog.Action](../../../../internal/frontend/ui/dialog.go#L48) maps click and Enter to confirmation. [UpdateDialog](../../../../internal/smsengine/gui/editor/shell/dialog.go#L44) returns ebiten.Termination for each close variant. [Run](../../../../internal/smsengine/gui/editor/workspace.go#L81) performs [cleanup](../../../../internal/smsengine/gui/editor/workspace.go#L290) after the game loop ends. The [Save command](../../../../internal/smsengine/gui/editor/assets.go#L149) is separate.

This sequence follows the code. The regression checks the termination signal and cleanup. The desktop recordings show prompts and reopened projects, with exit codes and file comparisons checked separately.

```mermaid
sequenceDiagram
    participant B as Ebitengine
    participant E as Editor
    participant S as Shell
    participant U as UI
    participant P as Project
    E->>P: Explicit Save of first stroke
    E->>E: Add unsaved stroke and optional draft
    B->>E: Window close request
    E->>S: Show applicable warning
    E->>S: Dispatch input
    S->>U: Resolve dialog action
    alt Cancel
        U-->>S: DialogCancel
        S-->>E: Resume with history intact
    else Discard changes
        U-->>S: DialogConfirm
        S-->>E: Termination
        E-->>B: End loop
        B-->>E: Return to Run
        E->>E: Dispose draft and views without Save
        Note over E,P: New process
        E->>P: Reopen last saved version
    end
```

Selected direct imports verified with `go list -json ./internal/smsengine/gui/editor{,/shell} ./internal/frontend/ui`. The shell signals termination and has no project storage dependency.

```mermaid
flowchart LR
    E[gui/editor] --> S[editor/shell]
    E --> P[editor/project]
    E --> T[editor/tiles]
    E --> H[smsengine/history]
    E --> B[Ebitengine]
    S --> B
    S --> U[frontend/ui]
    U --> I[frontend/interaction]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Cover both confirmation routes for project, import and combined warnings in one regression that checks termination and saved data. | editor | Implemented | [Six cases](../../../../internal/smsengine/gui/editor/import_discard_test.go#L130) passed. S01 and S02 verify real exits. |
| R02 | Workflow | Use “Close the editor and discard unsaved changes (Enter)” on the three window close prompts. Keep the warning text specific to the work at risk. | editor/shell | Implemented | [Close hint](../../../../internal/smsengine/gui/editor/shell/dialog.go#L114) verified in S03 frame 5, S04 frame 10 and S05 frame 8. |

## File review

Review the shared hint and the three different warning messages in S03–S05.

**Reviewer notes**

**Feedback log**

**F01 · Chat · S01 and S02 · R02**

> yes, proceed with that

Implemented the [shared exit hint](../../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml#L17). See [project](S03.gif), [combined](S04.gif) and [artwork](S05.gif) recordings.

**F02 · Chat approval · S03–S05 · R02**

> approved, please proceed

Approved the shared tooltip for all three exit warnings.
