# M141 · Tiles

[Checklist](../../../milestones/sprites-control-checklist.md#m141) · [Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors)

**Review status** Pass on scripted checks. Artist comments are recorded separately.

## Process

Switch back to the same pattern, tile set and scroll position. Confirm a click adds only one part.

## Starting point

Use revision `5dcc9e96` and a clean, disposable Pickup Room with Player marker selected in Fit. Start with an empty history and a private library. Use the expanded [fixture and recovery procedure](../141-sprite-source-header/workflow.md) for scrolling and color comparisons.

## Control

Tiles in the source inspector. Use the pointer, wheel and keyboard where supported.

## Expected behavior

Switch back to the same pattern, tile set and scroll position. Confirm a click adds only one part. Preserve tile artwork and game palette assignments. Only confirmed asset edits may enter project history.

## Validation method

Compare real window states in paced Xvfb captures. The [shared workflow](../141-sprite-source-header/workflow.md) lists the fixture variants, disk comparisons, recovery runs and limits of the artist evidence. Pair this control with **Place tile 210** for the project boundary.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map Brush and Tiles group grid. Preserve the active project slot across source changes. |
| Use and usability | Pass | S01–S02. The bottom row and L returned. Exactly one L was added and reversed. |
| Undo | Pass | Undo removed the added L without undoing the choice. |
| Redo | Pass | Redo restored one tile. Moving it after deletion took another step. |
| Save | Pass | The saved marker contained tile 210 at the origin. |
| Discard changes | Pass | A discarded tile 1 branch did not overwrite saved Spark or B. |
| Runtime calls | Pass | The Editor.Click path below agrees with S01–S02. |
| Package imports | Pass | Direct edges checked with `go list`. See the shared workflow. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01–S02. The bottom row and L returned. Exactly one L was added and reversed. |
| Repeated work | Choose All tile sets and slot 210. Visit Groups, return to Tiles, click beside Player marker and undo and redo. |
| Undo unit | View only. Undo removed the added L without undoing the choice. |
| Repeated activation | Each input updates the view only. The shared double-click runs cover the subsequent commit. |
| Cancellation and focus | A picker gesture stays in the panel. Escape cancels an uncommitted canvas drag. |

## Scenarios

### S01 — Tiles at 848 × 620

**Steps** Choose All tile sets and slot 210. Visit Groups, return to Tiles, click beside Player marker and undo and redo.

![Tiles at 848 × 620](S01.gif)

**Result** Pass. The bottom row and L returned. Exactly one L was added and reversed.

### S02 — Tiles at 1160 × 820

**Steps** Choose All tile sets and slot 210. Visit Groups, return to Tiles, click beside Player marker and undo and redo.

![Tiles at 1160 × 820](S02.gif)

**Result** Pass. The bottom row and L returned. Exactly one L was added and reversed.

## Code and packages

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) and [actor routing](../../../../internal/smsengine/gui/editor/actors.go) to [`Editor.Click`](../../../../internal/smsengine/gui/editor/sprites/editor.go). [History](../../../../internal/smsengine/gui/editor/history.go) captures revisions and [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data. The recordings show outcomes. The arrows below describe calls inferred from source, including host callbacks. [`TestSpriteTilePickerWorkflow`](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) supplies a supporting automated check.

```mermaid
sequenceDiagram
    User->>Workspace: Tiles
    Workspace->>Sprites: Editor.Click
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
| R01 | Code | Keep Editor.Click in sprites and exercise it through TestSpriteTilePickerWorkflow. | sprites | Implemented | Current trace and supporting check above. |
| R02 | Workflow | Preserve the active project slot across source changes. | Sprites | Implemented | S01–S02. The bottom row and L returned. Exactly one L was added and reversed. |

## File review

**Reviewer notes**

**Feedback log**

See the [artist comparison](../141-sprite-source-header/workflow.md#artist-comparison) for the original feedback and scope of the retest. No separate per-control endorsement is assumed.
