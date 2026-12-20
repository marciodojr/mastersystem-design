# M120 · Map · Reset

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Return a modified group to its original orientation and per-tile palette before stamping.

## Starting point

- Revision `559f9d29` · Linux Xvfb with the local M120 picker changes and a temporary input and capture overlay.
- Open a fresh Grimoires copy in Map, village, Base, all sources, clean history, empty private library and no brush.

## Control

Map → Visual → Brush → Reset. Choose Stone details, priority 1, placement slot 0, horizontal flip and Rotate right.

## Expected behavior

Clear combined transforms and verify the next placement.

Reset twice should preserve the brush, layer and priority but remove the combined transform and override. Only the final release commits. Expect tiles 156 and 157 in palette 1 with priority 1.

## Validation method

S01 (1160 × 820) and S02 (848 × 620) compare the modified preview to the reset preview. Repeat Reset and verify the room stays clean. Stamp Stone details centered at (4,3), undo, redo, save and reopen. S03 and S04 repeat with denied Save, retry, Undo, a branch centered at (7,4) and discard via Close or Open. Compare manifests and recorded editor state.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Brush and the centered preview returned to 2 × 1, with Use tile colors and the high priority arrow still selected. |
| Undo | Pass | Undo restored the initial base. Redo reapplied both cells in one step. |
| Redo | Pass | Redo restored the two restored cells. After branching at center (7,4) the old placement stayed undone. |
| Save | Pass | All four saves matched the expected manifest. Columns 3 and 4 on row 3 held 156 and 157 with identity transform, slot 1 and high priority. Other layers, source artwork and 313 slots were unchanged. The [known defaults](../120-map-source-tile-set/review.md) serialized as before. |
| Discard changes | Pass | Escape retained the branch. Both confirmations discarded it. Reopening restored only the first stamp. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestBrushResetPreservesPlacementSettings. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Brush and the centered preview returned to 2 × 1, with Use tile colors and the high priority arrow still selected. |
| Repeated work | Two clicks changed no room data. The regression also verifies Scenery, Skip blanks and palette-only reselection through the panel binding. |
| Undo unit | Undo restored the initial base. Redo reapplied both cells in one step. TestSheetSearchAndPaintShareHistory separately covers Tiles search and painting. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | Escape retained the branch. Both confirmations discarded it. Reopening restored only the first stamp. |

## Scenarios

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — Reset at 1160 × 820

**Steps** Select Stone details via Find group. Set priority 1, override slot 0, flip horizontally and rotate right. Hover Reset, click twice and place the group centered at (4,3). Undo, redo, save and reopen.

![Reset at 1160 × 820](S01.gif)

**Result** Pass. The preview changed from a vertical slot 0 pair to the original horizontal pair in slot 1. Priority stayed at 1. The second Reset left the room clean.

### S02 — Reset at 848 × 620

**Steps** Select Stone details via Find group. Set priority 1, override slot 0, flip horizontally and rotate right. Hover Reset, click twice and place the group centered at (4,3). Undo, redo, save and reopen.

![Reset at 848 × 620](S02.gif)

**Result** Pass. The preview changed from a vertical slot 0 pair to the original horizontal pair in slot 1. Priority stayed at 1. The second Reset left the room clean.

### S03 — Close at 1160 × 820

**Steps** Select Stone details via Find group. Set priority 1, override slot 0, flip horizontally and rotate right. Hover Reset, click twice and place the group centered at (4,3). Deny Save, retry with write access, undo, stamp at center (7,4), attempt Redo, cancel and then confirm discard via Close and reopen.

![Close at 1160 × 820](S03.gif)

**Result** Pass. The preview changed from a vertical slot 0 pair to the original horizontal pair in slot 1. Priority stayed at 1. The second Reset left the room clean. Retry saved both cells.

### S04 — Open at 848 × 620

**Steps** Select Stone details via Find group. Set priority 1, override slot 0, flip horizontally and rotate right. Hover Reset, click twice and place the group centered at (4,3). Deny Save, retry with write access, undo, stamp at center (7,4), attempt Redo, cancel and then confirm discard via Open and reopen Grimoires.

![Open at 848 × 620](S04.gif)

**Result** Pass. The preview changed from a vertical slot 0 pair to the original horizontal pair in slot 1. Priority stayed at 1. The second Reset left the room clean. The replacement project remained byte-identical.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). [Group selection](../../../../internal/smsengine/gui/editor/maps/groups.go) and the inspector call resetGroupAppearance. The [active_group binding](../../../../internal/smsengine/gui/editor/maps/config.go) previously skipped reselection when only a palette override was active. The regression failed at that step before the fix and passed afterwards. [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: Click Reset
    B->>R: resetGroupAppearance
    R->>R: Clear orientation and override
    R-->>B: Keep layer, priority and skip policy
    R-->>M: Preview with source tile palettes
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
| R01 | Code | Share the reset operation across brush selection, clearing and the Reset button. Test a palette override with no transform through active_group. | editor/maps | Implemented | [TestBrushResetPreservesPlacementSettings](../../../../internal/smsengine/gui/editor/maps/placement_test.go) passed. |
| R02 | Workflow | Explain which settings survive Reset and verify a repeated click leaves history untouched. | editor/maps | Implemented | [Wide](S03.gif) and [compact](S04.gif) recordings verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
