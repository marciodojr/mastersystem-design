# M120 · Map · Whole set

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Compare Whole set at 1 × 1 and 32 × 24.

## Starting point

- Revision `559f9d29` · Linux Xvfb with the local M120 picker changes and a temporary input and capture overlay.
- Open a fresh Grimoires copy in Map, village, Base, all sources, clean history, empty private library and no brush.

## Control

Map → Visual → Brush → Whole set. The private village fixture uses only the first pillar cell in a 1 × 1 sheet, the original Default Tile Set and empty scenery to isolate Base.

## Expected behavior

Place a single tile, then a complete room. Compare every destination cell.

The first stamp must affect just (3,3). The room-sized stamp must align to (0,0) regardless of pointer position. Compare all 768 cells, palettes, transforms and pixel data.

## Validation method

S01 (1160 × 820) and S02 (848 × 620) place the single tile, save, then select Whole set in Default Tile Set. Stamp the complete 32 × 24 sheet from (4,4), undo, redo, save and reopen. S03 and S04 repeat with denied Save, retry, Undo, a branch centered at (7,4) and discard via Close or Open. Compare manifests and recorded editor state.

S01–S04 exposed a reopen failure after allocating repeated cells. S05–S08 repeat the same checks with editable project validation and allocation restored by room history.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The single tile follows the cursor. The room-sized preview stays pinned to (0,0). Only one base cell changed in the first save. |
| Undo | Pass | Before the fix Undo restored the room but left new entries dirty. S05–S06 and the regression now restore both and return to the clean saved position. |
| Redo | Pass | Redo restored the entire room and allocated references. After branching at (7,4) the old placement stayed undone. |
| Save | Pass | All eight full saves matched all 768 source cells by artwork, transform and palette. Each map ID matched its saved sheet position. S05–S08 reopened. The snapshot export limit remains enforced. |
| Discard changes | Pass | The failed write kept the unsaved state. Escape retained the branch. Both discard paths reopened the full room. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestMapWholeSetAllocationHistoryAndReopen. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The single tile follows the cursor. The room-sized preview stays pinned to (0,0). Only one base cell changed in the first save. |
| Repeated work | The full stamp gives repeated cells independent sheet identities. The private project grew from 313 to 772 editor entries. This is separate from the hardware pattern count. |
| Undo unit | Before the fix Undo restored the room but left new entries dirty. S05–S06 and the regression now restore both and return to the clean saved position. TestSheetSearchAndPaintShareHistory separately covers Tiles search and painting. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | The failed write kept the unsaved state. Escape retained the branch. Both discard paths reopened the full room. |

## Scenarios

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — Before on Save at 1160 × 820

**Steps** Choose Whole set in Single tile. Place at (3,3) and save. Switch to Default Tile Set, choose Whole set and stamp from (4,4). Undo, redo and save. Reopen.

![Before on Save at 1160 × 820](S01.gif)

**Result** Fail. Reopening stopped before the window appeared with “export exceeds 512 pattern slots”. The recording ends at the last available frame.

### S02 — Before on Save at 848 × 620

**Steps** Choose Whole set in Single tile. Place at (3,3) and save. Switch to Default Tile Set, choose Whole set and stamp from (4,4). Undo, redo and save. Reopen.

![Before on Save at 848 × 620](S02.gif)

**Result** Fail. Reopening stopped before the window appeared with “export exceeds 512 pattern slots”. The recording ends at the last available frame.

### S03 — Before on Close at 1160 × 820

**Steps** Choose Whole set in Single tile. Place at (3,3) and save. Switch to Default Tile Set, choose Whole set and stamp from (4,4). Deny Save, retry, undo, choose Single tile and paint at (7,4). Attempt Redo. Cancel then confirm discard via Close. Reopen.

![Before on Close at 1160 × 820](S03.gif)

**Result** Fail. Reopening stopped before the window appeared with “export exceeds 512 pattern slots”. The recording ends at the last available frame.

### S04 — Before on Open at 848 × 620

**Steps** Choose Whole set in Single tile. Place at (3,3) and save. Switch to Default Tile Set, choose Whole set and stamp from (4,4). Deny Save, retry, undo, choose Single tile and paint at (7,4). Attempt Redo. Cancel then confirm discard via Open. Reopen.

![Before on Open at 848 × 620](S04.gif)

**Result** Fail. Reopening stopped before the window appeared with “export exceeds 512 pattern slots”. The recording ends at the last available frame.

### S05 — After on Save at 1160 × 820

**Steps** Choose Whole set in Single tile. Place at (3,3) and save. Switch to Default Tile Set, choose Whole set and stamp from (4,4). Undo, redo and save. Reopen.

![After on Save at 1160 × 820](S05.gif)

**Result** Pass. All 768 saved cells matched. Reopening returned to the complete room with a clean project.

### S06 — After on Save at 848 × 620

**Steps** Choose Whole set in Single tile. Place at (3,3) and save. Switch to Default Tile Set, choose Whole set and stamp from (4,4). Undo, redo and save. Reopen.

![After on Save at 848 × 620](S06.gif)

**Result** Pass. All 768 saved cells matched. Reopening returned to the complete room with a clean project.

### S07 — After on Close at 1160 × 820

**Steps** Choose Whole set in Single tile. Place at (3,3) and save. Switch to Default Tile Set, choose Whole set and stamp from (4,4). Deny Save, retry, undo, choose Single tile and paint at (7,4). Attempt Redo. Cancel then confirm discard via Close. Reopen.

![After on Close at 1160 × 820](S07.gif)

**Result** Pass. All 768 saved cells matched. Reopening returned to the complete room with a clean project.

### S08 — After on Open at 848 × 620

**Steps** Choose Whole set in Single tile. Place at (3,3) and save. Switch to Default Tile Set, choose Whole set and stamp from (4,4). Deny Save, retry, undo, choose Single tile and paint at (7,4). Attempt Redo. Cancel then confirm discard via Open. Reopen.

![After on Open at 848 × 620](S08.gif)

**Result** Pass. All 768 saved cells matched. Reopening returned to the complete room with a clean project.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). [PlacementDraft](../../../../internal/romkit/tile/sheet_storage.go) separates repeated positions. [The workspace](../../../../internal/smsengine/gui/editor/sheet.go) prepares the inverse sheet change with the pending room snapshot. [Embedded Tiles](../../../../internal/smsengine/gui/editor/tiles/run.go) validates editable projects without encoding a raw snapshot. [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: Choose Whole set
    B->>R: Use full source extent
    R-->>M: Pin room-sized axes to zero
    Note over M,R: Browsing stops here without a project edit
    M->>R: beginPlacement with Whole set
    alt Outside room
        R-->>M: Reject before commit
    else Valid footprint
        R->>M: Validate draft on release
        M->>R: Attach allocation restore to pending stroke
        R->>R: Commit one history entry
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
| R01 | Code | Validate the editable catalog on open. Prepare dependent allocation changes with the room entry and reject conflicting edits. | editor/maps | Implemented | [TestMapWholeSetAllocationHistoryAndReopen](../../../../internal/smsengine/gui/editor/sheet_test.go) passed. |
| R02 | Workflow | Make a single Map Undo restore the saved allocation and room together. Explain the difference between editable references and export limits. | editor/maps | Implemented | [Wide](S05.gif) and [compact](S06.gif) recordings verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
