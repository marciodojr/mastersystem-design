# M121 · Piece

[Checklist](../../../milestones/tiles-control-checklist.md#m121) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Assemble a five-cell row of Ground A, Ground B, Left edge, Wall and Right edge from Grass.

## Starting point

- Revision `702bf5e8` · Linux Xvfb, local Generator redesign and temporary scripted Ebitengine input and capture overlay.
- Open a disposable gotiles copy with a private library. Begin with clean history and Grass 1 at seed 42. Create a one-cell sheet and leave it unsaved.

## Control

Generator right inspector, Tile → Piece (piece dropdown). Choose a ground or fixed piece with Terrain active. A modal captures input.

## Expected behavior

Stamp Ground A, Ground B, Left edge, Wall and Right edge. Check fixed pieces appear once.

Expect each choice to show eight variations for each ground and one for each edge and wall at seed 42. Repeated clicks keep the same seed, selection and draft. Each finished stamp adds one undo step. Only Create transfers the rectangle to the project. Failed Save keeps edits pending. Discard drops only unsaved work.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620. Compare repeated activation and a pause, draft count, Undo, Redo, branching, denied write, retry, reopen, cancel and confirm replacement and close. Compare saved JSON and room hashes. GIFs use paced desktop frames.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 show the same selected artwork across the round trip. |
| Undo | Pass | Undo removes only Right edge. Four cells and the first sheet remain. |
| Redo | Pass | Redo restores the exact footprint. A replacement stamp clears Redo. |
| Save | Pass | Both sizes retained edits on write failure and reopened both sheets after retry. |
| Discard changes | Pass | Escape retained the draft. Confirming replacement or close preserved saved files. |
| Runtime calls | Pass | Desktop events and TestGeneratorIndividualTerrainPieces exercise the handlers below. |
| Package imports | Pass | Direct edges checked with go list. History callbacks are separate. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Ground A and Ground B offer eight cards each. Each edge and Wall show one card with Count disabled. |
| Repeated work | The five pieces reuse one seed and batch. TestGeneratorIndividualTerrainPieces checks the same candidate array and exact recipe slot for every piece. |
| Undo unit | Only the released stamp creates a step. TestSheetSearchAndPaintShareHistory covers interleaved search and paint. |
| Repeated activation | Click to choose. Escape closes only the dropdown. Reselecting Right edge produced no edit. Save retry wrote once. |
| Cancellation and focus | Escape dismisses the modal. TestGeneratorStripsAndGestures checks cancellation during a stroke. |

## Scenarios

### S01 — Preserve work at 1160 × 820

**Steps** Stamp Ground A, open Piece and cancel with Escape. Append Ground B, Left edge and Wall. Choose Right edge twice, pause and stamp it to the left of Ground A. Return through Editor and Generator. Expect five adjacent cells. Undo, redo, undo and place Right edge after Wall. Create again. Deny directory writes, save, restore permissions and retry. Reopen, place another stamp, hide it and cancel folder replacement. Return, confirm replacement, place a stamp in the fresh project, cancel close and then confirm.

![Navigation, draft history, save retry and discard at 1160](S01.gif)

**Result** Pass. Draft counts went from 5 to four and back to 5. Both room layer hashes stayed fixed. The pending project snapshot held until Create. Save remained dirty on failure and cleared on retry. The saved manifest held the original and two numbered sheets. Tile set 01 measured 1 × 1 and Tile set 02 measured 5 × 1. Reopening reset history. Both prompts preserved work on Escape. Confirmation left both files byte-identical to their respective saved baselines. The recording ends at the final prompt before process exit.

### S02 — Preserve work at 848 × 620

**Steps** Stamp Ground A, open Piece and cancel with Escape. Append Ground B, Left edge and Wall. Choose Right edge twice, pause and stamp it to the left of Ground A. Return through Editor and Generator. Expect five adjacent cells. Undo, redo, undo and place Right edge after Wall. Create again. Deny directory writes, save, restore permissions and retry. Reopen, place another stamp, hide it and cancel folder replacement. Return, confirm replacement, place a stamp in the fresh project, cancel close and then confirm.

![Navigation, draft history, save retry and discard at 848](S02.gif)

**Result** Pass. Draft counts went from 5 to four and back to 5. Both room layer hashes stayed fixed. The pending project snapshot held until Create. Save remained dirty on failure and cleared on retry. The saved manifest held the original and two numbered sheets. Tile set 01 measured 1 × 1 and Tile set 02 measured 5 × 1. Reopening reset history. Both prompts preserved work on Escape. Confirmation left both files byte-identical to their respective saved baselines. The recording ends at the final prompt before process exit.

## Code and packages

The desktop log records inputs, dirty state, history availability and data fingerprints. The piece branch updates the selection using the existing batch. The fixed-piece check limits visible cards and disables Count. [Pieces](../../../../internal/romkit/assetgen/sheet.go) orders the recipe slots as 0, 1, 3, 2, 4 for the menu. The static trace follows [generatorMenu](../../../../internal/smsengine/gui/editor/tiles/generation_inspector.go), [draft state](../../../../internal/smsengine/gui/editor/tiles/generation.go), [workspace history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go). [Control tests](../../../../internal/smsengine/gui/editor/tiles/generation_test.go) and [workspace tests](../../../../internal/smsengine/gui/editor/generator_test.go) check the boundaries.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant H as History
    W->>T: UpdateAt and generatorMenu
    participant A as assetgen
    alt Piece changed
        T->>A: Read Pieces from cached variation
        A-->>T: Two grounds, left edge, wall and right edge
        T->>T: Show one fixed card or the selected count
    else Cancelled or same piece
        Note over T: Keep selection and batch
    end
    Note over T: No draft mutation until placement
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
    tiles --> history
    editor --> ui
    tiles --> assetgen
    history --> assetgen
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Check recipe slot order and prevent fixed pieces from changing the count. | Tiles | Implemented | [Test coverage](../../../../internal/smsengine/gui/editor/tiles/generation_test.go) · TestGeneratorIndividualTerrainPieces |
| R02 | Workflow | Show fixed pieces once and restore Count when returning to a ground. | Workspace | Implemented | S01 and S02 created a 5 × 1 sheet after switching [pieces](../../../../internal/smsengine/gui/editor/tiles/generation_inspector.go). |

## File review

**Reviewer notes**

**Feedback log**

No individual approval required. No control-specific feedback recorded.
