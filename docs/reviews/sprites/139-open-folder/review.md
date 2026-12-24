# M139 · Open folder

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Review procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted retest. Double-clicking Cancel in the built-in browser could save the animation or reopen the browser. The second click now stays with the original control.

## Process

Move Gold coin or extend Coin spin in Pickup Room. Look for a second project, change your mind and recover the original edit. Then switch projects deliberately.

## Starting point

Base `17dd65db`. Open disposable [Pickup Room](../../../../romkit/examples/gopickuproom/) copies with a private library. A starts clean with Gold coin (gold-coin) selected, tile 1 at (0, 0). Coin spin (coin-spin) loops over gold-coin and coin-edge for eight ticks each. A/B is a second copy named Second Room. Save only when requested in a scenario.

## Control

Compare [Tiles Open folder](../../tiles/114-open-folder/review.md). Click the [shell action](../../../../internal/smsengine/gui/editor/shell/ui/actions.yaml) at the upper right beside Save. It has [no default shortcut](../../../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml). The bottom button in the built-in browser is a separate checklist row.

## Expected behavior

One activation opens one chooser rooted at A. Cancelling the chooser or the subsequent replacement prompt keeps the mode, selection, unfinished fields, edits and history. A confirmed switch opens B on Tiles with fresh history. Neither browsing nor switching should save A or change B.

## Validation method

Use Linux Xvfb with X11 EGL at 848 × 620 and 1160 × 820. Compare real Zenity with the built-in browser by changing PATH for the editor process. Check rapid clicks on the overlapping Open folder and Cancel targets, cancellation before and after selecting B, one-step undo and redo, a denied save and retry, restart, branching and close. Compare both manifests and inspect the saved offset or frame ticks.

The recordings show paced desktop states. The ring marks the pointer in the built-in browser runs. For Zenity 4.2.1 use a private session bus without desktop portal activation and capture the whole X11 window area. The initial portal session exposed no selectable X11 chooser. Two setup attempts under load missed the requested window size or mode. The repeated runs below use the intended starting states.

The [browser regression test](../../../../internal/smsengine/gui/editor/file_browser_test.go) failed before the change. It now checks a frame duration and a sprite rename at both sizes, including unchanged manifest bytes and one-step Undo. [Linux chooser tests](../../../../internal/smsengine/gui/editor/folder_picker_linux_test.go) also cover an invalid path, cancellation and process failure. The editor, shared UI, interaction and history tests passed under Xvfb. Editor vet, UI generation and frontend dependency checks passed.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | S03, S06 and S07 use the same right-aligned 76 × 50 action, 4 px gap, enabled pointer and unclipped hint as Tiles. |
| Use and usability | Pass | S01–S04 reproduce and fix both overlapping targets. S09 resumes the unfinished name. S10–S11 cover a failed desktop helper. |
| Undo | Pass | S03 and S07 undo one move to X=0. S04 and S06 undo one frame to 16 ticks. |
| Redo | Pass | S03–S04 restore the edit. S08 branches after Undo and keeps the replacement duration. |
| Save | Pass | S02 caught an unintended write. S04 keeps the saved file unchanged. S08 checks failed Save, retry and restart. |
| Discard changes | Pass | S04, S06 and S07 cancel then confirm replacement. S08 cancels then confirms window close. |
| Runtime calls | Pass | S03–S12 and the dispatch tests check the picker, confirmation guard and project handoff below. |
| Package imports | Pass | Checked direct imports with go list. Project, history, edit and actor have no frontend or Ebitengine dependencies. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S03 shows the current directory. S06 shows the separate native window. |
| Repeated work | [Pending picker test](../../../../internal/smsengine/gui/editor/file_browser_test.go) keeps the same picker across repeated clicks and consumes input on the result tick. |
| Undo unit | S03 and S04 show one step per edit. Folder navigation adds no step. |
| Repeated activation | S03, S04 and S11 keep the second click from activating an exposed control. [Click tests](../../../../internal/frontend/interaction/click_test.go) check the 400 ms boundary and movement beyond four pixels. |
| Cancellation and focus | S07 resumes keyboard history after the native picker. S09 accepts typing in the original draft after cancellation. |

## Scenarios

### S01 — Open and cancel twice at 848 × 620

**Steps** Choose Edit, move Gold coin to X=8 and double-click Open folder with Zenity unavailable. Then open the browser with one click and double-click the center of Cancel.

![The first pair returns to the pose and the second pair leaves the browser open](S01.gif)

**Result** Fail before the fix. Both pairs ended where they started. The same screen point activated both controls in succession. Neither file changed.

### S02 — Cancel over Save at 848 × 620

**Steps** In Animations append Gold coin. Open the built-in browser and double-click Cancel near its left edge at (740, 35). Restart A.

![Cancelling the browser saves a third frame that remains after reopening](S02.gif)

**Result** Fail before the fix. The second click hit Save. The footer reported success and A now contained gold-coin, coin-edge and gold-coin at eight ticks each. The expected two-frame file had been replaced.

### S03 — Keep the pose at 848 × 620

**Steps** Repeat the two double-clicks from S01, pausing between them. Undo and redo the move, open B in the browser and cancel the discard question.

![One browser opens, Cancel returns to the pose and the move remains reversible](S03.gif)

**Result** Pass. Each pair produced one action. Ctrl+Z reached X=0 clean and Ctrl+Y returned to X=8 dirty. Cancelling replacement kept Gold coin at X=8. Both manifests matched their originals.

### S04 — Keep the append unsaved at 848 × 620

**Steps** Repeat S02. Undo and redo, pick B and cancel the prompt. Pick B again and discard. Restart A.

![Cancel leaves the third frame unsaved and deliberate replacement opens Second Room](S04.gif)

**Result** Pass. Cancel left the third frame selected and Unsaved visible. Undo and Redo switched between 16 and 24 ticks. Discard opened Second Room on Tiles. A reopened with two eight-tick frames. Neither file changed.

### S05 — Check the native destination at 1160 × 820

**Steps** Append Gold coin. Cancel Zenity, then try entering the full path to B in the native location field. Inspect the prompt, cancel, send Undo and Redo and try the selection again.

![The first typed destination ends in Bde and the second selection opens Second Room from a clean state](S05.gif)

**Result** Partial. The automated input produced Bde in the first prompt. Cancellation kept the append. Undo reached two frames and the short Redo input did not restore the third. The clean switch to B left both files unchanged. S06 repeats the dirty switch with an explicit row selection and longer key presses.

### S06 — Switch a dirty animation with Zenity at 1160 × 820

**Steps** Append Gold coin. Open the native chooser and press Esc. Reopen, select the B row, choose OK and cancel replacement. Undo and redo. Pick B again and confirm discard.

![Zenity selects B, cancellation retains the third frame and confirmation opens Second Room](S06.gif)

**Result** Pass. Both prompts showed A/B. The third frame survived cancellation. Undo returned to two frames and Redo restored three. The confirmed switch opened B with unchanged A and B files.

### S07 — Switch a dirty pose with Zenity at 848 × 620

**Steps** Move Gold coin to X=8. Cancel the native chooser, then pick B and cancel replacement. Check the hovered offset, undo and redo. Pick B again and confirm.

![The compact native route keeps the moved coin until discard is confirmed](S07.gif)

**Result** Pass. The footer showed (8, 0), (0, 0) and (8, 0) across cancellation, Undo and Redo. Only the confirmed switch opened B. Neither manifest changed.

### S08 — Retry after a denied write at 1160 × 820

**Steps** Append Gold coin, deny writes on A and try Ctrl+S. Restore access. Double-click Open folder and double-click Cancel over Save. Pick B and cancel replacement. Undo, redo and retry Save. Set frame three to 14 ticks, undo, set 19 and try Redo. Cancel close, close again with discard and reopen A.

![The failed save stays dirty until retry and the later duration branch is discarded on close](S08.gif)

**Result** Pass. The original file survived the error and cancellation. Retry saved three frames totaling 24 ticks. The new branch stayed at 35 ticks through Redo and cancelled close. Restart restored 24 ticks with frame three at eight. B remained unchanged.

### S09 — Protect an unfinished name at 1160 × 820

**Steps** Type Sun coin in Rename without confirming. Cancel the browser, select B and cancel replacement. Type a space and A, then cancel the draft with Esc. Pick B again, return to Sprites and try Undo.

![The name field regains input and cancelling the draft allows a clean switch](S09.gif)

**Result** Pass. The pending name alone triggered the discard question while Save was disabled. Typing continued in the same field. After Esc, B opened directly and had no edit from A to undo. Both manifests were unchanged.

### S10 — Fail after the chooser starts at 848 × 620

**Steps** With the first fix in place, use a temporary Zenity stand-in that immediately exits with status 2. Move Gold coin to X=8 and double-click Open folder.

![The browser disappears before the pointer moves away from Open folder](S10.gif)

**Result** Fail. The first fix covered a missing executable. When the helper started and then failed, the second click cancelled the fallback. The move stayed unsaved.

### S11 — Preserve the fallback at 848 × 620

**Steps** Repeat S10 after starting the double-click guard on the initiating press. Hover B, press Esc and check the part.

![The browser remains available after helper failure and Esc returns to the moved coin](S11.gif)

**Result** Pass. B was available in the browser. Esc restored the selected pose at X=8 with unchanged files.

### S12 — Recheck native selection at 1160 × 820

**Steps** Repeat S06 with the guard active before the native chooser starts.

![The native chooser opens again after cancellation and both replacement prompts target B](S12.gif)

**Result** Pass. Both cancellations, keyboard history and the final switch worked. The capture command exited with signal 15 after the final frame. A separate byte comparison confirmed both manifests matched the clean fixtures.

## Code and packages

The [shell](../../../../internal/smsengine/gui/editor/shell/shell.go) uses the same [action rectangles](../../../../internal/smsengine/gui/editor/shell/config.go) for drawing and clicking. [Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) filters repeats and gives the pending picker or browser exclusive input. The [folder controller](../../../../internal/smsengine/gui/editor/workspace_dialog.go) arms the shared [click guard](../../../../internal/frontend/interaction/click.go) on entry and on a pointer cancellation. The [desktop process](../../../../internal/smsengine/gui/editor/desktop_picker.go) returns a result through a channel. The [built-in browser](../../../../internal/smsengine/gui/editor/file_browser.go) returns an action. Both use the same [replacement decision](../../../../internal/smsengine/gui/editor/shell/dialog.go). Only [successful replacement](../../../../internal/smsengine/gui/editor/assets.go) resets the actor state and history. The original edit entered history on drag release or frame insertion.

```mermaid
sequenceDiagram
    actor User
    participant W as Workspace
    participant C as Chooser
    participant S as Shell
    participant P as Project
    User->>W: Click Open folder
    W->>W: Guard against a second click
    W->>C: Start in current folder
    opt Desktop helper unavailable or failed
        W->>C: Browse with built-in picker
    end
    alt Cancel chooser
        C-->>W: Resume current edit
    else Choose destination
        C-->>W: Selected directory
        W->>S: ConfirmFolder
        alt Unsaved edits or draft and user cancels
            S-->>W: Keep current project and history
        else Clean or discard confirmed
            S->>W: Open callback
            W->>P: Open and prepare project
            alt Load fails
                W-->>S: Keep current project and show path error
            else Ready
                W->>W: Replace editors, reset history, show Tiles
            end
        end
    end
```

Selected direct imports relative to internal. The shell calls back into the workspace through a bound function.

```mermaid
flowchart LR
    W["smsengine/gui/editor"] --> S["editor/shell"]
    W --> I["frontend/interaction"]
    S --> I
    S --> U["frontend/ui"]
    U --> I
    W --> P["editor/project"]
    P --> A["romkit/actor"]
    W --> H["smsengine/history"]
    H --> A
    H --> E["edit"]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Start the existing double-click guard before launching either chooser so the fallback stays open. | Workspace | Implemented | [Folder controller](../../../../internal/smsengine/gui/editor/workspace_dialog.go), S01, S03 and S10–S12. |
| R02 | Workflow | Keep Cancel from saving or reopening the browser when clicked twice. | Workspace | Implemented | [Regression test](../../../../internal/smsengine/gui/editor/file_browser_test.go), S02–S04 and S08. |

## File review

**Reviewer notes**

**Feedback log**

Scripted review on Linux. No unaided artist trial or other desktop platform was observed. The separate browser and dialog controls retain their own checklist rows.
