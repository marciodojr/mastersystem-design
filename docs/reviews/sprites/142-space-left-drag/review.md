# M142 · Space + left drag

[Checklist](../../../milestones/sprites-control-checklist.md#m142) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Pass on scripted checks. No unaided artist trial.

## Process

Pan without a middle button, release Space first and recover after a focus switch.

## Starting point

With the M142 changes on `796091f3`, open a disposable Pickup Room A with its own library under Linux Xvfb. Start with saved player-marker, pattern 3 at the origin, clean history and no pending text. Add distant parts to the fixture for edge checks. Use a separate project B in the replacement test.

## Control

Space held on left press inside the viewport. Shared by Sprites and Animations. Compare with [Map](../../../../internal/smsengine/gui/editor/maps/viewport.go) and the [shared canvas](../../../frontend-guide.md#shared-editor-canvas).

## Expected behavior

Pan from empty space and from a part. Check lost focus, release order and the next ordinary click. Keep asset IDs, offsets, frames, history and disk unchanged during navigation. An active name or duration field owns input until confirmation or cancellation.

## Validation method

Exercise the control between edits at 1160 × 820 and 848 × 620. Compare the screen, command state and stored assets. Repeat the gesture and check rejection, focus, recovery and retry through workspace dispatch.

See [navigation and recovery](../142-fit/navigation.md) for paced captures, disk checks and scope. [`TestActorNavigationHistory`](../../../../internal/smsengine/gui/editor/actor_navigation_test.go) checks the route in the workspace.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map shares the Space gesture and left-button capture. A captured pan takes priority over a tile press. |
| Use and usability | Pass | Pan continues after Space goes up. Switching focus ends capture and Edit responds. The animation view retains its own pan. |
| Undo | Pass | With the view change between edits, Undo removed the appended frame, then tile 1. |
| Redo | Pass | Both edits returned in order. Changing Loop after Undo cleared Redo. |
| Save | Pass | The failed write preserved A. A successful retry saved the part and frame without view state. |
| Discard changes | Pass | Cancel kept the branch. Replacement and close recovered the saved frame on reopen. |
| Runtime calls | Pass | CanvasPan.Update keeps left capture until release or cancellation. See the trace below. |
| Package imports | Pass | Direct edges checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Pan continues after Space goes up. Switching focus ends capture and Edit responds. The animation view retains its own pan. |
| Repeated work | The initial left press claims the pan. The held key cannot retrigger a second drag. |
| Undo unit | The two surrounding edits each take one step. |
| Repeated activation | Let artists release Space before the mouse without starting a move. TestActorNavigationHistory checks for unexpected edits across modes. |
| Cancellation and focus | [Capture and focus checks](../142-fit/navigation.md#capture-and-focus) cover Escape, a focus transfer and returning from Entities. |

## Scenarios

### S01 — Space + left drag at 1160 × 820

**Steps** Hold Space and drag from the marker. Release Space first, continue outside and release the mouse. Start on empty canvas, transfer focus and return to Edit. Try Animations.

![Space + left drag at 1160 × 820](S01.gif)

**Result** Pass. Pan continues after Space goes up. Switching focus ends capture and Edit responds. The animation view retains its own pan.

### S02 — Space + left drag at 848 × 620

**Steps** Hold Space and drag from the marker. Release Space first, continue outside and release the mouse. Start on empty canvas, transfer focus and return to Edit. Try Animations.

![Space + left drag at 848 × 620](S02.gif)

**Result** Pass. Pan continues after Space goes up. Switching focus ends capture and Edit responds. The animation view retains its own pan.

## Code and packages

Space is checked on press. CanvasPan then watches the button. Losing focus clears capture in workspace.Update.

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) through [updateActors](../../../../internal/smsengine/gui/editor/actors.go) to [the handler](../../../../internal/smsengine/gui/editor/actor_viewport.go). The [gesture router](../../../../internal/frontend/interaction/canvas.go) reads the [shared bindings](../../../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml). The [canvas](../../../../internal/frontend/ui/canvas.go) provides the viewport. [History](../../../../internal/smsengine/gui/editor/history.go) observes the asset revision. [Save](../../../../internal/smsengine/gui/editor/assets.go) runs separately. Recordings show visible outcomes and tests inspect state.

```mermaid
sequenceDiagram
    participant Input
    participant Editor
    participant View
    participant History
    Input->>Editor: Space and left press
    alt Dialog or inline draft owns input
        Editor-->>Input: Keep view unchanged
    else Navigation accepted
        Editor->>View: CanvasPan.Update keeps left capture until release or cancellation
        View-->>Editor: Draw Space + left drag result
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
| R01 | Code | Keep focus cleanup in workspace.cancelActorNavigation. | editor | Implemented | [Capture cleanup](../../../../internal/smsengine/gui/editor/workspace.go) and TestActorNavigationHistory. |
| R02 | Workflow | Let artists release Space before the mouse without starting a move. | Sprites | Implemented | Pan continues after Space goes up. Switching focus ends capture and Edit responds. The animation view retains its own pan. |

## File review

**Reviewer notes**

**Feedback log**

Scripted review only. No separate artist endorsement recorded.
