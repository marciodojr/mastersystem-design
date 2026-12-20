# M116 · Tile boundaries (`edges`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Use a tile boundary to align a stroke across two cells. Hide the lines to judge the result, undo and replace the stroke, then save and discard a later experiment.

## Starting point

Revision `ce79c3d6`, Linux Xvfb with X11 EGL. Use the [three-gem setup](../116-editor-select-all/review.md) with disposable gotiles A containing gopickuproom B, private library and settings. Pencil starts clean with ink 1. The 3 × 1 sheet repeats pattern 1 with a horizontally flipped middle cell.

## Control

Tiles → Editor → Tile boundaries (`tile.editor.edges`), beside Pixel grid. No default shortcut. Reuse the [M115 review](../115-second-row-tile-boundaries/review.md) for unused space and hover treatment and [Fit S05–06](../116-editor-fit/review.md) for the 1× threshold and preference restoration.

## Expected behavior

The boundary should guide painting without intercepting the stroke. A drag from x = 6 through 9 should change two pixels in each of the first two cells and leave the third copy intact. Undo the whole stroke in one step. Hiding or restoring lines must leave pixels, zoom, history and saved data unchanged.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 use paced desktop captures. Hover, toggle twice, draw on row 2 with boundaries visible, hide them, undo, redo and undo. Draw across the same seam on row 5 with boundaries hidden, restore them and try Redo. Save, including denied write and retry in S01. Add a dot, cancel and then confirm discard through Close or Open folder. Reopen and check full manifests. With the flip retained, both changed cells should have ink 1 at stored offsets 46 and 47.

S03 repeats the wide toggle and Close cancellation with longer pauses because S01 did not capture the first intermediate states.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01–03 show continuous strokes across a mirrored seam at both sizes. User observations pending. |
| Undo | Pass | Both halves disappeared together. Boundaries stayed hidden. |
| Redo | Pass | Redo restored row 2. A new stroke after Undo replaced it with row 5. |
| Save | Pass | S01 rejected a denied write and saved on retry. S02 saved the same two patterns. |
| Discard changes | Pass | S02 cancelled replacement and S03 cancelled Close. Confirming discard and reopening kept the on-disk drawing. |
| Runtime calls | Pass | Desktop runs and a permanent input test distinguish overlay state from painting and commit. |
| Package imports | Pass | Direct dependencies verified with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Lines disappear with the toggle. The hover outline remains while pointing at a tile. Moving away reveals the uninterrupted stroke. |
| Repeated work | Each accepted click toggles the view flag. No pattern or thumbnail rebuild is required by the toggle. |
| Undo unit | One release across two cells created one revision. The toggle did not intercept Undo. |
| Repeated activation | Off followed by on restored the original lines in S02 and S03. S01 missed the first intermediate frame. |
| Cancellation and focus | The permanent test checked Escape and rejected the command during a stroke. Escape in the discard dialog kept the drawing and M worked afterward. |

## Scenarios

### S01 — Paint across a seam at 1160 × 820

**Steps** Zoom to 7×, hover Tile boundaries, toggle twice and drag from (6,2) through (8,2) to (9,2). Hide boundaries, undo, redo and undo again. Repeat on row 5, restore lines and try redo. Deny folder writes, click Save, restore permission and retry with Ctrl+S. Paint (14,6). Cancel Close, press M, then close and discard. Reopen A and zoom.

![Wide strokes across two cells, history, rejected Save and reopened drawing](S01.gif)

**Result** Partial. The first off state and first Close prompt were missing from the captured frames. S03 repeats both. Both strokes crossed the seam correctly. A remained unchanged through frame 20. Frame 21 saved sheet-only patterns 2 and 3 with offsets 46 and 47 set to ink 1 in both, the second cell still flipped, and nextTileId 4. The original pattern, third copy, palettes and map stayed intact. Reopen showed only row 5.

### S02 — Paint across a seam at 848 × 620

**Steps** Repeat S01 at 6× using the compact button. Save normally, add the dot, open B and cancel. Press M, repeat and confirm discard. Verify B accepts M and reopen A.

![Compact boundary toggle and mirrored stroke followed by replacement and reopen](S02.gif)

**Result** Pass. The four-pixel line remained continuous with boundaries off. Both halves disappeared on Undo and returned on Redo. The second stroke replaced the first. Frame 20 saved the same changes as S01. Cancel preserved the dot, and reopening A after discard recovered only the line. All 64 manifest snapshots across S01–02 matched their expected state. B stayed unchanged.

### S03 — Repeat toggle and Close at 1160 × 820

**Steps** Zoom to 7×, toggle off and on with a pause after each click. Paint the first seam stroke. Cancel Close with Escape, press M, then close again and confirm discard. Reopen the original A.

![Paused wide toggle shows each state and cancellation retains both halves of the stroke](S03.gif)

**Result** Pass. Each toggle took effect. The first dialog was visible, Escape kept both halves and confirmation discarded both. Reopening recovered the original artwork without a write.

## Code and packages

[Toolbar YAML](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) defines the hint. [toolbarInput](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) dispatches the clicked command. [addOverlay](../../../../internal/smsengine/gui/editor/tiles/commands.go) uses [tileBoundariesAvailable](../../../../internal/smsengine/gui/editor/tiles/layout.go) and toggles edgesHidden independently of gridHidden. [Canvas](../../../../internal/smsengine/gui/editor/tiles/canvas.go) draws the tile boundaries through [Grid](../../../../internal/frontend/tilepreview/preview.go) using a one-screen-pixel line. The cell lookup divides position relative to the content origin by the pixel size before removing the drawing inset. At the seam the lookup resolves the first pixel in the next cell.

[UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) routes [Pencil input](../../../../internal/smsengine/gui/editor/tiles/pixels.go) through release or cancellation. [finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) uses [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go) to commit the displayed positions. The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

The sequence follows source inspection. Direct imports were checked with go list. [Threshold tests](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) cover disabled clicks and independent settings. [TestSheetPencilAcrossMirroredBoundary](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) checks both window sizes with boundaries on and off. The screen pixel immediately left of the seam mapped to column 7. The stroke covered columns 6–9. The boundaries command was unavailable during the drag. Escape cancelled cleanly and a completed drag added one revision. Repeat the existing tests with

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'TestPixelGridZoomThreshold|TestTileBoundaryZoomThreshold|TestSheetPixelGridEdgeStroke|TestSheetPencilAcrossMirroredBoundary|TestSheetStroke|TestWorkspaceSheetSeamHistory'
```

```mermaid
sequenceDiagram
    actor Artist
    participant Editor as Tiles Editor
    participant Canvas
    participant Sheet as ROMKit sheet
    participant Workspace
    Artist->>Editor: Click Tile boundaries
    alt Below 2× or stroke active
        Editor-->>Artist: Keep boundary preference
    else Ready
        Editor->>Canvas: Toggle tile boundaries
        Canvas-->>Artist: Redraw without a revision
    end
    Artist->>Canvas: Drag across mirrored seam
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
| R01 | Code | Extend the existing [grid-edge test](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) with a horizontal stroke across a mirrored tile seam. Cover both boundary settings and assert one revision, four changed pixels and an untouched third copy. | editor/tiles | Implemented | [TestSheetPencilAcrossMirroredBoundary](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed at both widths with boundaries visible and hidden, including cancellation and sheet reload. |
| R02 | Workflow | Keep the current 2× threshold, independent overlay settings and single-step Undo across the seam. | Tiles Editor | Implemented | Retained the [2× threshold](../../../../internal/smsengine/gui/editor/tiles/layout.go) and independent overlays. S01–03 and the seam and threshold tests verify the existing behavior. |

## File review

S01–03 remain the desktop evidence for the unchanged behavior.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “please do that” — Added the permanent seam test and retained the current boundary behavior. All four size and visibility combinations passed.
