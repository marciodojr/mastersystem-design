# M139 · Folder list

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Review procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted retest. A double-click enters one level, resizing keeps the focused row visible and the footer distinguishes a long list from a directory without subfolders.

## Process

Find a nested folder while editing Gold coin or Coin spin. Check the directory before opening a second project. Cancel and continue editing the same asset.

## Starting point

Base `17dd65db` with the local [Open folder changes](../139-open-folder/review.md). Use isolated [Pickup Room](../../../../romkit/examples/gopickuproom/) copies A and A/B, a private library and a PATH without Zenity. B is named Second Room. Add 32 directories D00 through D31 in B beside cmd. Start A clean with Gold coin (gold-coin) selected, tile 1 at (0, 0). Coin spin (coin-spin) starts with gold-coin and coin-edge for eight ticks each.

## Control

Open folder → directory rows in the built-in browser. Compare the [Tiles Import folder row](../../tiles/119-folder-row/review.md) and [keyboard and wheel navigation](../../tiles/119-picker-navigation/review.md). Try pointer clicks, rapid repeats, the wheel, Tab, Shift+Tab, Up, Down, Enter, Space and Esc.

## Expected behavior

Each activation enters one directory. Keyboard focus stays visible when scrolling or resizing. Enter opens the outlined row. Browsing leaves both files and A’s current edit, selection and undo history intact. Only the separate Open folder action can request replacement.

## Validation method

Run SMS Engine on Linux Xvfb with X11 EGL at 848 × 620 and 1160 × 820. Check a double-click on B over D00, focus near the end of a long list through a resize, mixed wheel and keyboard input, a missing folder and retry, cancellation, history, failed Save and retry, branching, discard and reopening. Compare the paths, focus borders, pose offsets, frame ticks and both manifests.

The recordings show paced application states with a yellow ring at the pointer. S01–S03 use the original row handling. S04–S10 retest navigation and recovery. S11–S12 repeat the navigation checks with the revised footer.

The [browser tests](../../../../internal/smsengine/gui/editor/file_browser_test.go) reproduced both failures before the fixes. They now exercise repeated clicks at both sizes, resizing in both directions in both pickers, the last visible range and a missing directory followed by a successful retry. The editor, interaction, shared UI, history and UI generator tests passed under Xvfb. Editor vet, generated UI and frontend dependency checks passed.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The project and Tiles Import pickers share 33 px rows on a 36 px spacing, hover labels, focus outlines and hit testing. S08 and S12 distinguish the hovered row from keyboard focus. Files are absent from the project list. |
| Use and usability | Pass | S01 and S03 expose skipped levels and hidden focus. S04–S06 and S11–S12 show one level per double-click, visible focus and accurate counts. |
| Undo | Pass | S04 reverses one move to X=0. S06 reverses one append to 16 ticks. |
| Redo | Pass | S04 and S06 restore the edits. S07 keeps a different move after branching. |
| Save | Pass | S07 confirms failed Save, browsing, retry and restart. S08 blocks Ctrl+S while browsing. |
| Discard changes | Pass | S07 checks cancellation and discard on close. S10 checks both during project replacement. |
| Runtime calls | Pass | S04, S08–S10 and the dispatch tests cover directory reads, input capture and the separate replacement action. |
| Package imports | Pass | Checked direct imports with go list and verified that project, history, edit and actor have no transitive frontend or Ebitengine dependency. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S11 shows a changed path, range, error and empty state in sequence. S12 shows the Browse folder D08 hint. |
| Repeated work | S04 enters successive levels at the same position. S09 and S11 repeat a rejected operation with the pointer and keyboard. |
| Undo unit | S04 and S06 each return to clean in one undo step. Browsing adds no step. |
| Repeated activation | S04 stops at B. A later click at the same position still enters D00. The [shared click guard](../../../../internal/frontend/interaction/click.go) uses 400 ms and four pixels. |
| Cancellation and focus | S06 and S12 keep the outlined row visible after shrinking. S08 restores keyboard focus after switching windows. Esc resumes the animation. |

## Scenarios

### S01 — Double-click a parent at 848 × 620

**Steps** Move tile 1 of Gold coin to X=8. Open the browser and double-click B at (103, 90). Press Esc.

![The path jumps from A to B/D00 and Escape returns to Gold coin](S01.gif)

**Result** Fail before the fix. D00 occupied the same position as B and received the second click. Esc restored the unsaved move. Neither manifest changed.

### S02 — Focus a row near the end at 1160 × 820

**Steps** Append Gold coin to Coin spin, enter B with a single click and press Shift+Tab four times from Up.

![The list scrolls to show D15 through cmd with D31 outlined](S02.gif)

**Result** Pass at this size. Focus traversed Open folder, Enter path and cmd before reaching D31. Keep the browser open for S03.

### S03 — Shrink the focused list to 848 × 620

**Steps** Resize S02 without moving focus. Press Enter, check the path and press Esc.

![D15 through D26 are visible but Enter opens D31](S03.gif)

**Result** Fail before the fix. The focus border disappeared while D31 remained active. Esc returned to frame three of three at 24 ticks. Both manifests were unchanged.

### S04 — Repeat the pointer route at 848 × 620

**Steps** Repeat S01. Pause after the pair, then click once for D00 and again for Inside. Press Esc, Ctrl+Z and Ctrl+Y.

![The double-click stops at B and subsequent clicks reach D00 and Inside before undo and redo](S04.gif)

**Result** Pass. Each intended level appeared. The pose returned at X=8, became clean at X=0 and returned to unsaved X=8. Neither file changed.

### S05 — Repeat reverse traversal at 1160 × 820

**Steps** Repeat S02 with the updated browser. Check the outline before shrinking.

![The third frame is selected before browsing and D31 is outlined near the bottom](S05.gif)

**Result** Pass. The last 18 entries were visible and D31 retained focus. Continue in S06.

### S06 — Keep the active row visible at 848 × 620

**Steps** Shrink S05, press Enter and cancel browsing. Undo and redo the append.

![D31 stays outlined at the bottom, Enter opens it and history restores the third frame](S06.gif)

**Result** Pass. The list moved to D20 through D31. Enter matched the border. Undo restored two frames and 16 ticks, Redo restored three and 24 ticks. Both files stayed unchanged.

### S07 — Browse between a failed Save and retry at 848 × 620

**Steps** Continue S04. Remove write permission on A, try Ctrl+S and restore permission. Tab twice and press Enter from the browser header to enter B. Scroll to the end, click D31, press Esc and save again. Move to X=16, undo, move to X=0 and try Redo. Cancel close once, then close with discard and restart A.

![Save fails, browsing preserves the move and reopening recovers the successful save](S07.gif)

**Result** Pass. The failure and navigation preserved both manifests. Retry saved X=8. The replacement move stayed at X=0 after Ctrl+Y. Restart recovered (8, 0) and B was untouched.

### S08 — Mix wheel, keys and window focus at 1160 × 820

**Steps** Append Gold coin, double-click B and Tab twice. Scroll down two wheel steps, press Up once and Down twice. Focus another window and return. Press Space, then Tab twice and Enter. Try Ctrl+S and Ctrl+Z before Esc. Undo and redo in the editor.

![Focus moves from D00 to D06, D05 and D07, then Space enters D07 and Enter reaches Scenes](S08.gif)

**Result** Pass. With the pointer over D12, Space followed the outline to D07. The browser blocked project shortcuts inside Scenes. Esc restored frame three. Undo and Redo showed 16 and 24 ticks. Neither manifest changed.

### S09 — Retry a missing directory at 1160 × 820

**Steps** Continue S08. Enter B and remove the empty D06 directory externally. Click its row, recreate the directory and click the same row. Press Esc.

![The path stays at B on error and the restored D06 opens on retry](S09.gif)

**Result** Pass. The browser reported the missing path and kept the list available. Retry reached D06 without creating a manifest. A retained the third frame and neither project file changed.

### S10 — Separate browsing from replacement at 1160 × 820

**Steps** Continue S09. Browse B, scroll to the bottom and choose Open folder. Cancel the prompt, undo and redo. Enter B again and confirm discard at the prompt. Reopen A.

![The prompt names B, cancellation preserves history and confirmed discard opens Second Room on Tiles](S10.gif)

**Result** Pass. Only the footer action requested replacement. Cancelling preserved the 16 and 24 tick history states. Restart showed A’s original two frames. Neither manifest changed.

### S11 — Check the footer and error priority at 1160 × 820

**Steps** Append Gold coin, double-click B, Tab twice and scroll down two steps. Remove D06, press Enter, recreate it and press Enter again. Go Up, scroll to the end and focus D31 with Shift+Tab four times.

![Ranges change from 1–18 to 7–24, a missing path replaces the count, retry shows no subfolders and Up returns to B](S11.gif)

**Result** Pass. The error took precedence over the range. The restored directory showed no subfolders. B showed 16–33 of 33 at the end. Continue in S12.

### S12 — Check counts and file filtering at 848 × 620

**Steps** Shrink S11. Press Enter on D31 and Esc. Reopen the browser, double-click B, scroll to the end and back, hover D08 and click it. It contains only unused.png. Press Esc.

![D31 stays outlined in rows 21–32 and the footer identifies D08 as having no subfolders](S12.gif)

**Result** Pass. The range followed the focus and then showed 1–12 and 22–33 of 33 on the second visit. D08 offered no file rows and gained no manifest. Esc restored the unsaved third frame at 24 ticks. Both project files were unchanged.

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) filters a repeated click before it can reach the newly exposed row. The [project picker](../../../../internal/smsengine/gui/editor/workspace_dialog.go) and [Tiles Import](../../../../internal/smsengine/gui/editor/import_input.go) use the same [browser update and layout](../../../../internal/smsengine/gui/editor/file_browser.go) and [keyboard helpers](../../../../internal/smsengine/gui/editor/import_focus.go). A directory read changes browser state only. The [Open folder review](../139-open-folder/review.md#code-and-packages) follows the separate confirmation and load path.

```mermaid
sequenceDiagram
    actor User
    participant W as Workspace
    participant B as Browser
    participant FS as Filesystem
    participant S as Shell
    User->>W: Pointer, key, wheel or resize
    alt Guarded second click
        W->>W: Consume repeat
    else Browser owns input
        W->>B: Update focus and visible rows
        alt Activate directory
            B->>FS: ReadDir on child path
            alt Read succeeds
                FS-->>B: Entries
                B->>B: List directories and focus Up
                B-->>W: Stay in browser
                opt Pointer entry
                    W->>W: Guard the next click
                end
            else Read fails
                FS-->>B: Error
                B->>B: Keep path and rows, show error
            end
        else Cancel
            B-->>W: Resume edit with same history
        else Open folder button
            B-->>W: Select displayed directory
            W->>S: ConfirmFolder
        end
    end
```

Selected direct imports relative to internal. The workspace owns picker state. Directory navigation bypasses project loading and history.

```mermaid
flowchart LR
    W["smsengine/gui/editor"] --> T["editor/tiles"]
    W --> S["editor/shell"]
    W --> I["frontend/interaction"]
    W --> U["frontend/ui"]
    T --> I
    T --> U
    S --> I
    S --> U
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
| R01 | Code | Share the Tiles Import guard for folder entry and cancellation. | Workspace | Implemented | [Browser](../../../../internal/smsengine/gui/editor/file_browser.go), [S01](S01.gif) and [S04](S04.gif). |
| R02 | Workflow | Keep the focused row visible through a resize. | Workspace | Implemented | [Regression tests](../../../../internal/smsengine/gui/editor/file_browser_test.go), [S03](S03.gif) and [S06](S06.gif). |
| R03 | Workflow | Distinguish a list with more rows from one with no subfolders. Keep errors visible. | Workspace | Implemented | [Footer](../../../../internal/smsengine/gui/editor/file_browser.go), [S11](S11.gif) and [S12](S12.gif). |

## File review

**Reviewer notes**

**Feedback log**

Scripted Linux desktop checks only. No unaided artist trial or other platform was observed. Up and the browser footer actions retain separate checklist rows.
