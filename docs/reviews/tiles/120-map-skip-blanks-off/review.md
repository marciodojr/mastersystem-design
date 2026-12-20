# M120 · Map · Skip blanks off

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Replace the partially painted tile at (2,3) and replace (3,3) with the fully blank tile.

## Starting point

- Revision `559f9d29` · Linux Xvfb with the M120 changes and temporary input and capture overlay.
- Fresh Grimoires village on Base with no brush, an empty private library and clean history. In the isolated manifest, tile 156 contains one pixel of ink 5 and 63 zeroes. Its neighbor 157 contains only zeroes.

## Control

Map → Visual → Brush. Find Details, select Stone details, turn Skip blanks on and back off and hold at (3,3). Release.

## Expected behavior

Include blank tiles while preserving other layers and cells outside the rectangle.

Replace the partially painted tile at (2,3) and replace (3,3) with the fully blank tile.

## Validation method

Compare captured editor state and the entire saved manifest against the expected Base edits, source identities and [serializer defaults](../120-map-source-tile-set/review.md). Check the replacement project and empty library independently.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | 2 changed · 322/448 patterns. Tile 157 replaced tile 9. |
| Undo | Pass | One Undo restored the pre-stroke room. |
| Redo | Pass | Redo restored the saved stroke. After branching at (7,4) the old placement stayed undone. |
| Save | Pass | Reopened manifests matched the expected placements. Denied writes kept the room dirty until retry. |
| Discard changes | Pass | Escape kept the alternate stamp. Confirmation restored the saved stroke on reopen. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestMapGroupBlankPolicyAndCancel. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | 2 changed · 322/448 patterns. Tile 157 replaced tile 9. |
| Repeated work | Changing the checkbox alone kept the room clean. |
| Undo unit | One Undo restored the pre-stroke room. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | Escape kept the alternate stamp. Confirmation restored the saved stroke on reopen. |

## Scenarios

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — History at 1160 × 820

**Steps** Find Details, select Stone details, turn Skip blanks on and back off and hold at (3,3). Release. Undo, redo, save and reopen.

![History at 1160 × 820](S01.gif)

**Result** Pass. 2 changed · 322/448 patterns. Tile 157 replaced tile 9.

### S02 — History at 848 × 620

**Steps** Find Details, select Stone details, turn Skip blanks on and back off and hold at (3,3). Release. Undo, redo, save and reopen.

![History at 848 × 620](S02.gif)

**Result** Pass. 2 changed · 322/448 patterns. Tile 157 replaced tile 9.

### S03 — Close at 1160 × 820

**Steps** Find Details, select Stone details, turn Skip blanks on and back off and hold at (3,3). Release. Deny Save, retry with writes enabled, undo, stamp at (7,4), try Redo, cancel then confirm discard via Close and reopen.

![Close at 1160 × 820](S03.gif)

**Result** Pass. 2 changed · 322/448 patterns. Tile 157 replaced tile 9.

### S04 — Open at 848 × 620

**Steps** Find Details, select Stone details, turn Skip blanks on and back off and hold at (3,3). Release. Deny Save, retry with writes enabled, undo, stamp at (7,4), try Redo, cancel then confirm discard via Open and reopen.

![Open at 848 × 620](S04.gif)

**Result** Pass. 2 changed · 322/448 patterns. Tile 157 replaced tile 9.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). [SheetStamp](../../../../internal/romkit/tilemap/stamp.go) builds the cell mask before painting.  [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: Set blank policy
    B->>R: Prepare Stone details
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
| R01 | Code | Compare all cells outside the repeated group and all other layers. | editor/maps | Implemented | [TestMapGroupBlankPolicyAndCancel](../../../../internal/smsengine/gui/editor/sheet_test.go) passed. |
| R02 | Workflow | Explain how to replace an existing cell with an empty tile. | editor/maps | Implemented | [Wide](S03.gif) and [compact](S04.gif) recordings verified against the [Map guide](../../../guides/smstile.md). |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
