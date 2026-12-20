# M120 · Map · Brush header

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Collapse Brush while drawing, restore it and keep the same named group ready to paint.

## Starting point

- Revision `559f9d29` · Linux Xvfb with the local M120 picker changes and a temporary input and capture overlay.
- Open a fresh Grimoires copy in Map, village, Base, all sources, clean history, empty private library and no brush.

## Control

Map → Visual → Brush header. Click anywhere in the header to toggle the expansion.

## Expected behavior

Collapse and restore the brush inspector with a named group selected.

Keep the group and search while collapsed. Neither toggling nor hovering may edit the room. Only the two cells covered by Stone details should be committed on release.

## Validation method

S01 (1160 × 820) and S02 (848 × 620) select Stone details, collapse and restore, then paint with Brush collapsed and reopen it. Stamp Stone details at 3,3, undo, redo, save and reopen. S03 and S04 repeat with denied Save, retry, Undo, a branch at 6,3 and discard via Close or Open. Compare manifests and recorded editor state.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Pass. Painting still works with Brush collapsed. Its header offers Expand Brush. |
| Undo | Pass | Undo removed the two Stone details cells in one step. No browsing action intervened. |
| Redo | Pass | Redo restored the two Stone details cells. After branching at 6,3 the old placement stayed undone. |
| Save | Pass | All four saves were byte-identical. Base gained tiles 156 and 157 in palette 1 at (3,3) and (4,3). The only other differences were the [documented serializer defaults](../120-map-source-tile-set/review.md). Scenery, graphics and the 313 existing slots were unchanged. |
| Discard changes | Pass | Escape kept the branch. Confirmation discarded it. Reopening showed only the first stamp. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestMapBrushHeaderPreservesNamedBrush. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Pass. Painting still works with Brush collapsed. Its header offers Expand Brush. |
| Repeated work | Repeated input and a pause left the village clean until placement. |
| Undo unit | Undo removed the two Stone details cells in one step. No browsing action intervened. TestSheetSearchAndPaintShareHistory separately covers Tiles search and painting. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | Escape kept the branch. Confirmation discarded it. Reopening showed only the first stamp. |

## Scenarios

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — Placement at 1160 × 820

**Steps** Find Details and select Stone details. Hover Brush, collapse, reopen and collapse again. Hover the intended stamp location. Stamp at 3,3, reopen Brush, undo, redo, save and reopen.

![Placement at 1160 × 820](S01.gif)

**Result** Pass. Reopening Brush after the stamp restored Details and the selected picture. Undo removed just the stamp.

### S02 — Placement at 848 × 620

**Steps** Find Details and select Stone details. Hover Brush, collapse, reopen and collapse again. Hover the intended stamp location. Stamp at 3,3, reopen Brush, undo, redo, save and reopen.

![Placement at 848 × 620](S02.gif)

**Result** Pass. Reopening Brush after the stamp restored Details and the selected picture. Undo removed just the stamp.

### S03 — Close at 1160 × 820

**Steps** Find Details and select Stone details. Collapse Brush and pause. Stamp at 3,3, deny Save, retry with write access, undo, stamp at 6,3 and try Redo. Cancel then confirm discard via Close and reopen.

![Close at 1160 × 820](S03.gif)

**Result** Pass. Painting still works with Brush collapsed. Its header offers Expand Brush. The failed save left the room dirty. Retry succeeded.

### S04 — Open at 848 × 620

**Steps** Find Details and select Stone details. Collapse Brush and pause. Stamp at 3,3, deny Save, retry with write access, undo, stamp at 6,3 and try Redo. Cancel then confirm discard via Open for gotiles and reopen Grimoires.

![Open at 848 × 620](S04.gif)

**Result** Pass. Painting still works with Brush collapsed. Its header offers Expand Brush. The second project remained byte-identical.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). [ToggleSection](../../../../internal/smsengine/gui/editor/maps/inspector.go) changes only the section flag. The next layout omits the controls. The [shared expansion](../../../../internal/frontend/ui/expansion.go) draws the matching header and hint. [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: Click Brush header
    B->>R: ToggleSection brush
    R-->>B: Recompute layout with header only
    B-->>M: Hide controls and preserve active group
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
| R01 | Code | Verify the picker, search and preview hide and return together without clearing a rotated named brush. | editor/maps | Implemented | [TestMapBrushHeaderPreservesNamedBrush](../../../../internal/smsengine/gui/editor/maps/groups_test.go) passed. |
| R02 | Workflow | Document how to continue stamping with the panel closed and recover the same search. | editor/maps | Implemented | [Wide](S03.gif) and [compact](S04.gif) recordings verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
