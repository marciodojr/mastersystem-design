# M115 · More actions

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved after S07 and S08.

## Process

Hide the pixel grid to inspect the bottom edge of Gem 2. Paint a two-pixel highlight, restore the grid, keep the highlight and discard a later experiment.

## Starting point

Build the normal desktop from `02880b2` with local M115 rail hint and regression tests. Use Linux X11 under private Xvfb, isolated configuration, a private empty library and fresh disposable copies of gotiles (A) and gopickuproom (A/B). Use the [Editor rail fixture](../115-editor-rail/review.md#starting-point) with two 1 × 1 tilesets. Start clean with empty history. Select Gem 2, pattern ID 2, palette 0 and Pencil ink 1. Zoom until individual pixels are visible.

## Control

S01–S06 document the original behavior. S07 and S08 verify the replacement. The ellipsis at the right of the compact Tiles Editor toolbar is **More actions** (`more`). It appears only when tools overflow. Test opening by pointer, dismissal by Escape, the same button and outside click, suppression of local shortcuts and one menu choice. Compare Pixel grid with the full-width button. There is no dedicated shortcut for More or Pixel grid.

## Expected behavior

The menu and grid changes should leave pixels, history and the saved position untouched. Dismissing over the canvas must not paint. Choosing a row should close the menu, apply one action and restore input to the canvas. Only two Pencil releases should change pattern 2 at indices 58 and 59 from 0 to 1. Undo and Redo should step across each release. A failed Save must retain the original manifest. Both discard routes must retain the saved highlight.

## Validation method

Capture paced window states with xdotool and the skill helper, with a ring for the pointer. Compare project bytes at each frame, decoded changes after Save and the reopened canvas. Check B, source files and library separately.

- S01 at 848 × 620. Hover More, open it, press X while open, dismiss with Escape, repeat rapidly and click outside. Toggle Pixel grid through More before and after painting. Use toolbar history, save, branch, cancel replacement, confirm on retry and reopen.
- S02 at 1160 × 820. Verify More is absent, use Pixel grid directly, repeat the edits and restore the grid. Use keyboard history, deny folder writes, retry Save, branch, cancel close, discard and reopen.
- S03 at 848 × 620. Open More, click another tileset card, and check whether the first click dismisses the menu or also changes the active tileset. Check the selected card, menu and project before leaving.
- S04 starts compact and grows to 1160 × 820 with More open. Expect the menu to disappear and X to swap inks immediately. Compare X after Escape and check tab navigation. Capture the private display at a fixed size to show the resize.
- S05 repeats the full toolbar case with explicitly held shortcuts after an inconclusive retry. S06 repeats the resize with two separate X presses before Escape and one after. Compare with an X press before opening More.

The original 119 manifest snapshots matched the expected bytes for their stage. Only S01 and S05 wrote A, starting at frames 25 and 17 respectively. Decoding showed exactly the two expected pixel changes. B and the source trees stayed unchanged and the library stayed empty. The resize recordings use the full display without the pointer ring.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S07 and S08 resolve the following original failures.  S01 and S05 agree on grid behavior. S04 shows obscured text. S04 and S06 lose shortcuts after resizing. |
| Undo | Pass | S01 frames 21–22 and S05 frames 12–13 remove one pixel per step and reach clean state. |
| Redo | Pass | S01 frames 23–24 and S05 frames 14–15 restore both. A new edit invalidates the old branch. |
| Save | Pass | S01 toolbar Save and S05 keyboard retry persisted only the highlight. Denied writes left A intact. |
| Discard changes | Pass | S01 replacement and S05 close both supported cancellation. Confirming and reopening preserved only the saved marks. |
| Runtime calls | Pass | Source trace below accounts for click routing and the reproduced input failure. |
| Package imports | Pass | Direct dependencies checked with go list below. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S04 frames 3–5 show the first row overflowing and hints covering neighboring controls. |
| Repeated work | S01 opens More twice to hide and restore the grid around the same drawing operation as S05. |
| Undo unit | Each Pencil release takes one step. Toggling the grid adds none. |
| Repeated activation | S01 frame 8 shows a second click closing More after 180 ms. |
| Cancellation and focus | Escape and outside clicks dismiss safely in S01 and S03. In S06 the invisible menu captures X until Escape. |

## Scenarios

### S01 — Draw using the compact menu

**Steps** Open More, try X, cancel, double-click More, reopen and dismiss on the gem. Hide Pixel grid through More, paint (2,7) and (3,7), then restore the grid. Undo twice, redo twice, save and cross the save point in both directions. Paint (4,7), undo, paint (5,7) and try Redo. Open B, cancel the warning, retry and discard. Restart A.

![Compact menu, painting and project replacement](S01.gif)

**Result** Partial. X stayed inactive while open. The outside click left the gem untouched. The menu text was obscured. The grid, history and replacement worked. Frame 35 retained the experiment and frame 43 shows the saved highlight alone.

### S02 — Compare the full toolbar

**Steps** Use Pixel grid directly around the same marks. Send keyboard Undo and Redo twice each. Deny writes to A, try Save, restore permissions and retry.

![Full toolbar with inconclusive keyboard retry](S02.gif)

**Result** Partial. After a gamepad startup interruption the run used the default EGL platform. More was absent and the grid matched S01. Frame 13 remained dirty. Only one denied write was logged and frame 17 still matched the original. Shortcut delivery was uncertain, so the run stopped here.

### S03 — Dismiss over a tileset

**Steps** Open More and click the other tileset card once. Check the selected card and press Escape.

![Outside click over the first card](S03.gif)

**Result** Pass. The menu closed and Gem 2 remained selected. No project change occurred.

### S04 — Widen with More open

**Steps** Hover More, open it, move away and hover Zoom in. Widen the window, press X, press Escape and try X again. Switch to Map.

![Menu labels and shortcut after widening](S04.gif)

**Result** Fail. In frames 3–5 the More hint covers Zoom in, the shortcut list extends outside its 188 px row and the Zoom in hint covers Pixel grid. Frame 6 has no menu. X leaves ink 1 on the left in frame 7. After Escape, X switches it to 0 in frame 9.

### S05 — Repeat with held shortcuts

**Steps** Repeat S02 under X11 with longer key presses. After retrying Save, undo and redo, branch as in S01, try Redo, request close, cancel with Escape, then close with discard. Restart A and inspect Gem 2.

![Full toolbar, failed Save, retry and close](S05.gif)

**Result** Pass. Frame 13 was clean. Frame 16 showed the denied Save and frame 17 saved both marks. Cancellation preserved the branch in frame 25. Frame 29 retained only the saved pair.

### S06 — Isolate shortcut capture

**Steps** Press X twice before opening More. Widen with it open. Try X twice, press Escape, try X again and switch to Map.

![Ink swap control before and after resize](S06.gif)

**Result** Fail. Left ink changed from 1 to 0 and back before opening. Frames 8–10 kept ink 1 despite two presses with no menu visible. Escape released input and frame 12 shows ink 0.

### S07 — Paint with the second row at 848 × 620

**Steps** Repeat S01 with direct Pixel grid clicks on the second row. Check its hover hint, hide and restore the grid, use Undo, Redo and Save, branch and cancel replacement. Retry, discard and reopen A.

![Compact toolbar and saved highlight](S07.gif)

**Result** Pass. Frame 4 shows the hint. Frames 5–10 show both grid states. Frames 12–15 step through the two marks. Only the expected pair changed on disk at frame 16. Frame 26 preserved the experiment and frame 34 shows only the saved highlight. All 34 snapshots matched.

### S08 — Resize with a tool active

**Steps** Hover Zoom in and click Swap colors on the second row. Widen to 1160 × 820, press X, zoom with the wheel, click the gem and undo. Shrink and press X again.

![Direct buttons, resizing and immediate input](S08.gif)

**Result** Pass. Frames 2–5 show the shortcut hint, swap, single row and immediate reversal by X. The first click painted in frame 7. Undo restored the clean document. Frames 9–10 show X working again at compact width. No Escape was needed. All ten snapshots remained byte-identical. Both runs left B, source files and library unchanged.

## Code and packages

The current [row calculation](../../../../internal/frontend/ui/toolbar.go#L255) groups actions using existing separators. [ArtworkLayout](../../../../internal/smsengine/gui/editor/tiles/layout.go) reserves the extra height. [Toolbar drawing and input](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) share the same positions with [history buttons](../../../../internal/smsengine/gui/editor/tiles/run.go). Package dependencies are unchanged.

```mermaid
sequenceDiagram
  participant W as Workspace
  participant T as Tiles
  participant U as CompactToolbar
  W->>T: Layout and draw
  T->>U: Rows with available width
  U-->>T: Extra height and button positions
  W->>T: Click second row
  T->>U: Rows for hit testing
  U-->>T: Same button positions
  T->>T: Execute Swap colors
  W->>T: Widen and press X
  T->>T: Execute Swap colors directly
```

### Original failure trace

At revision `02880b2`, Visit stopped emitting More when all actions fit. The open flag still routed input to toolbarInput. The following sequence is inferred from source and S04 and S06.

```mermaid
sequenceDiagram
  participant W as Workspace
  participant T as Tiles
  participant U as CompactToolbar
  participant H as History
  T->>U: Visit at compact width
  U-->>T: More and overflow actions
  W->>T: Click More
  T->>T: toolbarInput toggles overflow
  alt Choose Pixel grid
    T->>T: Close and execute grid toggle
  else Widen while open
    T->>U: Visit at full width
    U-->>T: All tools fit
    W->>T: X
    T->>T: toolbarInput consumes X
    W->>T: Escape clears overflow
  end
  W->>H: Begin
  W->>T: Pencil release
  T->>T: commitSheet
  W->>H: Finish records changed revision
```

Selected direct imports from go list. Arrows point to dependencies.

```mermaid
flowchart LR
  W[gui/editor] --> T[editor/tiles]
  W --> H[smsengine/history]
  W --> S[editor/shell]
  W --> P[editor/project]
  T --> H
  T --> U[frontend/ui]
  T --> I[frontend/interaction]
  T --> C[command]
  T --> R[romkit/tile]
  U --> I
  H --> E[edit]
  P --> O[os]
```

The [row test](../../../../internal/frontend/ui/toolbar_test.go) checks exact fit and a one-pixel reduction. [Tiles bounds tests](../../../../internal/smsengine/gui/editor/tiles/redesign_test.go) cover centered rows. [Workspace tests](../../../../internal/smsengine/gui/editor/sheet_test.go) exercise Swap, X and the first Pencil stroke after resizing.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Clear overflow when More disappears. Test that X and the first canvas click work immediately after widening. | editor/tiles | Implemented | F02. Removed menu capture in [toolbar input](../../../../internal/smsengine/gui/editor/tiles/toolbar.go). [Resize regression](../../../../internal/smsengine/gui/editor/sheet_test.go) and [S08](S08.gif) cover X and the first click. |
| R02 | Workflow | Use short action names in the menu and reserve full shortcut lists for hover. | editor/tiles | Rejected | F02 chose direct icons in place of menu captions. See [S07](S07.gif). |
| R03 | Workflow | Hide the More hint while open and place row hints beside the menu so all choices stay visible. | editor/tiles | Rejected | F02 removes More and its menu entirely. See [S08](S08.gif). |

## File review

Please check S04 frames 3–5 and S06 frames 8–12. Should widening dismiss More immediately? Would short labels and shortcuts on hover work for you? Indicate which of R01–R03 to implement.

**Reviewer notes**

1. Instead of a More button, can we have a second button row in the toolbar?

**Feedback log**

**F01 · Reviewer note 1 · S04 and S06 · Proposed layout**

> Instead of a More button, can we have a second button row in the toolbar?

Yes. Wrap the Tiles Editor toolbar only when one row cannot fit. Keep history, drawing, selection and transforms together. Move the entire group from Zoom out through Swap colors to a centered second row with the existing icon sizes and hover labels. The compact preview uses 40 px of the work area and leaves the bottom browser unchanged.

![Proposed compact toolbar at 848 × 620](compact.png)

![Existing single row at 1160 × 820 from S05](wide.png)

This is a layout preview using a temporary build. R01–R03 remain open pending design approval. Wrapping would remove the menu and its input state from this workflow. Verify shared bounds for drawing and clicks, hover labels, X and the first canvas click across resizes, then repeat grid and project history checks. No project or draft data should change during reflow.

**F02 · Chat · F01 and R01–R03 · Implemented**

> preview is good to go.

The approved [two-row layout](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) replaces the menu. [S07](S07.gif) verifies the drawing workflow and [S08](S08.gif) verifies resizing. R02 and R03 were superseded by the approved design.

**F03 · Chat · S07 and S08 · Approved**

> approved, let’s continue

Toolbar wrapping is approved. Continue with Second row · Zoom in.
