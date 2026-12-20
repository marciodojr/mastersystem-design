# M120 · Map · Priority

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Set the drawing order of a group relative to sprites and verify that earlier placements keep their own priority.

## Starting point

- Revision `559f9d29` · Linux Xvfb with the local M120 picker changes and a temporary input and capture overlay.
- Open a fresh Grimoires copy in Map, village, Base, all sources, clean history, empty private library and no brush.

## Control

Map → Visual → Brush → Priority 0 and Priority 1. Click the upper arrow before selecting a picture, then select Broken pillar.

## Expected behavior

Place with both priorities and inspect all group cells.

Disabled buttons must ignore clicks. Once a brush exists, both priority choices affect subsequent stamps only. Each release creates one edit.

## Validation method

S01 (1160 × 820) and S02 (848 × 620) check disabled controls, then place high and low priority copies. Stamp Broken pillar centered at (4,4), undo, redo, save and reopen. S03 and S04 repeat with denied Save, retry, Undo, a branch centered at (7,4) and discard via Close or Open. Compare manifests and recorded editor state.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The highlighted arrow matches the chosen priority after selection. The empty brush ignores priority and transform clicks. |
| Undo | Pass | Undo removed the low-priority stamp and retained the earlier high-priority copy. |
| Redo | Pass | Redo restored the four pillar cells. After branching at 6,3 the old placement stayed undone. |
| Save | Pass | Each manifest contained tiles 310–313 in slot 1 twice. Columns 6–7 had high priority and 3–4 had normal priority on rows 3–4. Other data matched the [source review](../120-map-source-tile-set/review.md), including serialization defaults. |
| Discard changes | Pass | Escape retained the low-priority branch. Both confirmed paths restored the saved two-stamp arrangement on reopening. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestBrushAttributesRequireSelectedGroup. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The highlighted arrow matches the chosen priority after selection. The empty brush ignores priority and transform clicks. |
| Repeated work | Repeating Priority 1 left the map clean until the press on the canvas. |
| Undo unit | Undo removed the low-priority stamp and retained the earlier high-priority copy. TestSheetSearchAndPaintShareHistory separately covers Tiles search and painting. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | Escape retained the low-priority branch. Both confirmed paths restored the saved two-stamp arrangement on reopening. |

## Scenarios

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — Before at 1160 × 820

**Steps** Try Priority 1 before selection. Choose Broken pillar → Whole set, then Priority 1. Stamp at center (7,4), switch to Priority 0 and stamp at (4,4). Undo and redo. Save and reopen.

![Before at 1160 × 820](S01.gif)

**Result** Partial. The disabled button changed priority before selection. Both stamps saved correctly.

### S02 — Before at 848 × 620

**Steps** Try Priority 1 before selection. Choose Broken pillar → Whole set, then Priority 1. Stamp at center (7,4), switch to Priority 0 and stamp at (4,4). Undo and redo. Save and reopen.

![Before at 848 × 620](S02.gif)

**Result** Partial. The disabled button changed priority before selection. Both stamps saved correctly.

### S03 — After at 1160 × 820

**Steps** Try the disabled horizontal flip as well and repeat the priority test, pressing Priority 1 twice after selection. Deny Save, retry, undo and paint over the first stamp at low priority. Attempt Redo, cancel and then confirm discard on Close. Reopen.

![After at 1160 × 820](S03.gif)

**Result** Pass. Disabled buttons ignored input. Both priorities survived reopening. The denied write retained the dirty state and retry succeeded.

### S04 — After at 848 × 620

**Steps** Try the disabled horizontal flip as well and repeat the priority test, pressing Priority 1 twice after selection. Deny Save, retry, undo and paint over the first stamp at low priority. Attempt Redo, cancel and then confirm discard on Open. Reopen.

![After at 848 × 620](S04.gif)

**Result** Pass. Disabled buttons ignored input. Both priorities survived reopening. The denied write retained the dirty state and retry succeeded.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). [Brush buttons](../../../../internal/smsengine/gui/editor/maps/brush_icons.go) draw priority from the room. Input now uses the same selection condition. [SheetStamp](../../../../internal/romkit/tilemap/stamp.go) copies priority to each cell. [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: Click Priority
    alt Empty brush
        B-->>M: Ignore disabled input
    else Selected picture
        B->>R: Assign priority for subsequent stamps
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
| R01 | Code | Verify disabled priority and transform input and inspect every cell after both priority choices. | editor/maps | Implemented | [TestBrushAttributesRequireSelectedGroup](../../../../internal/smsengine/gui/editor/maps/placement_test.go) passed. |
| R02 | Workflow | Keep the disabled controls inert until a picture is selected. Explain priority relative to sprites in the manual. | editor/maps | Implemented | [Wide](S03.gif) and [compact](S04.gif) recordings verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
