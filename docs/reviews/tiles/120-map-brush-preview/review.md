# M120 · Map · Brush preview

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Check the name, thumbnail and transformed size before placing the brush.

## Starting point

- Revision `559f9d29` · Linux Xvfb with the local M120 picker changes and a temporary input and capture overlay.
- Open a fresh Grimoires copy in Map, village, Base, all sources, clean history, empty private library and no brush.

## Control

Map → Brush → picture and group information. Hover the preview after selecting Stone details. Use Rotate left and Reset to compare orientations.

## Expected behavior

Match the selected picture, group name, dimensions and footprint before painting.

The 2 × 1 picture must become 1 × 2 after rotation and return to 2 × 1 on reset. Only stamping commits two base cells. Hover and transform must preserve the project.

## Validation method

S01 (1160 × 820) and S02 (848 × 620) compare the hover label, preview, footprint and status before and after rotating, then reset. Stamp Stone details at 3,3, undo, redo, save and reopen. S03 and S04 repeat with denied Save, retry, Undo, a branch at 6,3 and discard via Close or Open. Compare manifests and recorded editor state.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Pass. The thumbnail now includes the original 2 × 1 size. The rotated picture and outline agree. The saved pair matches the reset orientation. |
| Undo | Pass | Undo removed the two Stone details cells in one step. No browsing action intervened. |
| Redo | Pass | Redo restored the two Stone details cells. After branching at 6,3 the old placement stayed undone. |
| Save | Pass | All four saves were byte-identical. Base gained tiles 156 and 157 in palette 1 at (3,3) and (4,3). The only other differences were the [documented serializer defaults](../120-map-source-tile-set/review.md). Scenery, graphics and the 313 existing slots were unchanged. |
| Discard changes | Pass | Escape kept the branch. Confirmation discarded it. Reopening showed only the first stamp. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestMapGroupHintUsesSheetOrientation. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Pass. The thumbnail now includes the original 2 × 1 size. The rotated picture and outline agree. The saved pair matches the reset orientation. |
| Repeated work | Repeated input and a pause left the village clean until placement. |
| Undo unit | Undo removed the two Stone details cells in one step. No browsing action intervened. TestSheetSearchAndPaintShareHistory separately covers Tiles search and painting. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | Escape kept the branch. Confirmation discarded it. Reopening showed only the first stamp. |

## Scenarios

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — Placement at 1160 × 820

**Steps** Find Details, hover the picture and select it. Compare the Brush preview and map outline at 3,3. Rotate left, compare again, reset and hover the original footprint. Stamp at 3,3, undo, redo, save and reopen.

![Placement at 1160 × 820](S01.gif)

**Result** Pass. The thumbnail gave the name. The preview and outline changed from 2 × 1 to 1 × 2, then returned to 2 × 1.

### S02 — Placement at 848 × 620

**Steps** Find Details, hover the picture and select it. Compare the Brush preview and map outline at 3,3. Rotate left, compare again, reset and hover the original footprint. Stamp at 3,3, undo, redo, save and reopen.

![Placement at 848 × 620](S02.gif)

**Result** Pass. The thumbnail gave the name. The preview and outline changed from 2 × 1 to 1 × 2, then returned to 2 × 1.

### S03 — Close at 1160 × 820

**Steps** Find Details, hover the picture and select it. Compare the Brush preview and map outline at 3,3. Rotate left, compare again, reset and hover the original footprint. Stamp at 3,3, deny Save, retry with write access, undo, stamp at 6,3 and try Redo. Cancel then confirm discard via Close and reopen.

![Close at 1160 × 820](S03.gif)

**Result** Pass. The thumbnail now includes the original 2 × 1 size. The rotated picture and outline agree. The saved pair matches the reset orientation. The failed save left the room dirty. Retry succeeded.

### S04 — Open at 848 × 620

**Steps** Find Details, hover the picture and select it. Compare the Brush preview and map outline at 3,3. Rotate left, compare again, reset and hover the original footprint. Stamp at 3,3, deny Save, retry with write access, undo, stamp at 6,3 and try Redo. Cancel then confirm discard via Open for gotiles and reopen Grimoires.

![Open at 848 × 620](S04.gif)

**Result** Pass. The thumbnail now includes the original 2 × 1 size. The rotated picture and outline agree. The saved pair matches the reset orientation. The second project remained byte-identical.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). [Map groupHint and drawActiveGroup](../../../../internal/smsengine/gui/editor/maps/groups.go) use [shared picture labels and previews](../../../../internal/smsengine/gui/editor/groupgrid/controls.go). The preview and groupSize both use [TransformPoint](../../../../internal/romkit/tilemap/stamp.go). [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: Hover named picture
    B-->>M: ThumbnailHint with source size
    M->>R: Select picture and rotate
    R-->>B: DrawPreview with current transform
    R-->>M: drawGroupFootprint with transformed size
    M->>R: Reset orientation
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
| R01 | Code | Test that the source dimensions stay separate from the rotated footprint and from searchable names. | editor/maps | Implemented | [TestMapGroupHintUsesSheetOrientation](../../../../internal/smsengine/gui/editor/maps/groups_test.go) passed. |
| R02 | Workflow | Show original dimensions before selection using the same thumbnail hint as Tiles. | editor/maps | Implemented | [Wide](S03.gif) and [compact](S04.gif) recordings verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
