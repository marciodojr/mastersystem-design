# M141 · Group borders

[Checklist](../../../milestones/sprites-control-checklist.md#m141) · [Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors)

**Review status** Pass on scripted checks. Artist comments are recorded separately.

## Process

Compare with the Map Grid toggle beside search. Keep canvas Grid independent.

## Starting point

Use revision `5dcc9e96` and a clean, disposable Pickup Room with Player marker selected in Fit. Start with an empty history and a private library. Use the expanded [fixture and recovery procedure](../141-sprite-source-header/workflow.md) for scrolling and color comparisons.

## Control

Group borders in the source inspector. Use the pointer, wheel and keyboard where supported.

## Expected behavior

Compare with the Map Grid toggle beside search. Keep canvas Grid independent. Preserve tile artwork and game palette assignments. Only confirmed asset edits may enter project history.

## Validation method

Compare real window states in paced Xvfb captures. The [shared workflow](../141-sprite-source-header/workflow.md) lists the fixture variants, disk comparisons, recovery runs and limits of the artist evidence. Pair this control with **Create Spark** for the project boundary.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map Brush and Tiles group grid. Keep group borders independent of both other grids. |
| Use and usability | Pass | S01–S02. Only thumbnail outlines disappeared and returned. The canvas guides stayed put. |
| Undo | Pass | Undo reached creation directly after browsing. |
| Redo | Pass | Redo recovered the same group references. A new tile after Undo replaced that branch. |
| Save | Pass | Denied write kept A unchanged. Retry preserved the Spark offsets. |
| Discard changes | Pass | Cancel kept the branch. Both discard routes recovered the saved Spark. |
| Runtime calls | Pass | The Browser.DrawGridToggle path below agrees with S01–S02. |
| Package imports | Pass | Direct edges checked with `go list`. See the shared workflow. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01–S02. Only thumbnail outlines disappeared and returned. The canvas guides stayed put. |
| Repeated work | With a group selected, hover over Grid beside search and toggle twice. |
| Undo unit | View only. Undo reached creation directly after browsing. |
| Repeated activation | Each input updates the view only. The shared double-click runs cover the subsequent commit. |
| Cancellation and focus | Clear stamp S03–S06 separate field, overview and canvas Escape. |

## Scenarios

### S01 — Group borders at 848 × 620

**Steps** With a group selected, hover over Grid beside search and toggle twice.

![Group borders at 848 × 620](S01.gif)

**Result** Pass. Only thumbnail outlines disappeared and returned. The canvas guides stayed put.

### S02 — Group borders at 1160 × 820

**Steps** With a group selected, hover over Grid beside search and toggle twice.

![Group borders at 1160 × 820](S02.gif)

**Result** Pass. Only thumbnail outlines disappeared and returned. The canvas guides stayed put.

## Code and packages

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) and [actor routing](../../../../internal/smsengine/gui/editor/actors.go) to [`Browser.DrawGridToggle`](../../../../internal/smsengine/gui/editor/groupgrid/controls.go). [History](../../../../internal/smsengine/gui/editor/history.go) captures revisions and [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data. The recordings show outcomes. The arrows below describe calls inferred from source, including host callbacks. [`TestSpriteGroupWorkflow`](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) supplies a supporting automated check.

```mermaid
sequenceDiagram
    User->>Workspace: Group borders
    Workspace->>Grid: Browser.DrawGridToggle
    alt Cancelled or unavailable
        Grid-->>Workspace: No project edit
    else View update
        Grid-->>Workspace: Render current choice
    end
    opt Separate confirmed edit
        Workspace->>History: Create Spark
        Workspace->>Project: Save on request or discard branch
    end
```

```mermaid
flowchart LR
    editor --> sprites
    sprites --> groupgrid
    groupgrid --> UI[frontend/ui]
    groupgrid --> interaction
    editor --> history
    editor --> project
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep Browser.DrawGridToggle in groupgrid and exercise it through TestSpriteGroupWorkflow. | groupgrid | Implemented | Current trace and supporting check above. |
| R02 | Workflow | Keep group borders independent of both other grids. | Sprites | Implemented | S01–S02. Only thumbnail outlines disappeared and returned. The canvas guides stayed put. |

## File review

**Reviewer notes**

**Feedback log**

See the [artist comparison](../141-sprite-source-header/workflow.md#artist-comparison) for the original feedback and scope of the retest. No separate per-control endorsement is assumed.
