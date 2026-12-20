# M121 · Tile panel

[Checklist](../../../milestones/tiles-control-checklist.md#m121) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Make room for Preview while keeping a two-tile stamp ready to place.

## Starting point

- Revision `702bf5e8` · Linux Xvfb, local Generator redesign and temporary scripted Ebitengine input and capture overlay.
- Open a disposable gotiles copy with a private library. Begin with clean history and Grass 1 at seed 42. Create a one-cell sheet and leave it unsaved.

## Control

Generator right inspector, Tile expansion header (gen_tile). Click to toggle when visible and outside a modal.

## Expected behavior

Collapse and restore the choices without changing the stamp.

Navigation and expansion leave the drawing and history intact. Each finished stamp adds one undo step. Only Create transfers the rectangle to the project. Failed Save keeps edits pending. Discard drops only unsaved work.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620. Compare repeated activation and a pause, draft count, Undo, Redo, branching, denied write, retry, reopen, cancel and confirm replacement and close. Compare saved JSON and room hashes. GIFs use paced desktop frames.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 show the same selected artwork across the round trip. |
| Undo | Pass | Undo clears the placement while the first sheet remains dirty. |
| Redo | Pass | Redo restores the exact footprint. A replacement stamp clears Redo. |
| Save | Pass | Both sizes retained edits on write failure and reopened both sheets after retry. |
| Discard changes | Pass | Escape retained the draft. Confirming replacement or close preserved saved files. |
| Runtime calls | Pass | Desktop events and TestGeneratorInspectorAndDock exercise the handlers below. |
| Package imports | Pass | Direct edges checked with go list. History callbacks are separate. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The Tile body hides and the Variations header moves up immediately. |
| Repeated work | Two toggles returned to the original layout without losing the selected pair. |
| Undo unit | Only the released stamp creates a step. TestSheetSearchAndPaintShareHistory covers interleaved search and paint. |
| Repeated activation | Pointer only. Two clicks produced no extra sheets. Save retry wrote once. |
| Cancellation and focus | Escape dismisses the modal. TestGeneratorStripsAndGestures checks cancellation during a stroke. |

## Scenarios

### S01 — Preserve work at 1160 × 820

**Steps** Ctrl-click Grass 2, hover Tile, collapse and reopen it, pause, then stamp the pair. Return through Editor and Generator. Expect two adjacent cells. Undo, redo, undo and stamp elsewhere. Create again. Deny directory writes, save, restore permissions and retry. Reopen, place another stamp, hide it and cancel folder replacement. Return, confirm replacement, place a stamp in the fresh project, cancel close and then confirm.

![Navigation, draft history, save retry and discard at 1160](S01.gif)

**Result** Pass. Draft counts went from 2 to zero and back to 2. Both room layer hashes stayed fixed. The pending project snapshot held until Create. Save remained dirty on failure and cleared on retry. The saved manifest held the original and two numbered sheets. Tile set 01 measured 1 × 1 and Tile set 02 measured 2 × 1. Reopening reset history. Both prompts preserved work on Escape. Confirmation left both files byte-identical to their respective saved baselines. The recording ends at the final prompt before process exit.

### S02 — Preserve work at 848 × 620

**Steps** Ctrl-click Grass 2, hover Tile, collapse and reopen it, pause, then stamp the pair. Return through Editor and Generator. Expect two adjacent cells. Undo, redo, undo and stamp elsewhere. Create again. Deny directory writes, save, restore permissions and retry. Reopen, place another stamp, hide it and cancel folder replacement. Return, confirm replacement, place a stamp in the fresh project, cancel close and then confirm.

![Navigation, draft history, save retry and discard at 848](S02.gif)

**Result** Pass. Draft counts went from 2 to zero and back to 2. Both room layer hashes stayed fixed. The pending project snapshot held until Create. Save remained dirty on failure and cleared on retry. The saved manifest held the original and two numbered sheets. Tile set 01 measured 1 × 1 and Tile set 02 measured 2 × 1. Reopening reset history. Both prompts preserved work on Escape. Confirmation left both files byte-identical to their respective saved baselines. The recording ends at the final prompt before process exit.

## Code and packages

The desktop log records inputs, dirty state, history availability and data fingerprints. The static trace follows [generationPanel](../../../../internal/smsengine/gui/editor/tiles/generation_inspector.go), [draft state](../../../../internal/smsengine/gui/editor/tiles/generation.go), [workspace history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go). [Control tests](../../../../internal/smsengine/gui/editor/tiles/generation_test.go) and [workspace tests](../../../../internal/smsengine/gui/editor/generator_test.go) check the boundaries.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant H as History
    W->>T: UpdateAt and generationPanel
    Note over T: View state only
    T->>H: RecordDraft on changed stamp release
    H-->>T: Restore draft on Undo or Redo
    T->>T: Create tile set
    T-->>W: Mark project dirty on success
    alt Save denied
        W->>W: Keep pending sheets
    else Retry
        W->>W: Save and reopen
    end
    W->>W: Confirm before discarding a later draft
```

```mermaid
flowchart LR
    editor --> tiles
    editor --> history
    tiles --> ui
    tiles --> assetgen
    history --> assetgen
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Guard the selected stamp against repeated activation. | Tiles | Implemented | [Test coverage](../../../../internal/smsengine/gui/editor/tiles/generation_test.go) · TestGeneratorInspectorAndDock |
| R02 | Workflow | Keep the selected pair intact when folding Tile to reach Preview. | Workspace | Implemented | S01 and S02 created a 2 × 1 sheet using the same pair after reopening [Tile](../../../../internal/smsengine/gui/editor/tiles/generation_inspector.go). |

## File review

**Reviewer notes**

**Feedback log**

No individual approval required. No control-specific feedback recorded.
