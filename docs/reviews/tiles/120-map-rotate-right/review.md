# M120 · Map · Rotate right

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Turn a horizontal group right and align it with the top of the room.

## Starting point

- Revision `559f9d29` · Linux Xvfb with the local M120 picker changes and a temporary input and capture overlay.
- Open a fresh Grimoires copy in Map, village, Base, all sources, clean history, empty private library and no brush.

## Control

Map → Visual → Brush → Rotate right. Choose Stone details via Find group.

## Expected behavior

Rotate clockwise and compare the preview with every placed cell.

The 2 × 1 group becomes 1 × 2. The first click crossing the edge must leave every layer clean. A valid release must stamp both cells in order without editing source artwork.

## Validation method

S01 (1160 × 820) and S02 (848 × 620) turn once, hover and click above the first valid center, then move down one row. Stamp Stone details centered at (3,1), undo, redo, save and reopen. S03 and S04 repeat with denied Save, retry, Undo, a branch centered at (7,4) and discard via Close or Open. Compare manifests and recorded editor state.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The preview changed from 2 × 1 to 1 × 2. The edge hint explained the rejected press. Moving down showed the complete vertical outline. |
| Undo | Pass | Undo restored the original village. Redo restored both transformed cells. |
| Redo | Pass | Redo restored the two rotated cells. After branching at center (7,4) the old placement stayed undone. |
| Save | Pass | Column 3 contained 156 above 157 on rows 0 and 1 in slot 1 with normal priority. All four manifests matched the expected stamp. Scenery, source artwork and 313 slots were unchanged. Only the [known serializer defaults](../120-map-source-tile-set/review.md) differed outside Base. |
| Discard changes | Pass | Escape kept the alternate stamp. Confirmation discarded it. The saved top-edge stamp survived both paths. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestBrushQuarterTurnAtTopEdge. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The preview changed from 2 × 1 to 1 × 2. The edge hint explained the rejected press. Moving down showed the complete vertical outline. |
| Repeated work | Neither rotating nor the rejected attempt made the room dirty. |
| Undo unit | Undo restored the original village. Redo restored both transformed cells. TestSheetSearchAndPaintShareHistory separately covers Tiles search and painting. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | Escape kept the alternate stamp. Confirmation discarded it. The saved top-edge stamp survived both paths. |

## Scenarios

The first wide launch stopped at gamepad initialization before any input. S01 records the retry.

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — Top edge at 1160 × 820

**Steps** Search Details and select Stone details. Hover Rotate right, then click it. Try the top of column 3, move down to the intersection between rows 0 and 1, then stamp. Undo, redo, save and reopen.

![Top edge at 1160 × 820](S01.gif)

**Result** Pass. The top edge blocked the first press. The valid stamp placed 156 above 157 with both tiles rotated right.

### S02 — Top edge at 848 × 620

**Steps** Search Details and select Stone details. Hover Rotate right, then click it. Try the top of column 3, move down to the intersection between rows 0 and 1, then stamp. Undo, redo, save and reopen.

![Top edge at 848 × 620](S02.gif)

**Result** Pass. The top edge blocked the first press. The valid stamp placed 156 above 157 with both tiles rotated right.

### S03 — Close at 1160 × 820

**Steps** Search Details and select Stone details. Hover Rotate right, then click it. Try the top of column 3, move down to the intersection between rows 0 and 1, then stamp. Deny Save, allow writes, retry, undo, paint at (7,4), try Redo and cancel then confirm discard via Close and reopen.

![Close at 1160 × 820](S03.gif)

**Result** Pass. The top edge blocked the first press. The valid stamp placed 156 above 157 with both tiles rotated right. Retry saved both cells.

### S04 — Open at 848 × 620

**Steps** Search Details and select Stone details. Hover Rotate right, then click it. Try the top of column 3, move down to the intersection between rows 0 and 1, then stamp. Deny Save, allow writes, retry, undo, paint at (7,4), try Redo and cancel then confirm discard via Open and reopen Grimoires.

![Open at 848 × 620](S04.gif)

**Result** Pass. The top edge blocked the first press. The valid stamp placed 156 above 157 with both tiles rotated right. The replacement project remained byte-identical.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). The inspector composes [tile transforms](../../../../internal/romkit/tile/transform.go). The [centered preview](../../../../internal/smsengine/gui/editor/maps/stamp_preview.go) and [SheetStamp](../../../../internal/romkit/tilemap/stamp.go) use TransformPoint for orientation. [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: Rotate right
    B->>R: Compose quarter turn
    R-->>B: Show vertical picture
    R-->>M: Recenter transformed footprint
    Note over M,R: Browsing stops here without a project edit
    M->>R: beginPlacement with Stone details
    alt Outside room
        R-->>M: Reject before commit
    else Valid footprint
        R->>R: Stamp and release once
        M->>R: Undo and redo
        M->>M: Save or retry
    end
```

```mermaid
flowchart LR
    M[editor/maps] --> V[editor/view]
    M --> G[editor/groupgrid]
    M --> T[romkit/tilemap]
    M --> U[frontend/ui]
    V --> U
    V --> P[romkit/tile]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Check the two tile positions and the pixel moving from top left to top right. Reject a partial stamp before checking history. | editor/maps | Implemented | [TestBrushQuarterTurnAtTopEdge](../../../../internal/smsengine/gui/editor/maps/placement_test.go) passed. |
| R02 | Workflow | Document the centered snap point for a rotated group at the room edge. | editor/maps | Implemented | [Wide](S03.gif) and [compact](S04.gif) recordings verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
