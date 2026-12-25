# M139 · Sprites tab

[Control checklist](../../../milestones/sprites-control-checklist.md#m139) · [Roadmap](../../../roadmaps/v1.22.0.md#139-entry-standards-and-recovery) · [Inventory](../139-inventory/review.md)

**Review status** Pass on the [redesigned workspace](left-rail.md#desktop-checks). [S15–S20](#s15--return-to-pose-12-at-minimum-size) repeat the original failures and recovery routes. S01–S14 retain the pre-redesign evidence. The verdict is based on scripted use, not an unaided artist trial.

## Process

**Artist task:** Add a second part to Gold coin. Look at the room, return to your work and add another part. Correct the last change without losing the first. Check the result in Coin spin and make its edge pose last longer.

## Starting point

Baseline: revision `791bc074`. Retest: the same base with the local redesign and draft fix. Linux Xvfb, private configuration and library, disposable copies of [Pickup Room](../../../../romkit/examples/gopickuproom/). Start in Tiles with clean history. Gold coin (`gold-coin`) contains tile 1 at (0, 0). Coin spin (`coin-spin`) references Gold coin and Coin edge for eight ticks each.

## Control

Third labeled button in the top navigation, [sprites](../../../../internal/smsengine/gui/editor/shell/ui/navigation.yaml). The tab has no keyboard binding. Compare with Tiles; the two left-rail buttons switch modes inside this tab.

## Expected behavior

The tab should reveal the previous mode, asset and selection, never commit an edit or write a file. A visit to Map or Tiles must not change the next Undo. An artist should be able to identify the next edit target before touching the canvas. Dialogs own input until dismissed.

## Validation method

Compare the library highlight, canvas, selected part or frame, dirty and history indicators and the saved manifest. Use the secondary toolbar and keyboard history routes. Check the selected asset after returning, not just the active tab.

These are scripted desktop checks, not a person's unaided first attempt. The [capture helper](../../../../.agents/skills/validate-tiles-control/scripts/capture.py) recorded paced window states with a ring at the measured pointer, not continuous video. The [Tiles tab review](../../tiles/114-tiles-tab/review.md) is the comparison.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The same labeled button, active highlight, bounds and hint mechanism as Tiles. S15 and S16 show both widths. S20 checks modal isolation. |
| Use and usability | Pass | S15–S17 reveal the right card among identical poses. The header and timeline identify the target. Names and duration drafts return intact, as in Tiles. |
| Undo | Pass | S17–S20 keep the intended asset selected. Confirmation or placement, not visiting a tab, sets the undo boundary. |
| Redo | Pass | S17–S20 restore the selected asset and its data. S18 rejects obsolete Redo and crosses the save point through Tiles. |
| Save | Pass | S18 records a failed write, retry, clean Redo and fresh process. S17 and S19 verify no implicit write. |
| Discard changes | Pass | S17 guards a draft while hidden. S19 and S20 exercise cancel, history, discard and reopen for replacement and close. |
| Runtime calls | Pass | [Trace](#code-and-packages), desktop captures and the two-size dispatch test agree on the separation of navigation and editing. |
| Package imports | Pass | Checked the direct imports below with go list and the frontend dependency audit. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The active tab is Sprites in either mode. The rail and library heading identify the mode; the canvas names the asset. Hover says “Assemble sprites and edit animations”. |
| Repeated work | Switching returns to the live editor. Reselecting the active tab returns before deactivation; neither route opens the project or writes it. |
| Undo unit | Each placement and each confirmed duration is a separate step. Tab visits, including one between Undo and Redo, add none. |
| Repeated activation | Two active-tab clicks 125 ms apart in S01 did not change the part, mode or dirty state. No tab shortcut is defined. |
| Cancellation and focus | S20 blocks navigation through the close dialog. S17 corrects S13: both focus loss and leaving for Map keep the pending name. |

### Fixtures and checks

**Original trials (S01–S14).** Built the desktop app with Go and launched it with `EGL_PLATFORM=x11` under Linux Xvfb (1280 × 960), with a private library and configuration. The app's PATH excluded Zenity to exercise the built-in picker. A helper sent the X11 window-close message. For S02–S03, removed write permission from the disposable project directory only, then restored it. The first attempt to resize during startup was overridden; S08 onward waited for launch and verified geometry before clicking. S04–S07 document the affected trials, not minimum-size evidence.

Compared A's manifest snapshots byte for byte with the original or saved version. The only semantic change on Save was adding tile 2 at (8, 0) and (−8, 0) to Gold coin. Other differences were omitted part and hitbox coordinates written as zero. Both frame references, the two 8-tick durations, palettes, tiles and room data were unchanged. B was another copy named Second Room; its manifest stayed byte-identical. Long-list trials used separate fixtures with distinct names/IDs but matching artwork; those manifests also stayed unchanged.

**Retest (S15–S20).** Same Linux Xvfb setup and Go 1.27.4. The Mesa DRI3 warning did not prevent rendering. Waited for startup and checked window geometry; repeated a missed startup click before counting S16. Pose 7 onward used the same two tiles (1, 2). Extra Turn sequences used Gold coin for the numbered duration and Coin edge for eight ticks. A in S18–S20 included five extra sequences alongside Coin spin. Rechecked the saved part triples and byte-compared the manifest after navigation, failed Save, history traversal and both discard paths. B stayed unchanged.

The [navigation regression test](../../../../internal/smsengine/gui/editor/actor_controls_test.go) sends pointer events through workspace dispatch at both sizes. It seeds the pattern and frame selection directly, places a real part, checks return from Map and Tiles, then appends Blue gem and reverses both edits across modes. The draft regression in the same file first failed on the missing discard guard. It now covers separate Entities input, hidden drafts, cancellation, history and project replacement at both widths. The [layout test](../../../../internal/smsengine/gui/editor/room_view_test.go) checks shared button dimensions and spacing. The following checks passed. A first integration run without the host’s EGL setting crashed in GLFW during the Tiles rendering test. The isolated test and the entire set passed with X11 EGL. The dependency audit counted 16 direct, four indirect and zero test-only Ebitengine users.

```sh
env EGL_PLATFORM=x11 xvfb-run -a -s '-screen 0 1280x960x24' go test -count=1 ./internal/smsengine/gui/editor/... ./internal/smsengine/history ./internal/frontend/ui ./internal/frontend/interaction ./internal/uigen ./internal/romkit/actor
python3 -B .agents/skills/verify-frontend/scripts/deps.py
go list -json=ImportPath,Imports ./internal/smsengine/gui/editor/... ./internal/smsengine/history ./internal/frontend/ui
go list -deps ./internal/smsengine/gui/editor/project ./internal/smsengine/history ./internal/romkit/actor
go run ./internal/uigen -all -check
go vet ./internal/smsengine/gui/editor/...
```

## Scenarios

### S01 — Return to Gold coin at 1160 × 820

**Steps** Hover over Sprites from Tiles. On Gold coin, place tile 2 to the right, visit Map, return and double-click the active tab. Add the same tile below the coin. Use toolbar Undo and Redo. Expect only the lower part to change.

![Map round trip and the extra selection needed after Undo and Redo](S01.gif)

**Result** Partial. The first placement and selection survived navigation. Undo removed only the lower part and Redo restored it, but each history action selected Player marker. I had to select Gold coin again to see the result.

### S02 — Branch and fail a write

**Steps** Undo the lower part, reselect Gold coin and add the left part instead. Try Ctrl+Y, then Save with the directory read-only. Restore access and try Ctrl+S.

![The horizontal branch stays intact after obsolete Redo and a denied save](S02.gif)

**Result** Partial. The old branch did not return. Permission denied left all three parts editable and the file unchanged. The short shortcut attempt did not produce a confirmed retry. S03 repeats with longer key holds.

### S03 — Retry and cross the save point

**Steps** Recreate the horizontal pose at 1160 × 820. Repeat the failure, restore access, press Ctrl+S, then Ctrl+Z and Ctrl+Shift+Z. Reopen A.

![Failed write, retry, dirty Undo and clean Redo; the last click lands in Tiles](S03.gif)

**Result** Partial. Save succeeded on retry. Undo made the project dirty, Redo made it clean and neither rewrote the saved file. The final startup click missed Sprites and opened Generator. S08 and S10 independently show the saved pose after reopening.

### S04 — Resize missed at startup

**Steps** Attempt to select Animations and change frame two at compact coordinates, then return through Tiles and Map.

![The full-size window receives a canvas click instead of a timeline selection](S04.gif)

**Result** Partial. The window remained 1160 × 820. A transparent part was placed on Player marker instead. Undo and Redo reversed and restored it; no duration was edited. See S08.

### S05 — Replacement target missed

**Steps** Attempt to open B and cancel, then repeat and confirm.

![Clicks target the Tiles tab instead of the compact Open folder button](S05.gif)

**Result** Partial. At the wrong width the clicks selected Tiles instead of Open folder. No replacement occurred. See S09.

### S06 — Close at default size

**Steps** Add a temporary part, visit Map and return. Request close, try Tiles behind the dialog, cancel, undo and redo. Close again, confirm and reopen.

![The dialog blocks the underlying tab and reopening restores three parts](S06.gif)

**Result** Pass for default-size close. The mispositioned click added an off-center transparent part, visible in the bounds and count. Cancellation kept it editable; discard removed it. See S10 for the intended compact task.

### S07 — Short list at default size

**Steps** Open a 12-pose fixture and try to reach the last entry with compact coordinates.

![At the larger size all twelve rows fit and the selected row remains visible](S07.gif)

**Result** Partial. The click selected Pose 8 and the whole list fit. This did not exercise overflow. See S11–S12.

### S08 — Return to an animation at 848 × 620

**Steps** Reopen A. In Coin spin check the saved horizontal pose, then change Coin edge from 8 to 12 ticks. Return via Tiles, undo, visit Map, return and redo.

![Coin edge remains selected while its duration changes from twelve to eight and back](S08.gif)

**Result** Pass. Both visits returned to Animations and frame two. Undo restored eight ticks and clean state; Redo restored twelve and Unsaved. The saved file still held eight.

### S09 — Cancel and confirm replacement

**Steps** Open B from the dirty sequence. Escape, return via Map and test Undo and Redo. Open B again and discard. Check Sprites in B, then reopen A.

![Cancellation retains twelve ticks, replacement starts clean, and A reopens with eight ticks](S09.gif)

**Result** Pass. Cancellation kept the selected frame and history. B opened in Tiles with a fresh Sprites session. A reopened with the saved three-part coin and eight ticks on each frame.

### S10 — Protect a pose during close

**Steps** At 848 × 620 add a fourth part below Gold coin and return from Map. Request close, click Tiles behind the prompt, escape and exercise history. Close again, discard and reopen.

![The modal blocks navigation, cancellation preserves the fourth part, and confirmed discard restores three](S10.gif)

**Result** Pass for close and discard. Tiles did not activate through the dialog. Escape preserved the fourth part and Undo/Redo. Reopening restored the three saved parts.

### S11 — Find Pose 12 after Map

**Steps** At 848 × 620 use six additional two-part poses named Pose 7 through Pose 12. Scroll down, select Pose 12, visit Map and return. Identify the pose before scrolling. Start a rename without confirming and visit Tiles.

![The canvas retains the two-part pose but the library jumps to its first eight rows](S11.gif)

**Result** Fail. Pose 12 was still selected, but no selected row was visible. Scrolling back revealed it. Leaving also cancelled the unconfirmed name.

### S12 — Find Pose 20 at default size

**Steps** At 1160 × 820 extend both libraries to 20 items. Select Pose 20, return from Map and look for the highlighted name. Repeat with Turn 20 via Tiles.

![The long sprite list returns to its first page despite the selected pose being retained](S12.gif)

**Result** Fail. The same loss of visible selection occurred with 20 poses. The animation capture advanced before the return settled, so S14 repeats that half separately.

### S13 — Leave a pending rename

**Steps** At 848 × 620 select Pose 20, append “ edit” to its name, move focus outside the window and back, then click the active Sprites tab. Visit Map, return and scroll to the selected row.

![The draft survives window focus loss and active-tab clicks but not a trip to Map](S13.gif)

**Result** Partial. The pending text survived focus loss and reselection. Switching tabs silently cancelled it. The saved name and history were unchanged. The desired handling of a draft is open for review.

### S14 — Find Turn 20 after Tiles

**Steps** At 1160 × 820 select Turn 20 and frame two, visit Tiles, then return through Sprites. Check the sequence name before scrolling.

![The second frame remains selected but Turn 20 is offscreen until the list is scrolled](S14.gif)

**Result** Fail. The timeline kept the correct 20- and 8-tick frames and selection, but the list returned to the top. Scrolling revealed the Turn 20 highlight without reselecting it.

### S15 — Return to Pose 12 at minimum size

**Steps** At 848 × 620 select Pose 12, scroll the browser back to the first row, visit Map and return to Sprites.

![Pose 12 returns in the fourth card of the last row](S15.gif)

**Result** Pass. The heading says Pose 12 and the highlighted card is visible without another scroll. No project edit or write.

### S16 — Reveal both selections at default size

**Steps** At 1160 × 820 select Pose 20, scroll it out of view and return via Map. Select Turn 20, frame two, scroll to the first row and return via Tiles.

![Both last rows return, with Coin edge selected on the timeline](S16.gif)

**Result** Pass. Both browsers show 19–20 of 20 with the correct card highlighted. Coin edge is still frame two of the 20/8-tick turn. The manifest did not change.

### S17 — Resume a name, then cancel another

**Steps** At 848 × 620 append “ edit” to Pose 20. Move focus to another X11 window and back. Reselect Sprites, visit Map, request close and cancel. Return, confirm with Enter, undo and redo. Replace the text with “Cancel this”, visit Tiles, return and press Esc.

![A pending rename survives navigation and close cancellation; only Enter records it](S17.gif)

**Result** Pass. Close prompted even with only a hidden draft. Enter committed one rename; Ctrl+Z and Ctrl+Y kept the last card visible. Esc returned to “Pose 20 edit”. The file still said “Pose 20”.

### S18 — Keep Gold coin selected through recovery

**Steps** At 1160 × 820 in Edit, place tile 2 to the right. Visit Map, return and double-click Sprites. Place below, use toolbar Undo and Redo, undo again and place left instead. Try Ctrl+Y. Deny directory writes, click Save, restore access and retry with Ctrl+S. Undo, visit Tiles, return, redo and reopen in a new process.

![The horizontal branch survives denied Save and reopens in both modes](S18.gif)

**Result** Pass. The selection never jumped to Player marker. Redo did not reinstate the lower tile after branching. The denial left Unsaved and the original file intact. Retry saved tile 1 at (0, 0) and tile 2 at (8, 0) and (−8, 0). Undo made the session dirty; Ctrl+Shift+Z made it clean. The reopened pose and first frame agree.

### S19 — Return to a duration and replace the project

**Steps** At 848 × 620 enter 12 for Coin spin frame two. Visit Tiles before confirming, return, press Enter and visit Map. Return, undo and redo. Type the path of B, cancel replacement and exit the path dialog. Undo and redo again. Repeat and discard, then reopen A.

![The retained duration draft, history, Second Room and original saved timeline](S19.gif)

**Result** Pass. The timeline stayed at eight until confirmation, then showed twelve. Undo restored eight and Redo twelve. Cancel preserved the session. B opened with its own selection and no history; A reopened with eight ticks. Neither manifest changed.

### S20 — Cancel and confirm close after a Map visit

**Steps** At 848 × 620 add tile 2 below the saved horizontal coin. Visit Map and return. Request close, click Tiles through the prompt, press Esc and use Ctrl+Z and Ctrl+Y. Close again, discard and reopen.

![The modal blocks the tab and only the saved three parts return](S20.gif)

**Result** Pass. The prompt kept Sprites active. Cancel left the fourth part editable; Undo and Redo kept Gold coin selected. Reopening restored three parts without rewriting A.

## Code and packages

[Dispatch and tab lifecycle](../../../../internal/smsengine/gui/editor/workspace.go) route a top-bar click to [Shell](../../../../internal/smsengine/gui/editor/shell/shell.go) before edit capture. Deactivation parks the Sprites draft separately from the active input used by Entities. [Activation](../../../../internal/smsengine/gui/editor/editor.go) restores it and requests a [browser reveal](../../../../internal/smsengine/gui/editor/actor_browser.go). The browser scrolls just enough to show a matching card; a deliberate filter is not cleared. [History restoration](../../../../internal/smsengine/gui/editor/history.go) restores both selections from the corresponding checkpoint and requests a reveal. The [draft guard](../../../../internal/smsengine/gui/editor/workspace_dialog.go) is separate from the project dirty flag, like [Tiles](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go).

```mermaid
sequenceDiagram
    actor Artist
    participant W as Workspace
    participant S as Shell
    participant E as Active editor
    participant H as History
    participant P as Project
    Artist->>W: Click Sprites
    alt Dialog open
        W->>S: UpdateDialog, consume input
    else Navigation available
        W->>S: Click using NavRect
        S-->>W: selectTab callback
        opt Different tab
            W->>H: Cancel pending capture on old tab
            W->>E: Deactivate and park any Sprites draft
            W->>E: Resume draft and request card reveal
        end
        W->>E: Draw retained mode, selection and visible row
        Note over W,H: Navigation ends without an edit
    end
    Artist->>W: Place a part or confirm a field
    W->>H: Begin Sprites checkpoint
    W->>E: Update actor library and revision
    W->>H: Finish on release or confirmation
    Artist->>W: Undo or Redo
    W->>H: Restore Sprites
    H-->>W: PrepareRestore, restore selection and reveal card
    Artist->>W: Save
    W->>P: SaveConfig
    alt Write succeeds
        W->>E: Mark actor version saved
    else Write fails
        W-->>Artist: Report error and keep dirty edits
    end
```

[History](../../../../internal/smsengine/history/history.go) compares revisions to drop unchanged steps. [Save](../../../../internal/smsengine/gui/editor/assets.go) marks the clean position only after [file replacement](../../../../internal/smsengine/gui/editor/project/project.go) succeeds. [Close and replacement](../../../../internal/smsengine/gui/editor/workspace_dialog.go) share the [dialog handling](../../../../internal/smsengine/gui/editor/shell/dialog.go); cancellation resumes the current workspace, confirmed replacement loads a separate project, and confirmed close terminates without saving.

Selected direct imports below are relative to `internal`. The callback from Shell to the workspace is **not** a reverse import. Neither the tab nor its activation owns encoding or hardware time.

```mermaid
flowchart LR
    W["smsengine/gui/editor"] --> S["editor/shell"]
    W --> G["editor/sprites"]
    W --> A["editor/animations"]
    W --> H["smsengine/history"]
    W --> P["editor/project"]
    S --> U["frontend/ui"]
    G --> V["editor/actorview"]
    A --> V
    V --> U
    V --> R["romkit/actor"]
    H --> R
    P --> R
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the shared navigation button and early return for reselecting it. | Shell | Implemented | S15–S20, S01, S08, S13 and the dispatch test show no need for a separate Sprites tab implementation. |
| R02 | Workflow | Reveal the selected row on return in both modes. Keep the current scroll position if the row is already visible. | Actor view | Implemented | The [project browser](../../../../internal/smsengine/gui/editor/actor_browser.go) reveals matching selections on activation and resize. S15–S16 retest S11, S12 and S14. |
| R03 | Workflow | Keep the edited asset visible after Undo and Redo when it still exists. Define a fallback when undoing creation or deletion. | Workspace history | Implemented | [History](../../../../internal/smsengine/gui/editor/history.go) restores the selected pose, part, sequence and frame from the corresponding snapshot. [Two-size regression](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) covers a non-first sprite and Undo of creation. |
| R04 | Workflow | Preserve an unfinished name when consulting another tab; keep Enter to commit and Escape to cancel. | Actor fields | Implemented | S17 and S19 replace implicit cancellation with the existing Tiles convention. The two-size draft test isolates Entities input. |
| R05 | Workflow | Put Sprites and Animations on the left and project thumbnails below the canvas. | Actor view | Implemented | F01, F04. [Desktop captures](left-rail.md#desktop-checks) show the rail and resizable project browser. |
| R06 | Workflow | Use independent expansion sections on the right. | Actor view | Implemented | F02, F04. The approved canvas revision moved Placement to the toolbar, leaving two Sprites and three Animations sections. [Headers](left-rail.md#desktop-checks) use the shared expansion component. |
| R07 | Workflow | Offer named groups alongside individual tiles. Expand placements into ordinary editable sprite parts. | Sprites | Implemented | F03, F04. [Shared picker](../../../../internal/smsengine/gui/editor/sprites/groups.go) and [editable parts](../../../../internal/romkit/actor/stamp.go). Review each route in M141. |

## File review

The scripted retest resolves the tab findings. Record any unaided observations separately from these results.

**Reviewer notes**

**Feedback log**

F01 · Chat · “I think we need to redesign the left bar to be similar to other workspaces, please suggest a redesign for that first.” → R05. Implemented after F04.

F02 · Chat · “add also Expansion controls on the right toolbar” → R06. Included in the proposal for both modes.

F03 · Chat · “also in the sprites part let's also propose a way to work with tile groups instead of pure tiles, is this approach better? or it has some drawback?” → R07. Implemented after F04; no asset format change.

F04 · Chat · “I would like one more change, the tile group component should be the same used in the Map and workspace, with this let's implement the redesign.” → R05–R07. Used the existing Map and Tiles group picker. [Compare the running editor and mockup](left-rail.html).
