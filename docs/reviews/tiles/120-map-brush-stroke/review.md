# M120 · Map · Brush stroke

[Checklist](../../../milestones/tiles-control-checklist.md#m120) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Reject a clipped stamp. Fill intermediate positions, count changed cells and reject an over-budget stroke without consuming history.

## Starting point

- Revision `559f9d29` · Linux Xvfb with the M120 changes and temporary input and capture overlay.
- Fresh Grimoires village on Base with no brush, an empty private library and clean history. S05 and S06 additionally seed a saved 32 × 24 sheet with 768 distinct patterns and a 2 × 1 named sample through the project API.

## Control

Map → Visual → Brush. Find Details, choose Stone details, try (0,3) across the left edge, then press (3,3), drag directly to (9,3) and release.

## Expected behavior

Hold and drag. Verify changed cells, pattern usage and the final report. Check the room edge and retry after overflow.

Reject a clipped stamp. Fill intermediate positions, count changed cells and reject an over-budget stroke without consuming history.

## Validation method

Compare captured editor state and the entire saved manifest against the expected Base edits, source identities and [serializer defaults](../120-map-source-tile-set/review.md). Check the replacement project and empty library independently.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The edge left Base clean. The preview advanced from 2 to 8 changed at 322/448 patterns. Columns 2–9 on row 3 contained four complete pairs. |
| Undo | Pass | One Undo restored the pre-stroke room. |
| Redo | Pass | Redo restored the saved stroke. After branching at (7,4) the old placement stayed undone. |
| Save | Pass | Reopened manifests matched the expected placements. Denied writes kept the room dirty until retry. |
| Discard changes | Pass | Escape kept the alternate stamp. Confirmation restored the saved stroke on reopen. |
| Runtime calls | Pass | Compared dispatched events and brush state against TestMapBrushCapacityRollback. The sequence follows the implementation. |
| Package imports | Pass | Verified direct dependencies with go list on editor/maps and editor/view. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The edge left Base clean. The preview advanced from 2 to 8 changed at 322/448 patterns. Columns 2–9 on row 3 contained four complete pairs. |
| Repeated work | The 768-pattern fixture exceeded capacity by 646. Release restored Base and the smaller retry showed 8 changed at 324/448. |
| Undo unit | One Undo restored the pre-stroke room. |
| Repeated activation | The prior placement was still available for Undo after a rejected write and successful retry. |
| Cancellation and focus | Escape kept the alternate stamp. Confirmation restored the saved stroke on reopen. |

## Scenarios

Paced frames from the running editor on isolated Linux Xvfb displays. A temporary build overlay supplied workspace input and captured Ebitengine frames and state. The manifest comparison checks the complete saved project. The private library stayed empty.

### S01 — History at 1160 × 820

**Steps** Find Details, choose Stone details, try (0,3) across the left edge, then press (3,3), drag directly to (9,3) and release. Undo, redo, save and reopen.

![History at 1160 × 820](S01.gif)

**Result** Pass. The edge left Base clean. The preview advanced from 2 to 8 changed at 322/448 patterns. Columns 2–9 on row 3 contained four complete pairs.

### S02 — History at 848 × 620

**Steps** Find Details, choose Stone details, try (0,3) across the left edge, then press (3,3), drag directly to (9,3) and release. Undo, redo, save and reopen.

![History at 848 × 620](S02.gif)

**Result** Pass. The edge left Base clean. The preview advanced from 2 to 8 changed at 322/448 patterns. Columns 2–9 on row 3 contained four complete pairs.

### S03 — Close at 1160 × 820

**Steps** Find Details, choose Stone details, try (0,3) across the left edge, then press (3,3), drag directly to (9,3) and release. Deny Save, retry with writes enabled, undo, stamp at (7,4), try Redo, cancel then confirm discard via Close and reopen.

![Close at 1160 × 820](S03.gif)

**Result** Pass. The edge left Base clean. The preview advanced from 2 to 8 changed at 322/448 patterns. Columns 2–9 on row 3 contained four complete pairs.

### S04 — Open at 848 × 620

**Steps** Find Details, choose Stone details, try (0,3) across the left edge, then press (3,3), drag directly to (9,3) and release. Deny Save, retry with writes enabled, undo, stamp at (7,4), try Redo, cancel then confirm discard via Open and reopen.

![Open at 848 × 620](S04.gif)

**Result** Pass. The edge left Base clean. The preview advanced from 2 to 8 changed at 322/448 patterns. Columns 2–9 on row 3 contained four complete pairs.

### S05 — Capacity at 1160 × 820

**Steps** Search Overflow. Press Whole set at (3,3), release, select Overflow sample and repeat the drag. Undo, redo, save and reopen.

![Capacity at 1160 × 820](S05.gif)

**Result** Pass. The 768-pattern fixture exceeded capacity by 646. Release restored Base and the smaller retry showed 8 changed at 324/448.

### S06 — Capacity at 848 × 620

**Steps** Search Overflow. Press Whole set at (3,3), release, select Overflow sample and repeat the drag. Undo, redo, save and reopen.

![Capacity at 848 × 620](S06.gif)

**Result** Pass. The 768-pattern fixture exceeded capacity by 646. Release restored Base and the smaller retry showed 8 changed at 324/448.

## Code and packages

[Map Update](../../../../internal/smsengine/gui/editor/maps/editor.go) translates the window pointer before [UpdateMap](../../../../internal/smsengine/gui/editor/maps/input.go) routes input to the [inspector](../../../../internal/smsengine/gui/editor/maps/inspector.go). GridLine fills each skipped stamp position. previewBrush recounts usage before [commitMapBrush](../../../../internal/smsengine/gui/editor/sheet.go) validates and reports the result. [Placement](../../../../internal/smsengine/gui/editor/maps/placement.go) handles the separate room gesture. [Map history](../../../../internal/smsengine/gui/editor/maps/history.go) restores edits and [workspace Save](../../../../internal/smsengine/gui/editor/assets.go) persists them.

```mermaid
sequenceDiagram
    participant M as Map
    participant B as Brush inspector
    participant R as Room
    M->>B: Select a two-cell stamp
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
| R01 | Code | Assert a clean history after overflow and one reversible step after a sparse drag. | editor/maps | Implemented | [TestMapBrushCapacityRollback](../../../../internal/smsengine/gui/editor/sheet_test.go) passed. |
| R02 | Workflow | Show how to retry a rejected stroke using a smaller group. | editor/maps | Implemented | [Wide](S03.gif) and [compact](S04.gif) recordings verified against the [Map guide](../../../guides/smstile.md). |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. No individual review verdict assumed.
