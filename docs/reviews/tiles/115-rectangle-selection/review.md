# M115 · Rectangle selection

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Reviewed · Both suggestions implemented · Follow-up recordings ready

## Process

Paint a stripe across a seam on Gem 2. Save it, try a second edit and discard that edit.

## Starting point

- Revision `b33e83b` · Linux Xvfb with EGL_PLATFORM=x11, private library and disposable gotiles copy. Local independent sheet drawing, Sprite preview, selection tools and automatic import reuse.
- Add Gem 2 with three adjacent copies of the first pattern, distinct IDs 2–4 and first inks 2–4. Give the middle copy palette 1 with the same colors. Add Gem 3 and five Stone sets, plus a nested Pickup Room copy named B. Start on the clean first sheet with no selection or history. Open the second card and zoom five steps.

## Control

Tiles → Editor · Select a pixel rectangle, `tile.editor.select`, toolbar or M on the editable canvas. Shift+M changes units to tiles.

## Expected behavior

Drag across a tile boundary in both directions.

The inclusive rectangle should follow the pointer and survive release without editing. Escape cancels. Fill commits once. Undo restores every index and Redo reapplies. Save preserves all unrelated data.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620. Drag (6,2) to (9,5) and back, compare the 4 × 4 overlay and fill with ink 1. Compare the full JSON with a predicted edit. S01 denies a save then retries and tests close. S02 tests project replacement. Paced window captures with a pointer ring.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 show the tooltip, selected tool and 4 × 4 status. Reviewer confirmed the outline is clear. |
| Undo | Pass | Both runs restored the unpainted selection in one step and cleared Unsaved. |
| Redo | Pass | Both restored the fill. New pencil input after undoing Delete invalidated Redo. |
| Save | Pass | S01 retry and S02 direct Save matched the predicted JSON. Only x=6–9 and y=2–5 changed to 1. Both reopened. |
| Discard changes | Pass | S01 close and S02 replacement each include cancel, resume and discard. |
| Runtime calls | Pass | Both recordings and the focused selection tests support the static trace below. |
| Package imports | Pass | Direct edges checked with go list. The frontend dependency audit passed. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Both sizes showed an intermediate rectangle and dimensions before release. |
| Repeated work | Two quick M presses and a pause retained one tool. Selection created no saved edit. No performance counters were collected. |
| Undo unit | G committed one step. [Shared history test](../../../../internal/smsengine/gui/editor/sheet_test.go) checks chronological search and painting. No import draft involved. |
| Repeated activation | Click then M twice caused no edit. Failed Save could be retried without repeating Fill. |
| Cancellation and focus | Esc while held restored the prior blank selection. Both dialogs returned keyboard control on cancellation. OS focus loss during drag was not recorded. |

## Scenarios

Follow-up plan for S03 (1160 × 820) and S04 (848 × 620) on the same fixture. Check the footer after dragging, filling and undoing. Esc should drop the selection, restore the active tile outline and leave the file unchanged.

### S01 — Cross the seam and retry Save at 1160 × 820

**Steps** Hover over the dashed square with a center dot. Click, repeat M, cancel a drag with Esc, then finish both directions. Press G, undo and redo. Make the disposable folder read-only, try Save, restore permissions and press Ctrl+S. Delete the selection, undo, deselect and paint one different pixel. Try Redo. Cancel close, press M, then close and discard. Reopen Gem 2.

![Wide selection across the first seam, failed Save, successful retry and close](S01.gif)

**Result** Pass. Both drags ended with identical overlays. The permission error left disk unchanged and the tab dirty. Retry saved 16 ink changes. The branch survived the Redo attempt and cancelled close. Reopening showed only the saved stripe.

### S02 — Reverse the drag and replace the project at 848 × 620

**Steps** Repeat the selection, Fill and history sequence. Save directly. After branching, use Open folder to choose B, cancel discard, press M and repeat. Accept discard, try M in Pickup Room and reopen A.

![Compact selection, editing, cancellation and replacement with Pickup Room](S02.gif)

**Result** Pass. The same 16 indices changed. Cancelling kept Gem 2 editable. Pickup Room responded to M after replacement. A reopened with its saved edit and no branch pixel.

The 150 × 50 canvas crops in each run had zero differing pixels between frames 12 and 17 (opposite drags), 17 and 19 (Undo), and 18 and 20 (Redo). The manifest was copied at every capture. The third gem and unrelated assets stayed unchanged.

Supporting checks ran with `go test -count=1 ./internal/edit ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'Selection|Search|SheetStroke|SheetErase'`. See [Fill tests](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) for unavailable input.

### S03 — Selection footer at 1160 × 820

**Steps** Drag across the seam, fill with G, undo and press Esc. Check that the footer keeps the tool name and all three shortcuts.

![Wide footer and return of the yellow active tile after Escape](S03.gif)

**Result** Pass. The selection stayed through Fill and Undo. The canvas crop matched the pre-fill region after Undo. Esc restored the yellow marker. Disk was unchanged.

### S04 — Selection footer at 848 × 620

**Steps** Repeat S03 at minimum size. Check the complete hint and the selection after Undo.

![Narrow footer showing dimensions and all three shortcuts](S04.gif)

**Result** Pass. The footer reads “4 × 4 px · Enter fills · Delete erases · Esc deselects”. The tool name yields space when needed. Undo restored an identical crop. Esc deselected without editing the file.

## Code and packages

Static trace of the editor path. Desktop captures show outcomes, without instrumenting function calls. The [workspace](../../../../internal/smsengine/gui/editor/workspace.go) owns dispatch and history. [Toolbar actions](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) and [shortcuts](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) reach the same [commands](../../../../internal/smsengine/gui/editor/tiles/commands.go). [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) routes [canvas input](../../../../internal/smsengine/gui/editor/tiles/canvas.go) into [startStroke, dragStroke and selectShape](../../../../internal/smsengine/gui/editor/tiles/pixels.go). [GridRectangle](../../../../internal/edit/grid.go) includes the release cell in either direction. The selection stays in memory.

Fill uses applyPixels and [finishPixels](../../../../internal/smsengine/gui/editor/tiles/sheet.go) to submit the displayed cells to [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). [Save](../../../../internal/smsengine/gui/editor/assets.go) calls through the [project package](../../../../internal/smsengine/gui/editor/project/project.go). [Discard dialogs](../../../../internal/smsengine/gui/editor/workspace_dialog.go) leave the saved file intact.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant E as Grid helper
    participant R as ROMKit
    participant H as History
    W->>T: Toolbar or M, then drag
    T->>E: GridRectangle with both endpoints
    E-->>T: Inclusive region
    alt Escape during drag
        T->>T: Restore previous selection
    else Release
        T->>T: Keep selection only
        opt Fill with G
            T->>R: PaintSheet
            R-->>T: Updated project or error
            alt Accepted
                W->>H: Finish one edit on revision change
            else Rejected
                T->>T: Reload original pixels
            end
        end
    end
    alt Save
        W->>W: SaveConfig or report error
    else Discard
        W->>W: Leave saved file unchanged
    end
```

Direct imports checked with `go list` on the selected packages. The graph omits unrelated dependencies. Undo and Redo are workspace operations.

```mermaid
flowchart LR
    W[editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    W --> P[editor/project]
    T --> H
    T --> I[frontend/interaction]
    T --> E[edit]
    T --> R[romkit/tile]
    P --> R
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add a two-direction pixel seam regression that compares all 192 indices after Fill and Undo. | tiles | Implemented | [TestPixelRectangleAcrossSheetSeam](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed for both directions, including a flipped middle tile, all 192 indices and Redo. S01–S02. [Release coverage](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) currently exercises whole tiles. Check both endpoints and the untouched third tile. |
| R02 | Workflow | Add “Esc deselects” to the selection footer if room permits. | Tiles editor | Implemented | [Responsive footer](../../../../internal/smsengine/gui/editor/tiles/canvas.go) verified in S03 and S04. Original finding in S02. The footer explains Enter and Delete, while the Esc reminder sits in the inspector. Verify readability at minimum width. |

## File review

Does the outline make both included columns on each side of the seam clear? Should the selection remain after Fill and Undo as shown? Please mark R01 and R02 separately as implement, defer or reject.

**Reviewer notes**

1. Implement both suggestions.
2. Selection should remain after Fill and Undo.
3. Outline is clear.
4. One addition the yellow outline is necessary? What is it's purpose?

**Feedback log**

All four comments come from the reviewer notes above.

- F01 · “Implement both suggestions.” R01 and R02 implemented and verified above.
- F02 · “Selection should remain after Fill and Undo.” Retained and verified in S03–S04.
- F03 · “Outline is clear.” Accepted the selection outline as shown in S01–S02.
- F04 · “One addition the yellow outline is necessary? What is it's purpose?” The [yellow outline](../../../../internal/smsengine/gui/editor/tiles/canvas.go) marks the active tile when no region is selected. It locates the cell used for [tile information](../../../../internal/smsengine/gui/editor/tiles/inspector.go) and the [actual-size preview](../../../../internal/smsengine/gui/editor/tiles/sheet.go). Painting follows the pointer. No change requested. See the last frame of S04.

- F05 · Chat follow-up to F04. “if none of the tools use the outline please remove it.” Removed the [canvas marker](../../../../internal/smsengine/gui/editor/tiles/canvas.go) and updated the [Tile boundaries tooltip](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml). S01–S04 show the earlier appearance. The active cell still supplies coordinates, preview position and palette context. Explicit selections keep their outline.
