# M120 · Map · Cancel stroke

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Restore the original layers and allocation, clear the brush and leave history untouched until the retry.

## Starting point

- Revision `559f9d29` · Linux Xvfb with the M120 changes and temporary input and capture overlay.
- Fresh Grimoires village on Base with no brush, an empty private library and clean history.

## Control

Map → Visual → Brush. Find Health, choose Ruins health, press (4,4), drag to (9,4) and press Escape before release. Reselect the group and repeat without Escape.

## Expected behavior

Escape restores the room without allocating patterns or changing history.

Restore the original layers and allocation, clear the brush and leave history untouched until the retry.

## Validation method

Compare captured editor state and the entire saved manifest against the expected Base edits, source identities and [serializer defaults](../120-map-source-tile-set/review.md). Check the replacement project and empty library independently.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Escape cleared the preview and brush. Base, Scenery and artwork matched the starting state with no undo or redo. The retry placed two 5 × 2 groups. |
| Undo | Pass | One Undo restored the pre-stroke room. |
| Redo | Pass | Redo restored the saved stroke. After branching at (7,4) the old placement stayed undone. |
| Save | Pass | Reopened manifests matched the expected placements. Denied writes kept the room dirty until retry. |
| Discard changes | Pass | Escape kept the alternate stamp. Confirmation restored the saved stroke on reopen. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestNamedGroupStrokeSurvivesRegrouping. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Escape cleared the preview and brush. Base, Scenery and artwork matched the starting state with no undo or redo. The retry placed two 5 × 2 groups. |
| Repeated work | Only the committed retry added six references to the 313 starting entries. |
| Undo unit | One Undo restored the pre-stroke room. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | Escape kept the alternate stamp. Confirmation restored the saved stroke on reopen. |

## Scenarios

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — History at 1160 × 820

**Steps** Find Health, choose Ruins health, press (4,4), drag to (9,4) and press Escape before release. Reselect the group and repeat without Escape. Undo, redo, save and reopen.

![History at 1160 × 820](S01.gif)

**Result** Pass. Escape cleared the preview and brush. Base, Scenery and artwork matched the starting state with no undo or redo. The retry placed two 5 × 2 groups.

### S02 — History at 848 × 620

**Steps** Find Health, choose Ruins health, press (4,4), drag to (9,4) and press Escape before release. Reselect the group and repeat without Escape. Undo, redo, save and reopen.

![History at 848 × 620](S02.gif)

**Result** Pass. Escape cleared the preview and brush. Base, Scenery and artwork matched the starting state with no undo or redo. The retry placed two 5 × 2 groups.

### S03 — Close at 1160 × 820

**Steps** Find Health, choose Ruins health, press (4,4), drag to (9,4) and press Escape before release. Reselect the group and repeat without Escape. Deny Save, retry with writes enabled, undo, stamp at (7,4), try Redo, cancel then confirm discard via Close and reopen.

![Close at 1160 × 820](S03.gif)

**Result** Pass. Escape cleared the preview and brush. Base, Scenery and artwork matched the starting state with no undo or redo. The retry placed two 5 × 2 groups.

### S04 — Open at 848 × 620

**Steps** Find Health, choose Ruins health, press (4,4), drag to (9,4) and press Escape before release. Reselect the group and repeat without Escape. Deny Save, retry with writes enabled, undo, stamp at (7,4), try Redo, cancel then confirm discard via Open and reopen.

![Open at 848 × 620](S04.gif)

**Result** Pass. Escape cleared the preview and brush. Base, Scenery and artwork matched the starting state with no undo or redo. The retry placed two 5 × 2 groups.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). UpdateMap checks cancel before routing release. The placement callback restores the pending layers and dirty flag, then clearBrush drops the selection. [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: Choose Ruins health
    B->>R: Prepare Ruins health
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
| R01 | Code | Assert no pending history or redo after cancelling a live preview. | editor/maps | Implemented | [TestNamedGroupStrokeSurvivesRegrouping](../../../../internal/smsengine/gui/editor/sheet_test.go) passed. |
| R02 | Workflow | Explain the difference between cancelling a drag and undoing a released stroke. | editor/maps | Implemented | [Wide](S03.gif) and [compact](S04.gif) recordings verified against the [Map guide](../../../guides/smstile.md). |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
