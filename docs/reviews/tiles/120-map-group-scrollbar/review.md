# M120 · Map · Group scrollbar

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Reach the last group by dragging the picture scrollbar, identify it by name and place it.

## Starting point

- Revision `559f9d29` · Linux Xvfb with the local M120 picker changes and a temporary input and capture overlay.
- Open a fresh Grimoires copy in Map, village, Base, all sources, clean history, empty private library and no brush.

## Control

Map → Brush → scrollbar beside the group pictures. Zoom with Ctrl+wheel so both displays overflow. Drag the thumb and release, then use the wheel.

## Expected behavior

Reach a clipped picture and verify the hovered name and selected group.

The last picture should show Whole set · Broken pillar and select that 2 × 2 brush. Scrolling must not select or paint. Only a released stamp should enter room history.

## Validation method

S01 (1160 × 820) and S02 (848 × 620) drag to the end, scroll up then down, pause over the final picture and compare the tooltip, selection and preview. Stamp Broken pillar at 3,3, undo, redo, save and reopen. S03 and S04 repeat with denied Save, retry, Undo, a branch at 6,3 and discard via Close or Open. Compare manifests and recorded editor state.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Pass. A track click reached the final row. Wheel movement preserved the selected brush. |
| Undo | Pass | Undo removed the four pillar cells in one step. No browsing action intervened. |
| Redo | Pass | Redo restored the four pillar cells. After branching at 6,3 the old placement stayed undone. |
| Save | Pass | All four saves matched the [source review](../120-map-source-tile-set/review.md) byte for byte, including the documented default serialization changes. Scenery, graphics and the 313 existing slots were unchanged. |
| Discard changes | Pass | Escape kept the branch. Confirmation discarded it. Reopening showed only the first pillar. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestMapGroupScrollbarSelectsLastFilteredPicture. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Pass. A track click reached the final row. Wheel movement preserved the selected brush. |
| Repeated work | Repeated input and a pause left the village clean until placement. |
| Undo unit | Undo removed the four pillar cells in one step. No browsing action intervened. TestSheetSearchAndPaintShareHistory separately covers Tiles search and painting. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | Escape kept the branch. Confirmation discarded it. Reopening showed only the first pillar. |

## Scenarios

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — Placement at 1160 × 820

**Steps** Zoom the pictures once. Drag the thumb to the end, release and wheel up then down. Hover and select the last picture. Stamp at 3,3, undo, redo, save and reopen.

![Placement at 1160 × 820](S01.gif)

**Result** Pass. The last picture was Whole set · Broken pillar. The preview and the four saved cells matched.

### S02 — Placement at 848 × 620

**Steps** Zoom the pictures once. Drag the thumb to the end, release and wheel up then down. Hover and select the last picture. Stamp at 3,3, undo, redo, save and reopen.

![Placement at 848 × 620](S02.gif)

**Result** Pass. The last picture was Whole set · Broken pillar. The preview and the four saved cells matched.

### S03 — Close at 1160 × 820

**Steps** Zoom the pictures once. Press and release the thumb, click the bottom of the track, hover and select the last picture, then wheel up and down. Stamp at 3,3, deny Save, retry with write access, undo, stamp at 6,3 and try Redo. Cancel then confirm discard via Close and reopen.

![Close at 1160 × 820](S03.gif)

**Result** Pass. A track click reached the final row. Wheel movement preserved the selected brush. The failed save left the room dirty. Retry succeeded.

### S04 — Open at 848 × 620

**Steps** Zoom the pictures once. Press and release the thumb, click the bottom of the track, hover and select the last picture, then wheel up and down. Stamp at 3,3, deny Save, retry with write access, undo, stamp at 6,3 and try Redo. Cancel then confirm discard via Open for gotiles and reopen Grimoires.

![Open at 848 × 620](S04.gif)

**Result** Pass. A track click reached the final row. Wheel movement preserved the selected brush. The second project remained byte-identical.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). [PickerScrollbar](../../../../internal/smsengine/gui/editor/maps/room.go) supplies the current filtered count to [Browser.Drag](../../../../internal/smsengine/gui/editor/groupgrid/grid.go). Drawing uses Window and the inspector maps Index through the same filtered list. [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: Press thumb or track
    B->>R: Drag updates PickerRow
    R-->>B: Window of visible pictures
    M->>B: Release and hover final picture
    B-->>M: Hint from filtered group name
    M->>B: Click picture
    B->>R: useGroup with matching filtered index
    Note over M,R: Browsing stops here without a project edit
    M->>R: beginPlacement with Whole set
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
| R01 | Code | Check track clicks with a filtered list, an incomplete final row and a click on its empty neighbor. | editor/maps | Implemented | [TestMapGroupScrollbarSelectsLastFilteredPicture](../../../../internal/smsengine/gui/editor/maps/groups_test.go) passed. |
| R02 | Workflow | Document the track and wheel alternatives and verify the current brush survives scrolling. | editor/maps | Implemented | [Wide](S03.gif) and [compact](S04.gif) recordings verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
