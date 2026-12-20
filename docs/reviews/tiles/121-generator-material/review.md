# M121 · Material

[Checklist](../../../milestones/tiles-control-checklist.md#m121) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Keep a grass tile and compare the other four materials before placing stone at the same seed.

## Starting point

- Revision `702bf5e8` · Linux Xvfb, local Generator redesign and temporary scripted Ebitengine input and capture overlay.
- Open a disposable gotiles copy with a private library. Begin with clean history and Grass 1 at seed 42. Create a one-cell sheet and leave it unsaved.

## Control

Generator right inspector, Tile → Material (kind dropdown). Click the trigger and choose a surface with Terrain active. A modal captures input.

## Expected behavior

Compare Grass, Soil, Concrete, Brick and Stone with the same seed.

Expect each choice to refresh the strip while keeping Ground A and seed 42. Repeated clicks keep the same seed, selection and draft. Each finished stamp adds one undo step. Only Create transfers the rectangle to the project. Failed Save keeps edits pending. Discard drops only unsaved work.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620. Compare repeated activation and a pause, draft count, Undo, Redo, branching, denied write, retry, reopen, cancel and confirm replacement and close. Compare saved JSON and room hashes. GIFs use paced desktop frames.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 show the same selected artwork across the round trip. |
| Undo | Pass | Undo removes Stone and leaves Grass and unsaved sheet intact. |
| Redo | Pass | Redo restores the exact footprint. A replacement stamp clears Redo. |
| Save | Pass | Both sizes retained edits on write failure and reopened both sheets after retry. |
| Discard changes | Pass | Escape retained the draft. Confirming replacement or close preserved saved files. |
| Runtime calls | Pass | Desktop events and TestGeneratorMaterialPreservesDraft exercise the handlers below. |
| Package imports | Pass | Direct edges checked with go list. History callbacks are separate. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Each new surface changes the strip while Ground A and seed 42 remain visible. |
| Repeated work | Reselecting Stone kept the batch. TestGeneratorMaterialPreservesDraft checks the same candidate array and selected card. |
| Undo unit | Only the released stamp creates a step. TestSheetSearchAndPaintShareHistory covers interleaved search and paint. |
| Repeated activation | Click to choose. Escape closes only the dropdown. Reselecting Stone produced no edit. Save retry wrote once. |
| Cancellation and focus | Escape dismisses the modal. TestGeneratorStripsAndGestures checks cancellation during a stroke. |

## Scenarios

### S01 — Preserve work at 1160 × 820

**Steps** Stamp Grass 1. Open Material and press Escape. Choose Soil, Concrete, Brick and Stone. Reselect Stone, pause and stamp it left of Grass. Return through Editor and Generator. Expect two adjacent cells. Undo, redo, undo and stamp Stone to the right of Grass. Create again. Deny directory writes, save, restore permissions and retry. Reopen, place another stamp, hide it and cancel folder replacement. Return, confirm replacement, place a stamp in the fresh project, cancel close and then confirm.

![Navigation, draft history, save retry and discard at 1160](S01.gif)

**Result** Pass. Draft counts went from 2 to one and back to 2. Both room layer hashes stayed fixed. The pending project snapshot held until Create. Save remained dirty on failure and cleared on retry. The saved manifest held the original and two numbered sheets. Tile set 01 measured 1 × 1 and Tile set 02 measured 2 × 1. Reopening reset history. Both prompts preserved work on Escape. Confirmation left both files byte-identical to their respective saved baselines. The recording ends at the final prompt before process exit.

### S02 — Preserve work at 848 × 620

**Steps** Stamp Grass 1. Open Material and press Escape. Choose Soil, Concrete, Brick and Stone. Reselect Stone, pause and stamp it left of Grass. Return through Editor and Generator. Expect two adjacent cells. Undo, redo, undo and stamp Stone to the right of Grass. Create again. Deny directory writes, save, restore permissions and retry. Reopen, place another stamp, hide it and cancel folder replacement. Return, confirm replacement, place a stamp in the fresh project, cancel close and then confirm.

![Navigation, draft history, save retry and discard at 848](S02.gif)

**Result** Pass. Draft counts went from 2 to one and back to 2. Both room layer hashes stayed fixed. The pending project snapshot held until Create. Save remained dirty on failure and cleared on retry. The saved manifest held the original and two numbered sheets. Tile set 01 measured 1 × 1 and Tile set 02 measured 2 × 1. Reopening reset history. Both prompts preserved work on Escape. Confirmation left both files byte-identical to their respective saved baselines. The recording ends at the final prompt before process exit.

## Code and packages

The desktop log records inputs, dirty state, history availability and data fingerprints. The generatorMenu handler skips generation on Escape and for the active material. Otherwise it invokes generateVisual and [VisualCandidates](../../../../internal/romkit/assetgen/objects.go) to replace the cards. The static trace follows [generatorMenu](../../../../internal/smsengine/gui/editor/tiles/generation_inspector.go), [draft state](../../../../internal/smsengine/gui/editor/tiles/generation.go), [workspace history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go). [Control tests](../../../../internal/smsengine/gui/editor/tiles/generation_test.go) and [workspace tests](../../../../internal/smsengine/gui/editor/generator_test.go) check the boundaries.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant H as History
    W->>T: UpdateAt and generatorMenu
    participant A as assetgen
    alt Material changed
        T->>A: generateVisual calls VisualCandidates
        A-->>T: Material variations for the same seed
        T->>T: Keep the chosen piece and select variation one
    else Cancelled or same material
        Note over T: Keep selection and batch
    end
    Note over T: Draft still contains Grass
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
| R01 | Code | Compare all eight cards per material to the seeded recipe and guard against redundant generation. | Tiles | Implemented | [Test coverage](../../../../internal/smsengine/gui/editor/tiles/generation_test.go) · TestGeneratorMaterialPreservesDraft |
| R02 | Workflow | Keep existing placements when changing material. | Workspace | Implemented | S01 and S02 created a 2 × 1 sheet with identical manifests after switching [materials](../../../../internal/smsengine/gui/editor/tiles/generation_inspector.go). |

## File review

**Reviewer notes**

**Feedback log**

No individual approval required. No control-specific feedback recorded.
