# M120 · Map · Flip horizontally

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Mirror Broken pillar horizontally as a unit, then paint and check all four cells.

## Starting point

- Revision `559f9d29` · Linux Xvfb with the local M120 picker changes and a temporary input and capture overlay.
- Open a fresh Grimoires copy in Map, village, Base, all sources, clean history, empty private library and no brush.

## Control

Map → Visual → Brush → Flip horizontally. Click the icon after choosing Whole set in Broken pillar.

## Expected behavior

Mirror an asymmetric group and inspect placement and undo.

The picture, centered overlay and saved stamp must agree. Two flips restore the original. Only release commits. Keep all source pixels, palette 1, normal priority and Scenery.

## Validation method

S01 (1160 × 820) and S02 (848 × 620) click three times, compare the final mirror to the original and pause over the room. Stamp Broken pillar centered at (4,4), undo, redo, save and reopen. S03 and S04 repeat with denied Save, retry, Undo, a branch centered at (7,4) and discard via Close or Open. Compare manifests and recorded editor state.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The selected icon, Brush picture and centered preview agree. The source thumbnail stays in its original orientation. |
| Undo | Pass | One Undo restored the initial base layer. Redo brought back all four transformed cells. |
| Redo | Pass | Redo restored the four pillar cells. After branching at 6,3 the old placement stayed undone. |
| Save | Pass | At columns 3–4 and rows 3–4 the IDs in reading order were 311, 310 / 313, 312. Each cell used slot 1 with normal priority and the corresponding transform. Scenery, source artwork and all 313 slots matched the [reference save](../120-map-source-tile-set/review.md). |
| Discard changes | Pass | Escape kept the alternate placement. Both discard paths returned to the saved mirror on reopening. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestBrushFlipPlacement. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The selected icon, Brush picture and centered preview agree. The source thumbnail stays in its original orientation. |
| Repeated work | Each click updates orientation without editing the room or source artwork. |
| Undo unit | One Undo restored the initial base layer. Redo brought back all four transformed cells. TestSheetSearchAndPaintShareHistory separately covers Tiles search and painting. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | Escape kept the alternate placement. Both discard paths returned to the saved mirror on reopening. |

## Scenarios

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — Mirror at 1160 × 820

**Steps** Choose Broken pillar → Whole set. Hover Flip horizontally. Click it three times. Pause over (4,4) and click to place the centered group. Undo, redo, save and reopen.

![Mirror at 1160 × 820](S01.gif)

**Result** Pass. The second flip restored the original and the third mirrored the group again. The two columns exchanged positions and every tile flipped.

### S02 — Mirror at 848 × 620

**Steps** Choose Broken pillar → Whole set. Hover Flip horizontally. Click it three times. Pause over (4,4) and click to place the centered group. Undo, redo, save and reopen.

![Mirror at 848 × 620](S02.gif)

**Result** Pass. The second flip restored the original and the third mirrored the group again. The two columns exchanged positions and every tile flipped.

### S03 — Close at 1160 × 820

**Steps** Choose Broken pillar → Whole set. Hover Flip horizontally. Click it three times. Pause over (4,4) and click to place the centered group. Deny Save, retry with write access, undo and paint at (7,4). Try Redo, cancel then confirm discard via Close and reopen.

![Close at 1160 × 820](S03.gif)

**Result** Pass. The second flip restored the original and the third mirrored the group again. The two columns exchanged positions and every tile flipped. The rejected save left the project dirty. Retry succeeded.

### S04 — Open at 848 × 620

**Steps** Choose Broken pillar → Whole set. Hover Flip horizontally. Click it three times. Pause over (4,4) and click to place the centered group. Deny Save, retry with write access, undo and paint at (7,4). Try Redo, cancel then confirm discard via Open and reopen Grimoires.

![Open at 848 × 620](S04.gif)

**Result** Pass. The second flip restored the original and the third mirrored the group again. The two columns exchanged positions and every tile flipped. The replacement project remained byte-identical.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). The inspector composes [tile transforms](../../../../internal/romkit/tile/transform.go). The [centered preview](../../../../internal/smsengine/gui/editor/maps/stamp_preview.go) draws transformed pixels. [SheetStamp](../../../../internal/romkit/tilemap/stamp.go) transforms both position and contents. [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: Flip horizontally
    B->>R: Compose current orientation
    R-->>B: Update picture and active icon
    R-->>M: Show centered transformed artwork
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
| R01 | Code | Use four distinct corner markers to test the order of columns and verify each top-left pixel moves to the top right. | editor/maps | Implemented | [TestBrushFlipPlacement](../../../../internal/smsengine/gui/editor/maps/placement_test.go) passed. |
| R02 | Workflow | Document how to mirror columns before placement and repeat the flip to return to the previous orientation. | editor/maps | Implemented | [Wide](S03.gif) and [compact](S04.gif) recordings verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
