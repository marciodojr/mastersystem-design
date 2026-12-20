# M114 · Open confirmation

[Checklist](../../../milestones/tiles-control-checklist.md#m114) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All seven checks passed

## Process

Switch from a tile project to a second project by entering a directory. Recover from a missing destination and decide whether to keep a pending drawing.

## Starting point

Build `3adb58a` plus the reviewed text selection changes with `go build -o /tmp/smsengine ./cmd/smsengine`. Use a private Linux Xvfb display, home and empty library for each run. Copy the manifest and cmd directory of gotiles to A and gopickuproom to A/B. Hide Zenity from the app PATH. Launch `/tmp/smsengine project open --library-dir LIB A`. Start with the clean gem, Pencil, ink 1 and no history. Zoom over the gem.

## Control

The **Open** button at the bottom right of **Open folder → Enter path**. The keyboard route is Enter. The browser’s Open folder and the subsequent Discard changes are separate controls.

## Expected behavior

Reject empty or whitespace-only input before asking to discard. Keep the field editable. A valid path opens B directly from clean A. From dirty A, wait for confirmation. Cancel must retain the path, stroke and history. Only Save may persist the stroke. Opening B must start fresh history.

## Validation method

- S01 at 1160 × 820. Paint (2,0), submit an empty path by click, correct to B and cancel replacement. Return to A, undo, redo and save. Add (7,7), choose B by click and discard. Reopen A.
- S02 at 848 × 620. Paint, undo, redo and save. Submit whitespace by Enter and correct to B. Check for a direct switch. Reopen A.
- Capture paced X11 frames and manifest copies. Expect only index 2 set to ink 1. Verify B, the isolated library and both projects’ sources.
- S03 repeats Open at the same coordinates with two 95 ms presses separated by 90 ms. GIFs show sampled states, not real-time playback.
- Run `EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor -run 'OpenConfirmation|Folder|DispatchDialogInput|TilesSaveFailureRetry|TilesHistoryStatus'`. The [blank input regression](../../../../internal/smsengine/gui/editor/file_browser_test.go#L251) counts calls with a substitute Open callback. All recordings use real projects.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both sizes reject blank paths and accept corrections. S06 and S07 verify the fix for S03. |
| Undo | Pass | S01 undoes the stroke after cancellation. Undo in B leaves B unchanged. |
| Redo | Pass | S01 and S02 restore the stroke before saving. |
| Save | Pass | Only index 2 changed from frame 18 in S01 and frame 6 in S02. Both reopened correctly. See [Save retry](../114-save/S05.gif) for failure coverage. |
| Discard changes | Pass | S01 handles deliberate cancellation and discard. S06 and S07 keep the question open after double-click. |
| Runtime calls | Pass | Desktop outcomes and dispatch assertions match the handler branches below. |
| Package imports | Pass | Direct edges checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01 frames 9–10 show “Confirm · Open” and “Enter a project folder.” Editing clears the error. |
| Repeated work | Blank submissions never call Open, including Unicode whitespace in the regression test. |
| Undo unit | The stroke remains the project history entry after cancellation. |
| Repeated activation | S03 reproduced accidental discard before the change. S06 and S07 repeat the inputs after the fix. |
| Cancellation and focus | S01 first Escape restores the typed path with focus. Second Escape returns to the drawing. |

## Scenarios

### S01 — Correct an empty path and protect a drawing at 1160 × 820

**Steps** Click Open with no path. Correct to B, cancel twice, undo, redo and save. Add a second stroke, open B, deliberately confirm with Enter, try Undo and reopen A.

![Blank error, cancellation, save and deliberate discard](S01.gif)

**Result** Pass. A retained the saved pixel only. B stayed unchanged.

### S02 — Submit by keyboard at 848 × 620

**Steps** Undo, redo and save the mark. Enter a space and press Enter. Replace it with B’s path and press Enter again. Try Undo in B and reopen A.

![Whitespace rejection followed by direct opening of B](S02.gif)

**Result** Pass. The error cleared on correction. Clean A needed no discard prompt. Its saved mark survived.

### S03 — Double-click Open at 1160 × 820

**Steps** Paint without saving, append /B to the path and double-click Open. Expect the discard question to remain visible. Restart A to check disk.

![Dirty gem followed by Open, the other project and reopened A](S03.gif)

**Result** Fail. Frames 8–9 show Open followed by B. The intermediate prompt falls between captures. The second press hits the same confirmation rectangle used for Discard changes. A reopened without the stroke. Its manifest remained byte-identical throughout. Across all three runs B’s manifest and both source trees matched the fixtures and the library stayed empty.

### S04 — First cancellation recording at 848 × 620

**Steps** Double-click Open on dirty A, cancel twice, undo, redo and save.

![First compact run with delayed input](S04.gif)

**Result** Partial. The question appeared but recorded frames lagged behind the inputs. The expected save was absent at the assertion. See S06 for the isolated rerun.

### S05 — First keyboard recording at 1160 × 820

**Steps** Double-click Open, cancel, hold Enter and click Discard changes.

![First large run with delayed dialog frames](S05.gif)

**Result** Partial. B opened and A stayed unchanged on disk. The recording did not clearly separate Escape from the following Enter. See S07.

### S06 — Keep the stroke at 848 × 620

**Steps** Run the revised build in isolation. Hover Open, repeat the S03 double-click, press Escape twice, undo, redo, save and reopen A.

![Revised hint, persistent question and saved drawing](S06.gif)

**Result** Pass. The question stayed open. Cancellation preserved the stroke and its history. Only index 2 changed on disk.

### S07 — Deliberately discard at 1160 × 820

**Steps** Repeat S03 on the revised build. Escape to the field, hold Enter for 1.2 seconds, release and deliberately click Discard changes. Reopen A.

![New Open hint, held Enter and deliberate discard](S07.gif)

**Result** Pass. Both the double-click and held Enter stopped at the question. A separate click opened B. A reopened with the original manifest.

## Code and packages

The [dialog labels](../../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml) change while [DialogLayout and UpdateDialog](../../../../internal/smsengine/gui/editor/shell/dialog.go#L22) originally reused the same bounds. The revised layout shifts the replacement prompt down one button height plus panel padding when returning to a typed path. The previous target overlaps neither action. [ReadInput](../../../../internal/frontend/ui/input.go#L29) emits only newly pressed keys, so holding Enter cannot accept both dialogs. Releasing and pressing Enter again still confirms. [Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go#L141) routes events to [Dialog.Action](../../../../internal/frontend/ui/dialog.go#L48). S03 shows the original behavior. S06 and S07 exercise the revised branch. The recording samples outcomes and does not instrument individual calls.

```mermaid
sequenceDiagram
    participant E as Editor
    participant S as Shell
    participant U as UI
    participant P as Project
    E->>S: UpdateDialog
    S->>U: Action for click or Enter
    U-->>S: Confirm
    S->>S: ConfirmFolder
    alt Blank
        S-->>E: Keep field and show error
    else Dirty
        S->>S: Show offset ReplaceDialog
        alt Escape
            S-->>E: Restore path and retain history
            E->>E: Undo and redo stroke
            E->>P: Save on request
        else Fresh confirmation
            S->>E: Open callback
        end
    else Clean
        S->>E: Open callback
    end
    opt Open requested
        E->>P: Load destination
        alt Success
            E->>E: Install views and reset history
        else Error
            E-->>S: Focus field with error
        end
    end
```

The [callback](../../../../internal/smsengine/gui/editor/workspace.go#L382) keeps [project loading](../../../../internal/smsengine/gui/editor/project/project.go#L27), [history reset](../../../../internal/smsengine/gui/editor/assets.go#L125) and [saving](../../../../internal/smsengine/gui/editor/assets.go#L149) under editor control. Verify the selected direct imports with `go list -json ./internal/smsengine/gui/editor{,/shell} ./internal/frontend/ui`.

```mermaid
flowchart LR
    E[gui/editor] --> S[editor/shell]
    E --> P[editor/project]
    E --> H[smsengine/history]
    E --> U[frontend/ui]
    E --> I[frontend/interaction]
    S --> U
    S --> I
    U --> I
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Prevent a repeated press from confirming a newly displayed destructive prompt. Test double-click, repeated Enter and deliberate acceptance at both sizes. | editor/shell | Implemented | [Double-click regression](../../../../internal/smsengine/gui/editor/file_browser_test.go#L301), S06 and S07. Fresh Enter still confirms. |
| R02 | Workflow | Move Discard changes away from the original Open target and leave that spot inactive so a second click keeps the question visible. | Editor | Implemented | [Layout](../../../../internal/smsengine/gui/editor/shell/dialog.go#L22) verified in S06 and S07. |
| R03 | Workflow | Change the hover hint to “Open the project in this folder (Enter)”. | Editor | Implemented | [Hint](../../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml) visible in S06 and S07. |

## File review

Should a double-click leave the discard question open as proposed in R02? Does the R03 hint explain the action clearly?

**Reviewer notes**

1. Keep the discard question open after double-click.
2. Change the hover hint to “Open the project in this folder (Enter)”.

**Feedback log**

**F01 · Reviewer note 1 · S03 · R01 and R02**

> Keep the discard question open after double-click.

Implemented in [DialogLayout](../../../../internal/smsengine/gui/editor/shell/dialog.go#L22). Review [cancellation](S06.gif) and [deliberate discard](S07.gif) at the new position.

**F02 · Reviewer note 2 · S01 · R03**

> Change the hover hint to “Open the project in this folder (Enter)”.

Implemented in the [dialog manifest](../../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml). Check the hover text in [S06](S06.gif) and [S07](S07.gif).

**F03 · Chat approval · S06 and S07 · R01–R03**

> approved

Approved the revised discard prompt and Open tooltip. All three suggestions are implemented. No further changes requested.
