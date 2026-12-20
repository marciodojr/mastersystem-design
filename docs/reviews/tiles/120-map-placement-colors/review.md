# M120 · Map · Placement colors

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Use both game slots on separate copies of a mixed group and restore source slots.

## Starting point

- Revision `559f9d29` · Linux Xvfb with the local M120 picker changes and a temporary input and capture overlay.
- Open a fresh Grimoires copy in Map, village, Base, all sources, clean history, empty private library and no brush.

## Control

Map → Brush → Placement colors. Initially disabled. Search Health and select Ruins health. Open the menu, use Escape, choose slot 0 or 1 and click Reset.

## Expected behavior

Verify Use tile colors on entry, override both ways, reset and verify mixed groups.

Brush choices never recolor prior stamps or the sheet. The final stamp must use slots 1,0,0,0,1 on each row. One Undo affects only the last stamp.

## Validation method

S01 (1160 × 820) and S02 (848 × 620) compare the initial label, cancel a menu, stamp slot 0 at (1,3), slot 1 at (1,6) and restore source slots. Stamp Ruins health after Reset at 1,8, undo, redo, save and reopen. S03 and S04 repeat with denied Save, retry, Undo, a branch at 6,3 and discard via Close or Open. Compare manifests and recorded editor state.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Use tile colors was disabled before selection. The mixed group showed P0 + P1. Explicit overrides showed Colors differ. Reset restored Mixed. |
| Undo | Pass | Undo restored the exact state after the slot 1 placement, leaving the first two stamps on Base. |
| Redo | Pass | Redo restored the mixed stamp. After branching at 6,3 the old placement stayed undone. |
| Save | Pass | All four saves matched the expected project. The three 5 × 2 stamps used slot 0, slot 1 and the original 1,0,0,0,1 on both rows. Six repeated positions gained sheet-only IDs 314–319 with byte-identical artwork from 181 and 184. All copies used those same IDs. Scenery and palette definitions stayed unchanged. The [known defaults](../120-map-source-tile-set/review.md) serialized as before. |
| Discard changes | Pass | Escape kept the branch. Confirmation restored only the saved three stamps on reopening. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestPlacementColorsOnlyAffectFutureStamps. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Use tile colors was disabled before selection. The mixed group showed P0 + P1. Explicit overrides showed Colors differ. Reset restored Mixed. |
| Repeated work | Opening and dismissing the menu retained the brush. Each override affected only later releases. |
| Undo unit | Undo restored the exact state after the slot 1 placement, leaving the first two stamps on Base. TestSheetSearchAndPaintShareHistory separately covers Tiles search and painting. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | Escape kept the branch. Confirmation restored only the saved three stamps on reopening. |

## Scenarios

S04 was relaunched after a gamepad initialization error prevented startup. The failed launch received no input.

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — Override and reset at 1160 × 820

**Steps** Try Placement colors before selecting a group. Search for Health and select Ruins health. Open the menu and press Escape. Choose slot 0, paint at (1,3), choose slot 1 and paint at (1,6). Reset and place at (1,8). Undo, redo, save and reopen.

![Override and reset at 1160 × 820](S01.gif)

**Result** Pass. Both rows of each stamp used the expected slots. Earlier copies retained their assigned colors.

### S02 — Override and reset at 848 × 620

**Steps** Try Placement colors before selecting a group. Search for Health and select Ruins health. Open the menu and press Escape. Choose slot 0, paint at (1,3), choose slot 1 and paint at (1,6). Reset and place at (1,8). Undo, redo, save and reopen.

![Override and reset at 848 × 620](S02.gif)

**Result** Pass. Both rows of each stamp used the expected slots. Earlier copies retained their assigned colors.

### S03 — Close at 1160 × 820

**Steps** Try Placement colors before selecting a group. Search for Health and select Ruins health. Open the menu and press Escape. Choose slot 0, paint at (1,3), choose slot 1 and paint at (1,6). Reset and place at (1,8). Deny Save, retry with write access, undo the mixed stamp, paint at (6,3), attempt Redo and cancel then confirm discard via Close and reopen.

![Close at 1160 × 820](S03.gif)

**Result** Pass. Both rows of each stamp used the expected slots. Earlier copies retained their assigned colors. Retry saved all three stamps.

### S04 — Open at 848 × 620

**Steps** Try Placement colors before selecting a group. Search for Health and select Ruins health. Open the menu and press Escape. Choose slot 0, paint at (1,3), choose slot 1 and paint at (1,6). Reset and place at (1,8). Deny Save, retry with write access, undo the mixed stamp, paint at (6,3), attempt Redo and cancel then confirm discard via Open and reopen Grimoires.

![Open at 848 × 620](S04.gif)

**Result** Pass. Both rows of each stamp used the expected slots. Earlier copies retained their assigned colors. The replacement project remained byte-identical.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). [choosePlacementColors](../../../../internal/smsengine/gui/editor/maps/palettes.go) sets the brush override. [SheetStamp](../../../../internal/romkit/tilemap/stamp.go) uses per-cell colors when the override is nil. [PlacementDraft](../../../../internal/romkit/tile/sheet_storage.go) separates repeated identities for placement. [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: Open Placement colors
    B->>R: Choose slot 0 or 1
    M->>R: Stamp using brushPalette
    M->>B: Reset
    B->>R: Clear override and orientation
    Note over M,R: Browsing stops here without a project edit
    M->>R: beginPlacement with source slots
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
| R01 | Code | Test both overrides and Reset in one room. Verify earlier stamps, sheet slots and history length. | editor/maps | Implemented | [TestPlacementColorsOnlyAffectFutureStamps](../../../../internal/smsengine/gui/editor/maps/placement_test.go) passed. |
| R02 | Workflow | Explain Mixed and how to restore original slots while preserving a rotation. | editor/maps | Implemented | [Wide](S03.gif) and [compact](S04.gif) recordings verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
