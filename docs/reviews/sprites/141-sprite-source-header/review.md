# M141 · Sprite source header

[Checklist](../../../milestones/sprites-control-checklist.md#m141) · [Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors)

**Review status** Pass on scripted checks. Artist comments are recorded separately.

## Process

Collapse the picker and identify the active source. Return after changing modes and resizing.

## Starting point

Use revision `5dcc9e96` and a clean, disposable Pickup Room with Player marker selected in Fit. Start with an empty history and a private library. Use the expanded [fixture and recovery procedure](../141-sprite-source-header/workflow.md) for scrolling and color comparisons.

## Control

Sprite source header in the source inspector. Use the pointer, wheel and keyboard where supported.

## Expected behavior

Collapse the picker and identify the active source. Return after changing modes and resizing. Preserve tile artwork and game palette assignments. Only confirmed asset edits may enter project history.

## Validation method

Compare real window states in paced Xvfb captures. The [shared workflow](../141-sprite-source-header/workflow.md) lists the fixture variants, disk comparisons, recovery runs and limits of the artist evidence. Pair this control with **Create Spark** for the project boundary.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map Visibility and the shared expansion header. Keep the Map expansion pattern and summarize the source when collapsed. |
| Use and usability | Pass | S01–S02. The header kept Groups visible. Opening it restored the two source buttons and picker. |
| Undo | Pass | Undo reached creation directly after browsing. |
| Redo | Pass | Redo recovered the same group references. A new tile after Undo replaced that branch. |
| Save | Pass | Denied write kept A unchanged. Retry preserved the Spark offsets. |
| Discard changes | Pass | Cancel kept the branch. Both discard routes recovered the saved Spark. |
| Runtime calls | Pass | The Inspector.Handle path below agrees with S01–S02. |
| Package imports | Pass | Direct edges checked with `go list`. See the shared workflow. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01–S02. The header kept Groups visible. Opening it restored the two source buttons and picker. |
| Repeated work | Collapse Sprite source, visit Animations, return, resize to the other width and back, then expand. |
| Undo unit | View only. Undo reached creation directly after browsing. |
| Repeated activation | Each input updates the view only. The shared double-click runs cover the subsequent commit. |
| Cancellation and focus | A picker gesture stays in the panel. Escape cancels an uncommitted canvas drag. |

## Scenarios

### S01 — Sprite source header at 848 × 620

**Steps** Collapse Sprite source, visit Animations, return, resize to the other width and back, then expand.

![Sprite source header at 848 × 620](S01.gif)

**Result** Pass. The header kept Groups visible. Opening it restored the two source buttons and picker.

### S02 — Sprite source header at 1160 × 820

**Steps** Collapse Sprite source, visit Animations, return, resize to the other width and back, then expand.

![Sprite source header at 1160 × 820](S02.gif)

**Result** Pass. The header kept Groups visible. Opening it restored the two source buttons and picker.

## Code and packages

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) and [actor routing](../../../../internal/smsengine/gui/editor/actors.go) to [`Inspector.Handle`](../../../../internal/smsengine/gui/editor/actorview/inspector.go). [History](../../../../internal/smsengine/gui/editor/history.go) captures revisions and [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data. The recordings show outcomes. The arrows below describe calls inferred from source, including host callbacks. [`TestSpriteBrowserAndInspectorRouting`](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) supplies a supporting automated check.

```mermaid
sequenceDiagram
    User->>Workspace: Sprite source header
    Workspace->>Inspector: Inspector.Handle
    alt Cancelled or unavailable
        Inspector-->>Workspace: No project edit
    else View update
        Inspector-->>Workspace: Render current choice
    end
    opt Separate confirmed edit
        Workspace->>History: Create Spark
        Workspace->>Project: Save on request or discard branch
    end
```

```mermaid
flowchart LR
    editor --> actorview
    actorview --> UI[frontend/ui]
    editor --> sprites
    editor --> history
    editor --> project
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep Inspector.Handle in actorview and exercise it through TestSpriteBrowserAndInspectorRouting. | actorview | Implemented | Current trace and supporting check above. |
| R02 | Workflow | Keep the Map expansion pattern and summarize the source when collapsed. | Sprites | Implemented | S01–S02. The header kept Groups visible. Opening it restored the two source buttons and picker. |

## File review

**Reviewer notes**

**Feedback log**

See the [artist comparison](../141-sprite-source-header/workflow.md#artist-comparison) for the original feedback and scope of the retest. No separate per-control endorsement is assumed.
