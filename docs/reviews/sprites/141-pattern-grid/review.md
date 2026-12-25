# M141 · Pattern grid

[Checklist](../../../milestones/sprites-control-checklist.md#m141) · [Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors)

**Review status** Pass on scripted checks. Artist comments are recorded separately.

## Process

Pick corners, slots 47 and 48 and an empty cell. Distinguish choosing for placement from replacing a selected part.

## Starting point

Use revision `5dcc9e96` and a clean, disposable Pickup Room with Player marker selected in Fit. Start with an empty history and a private library. Use the expanded [fixture and recovery procedure](../141-sprite-source-header/workflow.md) for scrolling and color comparisons.

## Control

Pattern grid in the source inspector. Use the pointer, wheel and keyboard where supported.

## Expected behavior

Pick corners, slots 47 and 48 and an empty cell. Distinguish choosing for placement from replacing a selected part. Preserve tile artwork and game palette assignments. Only confirmed asset edits may enter project history.

## Validation method

Compare real window states in paced Xvfb captures. The [shared workflow](../141-sprite-source-header/workflow.md) lists the fixture variants, disk comparisons, recovery runs and limits of the artist evidence. Pair this control with **Place tile 210** for the project boundary.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map Brush and Tiles group grid. Check the same bank rule for Create, pointer preview and commit. |
| Use and usability | Pass | S05–S06. Both invalid routes were blocked. The new sprite stored 257, whose artwork matches tile 1. |
| Undo | Pass | Undo removed the added L without undoing the choice. |
| Redo | Pass | Redo restored one tile. Moving it after deletion took another step. |
| Save | Pass | The saved marker contained tile 210 at the origin. |
| Discard changes | Pass | A discarded tile 1 branch did not overwrite saved Spark or B. |
| Runtime calls | Pass | The TileAvailability path below agrees with S05–S06. |
| Package imports | Pass | Direct edges checked with `go list`. See the shared workflow. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S05–S06. Both invalid routes were blocked. The new sprite stored 257, whose artwork matches tile 1. |
| Repeated work | Select the last slot outside the first bank without matching pixels and try +. |
| Undo unit | View only. Undo removed the added L without undoing the choice. |
| Repeated activation | Each input updates the view only. The shared double-click runs cover the subsequent commit. |
| Cancellation and focus | A picker gesture stays in the panel. Escape cancels an uncommitted canvas drag. |

## Scenarios

### S01 — Pattern grid at 848 × 620

**Steps** Select the last slot outside the first bank without matching pixels and try +.

![Pattern grid at 848 × 620](S01.gif)

**Result** Fail. Slot 256 was incorrectly available and produced an unencodable reference.

### S02 — Pattern grid at 1160 × 820

**Steps** Select the last slot outside the first bank without matching pixels and try +.

![Pattern grid at 1160 × 820](S02.gif)

**Result** Fail. Slot 256 was incorrectly available and produced an unencodable reference.

### S03 — Slot identity at 848 × 620

**Steps** Hover the first corner, choose 6, wheel six rows, select 47 and 48, then 210 and the blank cell after it.

![Slot identity at 848 × 620](S03.gif)

**Result** Pass. The boundary slots were distinct. The empty cell preserved 210. Player marker retained its own artwork.

### S04 — Slot identity at 1160 × 820

**Steps** Hover the first corner, choose 6, wheel six rows, select 47 and 48, then 210 and the blank cell after it.

![Slot identity at 1160 × 820](S04.gif)

**Result** Pass. The boundary slots were distinct. The empty cell preserved 210. Player marker retained its own artwork.

### S05 — Bank check at 848 × 620

**Steps** Try unique 256 with + and on the canvas, then select matching 257, create and save.

![Bank check at 848 × 620](S05.gif)

**Result** Pass. Both invalid routes were blocked. The new sprite stored 257, whose artwork matches tile 1.

### S06 — Bank check at 1160 × 820

**Steps** Try unique 256 with + and on the canvas, then select matching 257, create and save.

![Bank check at 1160 × 820](S06.gif)

**Result** Pass. Both invalid routes were blocked. The new sprite stored 257, whose artwork matches tile 1.

## Code and packages

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) and [actor routing](../../../../internal/smsengine/gui/editor/actors.go) to [`TileAvailability`](../../../../internal/smsengine/gui/editor/sprites/groups.go). [History](../../../../internal/smsengine/gui/editor/history.go) captures revisions and [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data. The recordings show outcomes. The arrows below describe calls inferred from source, including host callbacks. [`TestSpriteSourceBank`](../../../../internal/smsengine/gui/editor/sprite_source_test.go) supplies a supporting automated check.

```mermaid
sequenceDiagram
    User->>Workspace: Pattern grid
    Workspace->>Sprites: TileAvailability
    alt Cancelled or unavailable
        Sprites-->>Workspace: No project edit
    else View update
        Sprites-->>Workspace: Render current choice
    end
    opt Separate confirmed edit
        Workspace->>History: Place tile 210
        Workspace->>Project: Save on request or discard branch
    end
```

```mermaid
flowchart LR
    editor --> sprites
    sprites --> groupgrid
    sprites --> actorview
    sprites --> actor[romkit/actor]
    editor --> history
    editor --> project
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Use actor.SpriteSlot in the editor and encoder so both resolve the first matching low pattern. | sprites | Implemented | Current trace and supporting check above. |
| R02 | Workflow | Check the same bank rule for Create, pointer preview and commit. | Sprites | Implemented | S05–S06. Both invalid routes were blocked. The new sprite stored 257, whose artwork matches tile 1. |

## File review

**Reviewer notes**

**Feedback log**

See the [artist comparison](../141-sprite-source-header/workflow.md#artist-comparison) for the original feedback and scope of the retest. No separate per-control endorsement is assumed.
