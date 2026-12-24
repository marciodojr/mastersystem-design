# M139 · Up

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Review procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted retest. Up now preserves a scrolled list at the filesystem root. Both pickers explain why Up is unavailable.

## Process

Find a project one level above the current directory, then return to an unfinished sprite or animation. Check how far Up can go without losing the place in a long list.

## Starting point

Base `17dd65db` with local [Open folder](../139-open-folder/review.md) and [Folder list](../139-folder-list/review.md) changes. Start from clean, disposable [Pickup Room](../../../../romkit/examples/gopickuproom/) copies A and A/B with a private library and no Zenity on PATH. B is named Second Room and contains D00 through D31 and cmd. Gold coin (gold-coin) starts with tile 1 at (0, 0). Coin spin (coin-spin) starts with gold-coin and coin-edge at eight ticks each.

## Control

Open folder → Up in the built-in project browser. Compare [Tiles Import Up](../../tiles/119-up/review.md). Check pointer bounds and hint, Enter or Space on focused Up, Tab navigation, repeated activation, focus loss and cancellation.

## Expected behavior

A successful activation shows the parent once with a fresh listing. At the filesystem root there is no parent. Preserve the current list position there and retain the child on a failed read. Navigation must leave selection, history, dirty state and both manifests intact. Moving a part or adding a frame commits one edit. Only Save should write it.

## Validation method

Use isolated Linux Xvfb with X11 EGL. At 848 × 620 scroll at the root and check that Up leaves the list in place. Test a moved sprite before and after cancelling a parent visit. At 1160 × 820 preserve an unsaved third frame while ascending, retrying a denied parent and returning to a project. Check a rapid pair and a pause, loss of focus, Undo, Redo, branching, failed Save and retry, reopen, discard on close and replacement. Compare the displayed path, outline, frame count, ticks, part offset and saved bytes. Repeat any failures and exercise the artwork picker.

The [capture helper](../../../../.agents/skills/validate-tiles-control/scripts/capture.py) recorded paced application states on MARCIO-DIAS. The ring marks the pointer. The first two runs missed the frame edit, so they show the original problem with clean data only. A startup at the wrong size stopped before interaction. S03 repeats the baseline with the intended unsaved edit. S04–S09 use the root guard. S10–S11 include the updated footer.

The [browser tests](../../../../internal/smsengine/gui/editor/file_browser_test.go) reproduced the root reset before the fix. They check a simulated long root listing at both sizes in both pickers, empty hints with and without a parent, and retry after a missing parent. The editor, shared UI, interaction, history and UI generator suites passed. Editor and generator vet, UI generation checks and the frontend dependency audit passed.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Both pickers use the same 80 × 34 header control, label, unclipped hint, cursor state, focus outline and bounds. S08–S10 check both edges and the unavailable state. |
| Use and usability | Pass | S03–S04 show the corrected root behavior. S06 shows retry. S09–S11 check the revised guidance and both sizes. |
| Undo | Pass | S04 and S11 reverse one appended frame. S08 and S10 reverse one move to X=0. |
| Redo | Pass | S04 and S08 restore the original edits. S07 keeps the reordered timeline after branching. |
| Save | Pass | S07 checks the rejected write, parent visit, retry, saved frame order and restart. |
| Discard changes | Pass | S05 cancels and confirms replacement. S07 cancels and confirms close. |
| Runtime calls | Pass | S04–S06 and the browser tests cover the root guard, parent read, error, retry and return to the editor. |
| Package imports | Pass | Checked direct imports with go list. Project, history, edit and actor have no transitive frontend or Ebitengine dependency. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S05 changes the path and shows the first rows. S06 shows the permission error in place. S04 explains the root boundary on hover. |
| Repeated work | The Up branch reads once per parent attempt. At the root the guard exits before ReadDir. The root test verifies that a previous error, offset and focus remain intact. |
| Undo unit | S04 and S08 reach clean with a single Undo. Parent visits add no steps. |
| Repeated activation | S06 moves two levels for two clicks on the same button. S04 and S11 keep focus on disabled Up so repeated Enter cannot trigger Cancel or a folder row. |
| Cancellation and focus | S08 checks focus loss, Tab and Shift+Tab before activation. Esc restores the selected part. S05 keeps the animation after cancelling replacement. |

## Scenarios

### S01 — Try Up at the root at 848 × 620

**Steps** Open the built-in picker from Coin spin and press Enter on Up until the path is /. Scroll down, hover and click Up, then press Enter and Space. Press Esc.

![Up offers a parent at the root and resets the visible range to the first 12 rows](S01.gif)

**Result** Fail before the fix. The hint offered a parent and clicking reset folders 8–19 to 1–12 of 19. The path stayed at /. The setup had toggled Timeline instead of appending a frame, so this run only checks a clean animation.

### S02 — Repeat with Frame editing expanded at 848 × 620

**Steps** Expand Frame editing, try to append, then repeat S01. Check Undo and Redo after cancelling.

![The list jumps to the start again and both history buttons remain disabled](S02.gif)

**Result** Fail before the fix. Up again lost the list position. Expanding the panel shifted Add frame above the scripted click. Both project files remained unchanged and history was empty.

### S03 — Reproduce with an unsaved animation at 848 × 620

**Steps** Append Gold coin at its visible button. Verify frame three before repeating S01. Undo and redo after Esc.

![The unsaved third frame survives the root list reset and cancellation](S03.gif)

**Result** Fail before the fix. Up reset the scrolled list. Esc retained frame three. Undo restored two frames and 16 ticks. Redo returned to three and 24 ticks. Neither file changed.

### S04 — Preserve the root listing at 848 × 620

**Steps** Repeat S03 with the root guard. Check the hint, range, keyboard activation and animation history.

![At the root the disabled hint explains why Up is unavailable and rows 8–19 remain visible](S04.gif)

**Result** Pass. Click, Enter and Space preserved the path and range. Esc, Undo and Redo restored 24, 16 and 24 ticks respectively. Both files stayed unchanged.

### S05 — Open a parent project at 848 × 620

**Steps** Continue S04. Browse B/D00, press Space and click Up. Return to D00, choose Open folder and cancel the prompt. Undo and redo. Revisit D00, click Up once and choose Open folder. Confirm discard and restart A.

![Space returns to B, a click reaches A and using Up before confirmation opens Second Room](S05.gif)

**Result** Pass. Each activation moved one level. The first prompt named D00. Cancelling kept the edit and both history directions. The second prompt named B and confirmation opened Second Room on Tiles. A reopened with its original two frames. Both manifests were unchanged.

### S06 — Retry a denied parent and ascend twice at 1160 × 820

**Steps** Append Gold coin and scroll to the end of B. Deny directory listing permission on A. Try Up with a click and Enter. Restore permission and press Space. Enter B/D00, click Up twice about 200 ms apart, pause, cancel and try Undo and Redo.

![The error preserves B, Space retries successfully and two clicks from D00 reach A](S06.gif)

**Result** Pass. Both failures retained B’s rows 16–33. The retry showed A’s first row. Each click on the same Up button ascended one level. No additional navigation occurred during the pause. Esc restored frame three and history returned to 16 and 24 ticks. Neither file changed.

### S07 — Recover from a failed Save at 1160 × 820

**Steps** Continue S06. Deny writes on A and press Ctrl+S. Restore write access. Enter B, press Enter on Up and cancel. Save again. Append a fourth frame, undo, move frame three earlier and try Redo. Cancel a close request, close with discard and restart.

![A failed save precedes a parent visit and retry, branching and reopening with three saved frames](S07.gif)

**Result** Pass. Up and cancellation preserved the unsaved edit and original bytes. Retry saved gold-coin, coin-edge and gold-coin at eight ticks each. The replacement edit kept three frames with Gold coin second. Restart recovered the saved order and 24 ticks. B was unchanged.

### S08 — Check bounds and keyboard focus at 848 × 620

**Steps** Move Gold coin to X=8. Scroll to the end of B. Click just outside Up at (100, 33), focus another window and return. Press Tab and Shift+Tab, then Enter and Esc. Undo and redo.

![The outside click leaves B open, focus moves to Cancel and back to Up, then Enter shows A](S08.gif)

**Result** Pass. The outside click preserved folders 22–33. After focus returned, Enter opened A. Esc kept the selected part at (8, 0). Undo and Redo returned X to 0 and 8. Neither file changed.

### S09 — Compare Tiles Import at 848 × 620

**Steps** Continue S08. Switch to Tiles Import, scroll inside B and click the upper left corner of Up at (20, 16). Press Enter to reach /. Scroll to the end, click Up, press Space and Enter, then cancel. Return to Sprites and undo.

![Up is disabled at the root while the artwork footer still recommends it](S09.gif)

**Result** Fail on guidance. The corner entered A. At the root the range remained stable, but the artwork footer still suggested choosing Up. Cancelling retained the move and Undo restored X=0. Neither manifest changed.

### S10 — Check the artwork footer at 848 × 620

**Steps** Move Gold coin to X=8 and repeat S09. Compare the guidance in A, B and /.

![The artwork footer offers Up in B and Cancel at the root, and returning to Sprites keeps the move](S10.gif)

**Result** Pass. The root footer suggested another folder or Cancel. The list held its position during the three attempts. The sprite returned at X=8 and one Undo restored X=0 without writes.

### S11 — Verify both ends of parent navigation at 1160 × 820

**Steps** Append Gold coin. Enter the empty B/D01, press Enter to reach B and Space to reach A. Ascend to / using Enter and scroll down. Click Up, press Space and Enter, then Esc. Undo and redo.

![D01 offers Up, B shows its first 18 folders and the root keeps rows 2–19 after repeated activation](S11.gif)

**Result** Pass. Each available parent opened once. The root kept the same rows and keyboard focus. Frame three remained selected after cancelling. Undo and Redo restored 16 and 24 ticks. Both manifests matched their original bytes.

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) gives the [project browser](../../../../internal/smsengine/gui/editor/workspace_dialog.go) or [artwork picker](../../../../internal/smsengine/gui/editor/import_input.go) the input. Both call [updateBrowser and fileBrowser.update](../../../../internal/smsengine/gui/editor/file_browser.go). The [keyboard helpers](../../../../internal/smsengine/gui/editor/import_focus.go) resolve [Enter](../../../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml) and [Space](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml). Up uses one branch for all three routes. A successful read returns focus to Up, so another key cannot activate a different command on reaching the root.

The [Tiles control labels](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) pass through the [UI generator](../../../../internal/uigen/tile_controls.go) to the [picker hints](../../../../internal/smsengine/gui/editor/tiles/run.go). The [shared button](../../../../internal/frontend/ui/draw.go) and [hint renderer](../../../../internal/frontend/ui/hint.go) supply disabled color, default cursor and availability text. Navigation stops inside the browser. [History](../../../../internal/smsengine/gui/editor/history.go) and [Save](../../../../internal/smsengine/gui/editor/assets.go) handle the surrounding edits separately.

```mermaid
sequenceDiagram
    actor User
    participant W as Workspace
    participant B as File browser
    participant FS as Filesystem
    User->>W: Click Up or activate focused Up
    W->>B: updateBrowser
    B->>B: Compare folder with filepath.Dir
    alt Already at root
        B-->>W: Stay with same listing, offset and focus
    else Parent available
        B->>FS: ReadDir on parent
        alt Read failed
            FS-->>B: Error
            B-->>W: Stay in child and show error
        else Read succeeded
            FS-->>B: Entries
            B->>B: Filter entries, reset offset and focus Up
            B-->>W: Stay in picker with parent listing
        end
    end
    opt Later cancellation
        User->>W: Esc
        W-->>User: Resume editor with previous history
    end
```

Selected direct imports relative to internal. The UI generator runs separately at build time. The project and history branches show ownership of the surrounding edit.

```mermaid
flowchart LR
    W["smsengine/gui/editor"] --> T["editor/tiles"]
    W --> S["editor/shell"]
    W --> I["frontend/interaction"]
    W --> U["frontend/ui"]
    W --> F["os and path/filepath"]
    S --> I
    S --> U
    T --> I
    T --> U
    U --> I
    W --> P["editor/project"]
    W --> H["smsengine/history"]
    T --> H
    H --> E["edit"]
    H --> A["romkit/actor"]
    P --> A
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Share the parent availability check between input and drawing. Preserve focus and skip directory reads at the root. | Workspace | Implemented | [Browser](../../../../internal/smsengine/gui/editor/file_browser.go), [regression tests](../../../../internal/smsengine/gui/editor/file_browser_test.go), [S03](S03.gif) and [S04](S04.gif). |
| R02 | Workflow | Explain the disabled button and offer only available actions in both empty states. | Workspace and Tiles | Implemented | [Labels](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml), [S09](S09.gif), [S10](S10.gif) and [S11](S11.gif). |
| R03 | Workflow | Keep rapid, deliberate Up clicks repeatable while each parent exists. Preserve the child and allow retry on failure. | Workspace | Implemented | [Parent handling](../../../../internal/smsengine/gui/editor/file_browser.go) and [S06](S06.gif). |

## File review

**Reviewer notes**

**Feedback log**

Scripted Linux Xvfb review only. No unaided artist trial, physical desktop or other platform was observed. The browser’s Open folder and Cancel actions have separate checklist rows.
