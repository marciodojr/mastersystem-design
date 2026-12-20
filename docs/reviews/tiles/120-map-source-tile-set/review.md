# M120 · Map · Source tile set

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Find a named group on Default Tile Set. Switch to Broken pillar and stamp its 2 × 2 sheet on the base layer. Check the result after reopening.

## Starting point

Revision 559f9d29, disposable [Grimoires](../../../../romkit/examples/grimoires) project, private library, saved room, no brush or edits. Open Map. Default Tile Set has a 32 × 24 sheet. Broken pillar has a single 2 × 2 whole-sheet choice.

## Control

Map → Brush → source dropdown. Use pointer clicks to change the list, Escape to dismiss it and Ctrl+Z, Ctrl+Y and Ctrl+S after placement.

## Expected behavior

Each source offers Whole set and its named map groups. Individual cells and animation-only poses must stay out of the list. Dismissing the menu or reselecting the same source should preserve the chosen brush. Changing sources must prevent accidental painting with the previous brush. Only a completed placement may edit a room or allocate patterns.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 compare the source, names, brush and active room before and after repeated choices, a pause, cancellation and a placement. Check both room layers and allocations through Undo, Redo, Save and reopening. Exercise branching, denied writes, retry and discard separately.

S03 and S04 repeat the steps using window coordinates after the first two input traces missed the dropdown. Map receives positions relative to the workspace content.

S05 and S06 retry the pillar placement after a denied Save. Undo past Save and branch with a second placement at 6,3. Try Redo. Cancel the Close or Open warning and then confirm it. Reopen A and compare its room against S03 and S04. B is a clean copy of gotiles.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Changing the source clears the old preview. The single-sheet source exposes one picture. |
| Undo | Pass | A single Undo restored the village base. Scenery, graphics, slots and other rooms were unchanged. |
| Redo | Pass | Redo restored the four pillar cells. After branching at 6,3 the old placement stayed undone. |
| Save | Pass | S03–S06 produced identical saved manifests. The serializer omitted four false sound loop flags and wrote two default zero actor coordinates. Their values were unchanged. |
| Discard changes | Pass | S05 and S06 retained the branch on Escape and discarded it only on confirmation. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestMapSourceSelectionKeepsOnlyCompatibleBrush. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Changing the source clears the old preview. The single-sheet source exposes one picture. |
| Repeated work | The [shared filter](../../../../internal/smsengine/gui/editor/view/filter.go) returns false for the same ID. The inspector skips its reset and keeps the brush. |
| Undo unit | A single Undo restored the village base. Scenery, graphics, slots and other rooms were unchanged. TestSheetSearchAndPaintShareHistory separately covers Tiles search and painting. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | S05 and S06 retained the branch on Escape and discarded it only on confirmation. |

## Scenarios

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — Initial target at 1160 × 820

**Steps** Open Map, hover the source and choose Default Tile Set. Select Velis mural, open and dismiss the menu with Escape, then reselect Default Tile Set. Switch to Broken pillar, select Whole set, stamp at 3,3, undo, redo, save and reopen.

![Initial target at 1160 × 820](S01.gif)

**Result** Partial. The scripted pointer omitted the content offset. The intended source switch was not exercised. No manifest change.

### S02 — Initial target at 848 × 620

**Steps** Open Map, hover the source and choose Default Tile Set. Select Velis mural, open and dismiss the menu with Escape, then reselect Default Tile Set. Switch to Broken pillar, select Whole set, stamp at 3,3, undo, redo, save and reopen.

![Initial target at 848 × 620](S02.gif)

**Result** Partial. The scripted pointer omitted the content offset. The intended source switch was not exercised. No manifest change.

### S03 — Switch and place at 1160 × 820

**Steps** Open Map, hover the source and choose Default Tile Set. Select Velis mural, open and dismiss the menu with Escape, then reselect Default Tile Set. Switch to Broken pillar, select Whole set, stamp at 3,3, undo, redo, save and reopen.

![Switch and place at 1160 × 820](S03.gif)

**Result** Pass. Escape and the repeated choice preserved Velis mural. Broken pillar cleared it and offered Whole set. Reopening showed tiles 310–313 in palette 1 at columns 3–4 and rows 3–4. All 313 existing slots were retained.

### S04 — Switch and place at 848 × 620

**Steps** Open Map, hover the source and choose Default Tile Set. Select Velis mural, open and dismiss the menu with Escape, then reselect Default Tile Set. Switch to Broken pillar, select Whole set, stamp at 3,3, undo, redo, save and reopen.

![Switch and place at 848 × 620](S04.gif)

**Result** Pass. Escape and the repeated choice preserved Velis mural. Broken pillar cleared it and offered Whole set. Reopening showed tiles 310–313 in palette 1 at columns 3–4 and rows 3–4. All 313 existing slots were retained.

### S05 — Discard on Close at 1160 × 820

**Steps** Stamp Broken pillar at 3,3. Deny Save, restore write access and retry. Undo, stamp at 6,3, try Redo, then cancel and repeat Close. Confirm discard and reopen.

![Discard on Close at 1160 × 820](S05.gif)

**Result** Pass. The denied write left the dirty flag set. Escape retained the branch. Closing with discard preserved only the saved placement.

### S06 — Discard on Open at 848 × 620

**Steps** Stamp Broken pillar at 3,3. Deny Save, restore write access and retry. Undo, stamp at 6,3, try Redo, then cancel and repeat Open for gotiles. Confirm discard and reopen Grimoires.

![Discard on Open at 848 × 620](S06.gif)

**Result** Pass. The replacement opened clean and gotiles remained byte-identical. Only the saved pillar was present after reopening Grimoires.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). The [source filter](../../../../internal/smsengine/gui/editor/view/filter.go) reports changes to the inspector. [SyncPicker](../../../../internal/smsengine/gui/editor/maps/room.go) rebuilds the [group list](../../../../internal/smsengine/gui/editor/maps/groups.go) and excludes pose-only regions. [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: ClickMenu
    alt Same source or dismissal
        B-->>M: Keep brush and transform
    else Different source
        B->>R: Reset scroll and SyncPicker
        R->>R: Filter groups and clear old brush
        R-->>M: Show new pictures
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
| R01 | Code | Cover source changes through the inspector including one tile, a named region, a pose-only region and the current transform. | editor/maps | Implemented | [TestMapSourceSelectionKeepsOnlyCompatibleBrush](../../../../internal/smsengine/gui/editor/maps/groups_test.go) passed. |
| R02 | Workflow | Keep an existing brush on dismissal or same-source selection. Require a new picture after switching sets to prevent accidental placement. | editor/maps | Implemented | [Wide](S03.gif) and [compact](S04.gif) recordings verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
