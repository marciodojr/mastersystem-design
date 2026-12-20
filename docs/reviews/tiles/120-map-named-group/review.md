# M120 · Map · Named group

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Use a named mixed-palette group twice, then change its source grouping and compare the original map.

## Starting point

- Revision `559f9d29` · Linux Xvfb with the local M120 picker changes and a temporary input and capture overlay.
- Open a fresh Grimoires copy in Map, village, Base, all sources, clean history, empty private library and no brush.

## Control

Map → Brush → Find group → Health → Ruins health. Hover the second result, select and drag it across Base.

## Expected behavior

Hover a picture, select it, click or drag in the room and verify regrouping preserves the arrangement.

Two adjacent 5 × 2 stamps should share one undo unit. Repeated source positions must allocate only once. Later regrouping must preserve all placed cells.

## Validation method

S01 (1160 × 820) and S02 (848 × 620) check the hover label and both stamps. Only the temporary split uses a direct fixture change through the project API. Drag Ruins health from (4,4) through (9,4), undo, redo, save, split the source through WithGroups, save again and reopen. S03 and S04 repeat with denied Save, retry, Undo, a branch centered at (7,4) and discard via Close or Open. Compare manifests and recorded editor state.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The named preview followed the pointer. Both stamps used slot 1 on the outside and slot 0 in the three middle columns. |
| Undo | Pass | One Undo restored the village and its 313 entries. Redo restored both stamps and 319 entries. |
| Redo | Pass | Redo restored the two named stamps. After branching at center (7,4) the old placement stayed undone. |
| Save | Pass | Compared all four saved manifests with expected Base columns 2–11 on rows 3–4 and [serializer defaults](../120-map-source-tile-set/review.md). Only group metadata changed after splitting. |
| Discard changes | Pass | Escape kept the alternate placement. Confirmation restored the saved pair on reopen. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestNamedGroupStrokeSurvivesRegrouping. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The named preview followed the pointer. Both stamps used slot 1 on the outside and slot 0 in the three middle columns. |
| Repeated work | The second stamp reused all six new source identities. |
| Undo unit | One Undo restored the village and its 313 entries. Redo restored both stamps and 319 entries. TestSheetSearchAndPaintShareHistory separately covers Tiles search and painting. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | Escape kept the alternate placement. Confirmation restored the saved pair on reopen. |

## Scenarios

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — Split at 1160 × 820

**Steps** Search Health, choose Ruins health and drag from (4,4) to (9,4). Undo, redo and save. Use the fixture to split the source via WithGroups and RestoreHistory into 2 × 2 and 3 × 2 groups. Save and reopen. The split bypasses UI input.

![Split at 1160 × 820](S01.gif)

**Result** Pass. Both original 5 × 2 placements survived regrouping and reopening.

### S02 — Split at 848 × 620

**Steps** Search Health, choose Ruins health and drag from (4,4) to (9,4). Undo, redo and save. Use the fixture to split the source via WithGroups and RestoreHistory into 2 × 2 and 3 × 2 groups. Save and reopen. The split bypasses UI input.

![Split at 848 × 620](S02.gif)

**Result** Pass. Both original 5 × 2 placements survived regrouping and reopening.

### S03 — Close at 1160 × 820

**Steps** Search Health, choose Ruins health and drag from (4,4) to (9,4). Deny Save, retry with writes enabled, undo, stamp at (7,4), attempt Redo and cancel then confirm discard via Close and reopen.

![Close at 1160 × 820](S03.gif)

**Result** Pass. Retry saved both stamps.

### S04 — Open at 848 × 620

**Steps** Search Health, choose Ruins health and drag from (4,4) to (9,4). Deny Save, retry with writes enabled, undo, stamp at (7,4), attempt Redo and cancel then confirm discard via Open and reopen Grimoires.

![Open at 848 × 620](S04.gif)

**Result** Pass. The other project remained byte-identical.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). [SheetStamp](../../../../internal/romkit/tilemap/stamp.go) resolves the source positions to tile references. [WithGroups](../../../../internal/romkit/tile/group.go) changes the source regions independently. [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: Search Health
    B->>R: Select Ruins health
    R-->>M: Show centered preview
    Note over M,R: Browsing stops here without a project edit
    M->>R: beginPlacement with Ruins health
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
| R01 | Code | Cover allocation reuse, stroke history and reopening after a source split. | editor/maps | Implemented | [TestNamedGroupStrokeSurvivesRegrouping](../../../../internal/smsengine/gui/editor/sheet_test.go) passed. |
| R02 | Workflow | Explain why changing group boundaries leaves placed tiles in position. | editor/maps | Implemented | [Wide](S01.gif) and [compact](S02.gif) recordings verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
