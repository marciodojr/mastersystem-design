# M116 · Full-set canvas

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Start with a 32 × 24 sheet, open a 40 × 30 sheet and locate the lower-right gem. Paint one pixel, verify recovery and keep just that mark.

## Starting point

- Revision `3fe2faba` · Desktop build at 3fe2faba, Linux, isolated Xvfb, private library and separate copies of gotiles. Use gopickuproom for replacement.
- Start clean with no selection or history. Make the first sheet 32 × 24 using the original gem. Make Far corner 40 × 30 with blank ID 2 and gem ID 3 at the final position. Record the initial project bytes.

## Control

Tiles Editor canvas. Ctrl+wheel at the pointer zooms. Drag with the middle button or Space and left button to pan. F fits the canvas. Pencil commits on release inside the artwork.

## Expected behavior

Check 32 × 24 minimum, larger dimensions, zoom and pan to the far corner.

The working canvas must cover at least 32 × 24 tiles and accommodate larger sheets. Pan and zoom must not draw or dirty the file. At column 40 and row 30 change only local pixel (1,7) from index 0 to 1. Preserve all IDs, dimensions and unrelated project data.

## Validation method

S01 at 1160 × 820 uses middle drag, denied Save and retry, then close. S02 at 848 × 620 uses Space+drag and replacement. Inspect the last tile, test Undo and Redo, Save and Fit. Undo a later edit, branch, try Redo, cancel and confirm discard, reopen and compare full JSON. Use xdotool and paced real-window GIFs.

S03 and S04 hover Fit on both sheets before and after zooming, click Fit and verify that only the compact 40 × 30 sheet needs the extended hint.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 reach pixel (313,239) at 4×. Compact Fit leaves vertical scrolling at 1×. |
| Undo | Pass | One Undo removes the mark and returns to clean, without undoing pan or zoom. |
| Redo | Pass | Redo reapplies the mark. A different stroke after Undo replaces the later draft branch. |
| Save | Pass | S01 fails on a read-only folder, stays dirty and retries. Both reopened files match the full expected project. |
| Discard changes | Pass | S01 cancels then confirms close. S02 cancels then confirms replacement. Both reopen with only the saved mark. |
| Runtime calls | Pass | Both routes agree with the input and release paths below. |
| Package imports | Pass | Verified the direct edges with go list for editor and editor/tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The canvas scale, scroll thumbs and hover coordinates follow navigation. The dot appears only after painting. |
| Repeated work | Three wheel steps settle at 4×. Two drags reach the lower limit. Repeated F returns the same centered view. No asset revision from navigation in the probe. |
| Undo unit | Pencil release creates one edit. Pan and Fit do not create history. The shared search test passed separately. |
| Repeated activation | A second Fit does not disturb the draft. Save succeeded after directory access was restored. |
| Cancellation and focus | Space is released before the pointer in S02. The drag stays a pan. Escape from each discard prompt returns to Tiles and M selects the pixel tool. OS-level focus loss was not tested. |

## Scenarios

### S01 — Middle-drag to the last tile at 1160 × 820

**Steps** Open Far corner. Zoom at the center and middle-drag twice toward the upper left, releasing beyond the viewport. Hover the gem, click its second pixel on the bottom row and undo and redo. Deny directory writes for Save, restore them and retry. Mark the next pixel, undo, paint another and try Redo. Press F twice. Cancel close, verify M responds, then close and discard. Reopen and revisit the corner.

![Wide canvas, far-corner edit, failed Save, retry and reopen](S01.gif)

**Result** Pass. The last gem was visible at Fit and reachable at 4×. The denied Save preserved the initial file. The retry changed only tile ID 3 at index 57. The original 32 × 24 sheet, all 1,200 references in Far corner and all other project data matched.

### S02 — Space-drag and replace at 848 × 620

**Steps** Repeat S01 with Space and the left button. Release Space before releasing the button. Save normally. After branching and repeated Fit, cancel opening project B, check M, then confirm replacement. Reopen A and check the saved pixel.

![Compact canvas, Space-drag, history, Fit and project replacement](S02.gif)

**Result** Pass. At 1× the 240-pixel artwork was taller than the 202-pixel viewport. The scrollbar remained available. At 4× the last tile was reachable with no stray paint from releasing Space. The saved result matched S01. Cancelling replacement kept the branch, confirming discarded it, and B remained byte-identical.

The recordings show paced window states with a pointer ring. Each frame has a corresponding temporary manifest snapshot. Both runs matched the initial bytes before successful Save and the saved bytes thereafter.

### S03 — Fit on a wide viewport at 1160 × 820

**Steps** Hover Fit before and after switching to Far corner. Zoom in, check the hint again and click Fit.

![Short Fit hint when both sheets can fit at native size](S03.gif)

**Result** Pass. Both sheets fit at 1×, so the hint remained “Fit canvas [F]” even while zoomed in. Fit restored the centered view without writing the file.

### S04 — Explain the compact viewport limit at 848 × 620

**Steps** Repeat S03. Compare the 192-pixel-tall and 240-pixel-tall sheets with the same viewport.

![Compact Fit hint explains Space-drag and middle-drag only for the larger sheet](S04.gif)

**Result** Pass. The shorter artwork kept its standard hint. The larger one showed “Fit at 1× · Pan with Space+drag or middle-drag [F]” before and after zooming. Clicking Fit left the vertical scrollbar available. Disk stayed unchanged.

## Code and packages

The [toolbar hint](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) compares native sheet pixels with the actual viewport, ignoring drawing margins and current zoom. The [label](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) uses the configured pan key. Static trace compared with the recordings. [layoutForMode](../../../../internal/smsengine/gui/editor/tiles/layout.go) pads the canvas independently of saved dimensions. [pixelInput, zoomAt and cell](../../../../internal/smsengine/gui/editor/tiles/canvas.go) use [CanvasPan.Update](../../../../internal/frontend/interaction/canvas.go) and [CanvasPanel.Content](../../../../internal/frontend/ui/canvas.go) to clamp the view and translate the pointer. [Fit](../../../../internal/smsengine/gui/editor/tiles/commands.go) resets camera state. [Stroke release](../../../../internal/smsengine/gui/editor/tiles/pixels.go) calls [finishPixels](../../../../internal/smsengine/gui/editor/tiles/sheet.go) for [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). The workspace handles [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go), [close](../../../../internal/smsengine/gui/editor/workspace.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant I as Interaction
    participant R as ROMKit
    W->>T: Pointer and keyboard events
    T->>I: Check pan capture and wheel
    alt Pan, zoom or Fit
        T->>T: Clamp camera and redraw without revision
    else Outside viewport or scrollbar
        T->>T: Skip drawing
    else Pencil on final tile
        T->>T: Convert cursor to pixel and commit on release
        T->>R: PaintSheet
        R-->>T: Updated project
        T-->>W: One edit revision
        W->>T: Restore on Undo or Redo
        W->>W: Save or retain dirty state on failure
        W->>W: Cancel or discard later changes
    end
```

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> V[frontend/tilepreview]
    T --> R[romkit/tile]
```

[Minimum extent](../../../../internal/smsengine/gui/editor/tiles/layout_test.go), [zoom and last pixel](../../../../internal/smsengine/gui/editor/tiles/redesign_test.go), [Fit](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) and [pan capture](../../../../internal/frontend/interaction/input_test.go) passed. Repeat with `EGL_PLATFORM=x11 go test -count=1 ./internal/frontend/interaction ./internal/smsengine/gui/editor/tiles -run 'PanCapture|CanvasWheelOwnership|SheetCanvasFitsSet|CursorZoomAndClipping|TileCanvasScrollbars|SheetFitAndMapWheel|SharedSearchHistory|SheetGrowthHistory'`.

A temporary Go test measured working extents of 33 × 25, 34 × 26 and 42 × 32 tiles for saved sizes 1 × 1, 32 × 24 and 40 × 30 respectively. The first probe incorrectly expected a single centered gem to stay visible when scrolled to the far end of its empty margin. Centering the single tile and using maximum offsets for the two large sheets mapped the last pixel correctly in all six cases, with clean state and zero revisions.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Extend the canvas layout test with a 40 × 30 sheet at both editor sizes. At 4× and maximum offsets assert that the last pixel maps to (319,239) without a revision. | Tiles tests | Implemented | [TestSheetCanvasFitsSetWithoutGrowingSavedBounds](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) passed for both viewport sizes. |
| R02 | Workflow | Keep integer zoom. When Fit still overflows at 1×, explain how to pan in the Fit tooltip and the Tiles guide. | Tiles | Implemented | [Guide](../../../guides/smstile.md), TestFitPanHint, [S03](S03.gif) and [S04](S04.gif) cover the change. |

## File review

The accepted change keeps native minimum zoom and explains both pan gestures when artwork overflows.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement the sugestions and continue” · Implemented both suggestions. See S03 and S04.
