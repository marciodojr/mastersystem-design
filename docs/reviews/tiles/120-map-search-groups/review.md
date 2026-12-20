# M120 · Map · Search groups

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Find Stone details in a long list, clear Find group and check the selected picture. Compare a set-specific query with searching all sources. Place Broken pillar from a search result.

## Starting point

Base 559f9d29 with the [source review](../120-map-source-tile-set/review.md) test. Start a clean disposable Grimoires village in Map with an empty private library, all sources, empty search and no brush. Stone details is the last named Default Tile Set group. At 848 × 620 it starts below the visible rows.

## Control

Map → Brush → Find group. Type a mixed-case query, click the result, clear it with Ctrl+A and Backspace and inspect the current brush. Compare queries that exclude the active brush.

## Expected behavior

Filtering should never place a tile. Clearing the query should keep the active brush and bring its picture back into view. An empty result must not replace the current brush. A placement should be undoable and searching should stay out of the saved project.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 compare the last selected picture after clearing Find group. S03 and S04 repeat, search inside Default Tile Set and across sources, then check placement, history, Save and reopening. Test rejected writes and discard on a second branch.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The brush preview persists through filtering. Clearing the query reveals its picture once. |
| Undo | Pass | Searching left the map clean. Undo removed the entire stamp. |
| Redo | Pass | Redo restored the four pillar cells. After branching at 6,3 the old placement stayed undone. |
| Save | Pass | S03–S06 matched the [source review](../120-map-source-tile-set/review.md) saves byte for byte, including the documented default serialization changes. Search text was absent on reopening. |
| Discard changes | Pass | Escape kept the second stamp. Confirming discarded it. Reopening restored only the saved pillar. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestMapClearSearchRevealsActiveGroup. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The brush preview persists through filtering. Clearing the query reveals its picture once. |
| Repeated work | The regression test also scrolls away afterwards and verifies that the grid stays put. |
| Undo unit | Searching left the map clean. Undo removed the entire stamp. TestSheetSearchAndPaintShareHistory separately covers Tiles search and painting. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | Escape kept the second stamp. Confirming discarded it. Reopening restored only the saved pillar. |

## Scenarios

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — Before at 1160 × 820

**Steps** Search for DeTaiLs across all sets, select Stone details and clear with Ctrl+A and Backspace. Reopen.

![Before at 1160 × 820](S01.gif)

**Result** Pass. All seven rows fit and the brush remained selected.

### S02 — Before at 848 × 620

**Steps** Search for DeTaiLs across all sets, select Stone details and clear with Ctrl+A and Backspace. Reopen.

![Before at 848 × 620](S02.gif)

**Result** Fail. The brush stayed active but only rows 0 and 1 appeared. The selected picture was in row 6. Fixed in S04.

### S03 — Repeat at 1160 × 820

**Steps** Repeat the initial search. Switch to Default Tile Set, select Stone details again and replace the query with Broken. Switch to all sets, select Broken pillar, clear search, stamp at 3,3, undo, redo, save and reopen.

![Repeat at 1160 × 820](S03.gif)

**Result** Pass. Broken left Stone details active with no matching pictures in Default Tile Set. All sets exposed the pillar. Only the four intended base cells changed on the map.

### S04 — Repeat at 848 × 620

**Steps** Repeat the initial search. Switch to Default Tile Set, select Stone details again and replace the query with Broken. Switch to all sets, select Broken pillar, clear search, stamp at 3,3, undo, redo, save and reopen.

![Repeat at 848 × 620](S04.gif)

**Result** Pass. Broken left Stone details active with no matching pictures in Default Tile Set. All sets exposed the pillar. Only the four intended base cells changed on the map. Clearing the search revealed rows 5 and 6.

### S05 — Close at 1160 × 820

**Steps** Find BrOkEn, choose Whole set, clear search and stamp at 3,3. Deny Save, retry with write access, undo, stamp at 6,3 and try Redo. Cancel then confirm discard on Close and reopen.

![Close at 1160 × 820](S05.gif)

**Result** Pass. The failed write retained changes and retry saved the original stamp.

### S06 — Open at 848 × 620

**Steps** Find BrOkEn, choose Whole set, clear search and stamp at 3,3. Deny Save, retry with write access, undo, stamp at 6,3 and try Redo. Cancel then confirm discard on Open for gotiles and reopen Grimoires.

![Open at 848 × 620](S06.gif)

**Result** Pass. Only the first stamp survived. The replacement project stayed byte-identical.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). The [search callback](../../../../internal/smsengine/gui/editor/maps/groups.go) filters group names. The inspector consumes RevealPicker once when it clamps the visible grid. [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: Edit Find group
    B->>R: pickerSearchChanged
    R->>R: FilterPicker and reset scroll
    alt Cleared with a selected picture
        R->>R: clampPicker reveals selected row once
    else No matches
        R-->>B: Empty grid with previous brush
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
| R01 | Code | Test mixed case, missing results, clearing and subsequent manual scrolling together. | editor/maps | Implemented | [TestMapClearSearchRevealsActiveGroup](../../../../internal/smsengine/gui/editor/maps/groups_test.go) passed. |
| R02 | Workflow | Bring the current picture into view when clearing Find group without changing the brush. | editor/maps | Implemented | [Wide](S03.gif) and [compact](S04.gif) recordings verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
