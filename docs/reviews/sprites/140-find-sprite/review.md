# M140 · Find sprite

[Checklist](../../../milestones/sprites-control-checklist.md#m140) · [Roadmap](../../../roadmaps/v1.22.0.md#140-sprite-library) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted retest. Empty libraries and failed searches now have different captions. Hovering over the overview no longer interrupts typing, and blanking the filter reveals the selected card.

## Process

Find a particular pickup by the end of its name. Keep the current part selected until deliberately choosing a card. Tell whether a missing card means the project is empty or the search needs correcting.

## Starting point

Base `88311863`, Linux Xvfb with X11 EGL. Use isolated libraries and disposable [Pickup Room](../../../../romkit/examples/gopickuproom/) copies A and B. Start clean on Player marker or Gold coin (tile 1 at 0, 0). Add similar pickup names to exercise overflow. For an empty library start a fresh project.

## Control

Find sprite in the Project sprites browser below the canvas. Click to focus, edit the query, press Enter to leave it applied or Esc to clear the focused field. Compare the Tiles project search, Entities list and Find animation.

## Expected behavior

Typing filters cards by name, independent of case. It must never change the active pose, part, history, dirty state or saved data. Copy, Rename and Delete require a visible selection. A cleared filter reveals the current selection. Empty libraries and failed searches should be distinguishable. One released move should produce one Undo.

## Validation method

At 848 × 620 and 1160 × 820, compare a failed query with an empty project. Test rapid typing, pause, focus changes, Enter, Esc, explicit clearing and a matching retry. Follow a selected part through a hidden selection, Undo, Redo, branching, failed Save and retry, replacement and close. Compare both manifests and reopen the saved project. Use paced captures with pointer rings.

### Fixtures and checks

S01–S05 use the baseline. S06 onward use the local changes. Run on MARCIO-DIAS with a private HOME, library and Xvfb display. Leave Zenity off the app’s path. B is named Second Room. Create Blank by opening an empty directory. For S11–S16 append Cavern treasure pickup 1 through 14 to A using IDs `pickup-1` through `pickup-14`. Odd entries use the two parts of Blue gem, even entries the single part of Gold coin. This gives 20 cards with similar truncated names.

The [capture helper](../../../../.agents/skills/validate-tiles-control/scripts/capture.py) records paced window states. The ring marks the cursor. File comparisons, successful process exits and test assertions are separate checks.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The 190 × 30 field uses the same text input, selection and cursor as [Tiles search](../../tiles/115-search-tile-sets/review.md). Entities shares the library commands but has a list without search. The differences in timing and history are described below. |
| Use and usability | Pass | S06–S10 distinguish empty projects from misses and retain keyboard focus. S11 and S13 identify the exact pose by suffix and hover before selecting it. |
| Undo | Pass | S12 and S16 keep X = 8 during focused Ctrl+Z. After focus leaves, one Undo restores X = 0. |
| Redo | Pass | Redo restores eight. After undoing 16 and moving to zero, Ctrl+Y cannot recover 16. |
| Save | Pass | A failed Ctrl+S leaves both files unchanged. Retry saves only the move on pickup-14, preserving the original Gold coin and all IDs and names. The query clears on restart. |
| Discard changes | Pass | S12 cancels and confirms close. S16 cancels and confirms replacement. Restart A and find 14 again to see X = 8. |
| Runtime calls | Pass | [Dispatch tests](../../../../internal/smsengine/gui/editor/actor_browser_test.go) exercise the overview, filtered selection and both empty states. |
| Package imports | Pass | Direct edges checked with `go list` and the [frontend audit](../../../../.agents/skills/verify-frontend/scripts/deps.py). |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S06 and S08 retain Player marker when only Gold coin matches. A card click changes the canvas. The disabled Rename hint identifies the failed search. |
| Repeated work | S11 and S13 type in bursts and pause before adding the suffix. The browser compares names in memory, with at most 255 combined assets. It draws only visible thumbnails and schedules no delayed result. |
| Undo unit | Keep the [M139 search behavior](../139-undo/review.md#s04--protect-unfinished-text). The filter is transient and the released part move is one step. Tiles deliberately delays its search and records typing runs. The sprite filter has no pending work or history entry to restore. |
| Repeated activation | S10 clears on the first Esc. The next Esc leaves Gold coin intact. S11 and S13 keep the filter on Enter without choosing the first result. |
| Cancellation and focus | S05 reproduced the lost keystrokes. S10 fixes them. S12 and S16 keep the query across a window focus round trip. A disabled command cannot retarget the canvas. |

## Scenarios

### S01 — Miss in a populated project at 848 × 620

**Steps** Start on Player marker, hover Find sprite, type zz, hover Rename and press Esc.

![Miss in a populated project](S01.gif)

**Result** Pass. All cards disappeared, the active pose remained, and Esc restored the first four cards. Compare S02.

### S02 — Search an empty library at 848 × 620

**Steps** Open Blank, check the initial caption, type zz and clear it.

![Search an empty library](S02.gif)

**Result** Fail. The initial caption already said No matches. Adding zz claimed a selection was filtered although there was no sprite.

### S03 — Miss with the full row visible at 1160 × 820

**Steps** Repeat S01 with all six original sprites visible.

![Miss with the full row visible](S03.gif)

**Result** Pass. The filter hid all six, leaving Player marker on the canvas. Escape restored the row.

### S04 — Compare an empty wide project at 1160 × 820

**Steps** Repeat S02 at the default size.

![Compare an empty wide project](S04.gif)

**Result** Fail. Blank gave the same message as the six-card project in S03, including the false hidden selection.

### S05 — Move the pointer while typing at 848 × 620

**Steps** Select Gold coin, enter Edit, type go, hover the overview and type ld. Press Esc there, then again over the field.

![Move the pointer while typing](S05.gif)

**Result** Fail. The field stayed at go. Only the second Esc cleared it.

### S06 — Correct the query and select a card at 848 × 620

**Steps** Search for zz. Hover and click disabled Rename. Replace zz with gold, click the result, refocus and press Esc.

![Correct the query and select a card](S06.gif)

**Result** Pass. No matching sprites appeared with a clear-search hint. Rename stayed closed. Gold coin replaced Player marker only on the card click. Clearing kept the coin selected.

### S07 — Empty views stay empty at 848 × 620

**Steps** Check Blank before and after zz and Esc, then repeat in Animations.

![Empty views stay empty](S07.gif)

**Result** Pass. No sprites yet and No animations yet identified the missing assets with and without a filter. The hints no longer suggested selecting a hidden card.

### S08 — Retry at full width at 1160 × 820

**Steps** Repeat S06, watching the canvas title and command availability.

![Retry at full width](S08.gif)

**Result** Pass. The corrected query showed only Gold coin with the selection filtered. Clicking Gold coin activated its commands. Esc restored all six.

### S09 — Compare both empty views at full width at 1160 × 820

**Steps** Repeat S07 in Blank at the larger size.

![Compare both empty views at full width](S09.gif)

**Result** Pass. Both captions fit. Neither query invented a selection or enabled Rename.

### S10 — Keep typing over the overview at 848 × 620

**Steps** Repeat S05 with the pointer over the same overview.

![Keep typing over the overview](S10.gif)

**Result** Pass. The query reached gold and the first Esc cleared it without moving the canvas or changing the pose.

### S11 — Find a long name beyond the first row at 848 × 620

**Steps** Type pickup, pause, add a space and 14. Hover the result, press Enter, then click the card. Select all in the field, replace the query with a space and press Esc.

![Find a long name beyond the first row](S11.gif)

**Result** Pass. Four similar cards narrowed to the single pickup-14. Enter kept Player marker active. Clicking selected pickup-14. A space and then Esc both showed the selected card in positions 17–20.

### S12 — Move, save and quit at 848 × 620

**Steps** Continue S11 in Edit. Move the part to X = 8, search for blue, try Ctrl+Z, refocus the window, click disabled Rename and undo and redo. Clear, search for 14 and save with A temporarily read-only. Restore write access and retry. Clear, move to 16, undo, move to zero and try Redo. Cancel close, close again and discard. Reopen A and find 14.

![Move, save and quit](S12.gif)

**Result** Pass. Only Blue gem matched while pickup-14 remained editable. The failed save left dirty work at eight. Retry saved it. The new branch stayed at zero through Cancel. After discard the filter was empty and pickup-14 reopened at eight.

### S13 — Find the same pose among six columns at 1160 × 820

**Steps** Repeat S11 with six cards per row. Check the full name in the hover label.

![Find the same pose among six columns](S13.gif)

**Result** Pass. The first six results contained both one-part and two-part poses. Filtering down to 14 kept the original selection until the click. Clearing revealed positions 19–20.

### S14 — Interrupted wide history check at 1160 × 820

**Steps** Move pickup-14 to eight, filter for blue, try Ctrl+Z, switch window focus, click disabled Rename, undo and try Ctrl+Y. Continue to the save check.

![Interrupted wide history check](S14.gif)

**Result** Partial. Undo restored zero. The issued Redo did not restore eight, leaving nothing to save. The harness stopped at the saved-coordinate assertion. This run overlapped other checks. The recording does not establish whether the editor received the key.

### S15 — Repeat the wide selection at 1160 × 820

**Steps** Start again from a fresh copy and repeat S13 before the isolated history check.

![Repeat the wide selection](S15.gif)

**Result** Pass. The selected pickup remained on the last row when the query cleared.

### S16 — Move, save and replace at 1160 × 820

**Steps** Repeat the edits, focus checks, denied save, retry and branch from S12. Pick B and cancel the discard question. Pick B again, confirm replacement and restart A. Find 14 and inspect the part.

![Move, save and replace](S16.gif)

**Result** Pass. Cancellation preserved zero. Second Room opened clean. The saved pickup-14 returned at eight and neither the later move nor the search survived.

## Code and packages

The [workspace](../../../../internal/smsengine/gui/editor/workspace.go) routes project shortcuts and [actor input](../../../../internal/smsengine/gui/editor/actors.go). The [search field](../../../../internal/smsengine/gui/editor/actorview/browser.go) owns the query. The [card browser](../../../../internal/smsengine/gui/editor/actor_browser.go) matches names and maps a clicked result back to its original index. Both rendering and activation consult `browserAction`. The [canvas](../../../../internal/smsengine/gui/editor/sprites/canvas.go) commits a released part move. [History](../../../../internal/smsengine/gui/editor/history.go) restores the asset separately from its filter. [Save](../../../../internal/smsengine/gui/editor/assets.go) marks the project clean only after the write succeeds.

The [generator](../../../../internal/uigen/actors.go) requires different captions for an empty library and a failed query in both [Sprites](../../../../internal/smsengine/gui/editor/sprites/ui/inspector.yaml) and [Animations](../../../../internal/smsengine/gui/editor/animations/ui/inspector.yaml). The [configuration tests](../../../../internal/uigen/actors_test.go) reject blank and duplicate captions.

The isolated S16 rerun used longer key presses. `TestFindSpriteHistoryWithHiddenPart` also dispatches consecutive Undo and Redo inputs at both sizes. Ten focused test runs passed. In S12 and S16, pickup-14 saved tile 1 at (8, 0). A comparison with the source data confirmed unchanged part lists for all 19 other poses and unchanged animation frames. The following checks passed, including 14 packages with tests in the broader run.

```sh
go run ./internal/uigen -all -check
python3 -B .agents/skills/verify-frontend/scripts/deps.py
go vet ./internal/smsengine/gui/editor/... ./internal/uigen
env EGL_PLATFORM=x11 xvfb-run -a go test -count=10 ./internal/smsengine/gui/editor -run 'TestFindSprite|TestActorSearchEmpty'
env EGL_PLATFORM=x11 xvfb-run -a -s '-screen 0 1280x960x24' go test -count=1 ./internal/smsengine/gui/editor/... ./internal/frontend/interaction ./internal/frontend/ui ./internal/smsengine/history ./internal/uigen
```

Static call paths checked against the input tests and desktop outcomes.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant B as Card browser
    participant F as Search
    participant S as Sprites
    participant H as History
    participant P as Project
    W->>B: handleActorBrowser
    B->>F: Update focused input
    F-->>B: Query or Escape
    B->>B: Match names and reveal on clear
    alt Filtered action
        B-->>W: Disabled, keep asset
    else Visible card click
        B-->>W: Use original sprite index
    end
    Note over W,F: Search alone records no edit
    W->>S: Separate part move
    S-->>W: Changed on release
    W->>H: Finish the move
    W->>P: SaveConfig on explicit Save
    alt Write failed
        P-->>W: Retain dirty move
    else Success
        W->>W: Mark saved
    end
```

Selected direct imports. Shared UI receives the field state without importing the editor.

```mermaid
flowchart LR
    W["gui/editor"] --> A["editor/actorview"]
    W --> S["editor/sprites"]
    S --> A
    A --> U["frontend/ui"]
    A --> I["frontend/interaction"]
    U --> I
    W --> H["smsengine/history"]
    W --> P["editor/project"]
    P --> R["romkit/actor"]
    H --> R
    S --> R
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Workflow | Distinguish a project with no poses from a search that needs correction, including disabled command hints. | Sprites and Animations | Implemented | [Captions](../../../../internal/smsengine/gui/editor/sprites/ui/inspector.yaml), [generator validation](../../../../internal/uigen/actors_test.go), [S06](S06.gif), [S07](S07.gif) and [S09](S09.gif). |
| R02 | Code | Keep the overview from intercepting the focused field. | Workspace | Implemented | [Input routing](../../../../internal/smsengine/gui/editor/actors.go), [S10](S10.gif) and [keyboard test](../../../../internal/smsengine/gui/editor/actor_browser_test.go). |
| R03 | Workflow | Treat a whitespace-only query like a cleared filter when revealing the selected card. | Card browser | Implemented | [Reveal logic](../../../../internal/smsengine/gui/editor/actor_browser.go), [S11](S11.gif) and [S13](S13.gif). |

## File review

**Reviewer notes**

**Feedback log**

Scripted Linux Xvfb checks only. No unaided artist observation or physical desktop trial. The separate M144 Find animation review still needs its own timeline and history checks.
