# M116 · Zoom in shortcut

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

**Fixed in S05–06.** Zoom in now keeps the pointer over the intended pixel. Both saved strokes landed at (20,5).

## Process

Point at a pixel away from the center, zoom in with Equal, then paint without moving the mouse. Check what actually gets saved.

## Starting point

Revision `79a99beb` plus local changes through Fit. Linux Xvfb with X11 EGL, isolated home and library, disposable gotiles A containing gopickuproom B. Use the [three-gem fixture](../116-editor-select-all/review.md) with the middle cell mirrored. Start clean in Pencil with ink 1, no selection or history. Zoom in five steps with Ctrl+wheel.

## Control

Tiles → Editor → Equal, Shift+Equal or keypad plus (`tile.zoom_in`). Compare [Minus](../116-editor-zoom-out/review.md) and Ctrl+wheel over the canvas. Search and thumbnail cards handle their own input.

## Expected behavior

The pixel at (20,5) should stay under the pointer. A stationary click should write ink 1 to offset 44 in the third tile alone. Zoom should preserve history and saved state. One Undo should restore blue, Redo should restore the stroke and only Save should persist it.

## Validation method

S05–06 repeat the stationary click at both widths after the fix. Verify offset 44 after Undo, Redo and Save, then check keypad plus, Shift+Equal and four more Equal presses.

S01 at 1160 × 820 and S02 at 848 × 620 capture paced X11 frames before and after Equal. Paint without moving, undo, redo, undo and repaint. Try redo, deny Save and retry at wide width, save normally at compact width. Make another edit, cancel then confirm discard through Close or Open folder and reopen. Compare full manifests. S03–04 exercise Search, thumbnail routing, alternate keys, wheel zoom, a burst and Fit at both sizes.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S05–06 corrected the targeting failure in S01–02. S03–04 checked focus. User feedback pending. |
| Undo | Pass | S01–02 restored blue in one step and returned to a clean project. |
| Redo | Pass | Redo restored the actual stroke. A temporary workspace test verified branching and zoom after Undo. |
| Save | Pass | S01 denied write preserved A. Both successful saves persisted exactly the visible stroke, including its targeting error. |
| Discard changes | Pass | Cancel retained the second stroke. Confirming Close or replacement dropped it on reopen. |
| Runtime calls | Pass | Direct input checks isolated the anchor choice from the click and save paths. |
| Package imports | Pass | go list confirmed the dependencies shown below. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Originally the highlighted pixel moved from column 20 to 19. S05–06 keep it in column 20. |
| Repeated work | Four Equal events at 250 ms spacing took the wide canvas from 10× to 14× and compact from 9× to 12×. The compact run shows only three increments. Neither changed further after a pause. S05–06 registered four individually held presses at both sizes. |
| Undo unit | Zoom adds no edit. One Pencil stroke created one shared history step. |
| Repeated activation | Repeated direct inputs reached 160× and stopped without changing the revision. The desktop recording cannot establish whether all synthetic key events reached the app. |
| Cancellation and focus | Search accepted =. Escape released focus. Hovering a card routed Equal to thumbnails. Fit reset the drawing view. |

## Scenarios

### S01 — Stationary click at 1160 × 820

**Steps** At 7× hover (20,5), press Equal and click without moving. Undo, redo, undo, repaint at the same screen position and try redo. Deny writes, click Save, restore permissions and press Ctrl+S. Paint (18,6), cancel Close, repeat and confirm discard. Reopen A and zoom.

![The stationary pointer lands beside the initial target and the saved pixel survives discard](S01.gif)

**Result** Fail. At 8× the click landed at (19,4). Stored offset 35 changed to ink 1 instead of 44. Retry saved that stroke. After reopening, the full manifest matched a single new sheet-only pattern 2 for cell three, nextTileId 3 and the one changed pixel. The original copies, flip, palette assignments, map and B were unchanged.

### S02 — Stationary click at 848 × 620

**Steps** Repeat S01 starting at 6×. Save normally. After the second stroke open B, cancel, then confirm discard on the next attempt. Verify B accepts input and reopen A.

![At compact width the painted pixel moves left and the second edit is discarded](S02.gif)

**Result** Fail. At 7× the click landed at (19,5), stored offset 43. The complete saved project matched S01’s expected structure with that single offset difference. Replacement and reopening changed neither manifest.

### S03 — Alternate shortcuts at 1160 × 820

**Steps** Type = in Search and press Escape. Press Equal over a card, then move to (19,2). Press keypad plus and Shift+Equal, use Ctrl+wheel up, send four Equal presses and pause. Press F and undo.

![Text input, card enlargement, keyboard and wheel zoom followed by Fit](S03.gif)

**Result** Pass. The card enlarged independently. The canvas went from 7× through 8×, 9× and 10×, reaching 14× after the burst. Both files stayed unchanged. This scenario checks routing and scale only.

### S04 — Alternate shortcuts at 848 × 620

**Steps** Repeat S03 at compact width and compare the scale before and after the pause.

![Compact routing and zoom sequence with three visible increments during the burst](S04.gif)

**Result** Partial. Search and card routing worked. Keypad plus, Shift+Equal and the wheel took the sheet from 6× to 9×. Four requested presses reached 12×. The missing increment was not isolated. Neither file changed.

### S05 — Stationary stroke after the fix at 1160 × 820

**Steps** Repeat S01 through the stationary click. Undo, redo and save. Return to the same screen position, press keypad plus and Shift+Equal, then press Equal four more times with separate key-down and release events.

![Wide canvas keeps the third tile pixel under the pointer as zoom increases](S05.gif)

**Result** Pass. Equal changed 7× to 8×. The saved third tile changed only at offset 44. The wide recording still showed 8× in the first frame after keypad plus and reached 10× after both alternate keys. Four additional presses reached 14× and the scale stayed there.

### S06 — Stationary stroke after the fix at 848 × 620

**Steps** Repeat S05 at compact width. Check the saved stroke, scale after each alternate key and final scale after a pause.

![Compact stationary click and repeated keyboard zoom without targeting drift](S06.gif)

**Result** Pass. Equal changed 6× to 7×. The alternate keys reached 8× and 9×, then the four presses reached 13×. Both saved manifests matched the single intended change at (20,5), including the new third-cell pattern and nextTileId. Project B remained byte-identical.

## Code and packages

[Bindings](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) enter [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go). [sheetList](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) handles Search and thumbnail zoom. [toolbarShortcut](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) dispatches plus. [zoomCanvas](../../../../internal/smsengine/gui/editor/tiles/commands.go) now passes the cursor to [zoomAt](../../../../internal/smsengine/gui/editor/tiles/canvas.go) for both directions over the viewport, matching Ctrl+wheel. Outside the viewport the center remains the fallback. The next cell lookup uses the new content bounds.

The [Pencil stroke](../../../../internal/smsengine/gui/editor/tiles/pixels.go) commits through [finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) and [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

The diagrams follow source inspection and direct imports from go list. Before the fix a temporary UpdateAt test with centered starting views measured (19,5) for all three keyboard bindings and (20,5) for Ctrl+wheel at both sizes. The desktop wheel setup starts at a slightly different vertical offset. The test checked the 160× ceiling and revision stability, logging the drift separately. A second workspace overlay confirmed zoom after Undo preserved Redo and a new stroke invalidated it.

The [cursor test](../../../../internal/smsengine/gui/editor/tiles/redesign_test.go) calls zoomAt directly. The [Minus test](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) exercises shortcut dispatch. The new TestSheetZoomInShortcuts in that same file checks all three bindings, Search and card routing, a stationary click and each of 40 successive zoom presses. Repeat existing checks with

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'TestCursorZoomAndClipping|TestSheetZoomOutShortcut|TestSheetZoomInShortcuts|TestPixelGridZoomThreshold|TestCloseCancelKeepsUndoAndRedo'
```

```mermaid
sequenceDiagram
    actor Artist
    participant Editor as Tiles Editor
    participant Browser as Project tile sets
    participant Canvas
    participant Workspace
    Artist->>Editor: Equal
    Editor->>Browser: Route input
    alt Search focused
        Browser-->>Artist: Insert character
    else Pointer over cards
        Browser-->>Artist: Enlarge thumbnails
    else Editor busy
        Editor-->>Artist: Keep view
    else Canvas shortcut
        Editor->>Canvas: Zoom at pointer or use center outside viewport
        Canvas-->>Artist: Retain target under pointer
        Artist->>Canvas: Click without moving
        Canvas->>Editor: Paint targeted cell
        Editor-->>Workspace: Drawing revision
        Artist->>Workspace: Undo or Redo
        Workspace-->>Artist: Restore drawing
        Artist->>Workspace: Save
        Workspace-->>Artist: Persist stroke or allow retry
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
    T --> U[frontend/ui]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Extend the Minus input regression to cover Equal, Shift+Equal and keypad plus, a stationary stroke, repeated keys and the upper limit. | editor/tiles | Implemented | [TestSheetZoomInShortcuts](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed for all three bindings at both sizes. |
| R02 | Workflow | Use the pointer for zoom in and out over the canvas, retaining the center fallback elsewhere and preserving Search and card routing. | Tiles Editor | Implemented | [zoomCanvas](../../../../internal/smsengine/gui/editor/tiles/commands.go) verified in [S05](S05.gif) and [S06](S06.gif). |

## File review

See S05–06 for the corrected targeting and repeated input.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement it” — Unified keyboard zoom anchoring and added permanent regression tests. S05–06 confirm the saved stroke at offset 44.
