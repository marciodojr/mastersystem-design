# M142 · Grid

[Checklist](../../../milestones/sprites-control-checklist.md#m142) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Pass on scripted checks. No unaided artist trial.

## Process

Hide the guides to judge the silhouette, then restore them without changing placement.

## Starting point

With the M142 changes on `796091f3`, open a disposable Pickup Room A with its own library under Linux Xvfb. Start with saved player-marker, pattern 3 at the origin, clean history and no pending text. Add distant parts to the fixture for edge checks. Use a separate project B in the replacement test.

## Control

Grid in the centered toolbar. Shared by Sprites and Animations. Compare with [Map](../../../../internal/smsengine/gui/editor/maps/viewport.go) and the [shared canvas](../../../frontend-guide.md#shared-editor-canvas).

## Expected behavior

Toggle the guides without changing Snap. Check the icon, hit target and independent Entities setting. Keep asset IDs, offsets, frames, history and disk unchanged during navigation. An active name or duration field owns input until confirmation or cancellation.

## Validation method

Exercise the control between edits at 1160 × 820 and 848 × 620. Compare the screen, command state and stored assets. Repeat the gesture and check rejection, focus, recovery and retry through workspace dispatch.

See [navigation and recovery](../142-fit/navigation.md) for paced captures, disk checks and scope. [`TestActorNavigationHistory`](../../../../internal/smsengine/gui/editor/actor_navigation_test.go) checks the route in the workspace.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The shared icon-only Grid button sits after Redo. Snap is a separate sprite tool. Entities has an independent grid. |
| Use and usability | Pass | The guides toggle independently of Snap. Sprites and Animations share guides while Entities keeps its own setting. |
| Undo | Pass | With the view change between edits, Undo removed the appended frame, then tile 1. |
| Redo | Pass | Both edits returned in order. Changing Loop after Undo cleared Redo. |
| Save | Pass | The failed write preserved A. A successful retry saved the part and frame without view state. |
| Discard changes | Pass | Cancel kept the branch. Replacement and close recovered the saved frame on reopen. |
| Runtime calls | Pass | updateActors toggles HideGrid or EntityGridHidden. See the trace below. |
| Package imports | Pass | Direct edges checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The guides toggle independently of Snap. Sprites and Animations share guides while Entities keeps its own setting. |
| Repeated work | One left press toggles one flag. Holding the button leaves that value in place. |
| Undo unit | The two surrounding edits each take one step. |
| Repeated activation | Keep placement snapping available with guides hidden. TestActorNavigationHistory checks for unexpected edits across modes. |
| Cancellation and focus | [Capture and focus checks](../142-fit/navigation.md#capture-and-focus) cover Escape, a focus transfer and returning from Entities. |

## Scenarios

### S01 — Grid at 1160 × 820

**Steps** Toggle Grid and Snap separately. Toggle Grid from Animations, visit Entities and return.

![Grid at 1160 × 820](S01.gif)

**Result** Pass. The guides toggle independently of Snap. Sprites and Animations share guides while Entities keeps its own setting.

### S02 — Grid at 848 × 620

**Steps** Toggle Grid and Snap separately. Toggle Grid from Animations, visit Entities and return.

![Grid at 848 × 620](S02.gif)

**Result** Pass. The guides toggle independently of Snap. Sprites and Animations share guides while Entities keeps its own setting.

## Code and packages

Layout.GridButton supplies the rectangle for updateActors and drawActors. Both modes use HideGrid. Entities uses EntityGridHidden.

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) through [updateActors](../../../../internal/smsengine/gui/editor/actors.go) to [the handler](../../../../internal/smsengine/gui/editor/actors.go). [Layout](../../../../internal/smsengine/gui/editor/actorview/layout.go) supplies matching draw and hit bounds. The [canvas](../../../../internal/frontend/ui/canvas.go) provides the viewport. [History](../../../../internal/smsengine/gui/editor/history.go) observes the asset revision. [Save](../../../../internal/smsengine/gui/editor/assets.go) runs separately. Recordings show visible outcomes and tests inspect state.

```mermaid
sequenceDiagram
    participant Input
    participant Editor
    participant View
    participant History
    Input->>Editor: Press last pixel of Grid
    alt Dialog or inline draft owns input
        Editor-->>Input: Keep view unchanged
    else Navigation accepted
        Editor->>View: updateActors toggles HideGrid or EntityGridHidden
        View-->>Editor: Draw Grid result
        Editor-->>History: Asset revision unchanged
    end
    Note over Editor,History: Only a later asset edit adds a step
    alt Cancel or discard
        Editor-->>Input: Leave saved assets intact
    else Save
        Editor->>Project: Save confirmed parts and frames
    end
```

```mermaid
flowchart LR
    editor --> sprites
    sprites --> actorview
    editor --> animations
    animations --> actorview
    editor --> actorview
    actorview --> ui
    editor --> ui
    ui --> interaction
    editor --> history
    editor --> project
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep GridButton as the common drawing and input rectangle. | editor | Implemented | [Handler](../../../../internal/smsengine/gui/editor/actors.go) and TestActorNavigationHistory. |
| R02 | Workflow | Keep placement snapping available with guides hidden. | Sprites | Implemented | The guides toggle independently of Snap. Sprites and Animations share guides while Entities keeps its own setting. |

## File review

**Reviewer notes**

**Feedback log**

Scripted review only. No separate artist endorsement recorded.
