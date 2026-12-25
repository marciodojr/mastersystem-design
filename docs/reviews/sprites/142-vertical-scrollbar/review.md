# M142 · Vertical scrollbar

[Checklist](../../../milestones/sprites-control-checklist.md#m142) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Pass on scripted checks. No unaided artist trial.

## Process

Inspect the upper and lower edges, then enlarge the window until the board fits.

## Starting point

With the M142 changes on `796091f3`, open a disposable Pickup Room A with its own library under Linux Xvfb. Start with saved player-marker, pattern 3 at the origin, clean history and no pending text. Add distant parts to the fixture for edge checks. Use a separate project B in the replacement test.

## Control

Track and thumb on the right of the board. Shared by Sprites and Animations. Compare with [Map](../../../../internal/smsengine/gui/editor/maps/viewport.go) and the [shared canvas](../../../frontend-guide.md#shared-editor-canvas).

## Expected behavior

Repeat vertically. Resize until the axis fits and verify the thumb no longer takes input. Keep asset IDs, offsets, frames, history and disk unchanged during navigation. An active name or duration field owns input until confirmation or cancellation.

## Validation method

Exercise the control between edits at 1160 × 820 and 848 × 620. Compare the screen, command state and stored assets. Repeat the gesture and check rejection, focus, recovery and retry through workspace dispatch.

See [navigation and recovery](../142-fit/navigation.md) for paced captures, disk checks and scope. [`TestActorNavigationResize`](../../../../internal/smsengine/gui/editor/actor_navigation_test.go) checks the route in the workspace.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The right gutter belongs to the shared canvas. The thumb disappears when vertical travel reaches zero. |
| Use and usability | Pass | The right thumb changes vertical pan alone. The fit checks cover a compact board enlarged to a centered view with inactive gutters. |
| Undo | Pass | With the view change between edits, Undo removed the appended frame, then tile 1. |
| Redo | Pass | Both edits returned in order. Changing Loop after Undo cleared Redo. |
| Save | Pass | The failed write preserved A. A successful retry saved the part and frame without view state. |
| Discard changes | Pass | Cancel kept the branch. Replacement and close recovered the saved frame on reopen. |
| Runtime calls | Pass | CanvasScroll.Update captures the vertical thumb. See the trace below. |
| Package imports | Pass | Direct edges checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The right thumb changes vertical pan alone. The fit checks cover a compact board enlarged to a centered view with inactive gutters. |
| Repeated work | Each drag uses the current Y limit. At zero range the thumb is empty and a new press cannot capture it. |
| Undo unit | The two surrounding edits each take one step. |
| Repeated activation | Keep a fitting gutter inactive. TestActorNavigationHistory checks for unexpected edits across modes. |
| Cancellation and focus | [Capture and focus checks](../142-fit/navigation.md#capture-and-focus) cover Escape, a focus transfer and returning from Entities. |

## Scenarios

### S01 — Vertical scrollbar at 1160 × 820

**Steps** Press the top track. Drag to the lower end and back, releasing beyond the viewport. Repeat on the preview.

![Vertical scrollbar at 1160 × 820](S01.gif)

**Result** Partial. Some quick presses did not produce a visible transition at each endpoint. See the slower repeat and the exact offset assertions.

### S02 — Vertical scrollbar at 848 × 620

**Steps** Press the top track. Drag to the lower end and back, releasing beyond the viewport. Repeat on the preview.

![Vertical scrollbar at 848 × 620](S02.gif)

**Result** Partial. Some quick presses did not produce a visible transition at each endpoint. See the slower repeat and the exact offset assertions.

### S03 — Before resizing at 848 × 620

**Steps** Zoom out in Edit. Press the upper track.

![Before resizing at 848 × 620](S03.gif)

**Result** Pass. The compact viewport still has vertical travel.

### S04 — After resizing to 1160 × 820

**Steps** Enlarge the same window. Try the former gutter position and use Edit.

![After resizing to 1160 × 820](S04.gif)

**Result** Pass. Both axes fit at 1×. Pressing the gutter leaves the board centered and Edit returns to the cross.

### S05 — Hold the thumb at 848 × 620

**Steps** Press the near end, hold the thumb, move past each end, release and choose Edit.

![Hold the thumb at 848 × 620](S05.gif)

**Result** Pass. The right thumb changes vertical pan alone. The fit checks cover a compact board enlarged to a centered view with inactive gutters.

### S06 — Hold the thumb at 1160 × 820

**Steps** Press the near end, hold the thumb, move past each end, release and choose Edit.

![Hold the thumb at 1160 × 820](S06.gif)

**Result** Pass. The right thumb changes vertical pan alone. The fit checks cover a compact board enlarged to a centered view with inactive gutters.

## Code and packages

The viewport recalculates content and limits after a resize. CanvasScroll ignores a track with an empty thumb.

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) through [updateActors](../../../../internal/smsengine/gui/editor/actors.go) to [the handler](../../../../internal/smsengine/gui/editor/actor_viewport.go). [CanvasScroll](../../../../internal/frontend/ui/canvas_scroll.go) uses the shared [track geometry](../../../../internal/frontend/ui/scrollbar.go). The [canvas](../../../../internal/frontend/ui/canvas.go) provides the viewport. [History](../../../../internal/smsengine/gui/editor/history.go) observes the asset revision. [Save](../../../../internal/smsengine/gui/editor/assets.go) runs separately. Recordings show visible outcomes and tests inspect state.

```mermaid
sequenceDiagram
    participant Input
    participant Editor
    participant View
    participant History
    Input->>Editor: Left press on right track
    alt Dialog or inline draft owns input
        Editor-->>Input: Keep view unchanged
    else Navigation accepted
        Editor->>View: CanvasScroll.Update captures the vertical thumb
        View-->>Editor: Draw Vertical scrollbar result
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
| R01 | Code | Use the current layout to compute scroll range after resize. | editor | Implemented | [Handler](../../../../internal/smsengine/gui/editor/actor_viewport.go) and TestActorNavigationResize. |
| R02 | Workflow | Keep a fitting gutter inactive. | Sprites | Implemented | The right thumb changes vertical pan alone. The fit checks cover a compact board enlarged to a centered view with inactive gutters. |

## File review

**Reviewer notes**

**Feedback log**

Scripted review only. No separate artist endorsement recorded.
