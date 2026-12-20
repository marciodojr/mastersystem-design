# M120 · Map · Pick group

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Recover a 2 × 2 group by right-clicking a painted cell under the centered brush.

## Starting point

- Revision `559f9d29` · Linux Xvfb with the local M120 picker changes and a temporary input and capture overlay.
- Open a fresh Grimoires copy in Map, village, Base, all sources, clean history, empty private library and no brush.

## Control

Map → Visual → Base. A private copy has Broken pillar at (3,3) and a second copy missing its final cell at (6,3). Select Stone details first.

## Expected behavior

Pick a complete placed group and try a partial match. Verify which brush is active.

Picking any painted part of the complete group should select Broken pillar. A partial match must leave Stone details selected. Picking must never paint or enter history.

## Validation method

S01 (1160 × 820) and S02 (848 × 620) right-click the partial stamp, the bottom-right cell of the full stamp and then its top-left cell. Stamp the picked brush centered at (4,7), undo, redo, save and reopen. S03 and S04 repeat with denied Save, retry, Undo, a branch centered at (7,4) and discard via Close or Open. Compare manifests and recorded editor state.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | After the fix the picture and brush name change from Stone details to Broken pillar on the lower-right click. |
| Undo | Pass | Undo removed only the new pillar. All three picks left the room clean. |
| Redo | Pass | Redo restored the four pillar cells. After branching at center (7,4) the old placement stayed undone. |
| Save | Pass | All saves added only tiles 310–313 in slot 1 at columns 3–4 and rows 6–7 to the prepared fixture. Both earlier examples, scenery and tile data remained intact. |
| Discard changes | Pass | Escape kept the branch. Confirming restored only the saved arrangement after reopening. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestMatchFromAnyPaintedCell. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | After the fix the picture and brush name change from Stone details to Broken pillar on the lower-right click. |
| Repeated work | Repeated picks retain the same brush. A missing tile prevents the match. |
| Undo unit | Undo removed only the new pillar. All three picks left the room clean. TestSheetSearchAndPaintShareHistory separately covers Tiles search and painting. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | Escape kept the branch. Confirming restored only the saved arrangement after reopening. |

## Scenarios

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — Before at 1160 × 820

**Steps** Find Details and select Stone details. Right-click the partial pillar at (6,3), then the complete pillar at (4,4) and (3,3). Stamp at center (4,7). Undo, redo, save and reopen.

![Before at 1160 × 820](S01.gif)

**Result** Partial. The partial stamp correctly preserved Stone details, but picking the lower-right of the complete group also left Stone details active. The upper-left picked Broken pillar.

### S02 — Before at 848 × 620

**Steps** Find Details and select Stone details. Right-click the partial pillar at (6,3), then the complete pillar at (4,4) and (3,3). Stamp at center (4,7). Undo, redo, save and reopen.

![Before at 848 × 620](S02.gif)

**Result** Partial. The partial stamp correctly preserved Stone details, but picking the lower-right of the complete group also left Stone details active. The upper-left picked Broken pillar.

### S03 — After at 1160 × 820

**Steps** Find Details and select Stone details. Right-click the partial pillar at (6,3), then the complete pillar at (4,4) and (3,3). Stamp at center (4,7). Deny Save, retry, undo and paint at center (7,4). Try Redo and cancel then confirm discard via Close and reopen.

![After at 1160 × 820](S03.gif)

**Result** Pass. The incomplete stamp left Stone details selected. Either painted corner picked Broken pillar and cleared the old search. Retry saved the new stamp.

### S04 — After at 848 × 620

**Steps** Find Details and select Stone details. Right-click the partial pillar at (6,3), then the complete pillar at (4,4) and (3,3). Stamp at center (4,7). Deny Save, retry, undo and paint at center (7,4). Try Redo and cancel then confirm discard via Open and reopen Grimoires.

![After at 848 × 620](S04.gif)

**Result** Pass. The incomplete stamp left Stone details selected. Either painted corner picked Broken pillar and cleared the old search. Retry saved the new stamp.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes the right-click to the room. [RightClick](../../../../internal/smsengine/gui/editor/maps/room.go) calls [pickCell](../../../../internal/smsengine/gui/editor/maps/groups.go). [Match](../../../../internal/romkit/tilemap/stamp.go) derives a possible origin from the clicked tile and verifies every painted position before the inspector adopts the largest matching group. [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>R: Right-click Base
    R->>R: Check candidates under pointer
    alt Complete match
        R-->>B: Restore group and attributes
    else Partial match
        R-->>B: Keep current brush
    end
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
| R01 | Code | Test interior picking with a rotated group, a skipped cell, a uniform palette override and a priority mismatch. | romkit/tilemap | Implemented | [TestMatchFromAnyPaintedCell](../../../../internal/smsengine/gui/editor/../../../romkit/tilemap/stamp_test.go) passed. |
| R02 | Workflow | Pick from any painted cell and document how the Base and Scenery gestures differ. | editor/maps | Implemented | [Wide](S03.gif) and [compact](S04.gif) recordings verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
