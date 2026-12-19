# M115 · Second row · Tile boundaries

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All three suggestions implemented and verified

## Process

Hide the tile outlines to compare three adjacent gems as one strip. Add a highlight to the first gem, restore the outlines and verify that the other two gems are unchanged.

## Starting point

Build the Linux desktop from 02880b2 with local M115 toolbar wrapping, shared wheel navigation and the approved 20× Pixel grid rule. Use private Xvfb displays, settings and empty libraries. Start each run with disposable copies of gotiles (A) and gopickuproom (B) and the [three-pattern fixture](../115-second-row-pixel-grid/review.md#scenarios). Gem 2 has three cells in one row, using pattern IDs 2, 3 and 4 with the same drawing. Start clean with empty history. Select Gem 2, first cell, palette 0 and Pencil ink 1.

## Control

Tile boundaries (tile.editor.edges) sits between Pixel grid and Swap colors in the second row at 848 × 620 and the single row at 1160 × 820. There is no default shortcut. Exercise the button with Pixel grid disabled by zoom and with it available.

## Expected behavior

The button should hide and restore the sheet boundaries independently of the fine grid. The yellow active-pattern outline and the faint working area outside the strip are separate. Zoom, ink, selection, project bytes and history should stay unchanged by the toggle. Two Pencil releases at (2,7) and (3,7) should change only pattern 2 indices 58 and 59 from 0 to 1. Undo and Redo should each move one release at a time.

## Validation method

Record paced frames with pointer rings on clicks. Compare canvas regions with the pointer away, verify manifests after each step, decode saved differences and check both reopened projects, sources and private libraries.

- S01 compact. Toggle before and after the highlight. Use toolbar history and Save, cross the saved position, branch, cancel replacement, retry and reopen.
- S02 wide. Repeat using keyboard history, denied Save and retry, branching, close cancellation, discard and reopen.
- S03 wide. Zoom to 20× and compare all four overlay combinations. Double-click, pause and repeat from focused search. Verify identical restored pixels and no project write.
- S04 repeats S01 with slower zoom input. The capture script requires at least 5× to target the bottom row reliably.
- S05 repeats S03 using the width of the yellow outline to confirm 20× before testing both controls. S03 reached only 13× and instead checks that disabled grid clicks leave the boundary setting alone.

Across S01–S05, all 104 manifest snapshots matched their expected state. The only writes to A began at S02 frame 17 and S04 frame 16. Each decoded change was exactly the two intended pixel values. B and both source trees remained byte-identical and the private libraries stayed empty.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S04 verifies the second row. S05 shows all four overlay combinations. The yellow active outline remains even when both controls are off. |
| Undo | Pass | S02 and S04 frames 12–13 remove one Pencil mark at a time and reach the clean state. |
| Redo | Pass | Frames 14–15 restore both marks. After branching, S02 frame 23 and S04 frame 22 retain the new edit. |
| Save | Pass | S02 preserved the original file on denial and saved on retry. S04 saved by pointer. Both reopened with only the two intended marks. |
| Discard changes | Pass | Cancelling close in S02 and replacement in S04 preserved the experiment. Confirmation discarded it in both cases. |
| Runtime calls | Pass | The source trace below matches the independent overlay changes in S03 and S05. |
| Package imports | Pass | Selected direct imports checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The selected button and sheet lines change together. The hover label reads “Tile boundaries” at both sizes. |
| Repeated work | Two clicks 240 ms apart returned the canvas to its starting pixels. Frames 12–14 in S03 and S05 stayed identical through the pause. The handler schedules no asset work. |
| Undo unit | Restoring the boundaries after painting added no step. Undo targeted the second mark immediately. |
| Repeated activation | S05 shows one state change per isolated click. The rapid pair left no extra toggle. No default shortcut is bound. |
| Cancellation and focus | S05 frame 15 shows focus in empty search. The first click hides the boundaries and the second restores them. The control creates no draft to cancel. |

## Scenarios

### S01 — Locate the strip at 848 × 620

**Steps** Select Gem 2, Ctrl-scroll and locate the first pattern before painting.

![Compact setup stopped at four times zoom](S01.gif)

**Result** Partial. The zoom burst reached 4×. The capture script stopped before using the button because its targeting check expected at least 5×. This was a capture limitation. S04 repeated the workflow with slower wheel events.

### S02 — Paint and close at 1160 × 820

**Steps** Hover Tile boundaries, hide them, paint (2,7) and (3,7), and restore them. Use Ctrl+Z twice and Ctrl+Y twice. Deny folder writes, attempt Save, restore permissions and retry with Ctrl+S. Undo and redo across Save. Paint (4,7), undo, paint (5,7) and try Redo. Request close, cancel with Escape, retry, discard and reopen A.

![Wide toolbar, painting, failed Save, retry and close](S02.gif)

**Result** Pass. At 5×, frame 6 hides the boundaries, leaving the first gem outlined in yellow. Frame 11 shows the restored edges. Frame 16 shows the denied Save and frame 17 saved both marks. Frame 25 retains the later experiment. Frame 29 shows just the saved pair.

### S03 — Check disabled Pixel grid at 1160 × 820

**Steps** Select the three gems, zoom, hover Tile boundaries and alternate clicks on Tile boundaries and Pixel grid twice. Double-click Tile boundaries, pause, click Search tile sets and toggle boundaries twice.

![Independent boundaries below the pixel grid threshold](S03.gif)

**Result** Partial. The burst reached 13×. Pixel grid correctly remained unavailable. Frames 6 and 8 match after the disabled click. Restoring boundaries changed 830 pixels in the sampled viewport. Frames 3, 12 and 19 match exactly. S05 covers the enabled grid.

### S04 — Draw and replace at 848 × 620

**Steps** Select Gem 2 and zoom to 8×. Hide boundaries using the second row. Paint the same pair, restore the boundaries and use the toolbar for Undo, Redo and Save. Repeat the saved-position and branch checks from S02. Open B, cancel the warning, retry and confirm discard. Restart A.

![Compact boundaries, editing, replacement and reopening](S04.gif)

**Result** Pass. Frame 6 shows the strip without the sheet lines. Frame 11 shows the highlight with boundaries restored. Frame 16 saved both marks. Frame 26 kept the unsaved branch after cancellation. Frame 31 shows B. Frame 34 shows only the saved highlight in A.

### S05 — Compare both overlays at 20×

**Steps** Repeat S03 at 1160 × 820 and confirm the first gem spans 160 pixels before clicking. Compare a 580 × 360 region starting at (132,224) with the pointer away. Watch the seam between the second and third gems, away from the yellow outline.

![All four guide combinations and search focus at twenty times zoom](S05.gif)

**Result** Pass. Frame 3 shows both guides. Frame 6 shows fine guides only, frame 8 neither and frame 10 boundaries only. Each boundary toggle changed 1,278 pixels in the sample. Frame 12 restored frame 3 exactly. The rapid pair and pause did not alter it. After search focus, frames 17 and 19 match frames 6 and 3 respectively. The yellow active outline and the faint working area outside the sheet stayed visible.

### S06 — Distinguish blank tiles from unused space at 848 × 620

**Steps** Use a temporary Go overlay to fill the working area with the theme’s blue-gray Control color before drawing the grid and tiles. Open Gem 2 with a saved blank tile between two gems. Zoom in, turn boundaries off, hover over the center tile and then unused space, and turn boundaries back on.

[Compact preview with boundaries off](unused-space.png)

![Compact boundary toggle and hover comparison](S06.gif)

**Result** Pass. The center tile stays black. The blue-gray area retains the faint grid, and the left gem keeps its yellow outline. Frames 6 and 7 show tile information and Grow sheet respectively. Frames 3 and 9 match exactly in the 380 × 160 canvas sample. All nine manifest snapshots match the starting file.

### S07 — Check the same distinction at 1160 × 820

**Steps** Repeat S06 at the wider size. Compare the saved blank tile with unused space while boundaries are hidden.

![Wide boundary toggle and hover comparison](S07.gif)

**Result** Pass. The same colors and hover distinction are visible. Frames 3 and 9 match exactly in the 580 × 360 canvas sample. All nine manifest snapshots match the starting file. Both previews use private project copies and leave production code unchanged.

### S08 — Verify the approved changes at 848 × 620

**Steps** Repeat S06 in the normal build. Pause over Tile boundaries before toggling it. Compare frames 3, 6 and 10 with S06 frames 3, 5 and 9.

![Compact tooltip and unused drawing space](S08.gif)

**Result** Pass. The full hint fits in frame 4. All three frame pairs match pixel for pixel. The yellow outline remains visible with boundaries off. All ten manifest snapshots match the starting file.

### S09 — Verify the approved changes at 1160 × 820

**Steps** Repeat S08 at the wider size using S07 as the reference.

![Wide tooltip and unused drawing space](S09.gif)

**Result** Pass. The hint fits beside the right edge in frame 4. All three frame pairs match exactly. The blank tile and unused space remain distinct. All ten manifest snapshots match the starting file.

## Code and packages

The following trace comes from source inspection and the observed behavior. Calls were not instrumented. [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go#L163) routes the click through [toolbarInput](../../../../internal/smsengine/gui/editor/tiles/toolbar.go#L255). The [Editor command](../../../../internal/smsengine/gui/editor/tiles/commands.go#L84) switches from room preview to artwork when necessary and toggles edgesHidden. All scenarios start on artwork. The [20× availability rule](../../../../internal/smsengine/gui/editor/tiles/layout.go#L9) belongs only to Pixel grid.

```mermaid
sequenceDiagram
  participant W as Workspace
  participant T as Tiles
  participant C as Command registry
  participant H as History
  participant P as Tile preview
  W->>T: UpdateAt and toolbarInput
  T->>C: Execute tile.editor.edges
  alt Inactive mode or blocked command
    C-->>T: Disabled, no mutation
  else Ready
    C->>T: Toggle edgesHidden
  end
  W->>H: Finish without a revision change
  T->>T: Draw button selection and working area
  opt Pixel grid on and scale at least 20x
    T->>P: Grid at pixel spacing
  end
  opt Boundaries on
    T->>P: Grid at eight-pixel spacing
  end
  T->>T: Outline active pattern when no selection
```

[Canvas drawing](../../../../internal/smsengine/gui/editor/tiles/canvas.go#L188) draws the working area behind the artwork, then fine lines, tile edges and the active-pattern outline. [Grid](../../../../internal/frontend/tilepreview/preview.go#L42) includes the outer edges for tile boundaries. [Workspace history](../../../../internal/smsengine/gui/editor/workspace.go#L235) checks [revision changes](../../../../internal/smsengine/history/history.go#L92). A [sheet commit](../../../../internal/smsengine/gui/editor/tiles/sheet.go#L195) changes the revision. The boundary toggle only updates the view.

Selected direct imports from go list. Arrows point to dependencies.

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

Focused Go tests passed under Xvfb for [toolbar bounds](../../../../internal/smsengine/gui/editor/tiles/redesign_test.go#L191), [command focus and grid independence](../../../../internal/smsengine/gui/editor/tiles/commands_test.go#L71), Pencil history, save retry, replacement and close cancellation. The threshold test checks that toggling Pixel grid preserves the boundary flag. The same test now checks the reverse direction at 19× and 20× with both grid preferences.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Extend the existing threshold test to click Tile boundaries at 19× and 20× with Pixel grid on and off. Assert unchanged grid preference and revision. | editor/tiles | Implemented | [Change](../../../../internal/smsengine/gui/editor/tiles/commands_test.go#L207) · Threshold test passed at both sizes. |
| R02 | Workflow | Keep the active-pattern outline visible and explain it in the hover text, for example “Toggle tile boundaries · Active pattern stays outlined”. | editor/tiles | Implemented | [Change](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml#L20) · Full hint visible in S08 and S09, frame 4. |
| R03 | Workflow | Tint unused drawing space blue-gray while preserving tile colors and the faint grid. | editor/tiles | Implemented | [Change](../../../../internal/smsengine/gui/editor/tiles/canvas.go#L188) · S08 and S09 match the approved previews. |

## File review

In S05 frame 8, should the yellow active-pattern outline remain when both overlays are off? Is the faint grid outside the sheet useful? Please indicate which of R01 and R02 to implement.

**Reviewer notes**

1. Yellow active-pattern should remain active.
2. The faint grid is useful but maybe a color change to indicate where are the tiles and where is empty will be better.

**Feedback log**

- F01 · File review, S05 · “Yellow active-pattern should remain active.” Accepted. Keep the existing outline. R02 verified in S08 and S09.
- F02 · File review, S05 · “The faint grid is useful but maybe a color change to indicate where are the tiles and where is empty will be better.” Keep the grid. R03 approved in S06 and S07 and verified in S08 and S09.
- F03 · Chat review, S06 and S07 · “results are good, also implement the suggestions.” R01–R03 implemented. The Tiles package tests passed under Xvfb and S08 and S09 confirm the visual changes.
