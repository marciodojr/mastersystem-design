# M120 · Map · Paint base

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Paint underneath an existing scenery column without replacing it.

## Starting point

- Revision `559f9d29` · Linux Xvfb with the local M120 picker changes and a temporary input and capture overlay.
- Open a fresh Grimoires copy in Map, village, Base, all sources, clean history, empty private library and no brush.

## Control

Map → Visual → Brush → Paint base icon. Select Broken pillar and switch from scenery to base.

## Expected behavior

Choose the base layer in Brush and place a group under scenery.

Only four base cells may change on release. Scenery at (4,0) and (4,1) must retain tiles 188 and 189. Brush and slots must remain intact.

## Validation method

S01 (1160 × 820) and S02 (848 × 620) switch layers, repeat the base click and hover over occupied cells. Stamp Broken pillar at 3,0, undo, redo, save and reopen. S03 and S04 repeat with denied Save, retry, Undo, a branch at 6,3 and discard via Close or Open. Compare manifests and recorded editor state.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Pass. Tiles 310–313 used slot 1. Scenery tiles 188 and 189 at column 4 survived. Repeated layer choices preserved the brush and clean state. |
| Undo | Pass | Undo removed the four pillar cells on base in one step. No browsing action intervened. |
| Redo | Pass | Redo restored the four pillar cells on base. After branching at 6,3 the old placement stayed undone. |
| Save | Pass | All four saves matched the expected base stamp, including the [documented serializer defaults](../120-map-source-tile-set/review.md). The entire scenery layer, graphics and 313 slots were unchanged. |
| Discard changes | Pass | Escape kept the branch. Confirmation discarded it. Reopening showed only the first pillar. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestBrushPaintTargetPreservesOtherLayer. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Pass. Tiles 310–313 used slot 1. Scenery tiles 188 and 189 at column 4 survived. Repeated layer choices preserved the brush and clean state. |
| Repeated work | Repeated input and a pause left the village clean until placement. |
| Undo unit | Undo removed the four pillar cells on base in one step. No browsing action intervened. TestSheetSearchAndPaintShareHistory separately covers Tiles search and painting. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | Escape kept the branch. Confirmation discarded it. Reopening showed only the first pillar. |

## Scenarios

The first wide launch stopped during gamepad initialization before the editor opened. S01 records the successful retry.

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — Placement at 1160 × 820

**Steps** Select Broken pillar → Whole set. Click scenery, hover base, then click base twice. Pause over the target. Stamp at 3,0, undo, redo, save and reopen.

![Placement at 1160 × 820](S01.gif)

**Result** Pass. Tiles 310–313 used slot 1. Scenery tiles 188 and 189 at column 4 survived.

### S02 — Placement at 848 × 620

**Steps** Select Broken pillar → Whole set. Click scenery, hover base, then click base twice. Pause over the target. Stamp at 3,0, undo, redo, save and reopen.

![Placement at 848 × 620](S02.gif)

**Result** Pass. Tiles 310–313 used slot 1. Scenery tiles 188 and 189 at column 4 survived.

### S03 — Close at 1160 × 820

**Steps** Select Broken pillar → Whole set. Click scenery, hover base, then click base twice. Pause over the target. Stamp at 3,0, deny Save, retry with write access, undo, stamp at 6,3 and try Redo. Cancel then confirm discard via Close and reopen.

![Close at 1160 × 820](S03.gif)

**Result** Pass. Tiles 310–313 used slot 1. Scenery tiles 188 and 189 at column 4 survived. Repeated layer choices preserved the brush and clean state. The failed save left the room dirty. Retry succeeded.

### S04 — Open at 848 × 620

**Steps** Select Broken pillar → Whole set. Click scenery, hover base, then click base twice. Pause over the target. Stamp at 3,0, deny Save, retry with write access, undo, stamp at 6,3 and try Redo. Cancel then confirm discard via Open for gotiles and reopen Grimoires.

![Open at 848 × 620](S04.gif)

**Result** Pass. Tiles 310–313 used slot 1. Scenery tiles 188 and 189 at column 4 survived. Repeated layer choices preserved the brush and clean state. The second project remained byte-identical.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). The inspector selects the base tool. [Stamp.Paint](../../../../internal/romkit/tilemap/stamp.go) receives scenery=false and writes only the chosen layer. [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: Select base twice
    B->>R: Set tool and remember visual layer
    R-->>B: Keep brush and highlight base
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
| R01 | Code | Check repeated layer clicks with a transformed two-cell brush and occupied cells on both layers. Assert one history entry. | editor/maps | Implemented | [TestBrushPaintTargetPreservesOtherLayer](../../../../internal/smsengine/gui/editor/maps/placement_test.go) passed. |
| R02 | Workflow | Document the filled plane on the base button and how it preserves scenery. | editor/maps | Implemented | [Wide](S03.gif) and [compact](S04.gif) recordings verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
