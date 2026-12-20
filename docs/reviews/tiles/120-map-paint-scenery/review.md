# M120 · Map · Paint scenery

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Add a foreground pillar over the existing village.

## Starting point

- Revision `559f9d29` · Linux Xvfb with the local M120 picker changes and a temporary input and capture overlay.
- Open a fresh Grimoires copy in Map, village, Base, all sources, clean history, empty private library and no brush.

## Control

Map → Visual → Brush → Paint scenery. Select Broken pillar, choose base and then scenery.

## Expected behavior

Choose scenery in Brush and verify the base is preserved.

Only four scenery cells may change on release. Every base cell must match the original village. The brush and allocated slots must survive switching.

## Validation method

S01 (1160 × 820) and S02 (848 × 620) choose base then repeat scenery, pause over the target and verify the highlighted plane. Stamp Broken pillar at 3,3, undo, redo, save and reopen. S03 and S04 repeat with denied Save, retry, Undo, a branch at 6,3 and discard via Close or Open. Compare manifests and recorded editor state.

S01–S04 exposed a palette conflict before a stamp could commit. S05–S08 retry the same position with slot 0, check that the warning is readable and repeat the full lifecycle.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S05–S08 show the conflict first and a successful slot 0 retry. The active picture survived rejection. |
| Undo | Pass | S05–S08 removed the four foreground cells with one Undo. |
| Redo | Pass | Redo restored the four pillar cells. After branching at 6,3 the old placement stayed undone. |
| Save | Pass | S05–S08 wrote tiles 310–313 at (3,3) through (4,4) in slot 0. Base, tile artwork and other rooms were identical to the original. Only the [known serializer defaults](../120-map-source-tile-set/review.md) differed outside scenery. |
| Discard changes | Pass | S07–S08 retained the branch on Escape and discarded it on confirmation. Only the saved stamp remained. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestSceneryConflictPreservesBrushForRetry. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S05–S08 show the conflict first and a successful slot 0 retry. The active picture survived rejection. |
| Repeated work | The two scenery clicks preserved the brush. Rejection restored the snapshot without adding history. |
| Undo unit | S05–S08 removed the four foreground cells with one Undo. TestSheetSearchAndPaintShareHistory separately covers Tiles search and painting. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | S07–S08 retained the branch on Escape and discarded it on confirmation. Only the saved stamp remained. |

## Scenarios

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — Conflict at 1160 × 820

**Steps** Choose Broken pillar → Whole set, Base and Scenery twice. Stamp at 3,3. Undo, redo, save and reopen.

![Conflict at 1160 × 820](S01.gif)

**Result** Partial. The editor rejected the incompatible layers and kept the project clean. The warning clipped the reason. No accepted edit was available to test history or discard.

### S02 — Conflict at 848 × 620

**Steps** Choose Broken pillar → Whole set, Base and Scenery twice. Stamp at 3,3. Undo, redo, save and reopen.

![Conflict at 848 × 620](S02.gif)

**Result** Partial. The editor rejected the incompatible layers and kept the project clean. The warning clipped the reason. No accepted edit was available to test history or discard.

### S03 — Conflict at 1160 × 820

**Steps** Choose Broken pillar → Whole set, Base and Scenery twice. Stamp at 3,3. Deny Save, restore write access, retry, undo and stamp at 6,3. Try Redo and cancel then confirm discard via Close.

![Conflict at 1160 × 820](S03.gif)

**Result** Partial. The editor rejected the incompatible layers and kept the project clean. The warning clipped the reason. No accepted edit was available to test history or discard.

### S04 — Conflict at 848 × 620

**Steps** Choose Broken pillar → Whole set, Base and Scenery twice. Stamp at 3,3. Deny Save, restore write access, retry, undo and stamp at 6,3. Try Redo and cancel then confirm discard via Open.

![Conflict at 848 × 620](S04.gif)

**Result** Partial. The editor rejected the incompatible layers and kept the project clean. The warning clipped the reason. No accepted edit was available to test history or discard.

### S05 — Retry at 1160 × 820

**Steps** Choose Broken pillar → Whole set, Base and Scenery twice. Stamp at 3,3. Release to see the conflict. Choose slot 0, then stamp again at 3,3. Undo, redo, save and reopen.

![Retry at 1160 × 820](S05.gif)

**Result** Pass. The reason and retry instruction fit. Slot 0 persisted on all four scenery cells with the base unchanged.

### S06 — Retry at 848 × 620

**Steps** Choose Broken pillar → Whole set, Base and Scenery twice. Stamp at 3,3. Release to see the conflict. Choose slot 0, then stamp again at 3,3. Undo, redo, save and reopen.

![Retry at 848 × 620](S06.gif)

**Result** Pass. The reason and retry instruction fit. Slot 0 persisted on all four scenery cells with the base unchanged.

### S07 — Retry at 1160 × 820

**Steps** Choose Broken pillar → Whole set, Base and Scenery twice. Stamp at 3,3. Release to see the conflict. Choose slot 0, then stamp again at 3,3. Deny Save, restore write access, retry, undo and stamp at 6,3. Try Redo and cancel then confirm discard via Close.

![Retry at 1160 × 820](S07.gif)

**Result** Pass. The reason and retry instruction fit. Slot 0 persisted on all four scenery cells with the base unchanged.

### S08 — Retry at 848 × 620

**Steps** Choose Broken pillar → Whole set, Base and Scenery twice. Stamp at 3,3. Release to see the conflict. Choose slot 0, then stamp again at 3,3. Deny Save, restore write access, retry, undo and stamp at 6,3. Try Redo and cancel then confirm discard via Open.

![Retry at 848 × 620](S08.gif)

**Result** Pass. The reason and retry instruction fit. Slot 0 persisted on all four scenery cells with the base unchanged.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). [Stamp.Paint](../../../../internal/romkit/tilemap/stamp.go) changes the scenery layer. [Workspace validation](../../../../internal/smsengine/gui/editor/sheet.go) propagates the [composite error](../../../../internal/romkit/tilemap/layers.go) to placementError. The original error remains available in the log. [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: Select Paint scenery
    B->>R: Keep group and set foreground target
    Note over M,R: Browsing stops here without a project edit
    M->>R: beginPlacement with Whole set
    alt Incompatible combined colors
        R-->>M: Restore previous layers and report conflict
    else Retry with compatible slot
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
| R01 | Code | Identify palette conflicts through wrapped errors. Verify that rejected strokes leave history clean and allow retry. | editor/maps | Implemented | [TestSceneryConflictPreservesBrushForRetry](../../../../internal/smsengine/gui/editor/maps/placement_test.go) passed. |
| R02 | Workflow | Show the conflict and alternative slot action before room and cell details. Document the one-bank limit. | editor/maps | Implemented | [Wide](S05.gif) and [compact](S06.gif) recordings verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
