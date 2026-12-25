# M141 · Clear stamp

[Checklist](../../../milestones/sprites-control-checklist.md#m141) · [Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors)

**Review status** Pass on scripted checks. Artist comments are recorded separately.

## Process

Use Escape with search focused, then on canvas and with the source collapsed. Verify the next click.

## Starting point

Use revision `5dcc9e96` and a clean, disposable Pickup Room with Player marker selected in Fit. Start with an empty history and a private library. Use the expanded [fixture and recovery procedure](../141-sprite-source-header/workflow.md) for scrolling and color comparisons.

## Control

Clear stamp in the group placement workflow. Use the pointer, wheel and keyboard where supported.

## Expected behavior

Use Escape with search focused, then on canvas and with the source collapsed. Verify the next click. Preserve tile artwork and game palette assignments. Only confirmed asset edits may enter project history.

## Validation method

Compare real window states in paced Xvfb captures. The [shared workflow](../141-sprite-source-header/workflow.md) lists the fixture variants, disk comparisons, recovery runs and limits of the artist evidence. Pair this control with **Create Spark** for the project boundary.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map Brush with sprite offsets and ordinary parts. Give cancellation priority over overview hover while respecting focused fields. |
| Use and usability | Pass | S05–S06. Button and shortcut returned to the same tool. The next empty click left the saved pose clean. |
| Undo | Pass | Undo reached creation directly after browsing. |
| Redo | Pass | Redo recovered the same group references. A new tile after Undo replaced that branch. |
| Save | Pass | Denied write kept A unchanged. Retry preserved the Spark offsets. |
| Discard changes | Pass | Cancel kept the branch. Both discard routes recovered the saved Spark. |
| Runtime calls | Pass | The HandleSource path below agrees with S05–S06. |
| Package imports | Pass | Direct edges checked with `go list`. See the shared workflow. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S05–S06. Button and shortcut returned to the same tool. The next empty click left the saved pose clean. |
| Repeated work | With Gold coin selected, search for gold and press Escape. Hover the overview, press Escape and return to the canvas. |
| Undo unit | View only. Undo reached creation directly after browsing. |
| Repeated activation | Each input updates the view only. The shared double-click runs cover the subsequent commit. |
| Cancellation and focus | Clear stamp S03–S06 separate field, overview and canvas Escape. |

## Scenarios

### S01 — Clear stamp at 848 × 620

**Steps** With Gold coin selected, search for gold and press Escape. Hover the overview, press Escape and return to the canvas.

![Clear stamp at 848 × 620](S01.gif)

**Result** Fail. Escape in search cleared the query. The overview intercepted the second Escape.

### S02 — Clear stamp at 1160 × 820

**Steps** With Gold coin selected, search for gold and press Escape. Hover the overview, press Escape and return to the canvas.

![Clear stamp at 1160 × 820](S02.gif)

**Result** Fail. Escape in search cleared the query. The overview intercepted the second Escape.

### S03 — Overview and collapsed picker at 848 × 620

**Steps** Search for spark. Escape the field, press Esc over the overview, then click empty space. Repeat with the picker closed.

![Overview and collapsed picker at 848 × 620](S03.gif)

**Result** Pass. Both canvas clicks left the pose unchanged. Cancelling the search alone preserved the stamp.

### S04 — Overview and collapsed picker at 1160 × 820

**Steps** Search for spark. Escape the field, press Esc over the overview, then click empty space. Repeat with the picker closed.

![Overview and collapsed picker at 1160 × 820](S04.gif)

**Result** Pass. Both canvas clicks left the pose unchanged. Cancelling the search alone preserved the stamp.

### S05 — Toolbar and keyboard at 848 × 620

**Steps** Toggle Select parts by button and Shift+M. Rearm Spark and press Esc over the overview. Click an empty cell.

![Toolbar and keyboard at 848 × 620](S05.gif)

**Result** Pass. Button and shortcut returned to the same tool. The next empty click left the saved pose clean.

### S06 — Toolbar and keyboard at 1160 × 820

**Steps** Toggle Select parts by button and Shift+M. Rearm Spark and press Esc over the overview. Click an empty cell.

![Toolbar and keyboard at 1160 × 820](S06.gif)

**Result** Pass. Button and shortcut returned to the same tool. The next empty click left the saved pose clean.

## Code and packages

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) and [actor routing](../../../../internal/smsengine/gui/editor/actors.go) to [`HandleSource`](../../../../internal/smsengine/gui/editor/sprites/groups.go). [History](../../../../internal/smsengine/gui/editor/history.go) captures revisions and [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data. The recordings show outcomes. The arrows below describe calls inferred from source, including host callbacks. [`TestSpriteGroupWorkflow`](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) supplies a supporting automated check.

```mermaid
sequenceDiagram
    User->>Workspace: Clear stamp
    Workspace->>Sprites: HandleSource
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
| R01 | Code | Keep HandleSource in sprites and exercise it through TestSpriteGroupWorkflow. | sprites | Implemented | Current trace and supporting check above. |
| R02 | Workflow | Give cancellation priority over overview hover while respecting focused fields. | Sprites | Implemented | S05–S06. Button and shortcut returned to the same tool. The next empty click left the saved pose clean. |

## File review

**Reviewer notes**

**Feedback log**

See the [artist comparison](../141-sprite-source-header/workflow.md#artist-comparison) for the original feedback and scope of the retest. No separate per-control endorsement is assumed.
