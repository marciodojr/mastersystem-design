# M116 · Pixel grid (`grid`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Draw a vertical highlight directly on a pixel guide in a mirrored tile. Hide the grid to check the result, save the highlight and discard a second edit.

## Starting point

Revision `79a99beb` plus local changes through Zoom in. Linux Xvfb with X11 EGL. Use the [three-gem fixture](../116-editor-select-all/review.md), disposable gotiles A and nested gopickuproom B with private home and library. The middle cell is horizontally flipped. Start clean in Pencil with ink 1, empty history and both overlays enabled.

## Control

Tiles → Editor → Pixel grid (`tile.editor.grid`) between Fit and Tile boundaries. No default shortcut. Reuse the [approved M115 threshold review](../115-second-row-pixel-grid/review.md) for preference retention, rapid toggles and Search focus.

## Expected behavior

Below 20× the button should explain the limit and ignore clicks. At 20× the grid should toggle independently of tile boundaries and history. The line at x = 10 is the left edge of column 10. Dragging along it from y = 2 to 5 should change only those four pixels in one Undo step. A new stroke after Undo replaces Redo.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 record paced desktop frames. Hover and try the disabled button, zoom in, toggle twice and draw the line. Hide the grid, undo, redo and undo again. Branch one column right on x = 11, try redo and save. Check denied Save and retry at full width. Paint elsewhere, cancel then confirm discard via Close or Open folder. Reopen A and compare full manifests. The saved stroke should set mirrored pattern offsets 20, 28, 36 and 44 to ink 1. The original pattern, both other cells, palette assignments, map and B must remain intact.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both sizes showed the 20× hint, independent guides and the same four-pixel stroke. User observations pending. |
| Undo | Pass | One Undo removed the complete line with the grid hidden. The grid stayed hidden. |
| Redo | Pass | Redo restored column 10. Painting column 11 after Undo replaced the old branch. |
| Save | Pass | S01 preserved A through a denied write and saved on retry. Both runs persisted exactly four ink changes in the new mirrored pattern. |
| Discard changes | Pass | Both runs retained the later dot on cancellation and removed it on confirmed discard and reopen. |
| Runtime calls | Pass | Desktop, temporary input checks and focused tests agree with the trace below. |
| Package imports | Pass | Direct dependencies verified with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The button explained the 20× limit. At 20× the fine lines disappeared and returned independently of the heavier tile boundaries. |
| Repeated work | Each accepted click changes the visibility flag. Drawing uses the current flag without rebuilding the sheet. |
| Undo unit | Dragging across four rows produced one revision. Hiding the grid before Undo did not intercept history. |
| Repeated activation | Two clicks at 20× restored the initial appearance. The earlier [M115 review](../115-second-row-pixel-grid/review.md) covers rapid toggles and both preferences through zoom changes. |
| Cancellation and focus | The permanent input test rejected grid changes mid-stroke and verified Escape. M115 covers activation from Search. |

## Scenarios

### S01 — Paint along a guide at 1160 × 820

**Steps** Hover and click the disabled grid at Fit. Zoom to 20×, hide and show the grid, then drag on the guide from (10,2) to (10,5). Hide the grid, undo, redo and undo. Show the grid and repeat on column 11. Try Redo, deny folder writes and click Save. Restore permissions and press Ctrl+S. Paint (14,6), cancel Close, then close again and confirm discard. Reopen A, zoom and press M.

![Wide grid toggles, a stroke on the guide, branching, denied Save and recovery after discard](S01.gif)

**Result** Pass. The guide at screen x = 388 targeted column 10. The replacement at x = 408 targeted column 11. A stayed byte-identical through frame 20. Frame 21 saved sheet-only pattern 2 for the middle cell with ink 1 at offsets 20, 28, 36 and 44 and nextTileId 3. The complete manifest matched that change. The flip, original pattern, other cells, palettes and map stayed intact. Reopening showed the line alone.

### S02 — Paint along a guide at 848 × 620

**Steps** Repeat S01 with the second-row grid button. Save normally and paint the extra dot. Open B, cancel, then repeat and confirm discard. Press M in B, reopen A and zoom.

![Compact grid and mirrored stroke followed by cancelling and confirming project replacement](S02.gif)

**Result** Pass. Screen x = 275 and 295 targeted columns 10 and 11 respectively. Frame 20 saved the same four offsets as S01. B opened and accepted input. All 64 manifest snapshots across the two runs matched their expected state. B remained unchanged.

## Code and packages

[Toolbar YAML](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) defines the hint. [toolbarInput](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) dispatches the clicked command. [addOverlay](../../../../internal/smsengine/gui/editor/tiles/commands.go) uses [pixelGridAvailable](../../../../internal/smsengine/gui/editor/tiles/layout.go) and toggles gridHidden independently of edgesHidden. [Canvas](../../../../internal/smsengine/gui/editor/tiles/canvas.go) draws the fine guides through [Grid](../../../../internal/frontend/tilepreview/preview.go) using a one-screen-pixel line. The cell lookup divides position relative to the content origin by the pixel size before removing the drawing inset. At the guide the result is the new column.

[UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) routes [Pencil input](../../../../internal/smsengine/gui/editor/tiles/pixels.go) through release or cancellation. [finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) uses [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go) to commit the displayed positions. The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

The sequence follows source inspection. Direct imports were checked with go list. [Threshold tests](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) cover disabled clicks and independent settings. [TestSheetPixelGridEdgeStroke](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) now checks both window sizes with the grid on and off. The screen pixel immediately left of the guide mapped to column 9. The guide mapped to 10. The grid command was unavailable during the drag. Escape cancelled cleanly and a completed drag added one revision. Repeat the existing tests with

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'TestSheetPixelGridEdgeStroke|TestPixelGridZoomThreshold|TestTileBoundaryZoomThreshold|TestPencilGestureSwitchAndModal|TestSheetStroke|TestCloseCancelKeepsUndoAndRedo'
```

```mermaid
sequenceDiagram
    actor Artist
    participant Editor as Tiles Editor
    participant Canvas
    participant Sheet as ROMKit sheet
    participant Workspace
    Artist->>Editor: Click Pixel grid
    alt Below 20× or stroke active
        Editor-->>Artist: Keep grid preference
    else Ready
        Editor->>Canvas: Toggle fine guides
        Canvas-->>Artist: Redraw without a revision
    end
    Artist->>Canvas: Drag on guide
    Canvas->>Editor: Resolve cells and preview Pencil
    alt Escape
        Editor-->>Artist: Restore prior pixels
    else Release
        Editor->>Sheet: Paint displayed positions
        Sheet-->>Editor: Updated sheet
        Editor-->>Workspace: One drawing revision
        Artist->>Workspace: Undo or Redo
        Workspace-->>Artist: Restore drawing
        Artist->>Workspace: Save
        Workspace-->>Artist: Persist drawing or retry after failure
        Artist->>Workspace: Edit and close or replace
        Workspace-->>Artist: Cancel or discard
    end
```

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    W --> I[frontend/interaction]
    W --> P[romkit/tile]
    T --> H
    T --> I
    T --> P
    T --> C[internal/command]
    T --> G[frontend/tilepreview]
    T --> U[frontend/ui]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the temporary guide test as a regression test. Check the guide and one screen pixel to its left, grid on and off, cancellation and one revision for the completed mirrored stroke. | editor/tiles | Implemented | [TestSheetPixelGridEdgeStroke](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed at both widths with both grid settings. |
| R02 | Workflow | Keep the 20× threshold and current guide targeting. A guide marks the start of the next pixel and hiding it leaves the drawing target unchanged. | Tiles Editor | Implemented | Retained the [20× threshold](../../../../internal/smsengine/gui/editor/tiles/layout.go) and guide targeting. S01–02 and both permanent tests confirm the existing behavior. |

## File review

The approved workflow is unchanged. S01–02 remain the desktop evidence.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement that.” — Added permanent grid-edge and cancellation coverage. Retained the 20× threshold and existing targeting. The Tiles package passed.
