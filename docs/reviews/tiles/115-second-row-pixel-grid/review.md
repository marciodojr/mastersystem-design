# M115 · Second row · Pixel grid

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved after S06 and S07. Both cover the revised 20× threshold. S01–S05 document the earlier behavior.

## Process

Hide the pixel grid to judge the lower edge of a gem at drawing scale. Add a two-pixel highlight and bring back the guides to verify alignment. Save it and discard a later experiment.

## Starting point

Build the Linux desktop at 02880b2 with the local M115 toolbar, centered Fit and shared wheel changes. Run under Xvfb with X11 EGL, private settings, a private empty library and fresh disposable copies of gotiles (A) and gopickuproom (B). Use the [two-set fixture](../115-more-actions/review.md#starting-point). Open Gem 2 with both overlays enabled, Pencil ink 1, palette 0, clean history and no draft. S03 repeats pattern 2 in a second column to expose an internal tile boundary.

## Control

The **Pixel grid** icon between Fit and Tile boundaries on the second row at 848 × 620. Compare the same action in the single row at 1160 × 820. The Editor command tile.editor.grid has no default shortcut.

## Expected behavior

The button should toggle only the fine guides. The revised renderer shows them only at 20× or greater when enabled. Below that scale the disabled button must explain the threshold and preserve the setting. Tile boundaries, selection, zoom, ink, pixels and history should stay independent of the toggle. Each Pencil release adds one step. Only indices 58 and 59 of pattern 2 should change from 0 to 1 on Save.

## Validation method

Capture paced desktop frames with pointer rings on clicks. Compare canvas regions at fixed zoom, selected states, dirty indicators, manifest bytes at every frame and the reopened data. Verify B, sources and library.

- S01 compact. Hover, hide, paint twice, restore, use toolbar history and Save, cross the saved position, branch, cancel replacement, retry and reopen.
- S02 wide. Compare the same workflow with keyboard history, denied Save, retry, branch, close cancellation, discard and reopen.
- S03 compact. Check the 4× to 5× transition, all four combinations of grid and boundaries, rapid clicks and a pause. Check a click from focused search. No project change should occur.
- S04 repeats S01 using the full yellow outline for pointer targeting, avoiding the assumption that the gem straddles the viewport center.
- S05 repeats S03 with three distinct patterns to expose a boundary outside the active-pattern outline.

The first 116 manifest snapshots matched the expected state. The only writes to A were S02 frame 17 and S04 frame 16. Both decoded changes were exactly the two intended pixel values. B and both example source trees stayed unchanged. Private libraries remained empty.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S06 and S07 verify disabled clicks below 20×, the hover label and both grid states at 20×. S05 isolates the boundaries. |
| Undo | Pass | S02 and S04 frames 12–13 remove one mark at a time and reach clean state despite intervening grid changes. |
| Redo | Pass | Frames 14–15 restore both. The new branch disables the old Redo in S02 frame 23 and S04 frame 22. |
| Save | Pass | S02 preserved the original file on denial, then saved on retry. S04 saved with the toolbar. Both reopened with only the highlight. |
| Discard changes | Pass | S02 close and S04 replacement both preserved work on cancellation and discarded the later branch on confirmation. |
| Runtime calls | Pass | Source inspection and the four overlay combinations in S05 agree. |
| Package imports | Pass | Direct dependencies below verified with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S06 and S07 frames 7 and 11 show the threshold on hover. At 18× a click leaves the setting unchanged. At 20× it toggles immediately. |
| Repeated work | Two clicks 200 ms apart restore the original image. Frames 18–20 match exactly in the sampled viewport. The command schedules no asset work. |
| Undo unit | Each Pencil release adds one step. Restoring the grid before Undo leaves the second mark as the next edit to reverse. |
| Repeated activation | No extra toggle appeared after the pause in S03 or S05. No keyboard binding is declared for this control. |
| Cancellation and focus | After clicking the empty search field in frame 21, the first grid click takes effect. The second restores it. There is no pending grid operation to cancel. |

## Scenarios

### S01 — Locate the gem at 848 × 620

**Steps** Select Gem 2 and Ctrl-scroll to drawing scale. Locate its outline before painting.

![Compact setup stopped after magnification](S01.gif)

**Result** Partial. The gem appeared below the expected center line. The capture script could not find its upper edge along the sampled line and stopped before using Pixel grid. S04 repeats this run.

### S02 — Draw without fine guides at 1160 × 820

**Steps** Hover Pixel grid, hide it, paint (2,7) and (3,7), then restore it. Use Ctrl+Z twice and Ctrl+Y twice. Deny writes to A, click Save, restore write permission and retry with Ctrl+S. Undo and redo across Save. Paint (4,7), undo, paint (5,7) and try Redo. Request close, cancel with Escape, retry, discard and reopen A.

![Wide grid, history, denied Save, retry and close](S02.gif)

**Result** Pass. Frame 4 names the button. Frame 6 hides the fine lines while keeping the outline. Frame 11 shows both marks with the grid restored. Frame 16 shows a denied Save. Frame 17 saved both marks. Frame 25 preserved the experiment. Frame 29 shows the saved pair alone.

### S03 — Compare guides over a repeated pattern at 848 × 620

**Steps** Use a two-cell sheet with the same pattern twice. Toggle the grid off and on at 4×. Zoom to 5×. Toggle Pixel grid, Tile boundaries, Pixel grid and Tile boundaries in that order. Double-click Pixel grid, pause, focus search and toggle twice more.

![Repeated pattern and both overlays](S03.gif)

**Result** Pass. Toggling the grid at 5× changed 910 pixels in the sampled viewport with either boundary setting. The repeated pattern carried a yellow outline on both cells even with boundaries off. S05 separates the two overlays from that outline.

### S04 — Save and replace at 848 × 620

**Steps** Repeat S01 with the full outline as the target. Use the second-row button around the same marks as S02. Use toolbar Undo, Redo and Save. Repeat the branch check. Open B, cancel the discard warning, retry and confirm. Restart A.

![Second-row grid around painting and project replacement](S04.gif)

**Result** Pass. The hover label, hidden guides and restored grid match S02 at 8×. Frame 16 saved both marks. Frame 26 kept the later experiment. Frame 31 showed B and frame 34 showed only the saved pair in A.

### S05 — Isolate tile boundaries at 848 × 620

**Steps** Repeat S03 with three visually matching patterns with distinct IDs. Compare the second and third gem, away from the yellow active outline. Compare a 380 × 160 px canvas region starting at (125,245) with the pointer away.

![Three distinct patterns at the grid threshold](S05.gif)

**Result** Pass. Frames 5, 7 and 9 match at 4× despite the selected state changing. At 5×, frame 10 shows both guides, 12 only tile boundaries, 14 neither, 16 only fine guides and 18 both again. Frames 10 and 18 match exactly. The faint grid outside the sheet and the yellow active outline are separate from both settings. Frames 23 and 25 match the corresponding views before search focus.

### S06 — Verify the revised threshold at 848 × 620

**Steps** Open Gem 2 and try the disabled button at Fit. Ctrl-scroll to 18×. Hover and try again. At 20× hide the lines, zoom back to 18×, try the disabled button and return to 20×. Enable the lines and repeat the zoom cycle.

![Compact disabled button, threshold hint and zoom cycle](S06.gif)

**Result** Pass. Frame 7 explains the limit at 18×. Frames 10–13 show the enabled button and the fine lines being switched off at 20×. The click in frame 15 did not turn them on. Frames 17 and 21 show the off and on preferences surviving the same zoom cycle.

### S07 — Verify the single row at 1160 × 820

**Steps** Repeat S06 from wide Fit. Compare the hint at both scales, the button appearance, the artwork and the separate Tile boundaries setting.

![Wide disabled button, enabled state and preserved setting](S07.gif)

**Result** Pass. The wide control matched the compact control. The hint remained readable when disabled. All 42 project snapshots across S06 and S07 matched their starting manifests. Both source trees and private libraries stayed unchanged.

## Code and packages

[The shared threshold](../../../../internal/smsengine/gui/editor/tiles/layout.go#L9) controls the availability predicate and supplies the value in the [toolbar label](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml). Below the threshold, the button remains hoverable and the command registry rejects activation. The diagrams trace source paths checked against the recordings and focused Go tests. Calls were not instrumented. [Toolbar input](../../../../internal/smsengine/gui/editor/tiles/toolbar.go#L248) resolves the [Editor action](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) using the same rectangles as drawing. [The grid handler](../../../../internal/smsengine/gui/editor/tiles/commands.go#L75) returns to artwork if a room preview is showing and toggles gridHidden independently of edgesHidden. These scenarios start on artwork.

```mermaid
sequenceDiagram
  participant W as Workspace
  participant T as Tiles
  participant C as Command registry
  participant H as History
  participant P as Tile preview
  W->>T: UpdateAt and toolbarInput
  T->>C: Execute tile.editor.grid
  alt Below 20x, inactive mode or blocked input
    C-->>T: Disabled, no mutation
  else Ready
    C->>T: Toggle gridHidden
  end
  W->>H: Finish with unchanged revision
  T->>T: Draw selected state from gridHidden
  opt Grid enabled and scale at least 20x
    T->>P: Grid with pixel spacing
  end
  opt Tile boundaries enabled
    T->>P: Grid with eight-pixel spacing
  end
```

[Canvas drawing](../../../../internal/smsengine/gui/editor/tiles/canvas.go#L188) draws the working area first, then artwork, fine lines, tile boundaries and the active outline. [Grid](../../../../internal/frontend/tilepreview/preview.go#L42) draws interior lines or includes outer edges depending on the call. [History Finish](../../../../internal/smsengine/history/history.go#L92) records revision changes from [sheet edits](../../../../internal/smsengine/gui/editor/tiles/sheet.go#L195). The toggle never commits a sheet.

Selected direct imports verified with go list. Arrows point toward dependencies.

```mermaid
flowchart LR
 W[gui/editor] --> T[editor/tiles]
 W --> H[smsengine/history]
 T --> H
 T --> C[command]
 T --> I[frontend/interaction]
 T --> U[frontend/ui]
 T --> P[frontend/tilepreview]
 P --> U
 P --> R[romkit/tile]
```

Focused tests passed under Xvfb for [toolbar bounds](../../../../internal/smsengine/gui/editor/tiles/redesign_test.go#L191), [command focus](../../../../internal/smsengine/gui/editor/tiles/commands_test.go#L71), [sheet navigation](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go#L344), Pencil history, save retry and both discard routes. The [threshold test](../../../../internal/smsengine/gui/editor/tiles/commands_test.go#L207) checks 4×, 5×, 19×, 20×, 18× and 21× with each boundary setting at both sizes.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Share the minimum visible scale between drawing and the hover label. Test 4× and 5× with both boundary settings and unchanged edit revision. | editor/tiles | Implemented | F01. [Threshold test](../../../../internal/smsengine/gui/editor/tiles/commands_test.go#L207), [S06](S06.gif) and [S07](S07.gif) cover the revised 20× rule. |
| R02 | Workflow | Keep the toggle available below 5×. Show “Pixel grid on · Visible at 5× and above” or the corresponding off state on hover below the threshold. | editor/tiles | Rejected | F02 requires disabling the button below 20×. R03 replaces this proposal. |
| R03 | Workflow | Disable Pixel grid below 20× and explain the threshold on hover. | editor/tiles | Implemented | F01 and F02. [Toolbar](../../../../internal/smsengine/gui/editor/tiles/toolbar.go#L66), [S06](S06.gif) and [S07](S07.gif). |

## File review

Please check the disabled and enabled states in S06 and S07, especially frames 7, 11, 17 and 21.

**Reviewer notes**

1. Pixel grid should be added for zoom >= 20× label should explain when pixel grid is visible.
2. Grid pixel is disabled for zoom < 20×.

**Feedback log**

**F01 · Reviewer note 1 · S05 · Implemented**

> Pixel grid should be added for zoom >= 20× label should explain when pixel grid is visible.

[Canvas rendering](../../../../internal/smsengine/gui/editor/tiles/canvas.go#L208) and [hover text](../../../../internal/smsengine/gui/editor/tiles/toolbar.go#L36) share the threshold. [S06](S06.gif) and [S07](S07.gif) passed.

**F02 · Reviewer note 2 · S05 · Implemented**

> Grid pixel is disabled for zoom < 20×.

[Command availability](../../../../internal/smsengine/gui/editor/tiles/commands.go#L75) prevents disabled clicks from changing the stored preference. [S06](S06.gif) and [S07](S07.gif) cover the zoom cycle.

**F03 · Chat · S06 and S07 · Approved**

> approved, let's continue

The 20× threshold and disabled state are approved.
