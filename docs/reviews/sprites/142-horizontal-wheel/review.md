# M142 · Horizontal wheel

[Checklist](../../../milestones/sprites-control-checklist.md#m142) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Pass on scripted checks. No unaided artist trial.

## Process

Reach the gem left of the anchor without shifting its row.

## Starting point

With the M142 changes on `796091f3`, open a disposable Pickup Room A with its own library under Linux Xvfb. Start with saved player-marker, pattern 3 at the origin, clean history and no pending text. Add distant parts to the fixture for edge checks. Use a separate project B in the replacement test.

## Control

Shift + wheel or horizontal input inside the viewport. Shared by Sprites and Animations. Compare with [Map](../../../../internal/smsengine/gui/editor/maps/viewport.go) and the [shared canvas](../../../frontend-guide.md#shared-editor-canvas).

## Expected behavior

Shift+wheel to a negative X position. Check bounds and no vertical drift. Keep asset IDs, offsets, frames, history and disk unchanged during navigation. An active name or duration field owns input until confirmation or cancellation.

## Validation method

Exercise the control between edits at 1160 × 820 and 848 × 620. Compare the screen, command state and stored assets. Repeat the gesture and check rejection, focus, recovery and retry through workspace dispatch.

See [navigation and recovery](../142-fit/navigation.md) for paced captures, disk checks and scope. [`TestActorNavigationHistory`](../../../../internal/smsengine/gui/editor/actor_navigation_test.go) checks the route in the workspace.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map and the previews use the same Shift modifier. Actor offsets can extend to either side of zero. |
| Use and usability | Pass | The horizontal thumb travels and the row stays fixed. Both signed limits are covered by dispatch. |
| Undo | Pass | With the view change between edits, Undo removed the appended frame, then tile 1. |
| Redo | Pass | Both edits returned in order. Changing Loop after Undo cleared Redo. |
| Save | Pass | The failed write preserved A. A successful retry saved the part and frame without view state. |
| Discard changes | Pass | Cancel kept the branch. Replacement and close recovered the saved frame on reopen. |
| Runtime calls | Pass | CanvasWheelAt sends Shift wheel to the horizontal axis. See the trace below. |
| Package imports | Pass | Direct edges checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The horizontal thumb travels and the row stays fixed. Both signed limits are covered by dispatch. |
| Repeated work | Shift combines wheel axes into one bounded X offset. No vertical work is requested. |
| Undo unit | The two surrounding edits each take one step. |
| Repeated activation | Preserve Y while finding a part left of the anchor. TestActorNavigationHistory checks for unexpected edits across modes. |
| Cancellation and focus | [Capture and focus checks](../142-fit/navigation.md#capture-and-focus) cover Escape, a focus transfer and returning from Entities. |

## Scenarios

### S01 — Horizontal wheel at 1160 × 820

**Steps** Hold Shift while scrolling to the left gem, continue and reverse. Repeat across the animation preview.

![Horizontal wheel at 1160 × 820](S01.gif)

**Result** Pass. The horizontal thumb travels and the row stays fixed. Both signed limits are covered by dispatch.

### S02 — Horizontal wheel at 848 × 620

**Steps** Hold Shift while scrolling to the left gem, continue and reverse. Repeat across the animation preview.

![Horizontal wheel at 848 × 620](S02.gif)

**Result** Pass. The horizontal thumb travels and the row stays fixed. Both signed limits are covered by dispatch.

## Code and packages

updateActorPan uses the horizontal value from CanvasWheelAt. ScrollCanvas clamps each axis separately.

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) through [updateActors](../../../../internal/smsengine/gui/editor/actors.go) to [the handler](../../../../internal/smsengine/gui/editor/actor_viewport.go). The [gesture router](../../../../internal/frontend/interaction/canvas.go) reads the [shared bindings](../../../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml). The [canvas](../../../../internal/frontend/ui/canvas.go) provides the viewport. [History](../../../../internal/smsengine/gui/editor/history.go) observes the asset revision. [Save](../../../../internal/smsengine/gui/editor/assets.go) runs separately. Recordings show visible outcomes and tests inspect state.

```mermaid
sequenceDiagram
    participant Input
    participant Editor
    participant View
    participant History
    Input->>Editor: Shift and wheel over preview
    alt Dialog or inline draft owns input
        Editor-->>Input: Keep view unchanged
    else Navigation accepted
        Editor->>View: CanvasWheelAt sends Shift wheel to the horizontal axis
        View-->>Editor: Draw Horizontal wheel result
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
| R01 | Code | Share the horizontal gesture with Map. | editor | Implemented | [Handler](../../../../internal/smsengine/gui/editor/actor_viewport.go) and TestActorNavigationHistory. |
| R02 | Workflow | Preserve Y while finding a part left of the anchor. | Sprites | Implemented | The horizontal thumb travels and the row stays fixed. Both signed limits are covered by dispatch. |

## File review

**Reviewer notes**

**Feedback log**

Scripted review only. No separate artist endorsement recorded.
