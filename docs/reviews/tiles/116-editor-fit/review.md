# M116 · Fit canvas (`fit`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

**Fixed in S05–06.** The 1× boundary overlay that hid the S04 corner is now suppressed.

## Process

Recover a centered drawing after zooming and panning. Paint the final pixel of the last tile, save and reopen it. Check that touching the opposite corner can be discarded independently.

## Starting point

Revision `79a99beb` plus local Editor changes through Zoom out. Linux Xvfb with X11 EGL, isolated home and library, disposable gotiles A containing gopickuproom B. Use the [three-gem fixture](../116-editor-select-all/review.md) with three copies of pattern 1 and a horizontally flipped middle cell. Start clean in Pencil with ink 1 and no history. Sheet coordinates run from (0,0) to (23,7).

## Control

Tiles → Editor → Fit canvas (`tile.editor.fit`), icon button and F. Exclude Generator Fit and room previews.

## Expected behavior

Recenter the canvas and reset zoom and pan without changing the selection, drawing, sheet dimensions, history or disk. Repeated Fit should be stable. Focused Search and active strokes own their input. Only the subsequent click at (23,7) should write ink 1 at offset 63 of the third cell, leaving both earlier copies and their map uses untouched.

## Validation method

S05–06 recheck the first pixel at 1× after R02. Try the disabled button and cycle between 1× and 2× with boundaries both enabled and disabled.

Capture paced X11 frames. S01 at 1160 × 820 and S02 at 848 × 620 zoom and pan, hover Fit, click it, repeat with F and paint the far corner. Undo, redo, undo and branch. Save with denied write and retry at wide width. Paint the opposite corner, cancel and confirm discard through Close or Open folder, then reopen and compare full manifests. S03–04 test selection, focused Search and shortcut resets at both sizes.

In S03–04 also paint (0,0) after deselecting, move away and compare with Tile boundaries on and off. Undo the edit and check disk.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S05–06 confirm the fix for S04. User observations pending. |
| Undo | Pass | S01–02 restored the last pixel in one step. S03–04 restored the first pixel after toggling boundaries. |
| Redo | Pass | S01–02 restored the white corner. A workspace overlay confirmed Fit preserved Redo after Undo and a new stroke removed the branch. |
| Save | Pass | S01 denied write preserved A. Retry and S02 saved exactly the expected one-pixel change. |
| Discard changes | Pass | S01 cancelled Close, S02 cancelled replacement, then both discarded the second edit and reopened the saved result. |
| Runtime calls | Pass | Recordings and input tests distinguish view reset, painting and overlay drawing. |
| Package imports | Pass | Direct dependencies checked for editor and tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Fit returned the drawing to the center at 2× wide and 1× compact. S04 originally concealed the corner at 1×. S05–06 show the corrected color. |
| Repeated work | Each F resets view fields directly. Three presses 260 ms apart and a pause left the same bounds and selection. No artwork commit. |
| Undo unit | Fit and toggling boundaries added no drawing revisions. Undo reverted the stroke. |
| Repeated activation | Button followed by F in S01–02 preserved the target. Repeated F in S03–04 preserved a one-pixel selection. |
| Cancellation and focus | Search received f. Escape released focus, then F reset the view. Active strokes disabled Fit in a temporary input test. |

## Scenarios

### S01 — Paint the last pixel at 1160 × 820

**Steps** Zoom five steps and Space-drag from (10,2) to (19,6). Hover and click Fit, then press F. Paint (23,7), undo, redo, undo, repaint and try redo. Deny writes, click Save, restore permissions and press Ctrl+S. Paint (0,0). Cancel Close and then confirm discard. Reopen A, zoom and press M.

![Wide canvas recenters, saves a single corner pixel and discards the opposite corner](S01.gif)

**Result** Pass. The hint read “Fit canvas [F]”. At 2× the last pixel was reachable. The denied write preserved the original bytes. Retry created sheet-only pattern 2 for cell three with ink 1 at offset 63 and nextTileId 3. The full manifest matched that change, including unchanged dimensions, earlier cells, palettes and map. Cancel kept the second edit. Reopen recovered only the saved edit.

### S02 — Paint the last pixel at 848 × 620

**Steps** Repeat the pan, Fit, F and history checks from S01. Save normally. After painting (0,0), open B, cancel, then repeat and confirm discard. Press M in B and reopen A.

![Compact canvas fits at native scale and reopens the saved lower-right edit](S02.gif)

**Result** Pass. Fit reached 1×. The final pixel landed at offset 63 as in S01. B opened and accepted input. Both saved manifests were unchanged through replacement and reopen.

### S03 — Shortcut and first pixel at 1160 × 820

**Steps** Zoom five steps, press M and select (12,3). Type f in Search, press Escape, then F. Repeat F three times and pause. Deselect, choose Pencil, paint (0,0) and move away. Hide Tile boundaries and undo.

![Wide shortcut preserves the selection and the first pixel is visible at two times zoom](S03.gif)

**Result** Pass. Search held f without fitting. F restored 2× and retained the selection. Part of the white pixel was visible with boundaries enabled. Hiding them exposed the full pixel. Undo restored blue. Neither file changed.

### S04 — Hidden corner at 848 × 620

**Steps** Repeat S03 at compact width. Compare the top-left pixel after moving away, hiding boundaries and undoing.

![Compact Fit leaves a one-pixel boundary covering the white corner until boundaries are hidden](S04.gif)

**Result** Fail. Focus, repeated Fit and selection retention passed. At 1× the screen pixel at (303,301) showed boundary blue RGB (113,189,249) after painting. Hiding boundaries revealed white (255,255,255). Undo restored artwork blue (0,0,255). Both manifests remained byte-identical. The drawing changed correctly but the default overlay hid the result.

### S05 — Boundary preferences at 1160 × 820

**Steps** Zoom, press F and Minus to reach 1×. Hover and try the disabled Tile boundaries button. Paint (0,0), move away and undo. Zoom to 2×, turn boundaries off, return to 1×, try the disabled button again and zoom back in.

![The corner stays visible at 1× and zooming back to 2× honors both boundary preferences](S05.gif)

**Result** Pass. Screen pixel (416,401) went from blue to white and back to blue on Undo. At 2× lines returned on the first pass and stayed hidden on the second. Both manifests stayed unchanged.

### S06 — Compact Fit at 848 × 620

**Steps** Repeat S05 at compact width. F reaches 1× directly. Compare the same screen coordinate as S04.

![The compact fitted canvas shows the corner edit before any boundary toggle](S06.gif)

**Result** Pass. At (303,301) the painted pixel was white and Undo restored blue. The hint explained the 2× threshold. The disabled button preserved both choices and neither file changed.

## Code and packages

The [button](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) and [F](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) share [toolbar routing](../../../../internal/smsengine/gui/editor/tiles/toolbar.go). [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) checks gestures and [Search](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) before the shortcut. [zoomCanvas](../../../../internal/smsengine/gui/editor/tiles/commands.go) passes zero to [zoomAt](../../../../internal/smsengine/gui/editor/tiles/canvas.go), clearing zoomStep, pixelOffset, panned and zoomShift. [Layout](../../../../internal/smsengine/gui/editor/tiles/layout.go) fits the drawing plus growth margins at an integer scale of at least 1×. The viewport can still require panning for large sheets.

The next click resolves through cell, [Pencil](../../../../internal/smsengine/gui/editor/tiles/pixels.go), [finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) and [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). [Grid](../../../../internal/frontend/tilepreview/preview.go) draws one-pixel lines. The Tiles canvas now skips tile boundaries and the tile hover border at 1×. The command and toolbar use the same availability check. The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

The sequence follows code inspection. Direct imports were checked with go list. [Fit session](../../../../internal/smsengine/gui/editor/tiles/session_test.go) and [layout and hints](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) passed. Temporary Go overlays checked gesture rejection, focused Search, selection retention, repeated Fit, all four corner coordinates, clean history and branching. Repeat the repository checks with

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'TestFitSheetAfterZoomAndPan|TestSheetFitPreservesHistory|TestTileBoundaryZoomThreshold|TestFitIsLocalToTileSessionAndMode|TestSheetCanvasFitsSetWithoutGrowingSavedBounds|TestFitPanHint|TestCloseCancelKeepsUndoAndRedo'
```

```mermaid
sequenceDiagram
    actor Artist
    participant Editor as Tiles Editor
    participant Canvas
    participant Workspace
    Artist->>Editor: F or Fit button
    alt F during Search or stroke
        Editor-->>Artist: Keep current view
    else Ready
        Editor->>Canvas: Reset scale and offsets
        Canvas-->>Artist: Center drawing without a revision
        Artist->>Canvas: Click corner with Pencil
        Canvas->>Editor: Resolve cell and paint sheet
        Editor-->>Workspace: One drawing revision
        Artist->>Workspace: Undo or Redo
        Workspace-->>Artist: Restore drawing
        Artist->>Workspace: Save
        Workspace-->>Artist: Clean on success or retry after failure
        Artist->>Workspace: Edit again and close or replace
        Workspace-->>Artist: Cancel or discard
    end
```

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> I[frontend/interaction]
    W --> H[smsengine/history]
    W --> P[romkit/tile]
    T --> I
    T --> H
    T --> P
    T --> C[internal/command]
    T --> U[frontend/ui]
    T --> G[frontend/tilepreview]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add a permanent input test for Fit after zoom and pan, including selection retention, corner mapping, focused Search and unchanged history. | editor/tiles | Implemented | [Fit input and corners](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) and [workspace history](../../../../internal/smsengine/gui/editor/sheet_test.go) passed. |
| R02 | Workflow | At 1× suppress tile boundary lines over the artwork and explain this in the button hint. Restore the chosen setting automatically above 1×, as with Pixel grid. | Tiles Editor | Implemented | [Canvas](../../../../internal/smsengine/gui/editor/tiles/canvas.go) and [threshold test](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) verified in [S05](S05.gif) and [S06](S06.gif). |

## File review

See S05–06 for the corrected 1× behavior.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement it” — Added permanent Fit, history and threshold tests. Suppressed tile outlines at 1× while preserving the boundary preference. S05–06 verify the corner and both preferences.
