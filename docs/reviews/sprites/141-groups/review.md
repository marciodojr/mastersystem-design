# M141 · Groups

[Checklist](../../../milestones/sprites-control-checklist.md#m141) · [Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors)

**Review status** Pass on scripted checks. Artist comments are recorded separately.

## Process

Switch from a single tile to named groups without editing the selected pose. Try a project with no groups.

## Starting point

Use revision `5dcc9e96` and a clean, disposable Pickup Room with Player marker selected in Fit. Start with an empty history and a private library. Use the expanded [fixture and recovery procedure](../141-sprite-source-header/workflow.md) for scrolling and color comparisons.

## Control

Groups in the source inspector. Use the pointer, wheel and keyboard where supported.

## Expected behavior

Switch from a single tile to named groups without editing the selected pose. Try a project with no groups. Preserve tile artwork and game palette assignments. Only confirmed asset edits may enter project history.

## Validation method

Compare real window states in paced Xvfb captures. The [shared workflow](../141-sprite-source-header/workflow.md) lists the fixture variants, disk comparisons, recovery runs and limits of the artist evidence. Pair this control with **Create Spark** for the project boundary.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map Brush and Tiles group grid. Keep the source switch separate from the destination cards. |
| Use and usability | Pass | S03–S04. The empty group list could not create a pose. Tiles remained available. |
| Undo | Pass | Undo reached creation directly after browsing. |
| Redo | Pass | Redo recovered the same group references. A new tile after Undo replaced that branch. |
| Save | Pass | Denied write kept A unchanged. Retry preserved the Spark offsets. |
| Discard changes | Pass | Cancel kept the branch. Both discard routes recovered the saved Spark. |
| Runtime calls | Pass | The Editor.Click path below agrees with S03–S04. |
| Package imports | Pass | Direct edges checked with `go list`. See the shared workflow. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S03–S04. The empty group list could not create a pose. Tiles remained available. |
| Repeated work | Switch to Tiles, then click Groups. Compare the selected project card and pose. |
| Undo unit | View only. Undo reached creation directly after browsing. |
| Repeated activation | Each input updates the view only. The shared double-click runs cover the subsequent commit. |
| Cancellation and focus | Clear stamp S03–S06 separate field, overview and canvas Escape. |

## Scenarios

### S01 — Groups at 848 × 620

**Steps** Switch to Tiles, then click Groups. Compare the selected project card and pose.

![Groups at 848 × 620](S01.gif)

**Result** Pass. The group grid and search returned. Player marker did not change.

### S02 — Groups at 1160 × 820

**Steps** Switch to Tiles, then click Groups. Compare the selected project card and pose.

![Groups at 1160 × 820](S02.gif)

**Result** Pass. The group grid and search returned. Player marker did not change.

### S03 — Empty project at 848 × 620

**Steps** Open a fresh blank folder. Try Groups, + and Tiles.

![Empty project at 848 × 620](S03.gif)

**Result** Pass. The empty group list could not create a pose. Tiles remained available.

### S04 — Empty project at 1160 × 820

**Steps** Open a fresh blank folder. Try Groups, + and Tiles.

![Empty project at 1160 × 820](S04.gif)

**Result** Pass. The empty group list could not create a pose. Tiles remained available.

## Code and packages

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) and [actor routing](../../../../internal/smsengine/gui/editor/actors.go) to [`Editor.Click`](../../../../internal/smsengine/gui/editor/sprites/editor.go). [History](../../../../internal/smsengine/gui/editor/history.go) captures revisions and [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data. The recordings show outcomes. The arrows below describe calls inferred from source, including host callbacks. [`TestSpritePickerWithoutProjectSlots`](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) supplies a supporting automated check.

```mermaid
sequenceDiagram
    User->>Workspace: Groups
    Workspace->>Sprites: Editor.Click
    alt Cancelled or unavailable
        Sprites-->>Workspace: No project edit
    else View update
        Sprites-->>Workspace: Render current choice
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
    sprites --> actorview
    sprites --> actor[romkit/actor]
    editor --> history
    editor --> project
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep Editor.Click in sprites and exercise it through TestSpritePickerWithoutProjectSlots. | sprites | Implemented | Current trace and supporting check above. |
| R02 | Workflow | Keep the source switch separate from the destination cards. | Sprites | Implemented | S03–S04. The empty group list could not create a pose. Tiles remained available. |

## File review

**Reviewer notes**

**Feedback log**

See the [artist comparison](../141-sprite-source-header/workflow.md#artist-comparison) for the original feedback and scope of the retest. No separate per-control endorsement is assumed.
