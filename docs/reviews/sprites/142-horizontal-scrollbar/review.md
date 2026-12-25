# M142 · Horizontal scrollbar

[Checklist](../../../milestones/sprites-control-checklist.md#m142) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Pass on scripted checks. No unaided artist trial.

## Process

Reach the far left and right edges without touching artwork.

## Starting point

With the M142 changes on `796091f3`, open a disposable Pickup Room A with its own library under Linux Xvfb. Start with saved player-marker, pattern 3 at the origin, clean history and no pending text. Add distant parts to the fixture for edge checks. Use a separate project B in the replacement test.

## Control

Track and thumb below the board. Shared by Sprites and Animations. Compare with [Map](../../../../internal/smsengine/gui/editor/maps/viewport.go) and the [shared canvas](../../../frontend-guide.md#shared-editor-canvas).

## Expected behavior

Click track and drag thumb to each end. Release outside without placing a part. Keep asset IDs, offsets, frames, history and disk unchanged during navigation. An active name or duration field owns input until confirmation or cancellation.

## Validation method

Exercise the control between edits at 1160 × 820 and 848 × 620. Compare the screen, command state and stored assets. Repeat the gesture and check rejection, focus, recovery and retry through workspace dispatch.

See [navigation and recovery](../142-fit/navigation.md) for paced captures, disk checks and scope. [`TestActorNavigationHistory`](../../../../internal/smsengine/gui/editor/actor_navigation_test.go) checks the route in the workspace.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The shared horizontal track is below the viewport. A thumb press retains the grab offset. |
| Use and usability | Pass | The track jumps and a held thumb follows horizontal movement. The axis clamps and the next click is available. |
| Undo | Pass | With the view change between edits, Undo removed the appended frame, then tile 1. |
| Redo | Pass | Both edits returned in order. Changing Loop after Undo cleared Redo. |
| Save | Pass | The failed write preserved A. A successful retry saved the part and frame without view state. |
| Discard changes | Pass | Cancel kept the branch. Replacement and close recovered the saved frame on reopen. |
| Runtime calls | Pass | CanvasScroll.Update captures the horizontal thumb. See the trace below. |
| Package imports | Pass | Direct edges checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The track jumps and a held thumb follows horizontal movement. The axis clamps and the next click is available. |
| Repeated work | At the grab pixel the original X offset survives thumb rounding. Outside travel clamps to the ends. |
| Undo unit | The two surrounding edits each take one step. |
| Repeated activation | Allow release beyond the horizontal track. TestActorNavigationHistory checks for unexpected edits across modes. |
| Cancellation and focus | [Capture and focus checks](../142-fit/navigation.md#capture-and-focus) cover Escape, a focus transfer and returning from Entities. |

## Scenarios

### S01 — Horizontal scrollbar at 1160 × 820

**Steps** Press the left track, drag to the far right and back past the left edge, then release. Exercise the animation track.

![Horizontal scrollbar at 1160 × 820](S01.gif)

**Result** Partial. Some quick presses did not produce a visible transition at each endpoint. See the slower repeat and the exact offset assertions.

### S02 — Horizontal scrollbar at 848 × 620

**Steps** Press the left track, drag to the far right and back past the left edge, then release. Exercise the animation track.

![Horizontal scrollbar at 848 × 620](S02.gif)

**Result** Partial. Some quick presses did not produce a visible transition at each endpoint. See the slower repeat and the exact offset assertions.

### S03 — Hold the thumb at 848 × 620

**Steps** Press the near end, hold the thumb, move past each end, release and choose Edit.

![Hold the thumb at 848 × 620](S03.gif)

**Result** Pass. The track jumps and a held thumb follows horizontal movement. The axis clamps and the next click is available.

### S04 — Hold the thumb at 1160 × 820

**Steps** Press the near end, hold the thumb, move past each end, release and choose Edit.

![Hold the thumb at 1160 × 820](S04.gif)

**Result** Pass. The track jumps and a held thumb follows horizontal movement. The axis clamps and the next click is available.

## Code and packages

updateActorPan handles the bottom track before canvas edits. CanvasScroll preserves the grab point until the button goes up.

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) through [updateActors](../../../../internal/smsengine/gui/editor/actors.go) to [the handler](../../../../internal/smsengine/gui/editor/actor_viewport.go). [CanvasScroll](../../../../internal/frontend/ui/canvas_scroll.go) uses the shared [track geometry](../../../../internal/frontend/ui/scrollbar.go). The [canvas](../../../../internal/frontend/ui/canvas.go) provides the viewport. [History](../../../../internal/smsengine/gui/editor/history.go) observes the asset revision. [Save](../../../../internal/smsengine/gui/editor/assets.go) runs separately. Recordings show visible outcomes and tests inspect state.

```mermaid
sequenceDiagram
    participant Input
    participant Editor
    participant View
    participant History
    Input->>Editor: Left press on bottom track
    alt Dialog or inline draft owns input
        Editor-->>Input: Keep view unchanged
    else Navigation accepted
        Editor->>View: CanvasScroll.Update captures the horizontal thumb
        View-->>Editor: Draw Horizontal scrollbar result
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
| R01 | Code | Use CanvasContent.Bars for both drawing and capture. | editor | Implemented | [Handler](../../../../internal/smsengine/gui/editor/actor_viewport.go) and TestActorNavigationHistory. |
| R02 | Workflow | Allow release beyond the horizontal track. | Sprites | Implemented | The track jumps and a held thumb follows horizontal movement. The axis clamps and the next click is available. |

## File review

**Reviewer notes**

**Feedback log**

Scripted review only. No separate artist endorsement recorded.
