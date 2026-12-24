# M139 · Browser Open folder

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Review procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted retest. The footer opens the displayed path. A rapid second click stays out of the new project, and a missing destination at discard confirmation leaves the edit recoverable.

## Process

Open Second Room while working on a pickup. Check the proposed destination before deciding whether to leave Pickup Room. Try a cancelled switch and a failed switch, then recover the edit.

## Starting point

Base `17dd65db` with local [Open folder](../139-open-folder/review.md), [Folder list](../139-folder-list/review.md) and [Up](../139-up/review.md) changes. Use clean, disposable [Pickup Room](../../../../romkit/examples/gopickuproom/) copies A and A/B with a private library and no Zenity on PATH. B is named Second Room with subfolders D00–D31 and cmd. For overlap checks give B five additional tile sets. Gold coin (gold-coin) starts with tile 1 at (0, 0). Coin spin (coin-spin) loops over gold-coin and coin-edge at eight ticks each.

## Control

The bottom-right Open folder action in the built-in project picker. Compare the [Tiles project switch](../../tiles/114-open-folder/review.md) and [shared folder controls](../139-folder-list/review.md). Click with a child outlined or move focus to the button with Shift+Tab from Up and activate with Enter or Space.

## Expected behavior

The path in the header is the destination. A focused child only becomes the destination when entered. One request should open the displayed project on Tiles with fresh history, or ask about unsaved edits first. Cancelling or failing must retain the edit, history and files. Only a successful switch should replace A. A repeated click must leave the new project’s initial selection intact.

## Validation method

Use isolated Linux Xvfb with X11 EGL at 848 × 620 and 1160 × 820. Compare a clean double-click over the next workspace with a single click. Focus a child and check the header, hover hint, discard prompt and final project. Try a missing destination, invalid manifest, retry, interrupted focus and both keyboard routes. Move the coin or append one frame. Check offsets, ticks, Undo, Redo, branching, failed Save and retry, both discard routes, restart and saved bytes.

Linux Xvfb on MARCIO-DIAS with X11 EGL. The [capture helper](../../../../.agents/skills/validate-tiles-control/scripts/capture.py) recorded paced application states. The ring marks the pointer. For clean switches, place two clicks about 200 ms apart at the top edge of Open folder and try a separate click after the workspace appears. The test projects contain only temporary copies.

S01–S02 used invalid tile IDs in the extra sets. They cover invalid project recovery. S03–S04 repeat the clean switch with valid IDs. S05–S12 include the first click guard. S13–S14 add the destination check. The wider test run then reproduced the double-click failure when opening took longer than the guard interval. S15–S17 repeat the switch with the guard starting after the view is ready.

Both [browser regression tests](../../../../internal/smsengine/gui/editor/file_browser_test.go) failed before their respective fixes and passed three consecutive runs after the final change. The editor, interaction, shared UI, history and UI generator tests passed. Editor vet, generated UI and frontend dependency checks passed.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | S07–S09 and S16–S17 check the 150 × 36 footer button, 12 px gap from Enter path, hover hint, pointer bounds and focus border. Like Tiles, both modes use the same picker. The button stays available in empty directories because opening can initialize a project. |
| Use and usability | Pass | S07 and S09 identify B with a child outlined. S13 retains A if B disappears. S14 initializes a real empty directory. |
| Undo | Pass | S07 restores X=0. S09, S10 and S13 restore two frames and 16 ticks. |
| Redo | Pass | S07 restores X=8. S10 restores frame three. S08 keeps the replacement branch after Undo. |
| Save | Pass | S08 checks failed Save, cancellation, retry, disk contents and restart. |
| Discard changes | Pass | S07 and S11 cancel and confirm replacement. S08 checks both close choices. S13 preserves unsaved work through failed replacement. |
| Runtime calls | Pass | S09–S14 and the browser tests cover failed reads, cancellation, rechecking the directory and the project handoff. |
| Package imports | Pass | Verified direct imports with go list. Project, history, edit and actor have no transitive frontend or Ebitengine dependency. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S07 shows the destination before discard. S09 keeps the list on a failed read. S10 and S13 show the path field on failed replacement. |
| Repeated work | The picker reads the directory on activation. The workspace checks existence after the prompt. The project opens only on the clean or confirmed route. |
| Undo unit | S07 and S13 return to clean in one step. S11 shows that B starts with fresh history. |
| Repeated activation | S16–S17 preserve the first sheet through the pair and accept a fresh click. The [interaction tests](../../../../internal/frontend/interaction/click_test.go) cover the 400 ms and four-pixel boundaries. |
| Cancellation and focus | S07 cancels by pointer and S08 by keyboard. S10 switches windows before activating the focused footer with Enter. |

## Scenarios

### S01 — Reject invalid tile references at 848 × 620

**Steps** From clean Coin spin enter B. Press Tab twice to focus D00. Hover the footer and double-click at (728, 563). Click again after the response.

![The picker highlights D00 and the correction dialog reports an invalid sheet in B](S01.gif)

**Result** Partial. The path field named B and the browser rejected its invalid tile ID 0. A stayed open and both manifests were unchanged. S03 repeats the intended switch.

### S02 — Reject invalid tile references at 1160 × 820

**Steps** Repeat S01 at (1040, 763).

![At the wider size the correction field still names B and reports the invalid sheet](S02.gif)

**Result** Partial. The failed load preserved the original animation and files. S04 repeats the switch with valid references.

### S03 — Double-click over the fourth tile-set card at 848 × 620

**Steps** Give the five additional sets in B valid IDs 199–203 for their one-cell sheets. Repeat S01 and inspect the active sheet before the later click.

![The clean switch opens Second Room with Sheet 4 already selected](S03.gif)

**Result** Fail. The destination was B as expected, but the second click opened Sheet 4. The default sheet should have stayed active. Both files were unchanged.

### S04 — Double-click over the sixth card at 1160 × 820

**Steps** Repeat S02 with the corrected sets. Inspect the first sheet and click the same point again after the pause.

![The default sheet appears first and the later click selects Sheet 6](S04.gif)

**Result** Pass in this recording. The [dispatch test](../../../../internal/smsengine/gui/editor/file_browser_test.go) reproduced a second click reaching Sheet 6 at this size before the fix. The timing varied with loading.

### S05 — Check the first guard at 848 × 620

**Steps** Repeat S03. Leave D00 outlined while hovering the footer, double-click and pause before clicking the card.

![The default sheet stays active until a separate click selects Sheet 4](S05.gif)

**Result** Pass in this run. The clean switch showed Second Room on its first sheet. A later click selected Sheet 4. Neither manifest changed.

### S06 — Check the first guard at 1160 × 820

**Steps** Repeat S04 with the first guard.

![The initial sheet remains visible until the deliberate click on Sheet 6](S06.gif)

**Result** Pass in this run. The later integration test exposed a timing gap at both sizes. S15 and S16 check the revised implementation.

### S07 — Check the discard destination with a child focused at 848 × 620

**Steps** Move Gold coin to X=8. Enter B, Tab twice to D00 and hover Open folder. Click just outside at (828, 580), then double-click inside at (728, 563). Click Cancel on the prompt. Undo and redo.

![The outside click keeps D00 focused and the discard prompt names B before the pose returns](S07.gif)

**Result** Pass. The outside click left the browser open. The pair produced a single question for B. Cancel restored the unsaved pose at (8, 0). Undo returned X to 0 and Redo to 8. Both manifests were unchanged.

### S08 — Recover a failed save and branch at 848 × 620

**Steps** Continue S07. Deny writes on A and press Ctrl+S. Restore permission. Enter B, Shift+Tab to Open folder and press Space with the pointer over D00. Press Esc and save again. Move to X=16, undo, move to X=0 and try Redo. Cancel close once, then discard on close and reopen A.

![Space targets B, cancellation keeps the pending move and reopening recovers the successful save](S08.gif)

**Result** Pass. The failed save and cancelled prompt left A unchanged. Retry saved X=8. Ctrl+Y kept the new X=0 branch. Restart recovered (8, 0). B stayed unchanged.

### S09 — Move the destination before activation at 1160 × 820

**Steps** Append Gold coin, browse B and focus D00. Scroll to the end. Move B aside and click Open folder. Restore B and click again. Cancel the prompt and try Undo and Redo.

![The picker keeps the scrolled list on a missing-path error and a retry proposes B](S09.gif)

**Result** Pass. The first attempt kept the browser open. The second identified B even with a child outlined. Esc restored frame three. Undo and Redo showed 16 and 24 ticks. Both manifests matched their initial bytes.

### S10 — Reject a broken manifest after confirmation at 1160 × 820

**Steps** Continue S09. Replace B’s scratch manifest with incomplete JSON. Enter B, focus the footer with Shift+Tab, focus another window and return. Press Enter, confirm discard and press Esc in the correction dialog. Restore B’s manifest. Undo and redo.

![The path error leaves Pickup Room available and the third frame can be undone and redone](S10.gif)

**Result** Pass. Enter reached the correct prompt after focus returned. Loading failed before replacement. A retained the unsaved animation and both history directions. The broken input remained untouched until restored externally.

### S11 — Complete the corrected switch at 1160 × 820

**Steps** Repeat the keyboard route from S10. Click Discard changes, try Ctrl+Z on Tiles and restart A.

![The prompt names B, Second Room opens on Tiles and A reopens with the original two frames](S11.gif)

**Result** Pass. The new workspace had no prior edit to undo. Both files matched their original bytes.

### S12 — Move the destination during confirmation at 848 × 620

**Steps** Append Gold coin, enter B, focus D00 and click Open folder. While the prompt is visible, rename B to Moved. Press Enter, Esc and Ctrl+Z.

![A newly created blank project named B replaces the unsaved animation](S12.gif)

**Result** Fail. The missing directory was recreated with a new manifest. The editor switched to blank B and the pending frame was lost. A and the moved project retained their original files.

### S13 — Keep the edit when the destination vanishes at 848 × 620

**Steps** Repeat S12. Check the missing path, press Esc and undo. Restore B, redo the append, reopen the browser and repeat the confirmed switch.

![The error keeps A editable, then the restored destination opens Second Room](S13.gif)

**Result** Pass. The editor created no directory or manifest at the missing path. Esc retained frame three. Undo and Redo showed 16 and 24 ticks. The retry named and opened B. Neither original file changed.

### S14 — Initialize a real empty directory at 1160 × 820

**Steps** Append Gold coin and enter B/D01. Click Open folder and cancel the discard prompt. Return to D01, Shift+Tab to Open folder, press Space and confirm. Reopen A.

![Cancellation leaves the folder empty and confirmation opens a new project named D01](S14.gif)

**Result** Pass. The first attempt left D01 empty and A unsaved. Confirmation created smsengine.json and cmd/main.go in D01. A reopened at 16 ticks and both original manifests were unchanged.

### S15 — Attempt the final compact retest at 1160 × 820

**Steps** Request the compact size under load and repeat the S03 coordinates.

![The application returns to wide dimensions and the intended compact clicks miss the browser](S15.gif)

**Result** Partial. The window returned to 1160 × 820 after the initial size check. The browser never opened. The manifests stayed unchanged. S17 repeats the intended task after allowing startup to settle.

### S16 — Guard the new view at 1160 × 820

**Steps** Repeat S04 with the guard starting when the project finishes loading.

![The wide picker opens B on the default sheet and a separate click selects Sheet 6](S16.gif)

**Result** Pass. The double-click left the first sheet active. The fresh click opened Sheet 6 without changing either manifest.

### S17 — Guard the new view at 848 × 620

**Steps** Repeat S03 with the revised guard and verify the compact frame dimensions.

![At minimum size the default sheet remains selected until a later click opens Sheet 4](S17.gif)

**Result** Pass. D00 retained the outline until activation. B opened on its default sheet. The next independent click selected Sheet 4. Neither file changed.

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) gives the [browser](../../../../internal/smsengine/gui/editor/file_browser.go) the input. Click and [keyboard activation](../../../../internal/smsengine/gui/editor/import_focus.go) share one selection branch. It reads the displayed directory and passes its path to the [folder controller](../../../../internal/smsengine/gui/editor/workspace_dialog.go). The [shell](../../../../internal/smsengine/gui/editor/shell/dialog.go) uses the [replacement prompt](../../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml) when needed. The [workspace open callback](../../../../internal/smsengine/gui/editor/assets.go) checks the picked path again after confirmation before [project.Open](../../../../internal/smsengine/gui/editor/project/project.go) can initialize a missing project. A path supplied by typing can still name a new directory.

The [repeat filter](../../../../internal/frontend/interaction/click.go) starts after the synchronous call to ConfirmFolder returns. On a clean switch this covers the new [sheet cards](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go). The inner call ordering follows the source, with the UI transitions and file contents checked by the scenarios.

```mermaid
sequenceDiagram
    actor User
    participant W as Workspace
    participant B as Browser
    participant S as Shell
    participant P as Project
    User->>W: Activate browser Open folder
    W->>B: Check displayed directory
    alt Directory unavailable
        B-->>W: Keep list and show error
    else Directory readable
        B-->>W: Select header path
        W->>S: ConfirmFolder
        opt Unsaved edit or draft
            S-->>User: Show destination and ask about discard
            User->>S: Cancel or confirm
        end
        alt Cancelled
            S-->>W: Resume original edit
        else Clean or confirmed
            S->>W: Open callback
            alt Picked directory missing after prompt
                W-->>S: Keep A and show path error
            else Path available
                W->>P: Open or initialize project
                alt Load or preparation fails
                    W-->>S: Keep A and show correction field
                else Ready
                    W->>W: Install views, reset history, show Tiles
                end
            end
        end
    end
```

Selected direct imports relative to internal. The shell invokes the workspace through a callback.

```mermaid
flowchart LR
    W["smsengine/gui/editor"] --> S["editor/shell"]
    W --> T["editor/tiles"]
    W --> I["frontend/interaction"]
    W --> U["frontend/ui"]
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
    P --> F["os"]
    W --> F
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Start repeat protection after project loading so a second click cannot select a sheet. | Workspace | Implemented | [Folder controller](../../../../internal/smsengine/gui/editor/workspace_dialog.go), [S03](S03.gif), [S16](S16.gif) and [S17](S17.gif). |
| R02 | Workflow | Keep edits and offer path correction if the picked directory disappears during confirmation. Keep existing empty folders usable. | Workspace and Shell | Implemented | [Open callback](../../../../internal/smsengine/gui/editor/assets.go), [S12](S12.gif), [S13](S13.gif) and [S14](S14.gif). |
| R03 | Workflow | Keep the header as the destination and document how to reach the footer from Up. | Workspace | Implemented | [Workspace guide](../../../guides/smsengine-workspace.md#edit-and-save), [S07](S07.gif) and [S08](S08.gif). |

## File review

**Reviewer notes**

**Feedback log**

Scripted Linux Xvfb review only. No unaided artist trial or other platform was observed. The presence check covers a missing directory at confirmation. It does not establish the identity of a different directory substituted at the same path. The path field and replacement buttons retain separate checklist rows.
