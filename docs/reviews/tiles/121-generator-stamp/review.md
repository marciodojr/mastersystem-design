# M121 · Stamp (`B`)

[Checklist](../../../milestones/tiles-control-checklist.md#m121) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Place a Gem, change card and drag across it. Zoom out and try a partial eight-cell stamp at the left edge. Fit and replace the center.

## Starting point

- Revision `702bf5e8` · Generator redesign and local test additions. Linux Xvfb with a temporary input and capture overlay, a separate library and two disposable gotiles projects.
- Open Tiles → Generator with an empty draft, Grass, Ground A, seed 42 and clean history. The saved baseline contains one set.

## Control

Generator · Stamp (`B`). Place a Gem, change card and drag across it. Zoom out and try a partial eight-cell stamp at the left edge. Fit and replace the center.

## Expected behavior

Place, overwrite and drag at stamp spacing. Reject partial stamps at the edge.

Dragging fills all five cells, partial placement is blocked and overwriting the center preserves the row dimensions. Only completed edits belong to Tiles history. Create adds one sheet with its artwork colors. Room layers must remain unchanged.

## Validation method

S01 uses 1160 × 820 and S02 uses 848 × 620. Run the steps above, pause, compare the draft before and after Undo and Redo, create, deny a write and retry. Reopen, branch history, cancel and confirm discard. Compare saved files, project and room fingerprints. Paced GIFs show selected desktop frames. The temporary driver dispatches workspace inputs and checks the intermediate states.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Dragging fills all five cells, partial placement is blocked and overwriting the center preserves the row dimensions. See S01 and S02. |
| Undo | Pass | Undo restored the entire earlier cell map without changing the underlying sheet. |
| Redo | Pass | Redo restored the edited cell map. A new placement after Undo cleared Redo. |
| Save | Pass | The failed write left edits pending. Retry saved one new sheet. Both runs reopened it. |
| Discard changes | Pass | Escape retained each draft. Confirming replacement and close kept both disk baselines. |
| Runtime calls | Pass | See the input trace and draft assertions below. |
| Package imports | Pass | Direct imports checked with go list. The history recorder is a callback. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Check the complete footprint and start a gesture. |
| Repeated work | The scripted sequence includes a pause. Dragging fills all five cells, partial placement is blocked and overwriting the center preserves the row dimensions. |
| Undo unit | One changed gesture is one step. Search and painting share the timeline in TestSheetSearchAndPaintShareHistory. |
| Repeated activation | Replaying Undo and Redo produced no extra sheet. Both retry paths ended with two sets. |
| Cancellation and focus | Escape kept the hidden work. TestGeneratorStripsAndGestures covers cancellation during placement. |

## Scenarios

### S01 — Stamp (`B`) at 1160 × 820

**Steps** Place a Gem, change card and drag across it. Zoom out and try a partial eight-cell stamp at the left edge. Fit and replace the center. Undo the last draft change and redo it. Create the sheet. Deny a write, save, restore access, retry and reopen. Stamp, undo and branch. Hide the draft, cancel replacement and reopen Generator. Confirm replacement, then cancel and confirm close with another draft.

![Stamp (`B`) through placement, history, storage and discard at 1160](S01.gif)

**Result** Partial. The retry succeeded but retained the old rejection message. S03 and S04 verify the fix. Grass → Gem. Occupied cells before and after the action, Undo and Redo were 5, 5, 5 and 5. Both restored drafts matched the captured pixels and palettes. The new sheet measured 5 × 1. A denied write preserved the initial file. The successful retry reopened with two sets and empty draft history. Both discard checks preserved the saved files byte for byte. The last frame precedes confirmation and termination.

### S02 — Stamp (`B`) at 848 × 620

**Steps** Place a Gem, change card and drag across it. Zoom out and try a partial eight-cell stamp at the left edge. Fit and replace the center. Undo the last draft change and redo it. Create the sheet. Deny a write, save, restore access, retry and reopen. Stamp, undo and branch. Hide the draft, cancel replacement and reopen Generator. Confirm replacement, then cancel and confirm close with another draft.

![Stamp (`B`) through placement, history, storage and discard at 848](S02.gif)

**Result** Partial. The retry succeeded but retained the old rejection message. S03 and S04 verify the fix. Grass → Gem. Occupied cells before and after the action, Undo and Redo were 5, 5, 5 and 5. Both restored drafts matched the captured pixels and palettes. The new sheet measured 5 × 1. A denied write preserved the initial file. The successful retry reopened with two sets and empty draft history. Both discard checks preserved the saved files byte for byte. The last frame precedes confirmation and termination.

### S03 — Retry at 1160 × 820

**Steps** Attempt a stamp across the canvas edge, then overwrite the center of the row with a valid single tile. Check the status after recovery and repeat the history, Save and discard checks.

![Retry at 1160 × 820](S03.gif)

**Result** Pass. The failure flag cleared and the status became “Generator draft updated”. Undo and Redo restored the expected artwork. Both project files matched their expected snapshots after discard.

### S04 — Retry at 848 × 620

**Steps** Attempt a stamp across the canvas edge, then overwrite the center of the row with a valid single tile. Check the status after recovery and repeat the history, Save and discard checks.

![Retry at 848 × 620](S04.gif)

**Result** Pass. The failure flag cleared and the status became “Generator draft updated”. Undo and Redo restored the expected artwork. Both project files matched their expected snapshots after discard.

## Code and packages

The input log recorded the selected state, draft bounds and history flags. The driver compared complete draft maps across Undo and Redo and checked that draft work preserved the project and both room layers. The diagram follows the static path through [startStamp](../../../../internal/smsengine/gui/editor/tiles/generation.go), [draft and stamp logic](../../../../internal/smsengine/gui/editor/tiles/generation.go), [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go). [Control checks](../../../../internal/smsengine/gui/editor/tiles/generation_test.go) and [workspace tests](../../../../internal/smsengine/gui/editor/generator_test.go) cover the transfer into Editor. The package graph shows selected direct imports.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant H as Tiles history
    participant R as ROMKit
    W->>T: Stamp (B) via startStamp
    T->>T: Check the complete footprint and start a gesture
    alt Cancelled or no change
        Note over T: No additional history
    else Completed draft change
        T->>H: RecordDraft callback
        H-->>T: Restore on Undo and Redo
    end
    T->>R: Draft.Create
    R-->>T: Complete sheet or error with draft retained
    T-->>W: Mark successful creation dirty
    W->>W: Retry Save and reopen
    W->>W: Guard later drafts before discard
```

```mermaid
flowchart LR
    editor --> tiles
    editor --> history
    editor --> ui
    tiles --> ui
    tiles --> history
    tiles --> assetgen
    history --> assetgen
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep startStamp under a regression check for Stamp (`B`) and draft isolation. | Tiles | Implemented | [startStamp](../../../../internal/smsengine/gui/editor/tiles/generation.go) and both recorded draft comparisons verified the existing boundary. |
| R02 | Workflow | Dragging fills all five cells, partial placement is blocked and overwriting the center preserves the row dimensions. | Tiles | Implemented | S01 and S02 verified the existing behavior. |
| R03 | Workflow | Clear the rejection message after a successful retry. | Tiles | Implemented | [Retry feedback](../../../../internal/smsengine/gui/editor/tiles/generation.go) · S03 and S04 · TestGeneratorStripsAndGestures |

## File review

**Reviewer notes**

**Feedback log**

Standing authorization covers progression. No control-specific feedback recorded.
