# M121 · Draft discard

[Checklist](../../../milestones/tiles-control-checklist.md#m121) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Hide and resume a Gem draft, place the second tile and save. Start another draft and test both discard prompts.

## Starting point

- Revision `702bf5e8` · Generator redesign and local test additions. Linux Xvfb with a temporary input and capture overlay, a separate library and two disposable gotiles projects.
- Open Tiles → Generator with an empty draft, Grass, Ground A, seed 42 and clean history. The saved baseline contains one set.

## Control

Generator · Draft discard. Hide and resume a Gem draft, place the second tile and save. Start another draft and test both discard prompts.

## Expected behavior

Cancel close and folder replacement with a hidden draft, then discard and reopen.

Cancel returns to the current project with the draft intact. Confirm discards the new draft only. Only completed edits belong to Tiles history. Create adds one sheet with its artwork colors. Room layers must remain unchanged.

## Validation method

S01 uses 1160 × 820 and S02 uses 848 × 620. Run the steps above, pause, compare the draft before and after Undo and Redo, create, deny a write and retry. Reopen, branch history, cancel and confirm discard. Compare saved files, project and room fingerprints. Paced GIFs show selected desktop frames. The temporary driver dispatches workspace inputs and checks the intermediate states.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Cancel returns to the current project with the draft intact. Confirm discards the new draft only. See S01 and S02. |
| Undo | Pass | Undo restored the entire earlier cell map without changing the underlying sheet. |
| Redo | Pass | Redo restored the edited cell map. A new placement after Undo cleared Redo. |
| Save | Pass | The failed write left edits pending. Retry saved one new sheet. Both runs reopened it. |
| Discard changes | Pass | Escape retained each draft. Confirming replacement and close kept both disk baselines. |
| Runtime calls | Pass | See the input trace and draft assertions below. |
| Package imports | Pass | Direct imports checked with go list. The history recorder is a callback. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Include a hidden draft in the discard decision. |
| Repeated work | The scripted sequence includes a pause. Cancel returns to the current project with the draft intact. Confirm discards the new draft only. |
| Undo unit | One changed gesture is one step. Search and painting share the timeline in TestSheetSearchAndPaintShareHistory. |
| Repeated activation | Replaying Undo and Redo produced no extra sheet. Both retry paths ended with two sets. |
| Cancellation and focus | Escape kept the hidden work. TestGeneratorStripsAndGestures covers cancellation during placement. |

## Scenarios

### S01 — Draft discard at 1160 × 820

**Steps** Hide and resume a Gem draft, place the second tile and save. Start another draft and test both discard prompts. Undo the last draft change and redo it. Create the sheet. Deny a write, save, restore access, retry and reopen. Stamp, undo and branch. Hide the draft, cancel replacement and reopen Generator. Confirm replacement, then cancel and confirm close with another draft.

![Draft discard through placement, history, storage and discard at 1160](S01.gif)

**Result** Pass. Grass → Gem. Occupied cells before and after the action, Undo and Redo were 1, 2, 1 and 2. Both restored drafts matched the captured pixels and palettes. The new sheet measured 2 × 1. A denied write preserved the initial file. The successful retry reopened with two sets and empty draft history. Both discard checks preserved the saved files byte for byte. The last frame precedes confirmation and termination.

### S02 — Draft discard at 848 × 620

**Steps** Hide and resume a Gem draft, place the second tile and save. Start another draft and test both discard prompts. Undo the last draft change and redo it. Create the sheet. Deny a write, save, restore access, retry and reopen. Stamp, undo and branch. Hide the draft, cancel replacement and reopen Generator. Confirm replacement, then cancel and confirm close with another draft.

![Draft discard through placement, history, storage and discard at 848](S02.gif)

**Result** Pass. Grass → Gem. Occupied cells before and after the action, Undo and Redo were 1, 2, 1 and 2. Both restored drafts matched the captured pixels and palettes. The new sheet measured 2 × 1. A denied write preserved the initial file. The successful retry reopened with two sets and empty draft history. Both discard checks preserved the saved files byte for byte. The last frame precedes confirmation and termination.

## Code and packages

The [workspace](../../../../internal/smsengine/gui/editor/workspace.go) checks unsaved state even after leaving Generator. The [dialog](../../../../internal/smsengine/gui/editor/shell/dialog.go) presents the decision. [TestGeneratorWorkspaceHandoff](../../../../internal/smsengine/gui/editor/generator_test.go) also checks that a new draft after Save leaves the saved file intact.

The input log recorded the selected state, draft bounds and history flags. The driver compared complete draft maps across Undo and Redo and checked that draft work preserved the project and both room layers. The diagram follows the static path through [HasUnsavedChanges](../../../../internal/smsengine/gui/editor/tiles/editor.go), [draft and stamp logic](../../../../internal/smsengine/gui/editor/tiles/generation.go), [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go). [Control checks](../../../../internal/smsengine/gui/editor/tiles/generation_test.go) and [workspace tests](../../../../internal/smsengine/gui/editor/generator_test.go) cover the transfer into Editor. The package graph shows selected direct imports.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    W->>T: Check for pending changes on open or close
    T-->>W: Hidden draft is dirty
    W->>W: Show discard confirmation
    alt Cancel
        W-->>T: Keep session and draft
    else Confirm
        W->>W: Replace project or close without writing
    end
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
| R01 | Code | Keep HasUnsavedChanges under a regression check for Draft discard and draft isolation. | Tiles | Implemented | [HasUnsavedChanges](../../../../internal/smsengine/gui/editor/tiles/editor.go) and both recorded draft comparisons verified the existing boundary. |
| R02 | Workflow | Cancel returns to the current project with the draft intact. Confirm discards the new draft only. | Tiles | Implemented | S01 and S02 verified the existing behavior. |

## File review

**Reviewer notes**

**Feedback log**

Standing authorization covers progression. No control-specific feedback recorded.
