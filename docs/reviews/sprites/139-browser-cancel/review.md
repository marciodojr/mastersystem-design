# M139 · Browser Cancel

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Review procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted retest. Cancel and Esc restore the selected part or frame and any pending duration. The project picker now explains this with the same hint as the project dialog.

## Process

Start changing a pickup, browse another project and back out from several folders down. Resume the same part or frame without saving or discarding the current edit.

## Starting point

Base `17dd65db` with the local [project chooser](../139-open-folder/review.md), [folder list](../139-folder-list/review.md), [Up](../139-up/review.md) and [browser Open folder](../139-browser-open-folder/review.md) changes. Use isolated [Pickup Room](../../../../romkit/examples/gopickuproom/) copies A and A/B, private libraries and no Zenity on PATH. B is Second Room with D00/Inner and D01–D31. Start clean on Gold coin (gold-coin) with tile 1 at (0, 0) or Coin spin (coin-spin) with gold-coin and coin-edge at eight ticks each.

## Control

The upper-right Cancel button in the built-in project browser. Compare [Tiles Import Picker Cancel](../../tiles/119-picker-cancel/review.md) and the [project dialog’s Cancel hint](../../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml). Click, press Esc from any row, or Tab from Up and activate Cancel with Enter or Space.

## Expected behavior

One cancellation at any depth returns to the same mode and selection. It must preserve pending fields, unsaved edits and both history directions. A second click must not save or reopen the browser. The next deliberate Open folder starts at A. Cancelling never creates a project or adds an edit. Only a confirmed frame or part change enters history.

## Validation method

Use isolated Linux Xvfb with X11 EGL at 848 × 620 and 1160 × 820. Check hover, hit bounds, rapid clicks over Save and Open folder, focus loss, keyboard cancellation, a failed navigation and retry, a pending field, Undo, Redo, branching, failed Save and retry, discard through close and replacement, and restart. Compare part offsets, frame selection and ticks, dirty state, both manifests and the empty nested directory. Recheck a neighboring Tiles route.

The [capture helper](../../../../.agents/skills/validate-tiles-control/scripts/capture.py) recorded paced window states and marked the pointer with a ring on MARCIO-DIAS. S01–S04 show the earlier hint. S05 onward use the project dialog’s wording in the project picker. S11–S14 use a temporary Go build overlay to log the time and coordinates of each press and whether it passed the existing filter. The trace did not change the guard interval.

[Browser tests](../../../../internal/smsengine/gui/editor/file_browser_test.go) check nested keyboard cancellation with a pending frame duration, a fresh confirmation and a single Undo. They also cover the two underlying toolbar actions in both sizes. The editor, shared UI, interaction, history and UI generator tests passed. Editor and generator vet, generated UI and frontend dependency checks passed.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The two pickers use the same 104 × 34 button, right margin, hit bounds, pointer and focus outline. The project hint now matches the dialog and fits at both widths in S05 and S08. Cancel stays available on empty and failed listings. |
| Use and usability | Pass | S02, S03, S08 and S09 close the project browser at any depth by pointer, Esc, Enter or Space. S07 and S11 record a separate artwork picker timing discrepancy and retest. |
| Undo | Pass | S01 restores the saved offset. S04 reverses the append. S09 reverses just the duration. |
| Redo | Pass | S02 keeps a pending Redo across cancellation. S06 keeps the new branch and S09 restores 28 ticks. |
| Save | Pass | S05 checks a rejected save, blocked shortcuts while browsing and a successful explicit retry. S06 verifies the saved offset after restart. |
| Discard changes | Pass | S06 cancels and confirms close. S10 cancels and confirms replacement. |
| Runtime calls | Pass | S01–S12 and the dispatch tests check which surface receives each activation. |
| Package imports | Pass | Checked direct imports with go list. Project, history, edit and actor have no transitive frontend or Ebitengine dependencies. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S05 and S08 explain how to return with edits intact. The next visible editor state shows the same part or frame. |
| Repeated work | The cancellation path releases the picker. It never calls project load or Save. S02 and S03 start a deliberate new visit at A. |
| Undo unit | S09 confirms the pending duration after returning. Undo restores the appended frame at eight ticks. |
| Repeated activation | S11–S12 check the [click filter](../../../../internal/frontend/interaction/click.go) with measured intervals. Its [boundary tests](../../../../internal/frontend/interaction/click_test.go) distinguish 399 ms from 400 ms and movement beyond four pixels. |
| Cancellation and focus | S03 returns from another window before Enter. S04 and S09 keep the draft separate from the key used to exit the picker. |

## Scenarios

### S01 — Cancel over Save at 848 × 620

**Steps** Move Gold coin to X=8. Enter B/D00, hover Cancel, click one pixel outside its left edge at (725, 33), then double-click inside at (740, 34). Undo and redo.

![The outside click leaves the picker open and the pair returns to the unsaved part at X=8](S01.gif)

**Result** Partial. The bounds and repeat guard worked. Undo returned to clean X=0 and Redo restored X=8. The generic picker hint omitted Esc and the effect on unsaved work. S05 checks the project-specific hint.

### S02 — Cancel with a child focused and Redo pending at 848 × 620

**Steps** Reopen from S01. Enter B/D00 and Tab twice to Inner. Press Esc and undo the move. Reopen, enter Inner, click Cancel and redo.

![Esc from a focused child resumes the moved part and clicking Cancel in Inner preserves Redo](S02.gif)

**Result** Pass. Both visits started at A. One Esc returned to the part at X=8. Cancelling from the empty directory preserved the clean state and the pending Redo. Neither manifest changed and Inner stayed empty.

### S03 — Cancel over Open folder at 1160 × 820

**Steps** Append Gold coin to Coin spin, enter B/D00/Inner and double-click Cancel at (1106, 32). Open the browser again and Tab from Up to Cancel in B/D00. Switch to another window, return and press Enter while hovering Inner. Undo and redo.

![The browser stays closed after the pair and Enter follows the focus outline back to frame three](S03.gif)

**Result** Partial. The old hint offered no keyboard route. Both activations restored frame three, and the explicit second visit started at A. History moved from 24 ticks to 16 and back to 24. S08 checks the updated hint.

### S04 — Keep a pending duration through Space at 1160 × 820

**Steps** Continue S03. Type 12 into the third frame’s Duration field. Browse B/D00, Tab to Cancel and press Space. Press Esc in the editor, then Undo and Redo.

![The unconfirmed 12 remains visible after Space and a separate Esc cancels the field](S04.gif)

**Result** Pass. The draft returned without a trailing space. The timeline remained at eight ticks per frame. Esc cancelled only the draft and the next Undo reversed the append. Redo restored the three frames. Neither manifest changed.

### S05 — Recheck the hint and retry Save at 848 × 620

**Steps** Move Gold coin to X=8. Deny writes to A and try Ctrl+S. Restore write access. Browse B/D00 and hover Cancel. Try Ctrl+S and Ctrl+Z in the picker. Double-click Cancel over Save, then press Ctrl+S in the editor.

![The compact hint explains Esc and retained edits and the user saves the move after returning](S05.gif)

**Result** Pass. The full project hint fit. Neither shortcut ran in the browser and the pair did not save. The failed save and cancellation left both files unchanged. Explicit retry saved X=8 in A. B stayed unchanged.

### S06 — Branch and discard on close at 848 × 620

**Steps** Continue S05. Move to X=16, undo and browse to B/D00/Inner. Press Esc. Move to X=0 and try Redo. Cancel close once, close again with discard and restart A.

![The branch stays at X=0 and restarting restores the saved X=8](S06.gif)

**Result** Pass. Esc preserved the saved position at X=8. The new move replaced Redo. Cancelling close kept X=0. Restart recovered (8, 0) with the saved manifest intact.

### S07 — Check the neighboring artwork picker under load at 848 × 620

**Steps** Continue S06. Choose Tiles Import, browse B/D00, hover Cancel and send two clicks at (785, 33) with a scheduled interval of 200 ms. Try returning to Sprites.

![The artwork picker closes but the project picker opens on top of Tiles](S07.gif)

**Result** Fail in this run. The project browser appeared. Both files stayed intact. This run had no timing trace, so the interval between processed clicks is unknown. S11 repeats this route in isolation.

### S08 — Cancel after a directory error at 1160 × 820

**Steps** Append Gold coin. In B/D00 remove the empty Inner directory externally and click its stale row. Hover and double-click Cancel over Open folder. Restore Inner, open it on retry, Tab to Cancel and press Space. Undo and redo.

![The wide project hint remains visible after a failed read and the retry reaches Inner](S08.gif)

**Result** Pass. The missing path stayed visible alongside the full hint. Cancellation restored frame three without reopening the browser. Retry succeeded, Space returned to the same frame and history reversed and restored the append. Both files were unchanged.

### S09 — Separate Esc from duration confirmation at 1160 × 820

**Steps** Continue S08. Type 12 as frame three’s duration. Focus Inner in the picker, hover Cancel and press Esc. Press Enter in the editor, then Undo and Redo.

![Esc resumes the 12 tick draft and Enter changes the total to 28 ticks](S09.gif)

**Result** Pass. Esc restored the draft at the original total of 24 ticks. Only Enter changed the duration. Undo restored 24 and Redo restored 28 ticks without writing either file.

### S10 — Cancel before switching projects at 1160 × 820

**Steps** Continue S09. Click Cancel inside Inner. Reopen B, choose the footer Open folder and cancel replacement. Undo and redo the duration. Repeat the switch, confirm discard and restart A.

![The nested cancellation keeps frame three and the later switch opens Second Room only after confirmation](S10.gif)

**Result** Pass. Both cancellations retained the 28 tick animation. Undo and Redo worked. Confirmed discard opened B on Tiles and A reopened with the original two frames at 16 ticks. The original manifests matched and Inner stayed empty.

### S11 — Time the artwork picker route at 848 × 620

**Steps** Move Gold coin to X=8. Repeat the S07 route in isolation with timing enabled. Return to Sprites.

![Cancelling the artwork picker restores Tiles and the unsaved pose remains available in Sprites](S11.gif)

**Result** Pass. The editor processed the presses 256 ms apart. Only the first passed the filter. Tiles stayed visible and Sprites retained X=8. Both original files were unchanged.

### S12 — Time both exposed toolbar targets at 848 × 620

**Steps** Continue S11. Open the project browser at B/D00 twice. Double-click Cancel at (785, 33) and then (740, 33) on the second visit. Undo after returning to Sprites.

![Both project picker cancellations retain the move and one Undo restores the saved pose](S12.gif)

**Result** Pass. Dispatch measured 249 ms over Open folder and 234 ms over Save. The second press of each pair was filtered. X stayed at 8 until Undo and neither manifest changed.

### S13 — Repeat artwork cancellation under load at 848 × 620

**Steps** Repeat S11 while a second Xvfb session runs the editor suite twice.

![The timed artwork cancellation under load returns to Tiles and keeps the sprite move](S13.gif)

**Result** Pass. The measured interval was 337 ms. Only the first click passed the filter. The project browser remained closed. The cause of S07 is still unknown.

### S14 — Repeat project cancellation under load at 848 × 620

**Steps** Continue S13. Repeat S12 while the editor tests continue on the other display.

![Two timed attempts over Open folder and Save both resume Sprites with the same offset](S14.gif)

**Result** Pass. The measured intervals were 280 ms over Open folder and 235 ms over Save. Both second clicks were consumed. Undo restored X=0. Neither manifest changed. The repeated editor suite passed.

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes browser input ahead of toolbar actions, history and actor fields. The [file browser](../../../../internal/smsengine/gui/editor/file_browser.go) checks Esc before row navigation. A click inside Cancel or [keyboard activation](../../../../internal/smsengine/gui/editor/import_focus.go) with Cancel focused produces the same outcome. The [project picker controller](../../../../internal/smsengine/gui/editor/workspace_dialog.go) releases the browser and claims the input. It never sends a destination to the shell on this route.

The [shared dialog text](../../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml) reaches the project browser and [project dialogs](../../../../internal/smsengine/gui/editor/shell/dialog.go) through the [session generator](../../../../internal/uigen/session.go). The [artwork picker](../../../../internal/smsengine/gui/editor/import_picker.go) keeps its own hint and returns to Tiles or a pending import. Both use the [same repeat filter](../../../../internal/frontend/interaction/click.go). [Actor fields](../../../../internal/smsengine/gui/editor/actors.go) receive the next independent editor input.

```mermaid
sequenceDiagram
    actor User
    participant W as Workspace
    participant B as Browser
    participant E as Sprite editor
    User->>W: Click or key while browsing
    W->>B: Update picker
    alt Click outside controls
        B-->>W: Stay in browser
    else Esc or activate Cancel
        B-->>W: Cancel with no path
        opt Click on Cancel
            W->>W: Arm repeat filter at pointer
        end
        W->>W: Release picker and consume input
        W-->>User: Show same mode, selection and draft
        opt Nearby second click within interval
            User->>W: Click at same position
            W->>W: Consume repeat before toolbar dispatch
        end
        User->>W: Fresh editor input
        W->>E: Resume editing
    end
```

Selected direct imports relative to internal. The history and project packages are used for the surrounding edits and saves. Cancellation ends in the workspace.

```mermaid
flowchart LR
    W["smsengine/gui/editor"] --> S["editor/shell"]
    W --> T["editor/tiles"]
    W --> I["frontend/interaction"]
    W --> U["frontend/ui"]
    S --> I
    S --> U
    T --> U
    T --> I
    U --> I
    W --> P["editor/project"]
    W --> H["smsengine/history"]
    T --> H
    P --> A["romkit/actor"]
    H --> A
    H --> E["edit"]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Workflow | Use the existing project dialog hint to explain Esc and retention of edits. | Shell and workspace | Implemented | [Shared label](../../../../internal/uigen/session.go), [browser](../../../../internal/smsengine/gui/editor/file_browser.go), [S05](S05.gif) and [S08](S08.gif). |
| R02 | Code | Protect the pending frame duration against Esc, Enter and Space while the browser owns input. | Workspace | Implemented | [Nested cancellation test](../../../../internal/smsengine/gui/editor/file_browser_test.go), [S04](S04.gif) and [S09](S09.gif). |
| R03 | Code | Keep the existing repeat filter and verify the processed intervals over both toolbar actions. | Workspace | Implemented | [Boundary tests](../../../../internal/frontend/interaction/click_test.go), [S12](S12.gif) and [S14](S14.gif). The untraced neighboring run is recorded separately in S07. |

## File review

**Reviewer notes**

**Feedback log**

Scripted Linux Xvfb only. No unaided artist trial or physical desktop testing. The neighboring Tiles Import result in S07 did not recur in the two timed runs. Its original processed interval is unknown. The project picker passed at both sizes.
