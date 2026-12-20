# M116 · Zoom out shortcut

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Zoom out to see surrounding tiles, paint one pixel on the mirrored middle tile and verify the edit after saving and reopening.

## Starting point

Revision `79a99beb` plus local Editor changes through Delete. Linux Xvfb, X11 EGL, disposable gotiles A and nested gopickuproom B with isolated home and private library. Use the [three-gem fixture](../116-editor-select-all/review.md), a clean 24 × 8 drawing with a horizontally flipped middle copy. Start in Pencil with ink 1 and empty history. Zoom in five steps for visibility.

## Control

Tiles → Editor → Minus or keypad subtract (`tile.zoom_out`). S01–04 used the original center anchor. After R02, Minus uses the pointer inside the canvas and the viewport center elsewhere. Compare Ctrl+wheel anchored at the pointer. Search and the tile-set browser have their own input routes.

## Expected behavior

Shrink the view one step without changing artwork, history or saved state. Check whether the pixel under an off-center pointer moves. Reacquire the displayed target (9,2) before painting. Only the mirrored cell should change, at stored offset 22. Undo and Redo should affect the drawing. Discard must recover the saved version.

## Validation method

S05–06 repeat the pointer check after R02 at both widths. Zoom at (20,5), then zoom again at (9,2) using keypad subtract and paint without moving. Undo, redo and save. Compare the saved pattern and both manifests.

S01 at 1160 × 820 and S02 at 848 × 620 record paced X11 frames. Hover near the right edge, press Minus and compare geometry, then paint at (9,2). Undo, redo, undo, paint there again, try redo and save. Deny writes and retry in S01. Paint another pixel and cancel then confirm discard through Close or Open folder. Reopen and compare both complete manifests. S03–04 cover Search focus, repeated presses, minimum scale and alternate inputs at both widths.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01–04 cover both widths. S05–06 verify the corrected pointer anchor. User feedback pending. |
| Undo | Pass | S01–02 restored the blue pixel in one step. Zoom alone added no drawing step. |
| Redo | Pass | S01–02 restored ink 1. A temporary workspace test confirmed zoom after Undo preserved Redo and a new stroke removed it. |
| Save | Pass | S01 denied write left A unchanged. Retry and S02 persisted the same one-pixel edit. |
| Discard changes | Pass | S01 cancelled Close and S02 cancelled Open folder before confirming. Both reopened the saved result. |
| Runtime calls | Pass | Desktop frames, focused tests and two temporary Go overlays support the trace below. |
| Package imports | Pass | Direct edges checked with go list for editor and tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Before R02 the same pointer over (20,5) moved from column 20 to column 21 relative to the drawing at both widths. After R02 the same pixel stayed under the pointer. |
| Repeated work | S03–04 sent seven Minus presses 250 ms apart. Each accepted step calculates view geometry synchronously. A pause and another Minus left the scale at 1×. |
| Undo unit | Zoom is view state. The subsequent Pencil stroke contributed one project edit. Search editing remains in shared history. |
| Repeated activation | Keypad subtract shrank the drawing by one step. Repeated Minus stayed within the lower bound without a dirty flag. |
| Cancellation and focus | Escape cleared the Search hyphen. A card consumed Minus locally. A test confirmed the command was disabled during a stroke. |

## Scenarios

### S01 — Paint across a zoom change at 1160 × 820

**Steps** Hover (20,5) at 7×. Press Minus without moving. Move to (9,2), paint, undo, redo, undo, paint again and attempt redo. Deny folder writes, click Save, restore permission and retry with Ctrl+S. Paint (18,6), cancel Close, then confirm discard. Reopen A, zoom and press M.

![Zoom from seven to six, paint the mirrored cell and recover the saved pixel after discard](S01.gif)

**Result** Pass. Scale fell to 6×. The first write failed safely. The saved project added sheet-only pattern 2 for the middle cell with ink 1 at offset 22 and nextTileId 3. The horizontal flip, original pattern, neighbors, palettes and map stayed intact. Cancel kept the second edit. Reopening showed only the first.

### S02 — Paint and replace at 848 × 620

**Steps** Repeat S01 starting at 6×. Save normally. After the second edit open B, cancel, then repeat and confirm discard. Press M in B and reopen A.

![Compact canvas at five times zoom and project replacement with a pending edit](S02.gif)

**Result** Pass. At 5× the target remained editable. The complete saved manifest matched S01. B opened and accepted input. Neither project changed on disk during discard or reopen.

### S03 — Focus, keypad and minimum at 1160 × 820

**Steps** Focus Search, press Minus and Escape. Press Minus over a card. Move to (19,2), press keypad subtract and use Ctrl+wheel down. Repeat Minus seven times, pause, press Minus again and undo.

![Search accepts a hyphen, the card shrinks and canvas zoom stops at one](S03.gif)

**Result** Pass. Search accepted a hyphen and the card narrowed independently. Keypad subtract changed 7× to 6×. The wheel reached 5× at the pointer. The burst reached 1× and Undo left the scale unchanged. Neither file changed.

### S04 — Focus, keypad and minimum at 848 × 620

**Steps** Repeat S03 at compact width, watching the search results, thumbnail width and drawing separately.

![Compact search, card zoom and minimum canvas zoom](S04.gif)

**Result** Pass. The hyphen filtered the list, Escape restored it and Minus over the card shrank its preview. The sheet went from 6× to 5× by keypad and then 4× by wheel before reaching 1×. Neither file changed.

### S05 — Pointer anchor at 1160 × 820

**Steps** At 7× press Minus over (20,5). Locate (9,2) in the new view, press keypad subtract and click without moving. Undo, redo and save.

![The pointer stays on each target through both zoom shortcuts and the mirrored pixel turns white](S05.gif)

**Result** Pass. The first target stayed at (20,5) at 6×. The second stayed at (9,2) at 5×. Undo and Redo affected only that pixel. The saved manifest matched S01 exactly.

### S06 — Pointer anchor at 848 × 620

**Steps** Repeat S05 from 6×, checking the highlighted cells and the saved offset.

![Compact canvas keeps the two target pixels anchored through Minus and keypad subtract](S06.gif)

**Result** Pass. The two shortcuts reached 5× and 4× respectively. Painting without moving changed only offset 22 of the new mirrored pattern. Neither neighbor nor project B changed.

## Code and packages

[Shortcut bindings](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) enter [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go). [sheetList](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) handles focused text and card zoom before [toolbarShortcut](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) dispatches minus. [zoomCanvas](../../../../internal/smsengine/gui/editor/tiles/commands.go) uses the pointer for zoom out inside the viewport and defaults to the viewport center elsewhere. [zoomAt and cell](../../../../internal/smsengine/gui/editor/tiles/canvas.go) adjust the scale and offsets and translate the next click into drawing coordinates. Ctrl+wheel supplies the cursor directly.

Only the subsequent [stroke](../../../../internal/smsengine/gui/editor/tiles/pixels.go) reaches [finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) and [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

The diagrams follow source inspection. [Cursor zoom and clipping](../../../../internal/smsengine/gui/editor/tiles/redesign_test.go) and [grid threshold](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) passed. Temporary overlays checked both bindings, focus, gesture rejection, minimum scale, revision stability and branching. The overlays are outside the repository. Repeat the existing checks with

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'SheetZoomOutShortcut|CursorZoomAndClipping|PixelGridZoomThreshold|TileCanvasScrollbarsReachLastPixel|CloseCancelKeepsUndoAndRedo|SheetSearchAndPaintShareHistory'
```

```mermaid
sequenceDiagram
    actor Artist
    participant Editor as Tiles Editor
    participant Browser as Project tile sets
    participant Canvas
    participant Workspace
    Artist->>Editor: Minus
    Editor->>Browser: Check input target
    alt Search focused
        Browser-->>Artist: Edit text
    else Over cards
        Browser-->>Artist: Resize thumbnails
    else Busy
        Editor-->>Artist: Leave scale unchanged
    else Canvas shortcut
        Editor->>Canvas: Zoom at pointer or fall back to center
        Canvas-->>Artist: Redraw without revision
        Artist->>Canvas: Pencil click
        Canvas->>Editor: Resolve cell and paint sheet
        Editor-->>Workspace: Changed revision
        Artist->>Workspace: Undo or Redo
        Workspace-->>Artist: Restore drawing
        Artist->>Workspace: Save
        Workspace-->>Artist: Clean on success or retry on failure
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
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add a permanent shortcut test covering Search, cards, keypad, minimum scale and painting a known mirrored pixel after Minus. | editor/tiles | Implemented | [TestSheetZoomOutShortcut](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed at both widths, including gesture rejection and the center fallback. |
| R02 | Workflow | Anchor Minus at the pointer over the canvas like Ctrl+wheel. Keep the center fallback outside the canvas and the existing Search and card behavior. | Tiles Editor | Implemented | [zoomCanvas](../../../../internal/smsengine/gui/editor/tiles/commands.go) verified in [S05](S05.gif) and [S06](S06.gif). |

## File review

See S05 and S06 for the corrected behavior.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement them” — Added permanent shortcut coverage and pointer anchoring for zoom out. S05–06 verify the saved target at both widths.
