# M142 · Edit

[Checklist](../../../milestones/sprites-control-checklist.md#m142) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Pass on scripted checks. No unaided artist trial.

## Process

Return to the marker after checking the lower left gem.

## Starting point

With the M142 changes on `796091f3`, open a disposable Pickup Room A with its own library under Linux Xvfb. Start with saved player-marker, pattern 3 at the origin, clean history and no pending text. Add distant parts to the fixture for edge checks. Use a separate project B in the replacement test.

## Control

Edit beside Fit. Sprites only. Animations uses a separate preview. Compare with [Map](../../../../internal/smsengine/gui/editor/maps/viewport.go) and the [shared canvas](../../../frontend-guide.md#shared-editor-canvas).

## Expected behavior

Zoom back to the fixed anchor after panning away. Keep asset IDs, offsets, frames, history and disk unchanged during navigation. An active name or duration field owns input until confirmation or cancellation.

## Validation method

Exercise the control between edits at 1160 × 820 and 848 × 620. Compare the screen, command state and stored assets. Repeat the gesture and check rejection, focus, recovery and retry through workspace dispatch.

See [navigation and recovery](../142-fit/navigation.md) for paced captures, disk checks and scope. [`TestActorNavigationHistory`](../../../../internal/smsengine/gui/editor/actor_navigation_test.go) checks the route in the workspace.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Edit shares the header format with Fit. The fixed origin gives this button a meaningful reset target. |
| Use and usability | Pass | The origin returns to the center and the part reads (0, 0). Edit uses 8× in the wide view and 6× in the compact view. |
| Undo | Pass | With the view change between edits, Undo removed the appended frame, then tile 1. |
| Redo | Pass | Both edits returned in order. Changing Loop after Undo cleared Redo. |
| Save | Pass | The failed write preserved A. A successful retry saved the part and frame without view state. |
| Discard changes | Pass | Cancel kept the branch. Replacement and close recovered the saved frame on reopen. |
| Runtime calls | Pass | Click clears Fit and pan and chooses zoom from viewport height. See the trace below. |
| Package imports | Pass | Direct edges checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The origin returns to the center and the part reads (0, 0). Edit uses 8× in the wide view and 6× in the compact view. |
| Repeated work | Each reset sets the same zoom for a given viewport height and clears prior pan. |
| Undo unit | The two surrounding edits each take one step. |
| Repeated activation | Retain the one-click reset from any corner. TestActorNavigationHistory checks for unexpected edits across modes. |
| Cancellation and focus | [Capture and focus checks](../142-fit/navigation.md#capture-and-focus) cover Escape, a focus transfer and returning from Entities. |

## Scenarios

### S01 — Edit at 1160 × 820

**Steps** Visit the lower left corner, use Edit twice and hover the player.

![Edit at 1160 × 820](S01.gif)

**Result** Pass. The origin returns to the center and the part reads (0, 0). Edit uses 8× in the wide view and 6× in the compact view.

### S02 — Edit at 848 × 620

**Steps** Visit the lower left corner, use Edit twice and hover the player.

![Edit at 848 × 620](S02.gif)

**Result** Pass. The origin returns to the center and the part reads (0, 0). Edit uses 8× in the wide view and 6× in the compact view.

## Code and packages

Click handles edit. It clears SpritePan before choosing an integer zoom, capped at the common maximum.

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) through [updateActors](../../../../internal/smsengine/gui/editor/actors.go) to [the handler](../../../../internal/smsengine/gui/editor/sprites/editor.go). [Layout](../../../../internal/smsengine/gui/editor/actorview/layout.go) supplies matching draw and hit bounds. The [canvas](../../../../internal/frontend/ui/canvas.go) provides the viewport. [History](../../../../internal/smsengine/gui/editor/history.go) observes the asset revision. [Save](../../../../internal/smsengine/gui/editor/assets.go) runs separately. Recordings show visible outcomes and tests inspect state.

```mermaid
sequenceDiagram
    participant Input
    participant Editor
    participant View
    participant History
    Input->>Editor: Edit header press
    alt Dialog or inline draft owns input
        Editor-->>Input: Keep view unchanged
    else Navigation accepted
        Editor->>View: Click clears Fit and pan and chooses zoom from viewport height
        View-->>Editor: Draw Edit result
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
    sprites --> ui
    editor --> ui
    ui --> interaction
    editor --> history
    editor --> project
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the zoom cap shared with wheel navigation. | sprites | Implemented | [Handler](../../../../internal/smsengine/gui/editor/sprites/editor.go) and TestActorNavigationHistory. |
| R02 | Workflow | Retain the one-click reset from any corner. | Sprites | Implemented | The origin returns to the center and the part reads (0, 0). Edit uses 8× in the wide view and 6× in the compact view. |

## File review

**Reviewer notes**

**Feedback log**

Scripted review only. No separate artist endorsement recorded.
