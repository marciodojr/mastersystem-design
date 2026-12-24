# M142 · Pointer zoom

[Checklist](../../../milestones/sprites-control-checklist.md#m142) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Pass on scripted checks. No unaided artist trial.

## Process

Hold a pixel just above and left of the cross while changing scale.

## Starting point

With the M142 changes on `796091f3`, open a disposable Pickup Room A with its own library under Linux Xvfb. Start with saved player-marker, pattern 3 at the origin, clean history and no pending text. Add distant parts to the fixture for edge checks. Use a separate project B in the replacement test.

## Control

Ctrl/Command + wheel inside the viewport. Shared by Sprites and Animations. Compare with [Map](../../../../internal/smsengine/gui/editor/maps/viewport.go) and the [shared canvas](../../../frontend-guide.md#shared-editor-canvas).

## Expected behavior

Use Ctrl/Command+wheel from 1× to 8× and back. Keep the intended pixel under the pointer where bounds permit. Keep asset IDs, offsets, frames, history and disk unchanged during navigation. An active name or duration field owns input until confirmation or cancellation.

## Validation method

Exercise the control between edits at 1160 × 820 and 848 × 620. Compare the screen, command state and stored assets. Repeat the gesture and check rejection, focus, recovery and retry through workspace dispatch.

See [navigation and recovery](../142-fit/navigation.md) for paced captures, disk checks and scope. [`TestActorPointerZoom`](../../../../internal/smsengine/gui/editor/actor_navigation_test.go) checks the route in the workspace.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map scales a positive content offset. The actor view needs floor division on negative offsets to keep the same pixel. |
| Use and usability | Pass | The previews change scale independently. The dispatch test covers every step from 8× to 1× and back, including repeated end stops and fitting axes. |
| Undo | Pass | With the view change between edits, Undo removed the appended frame, then tile 1. |
| Redo | Pass | Both edits returned in order. Changing Loop after Undo cleared Redo. |
| Save | Pass | The failed write preserved A. A successful retry saved the part and frame without view state. |
| Discard changes | Pass | Cancel kept the branch. Replacement and close recovered the saved frame on reopen. |
| Runtime calls | Pass | CanvasWheelAt selects zoom and updateActors scales the signed offset. See the trace below. |
| Package imports | Pass | Direct edges checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The previews change scale independently. The dispatch test covers every step from 8× to 1× and back, including repeated end stops and fitting axes. |
| Repeated work | Each nonzero wheel sample changes one level. At the end stops no zoom calculation runs. |
| Undo unit | The two surrounding edits each take one step. |
| Repeated activation | Keep the chosen source pixel under the pointer when both axes have room. TestActorNavigationHistory checks for unexpected edits across modes. |
| Cancellation and focus | [Capture and focus checks](../142-fit/navigation.md#capture-and-focus) cover Escape, a focus transfer and returning from Entities. |

## Scenarios

### S01 — Pointer zoom at 1160 × 820

**Steps** Zoom out and back with Ctrl+wheel in both modes. Compare the relative position of the marker and coin.

![Pointer zoom at 1160 × 820](S01.gif)

**Result** Partial. The rapid wheel burst did not show both endpoints clearly. S03 repeats it with more time between events.

### S02 — Pointer zoom at 848 × 620

**Steps** Zoom out and back with Ctrl+wheel in both modes. Compare the relative position of the marker and coin.

![Pointer zoom at 848 × 620](S02.gif)

**Result** Pass. The marker and coin change size independently. Returning to Sprites restores the marker view. The dispatch test checks each zoom level.

### S03 — Paced wheel input at 1160 × 820

**Steps** Pause between zoom events and return from Animations.

![Paced wheel input at 1160 × 820](S03.gif)

**Result** Pass. The marker and coin change size independently. Returning to Sprites restores the marker view. The dispatch test checks each zoom level.

## Code and packages

actorViewport converts between the signed origin and bounded scroll offsets. A wheel event over the overview stops before zoom.

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) through [updateActors](../../../../internal/smsengine/gui/editor/actors.go) to [the handler](../../../../internal/smsengine/gui/editor/actors.go). The [gesture router](../../../../internal/frontend/interaction/canvas.go) reads the [shared bindings](../../../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml). The [canvas](../../../../internal/frontend/ui/canvas.go) provides the viewport. [History](../../../../internal/smsengine/gui/editor/history.go) observes the asset revision. [Save](../../../../internal/smsengine/gui/editor/assets.go) runs separately. Recordings show visible outcomes and tests inspect state.

```mermaid
sequenceDiagram
    participant Input
    participant Editor
    participant View
    participant History
    Input->>Editor: Primary modifier and wheel
    alt Dialog or inline draft owns input
        Editor-->>Input: Keep view unchanged
    else Navigation accepted
        Editor->>View: CanvasWheelAt selects zoom and updateActors scales the signed offset
        View-->>Editor: Draw Pointer zoom result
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
| R01 | Code | Round signed positions down before clamping the new viewport. | editor | Implemented | [Handler](../../../../internal/smsengine/gui/editor/actors.go) and TestActorPointerZoom. |
| R02 | Workflow | Keep the chosen source pixel under the pointer when both axes have room. | Sprites | Implemented | The previews change scale independently. The dispatch test covers every step from 8× to 1× and back, including repeated end stops and fitting axes. |

## File review

**Reviewer notes**

**Feedback log**

Scripted review only. No separate artist endorsement recorded.
