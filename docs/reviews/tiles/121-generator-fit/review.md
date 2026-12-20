# M121 · Fit (`F`)

[Checklist](../../../milestones/tiles-control-checklist.md#m121) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Fit an empty grid, place two adjacent cells, fit again with the button and F, and stamp another variation at the center.

## Starting point

- Revision `702bf5e8` · Generator redesign and local test additions. Linux Xvfb with a temporary input and capture overlay, a separate library and two disposable gotiles projects.
- Open Tiles → Generator with an empty draft, Grass, Ground A, seed 42 and clean history. The saved baseline contains one set.

## Control

Generator · Fit (`F`). Fit an empty grid, place two adjacent cells, fit again with the button and F, and stamp another variation at the center.

## Expected behavior

Recenter a partial draft and repeat on an empty grid.

Fit recenters occupied bounds and keeps the artwork usable on an empty canvas. Only completed edits belong to Tiles history. Create adds one sheet with its artwork colors. Room layers must remain unchanged.

## Validation method

S01 uses 1160 × 820 and S02 uses 848 × 620. Run the steps above, pause, compare the draft before and after Undo and Redo, create, deny a write and retry. Reopen, branch history, cancel and confirm discard. Compare saved files, project and room fingerprints. Paced GIFs show selected desktop frames. The temporary driver dispatches workspace inputs and checks the intermediate states.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Fit recenters occupied bounds and keeps the artwork usable on an empty canvas. See S01 and S02. |
| Undo | Pass | Undo restored the entire earlier cell map without changing the underlying sheet. |
| Redo | Pass | Redo restored the edited cell map. A new placement after Undo cleared Redo. |
| Save | Pass | The failed write left edits pending. Retry saved one new sheet. Both runs reopened it. |
| Discard changes | Pass | Escape retained each draft. Confirming replacement and close kept both disk baselines. |
| Runtime calls | Pass | See the input trace and draft assertions below. |
| Package imports | Pass | Direct imports checked with go list. The history recorder is a callback. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Route wheel and pointer to the canvas viewport. |
| Repeated work | The scripted sequence includes a pause. Fit recenters occupied bounds and keeps the artwork usable on an empty canvas. |
| Undo unit | One changed gesture is one step. Search and painting share the timeline in TestSheetSearchAndPaintShareHistory. |
| Repeated activation | Replaying Undo and Redo produced no extra sheet. Both retry paths ended with two sets. |
| Cancellation and focus | Escape kept the hidden work. TestGeneratorStripsAndGestures covers cancellation during placement. |

## Scenarios

### S01 — Fit (`F`) at 1160 × 820

**Steps** Fit an empty grid, place two adjacent cells, fit again with the button and F, and stamp another variation at the center. Undo the last draft change and redo it. Create the sheet. Deny a write, save, restore access, retry and reopen. Stamp, undo and branch. Hide the draft, cancel replacement and reopen Generator. Confirm replacement, then cancel and confirm close with another draft.

![Fit (`F`) through placement, history, storage and discard at 1160](S01.gif)

**Result** Pass. Grass. Zoom 12×, offset (1232, 1021). Occupied cells before and after the action, Undo and Redo were 2, 2, 2 and 2. Both restored drafts matched the captured pixels and palettes. The new sheet measured 2 × 1. A denied write preserved the initial file. The successful retry reopened with two sets and empty draft history. Both discard checks preserved the saved files byte for byte. The last frame precedes confirmation and termination.

### S02 — Fit (`F`) at 848 × 620

**Steps** Fit an empty grid, place two adjacent cells, fit again with the button and F, and stamp another variation at the center. Undo the last draft change and redo it. Create the sheet. Deny a write, save, restore access, retry and reopen. Stamp, undo and branch. Hide the draft, cancel replacement and reopen Generator. Confirm replacement, then cancel and confirm close with another draft.

![Fit (`F`) through placement, history, storage and discard at 848](S02.gif)

**Result** Pass. Grass. Zoom 12×, offset (1345, 1102). Occupied cells before and after the action, Undo and Redo were 2, 2, 2 and 2. Both restored drafts matched the captured pixels and palettes. The new sheet measured 2 × 1. A denied write preserved the initial file. The successful retry reopened with two sets and empty draft history. Both discard checks preserved the saved files byte for byte. The last frame precedes confirmation and termination.

## Code and packages

The input log recorded the selected state, draft bounds and history flags. The driver compared complete draft maps across Undo and Redo and checked that draft work preserved the project and both room layers. The diagram follows the static path through [draftInput](../../../../internal/smsengine/gui/editor/tiles/preview.go), [draft and stamp logic](../../../../internal/smsengine/gui/editor/tiles/generation.go), [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go). [Control checks](../../../../internal/smsengine/gui/editor/tiles/generation_test.go) and [workspace tests](../../../../internal/smsengine/gui/editor/generator_test.go) cover the transfer into Editor. The package graph shows selected direct imports.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant H as Tiles history
    participant R as ROMKit
    W->>T: Fit (F) via draftInput
    T->>T: Route wheel and pointer to the canvas viewport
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
| R01 | Code | Keep draftInput under a regression check for Fit (`F`) and draft isolation. | Tiles | Implemented | [draftInput](../../../../internal/smsengine/gui/editor/tiles/preview.go) and both recorded draft comparisons verified the existing boundary. |
| R02 | Workflow | Fit recenters occupied bounds and keeps the artwork usable on an empty canvas. | Tiles | Implemented | S01 and S02 verified the existing behavior. |

## File review

**Reviewer notes**

**Feedback log**

Standing authorization covers progression. No control-specific feedback recorded.
