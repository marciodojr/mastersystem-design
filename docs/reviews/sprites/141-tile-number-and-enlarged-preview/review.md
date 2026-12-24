# M141 · Tile number and enlarged preview

[Checklist](../../../milestones/sprites-control-checklist.md#m141) · [Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors)

**Review status** Pass on scripted checks. Artist comments are recorded separately.

## Process

Predict the next part by index and pixels. Compare with Tiles → Sprite and the placed result.

## Starting point

Use revision `5dcc9e96` and a clean, disposable Pickup Room with Player marker selected in Fit. Start with an empty history and a private library. Use the expanded [fixture and recovery procedure](../141-sprite-source-header/workflow.md) for scrolling and color comparisons.

## Control

Tile number and enlarged preview in the source inspector. Use the pointer, wheel and keyboard where supported.

## Expected behavior

Predict the next part by index and pixels. Compare with Tiles → Sprite and the placed result. Preserve tile artwork and game palette assignments. Only confirmed asset edits may enter project history.

## Validation method

Compare real window states in paced Xvfb captures. The [shared workflow](../141-sprite-source-header/workflow.md) lists the fixture variants, disk comparisons, recovery runs and limits of the artist evidence. Pair this control with **Place tile 210** for the project boundary.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map Brush and Tiles group grid. Label the next tile explicitly and document the multi-step replacement. |
| Use and usability | Pass | S01–S02. Choosing artwork did not replace a part. The saved marker contained only tile 210 at (0, 0). Delete and move were separate edits. |
| Undo | Pass | Undo removed the added L without undoing the choice. |
| Redo | Pass | Redo restored one tile. Moving it after deletion took another step. |
| Save | Pass | The saved marker contained tile 210 at the origin. |
| Discard changes | Pass | A discarded tile 1 branch did not overwrite saved Spark or B. |
| Runtime calls | Pass | The tilePictures path below agrees with S01–S02. |
| Package imports | Pass | Direct edges checked with `go list`. See the shared workflow. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01–S02. Choosing artwork did not replace a part. The saved marker contained only tile 210 at (0, 0). Delete and move were separate edits. |
| Repeated work | With 210 placed beside the marker, select the original and click 210 again. Delete the original over the canvas and drag the L into its place. Undo twice, redo twice and save. |
| Undo unit | View only. Undo removed the added L without undoing the choice. |
| Repeated activation | Each input updates the view only. The shared double-click runs cover the subsequent commit. |
| Cancellation and focus | A picker gesture stays in the panel. Escape cancels an uncommitted canvas drag. |

## Scenarios

### S01 — Tile number and enlarged preview at 848 × 620

**Steps** With 210 placed beside the marker, select the original and click 210 again. Delete the original over the canvas and drag the L into its place. Undo twice, redo twice and save.

![Tile number and enlarged preview at 848 × 620](S01.gif)

**Result** Pass. Choosing artwork did not replace a part. The saved marker contained only tile 210 at (0, 0). Delete and move were separate edits.

### S02 — Tile number and enlarged preview at 1160 × 820

**Steps** With 210 placed beside the marker, select the original and click 210 again. Delete the original over the canvas and drag the L into its place. Undo twice, redo twice and save.

![Tile number and enlarged preview at 1160 × 820](S02.gif)

**Result** Pass. Choosing artwork did not replace a part. The saved marker contained only tile 210 at (0, 0). Delete and move were separate edits.

## Code and packages

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) and [actor routing](../../../../internal/smsengine/gui/editor/actors.go) to [`tilePictures`](../../../../internal/smsengine/gui/editor/sprites/groups.go). [History](../../../../internal/smsengine/gui/editor/history.go) captures revisions and [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data. The recordings show outcomes. The arrows below describe calls inferred from source, including host callbacks. [`TestSpriteTilePickerWorkflow`](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) supplies a supporting automated check.

```mermaid
sequenceDiagram
    User->>Workspace: Tile number and enlarged preview
    Workspace->>Sprites: tilePictures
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
| R01 | Code | Keep tilePictures in sprites and exercise it through TestSpriteTilePickerWorkflow. | sprites | Implemented | Current trace and supporting check above. |
| R02 | Workflow | Label the next tile explicitly and document the multi-step replacement. | Sprites | Implemented | S01–S02. Choosing artwork did not replace a part. The saved marker contained only tile 210 at (0, 0). Delete and move were separate edits. |

## File review

**Reviewer notes**

**Feedback log**

See the [artist comparison](../141-sprite-source-header/workflow.md#artist-comparison) for the original feedback and scope of the retest. No separate per-control endorsement is assumed.
