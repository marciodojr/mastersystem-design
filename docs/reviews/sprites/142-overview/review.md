# M142 · Overview

[Checklist](../../../milestones/sprites-control-checklist.md#m142) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Pass on scripted checks. No unaided artist trial.

## Process

Visit every corner without adding a part. Try to drop tile 1 on the inset border.

## Starting point

With the M142 changes on `796091f3`, open a disposable Pickup Room A with its own library under Linux Xvfb. Start with saved player-marker, pattern 3 at the origin, clean history and no pending text. Add distant parts to the fixture for edge checks. Use a separate project B in the replacement test.

## Control

64 × 64 inset in the upper right of an overflowing board. Sprites only. Animations uses a separate preview. Compare with [Map](../../../../internal/smsengine/gui/editor/maps/viewport.go) and the [shared canvas](../../../frontend-guide.md#shared-editor-canvas).

## Expected behavior

Click near every corner and check that the last full tile is reachable without placing a part. Keep asset IDs, offsets, frames, history and disk unchanged during navigation. An active name or duration field owns input until confirmation or cancellation.

## Validation method

Exercise the control between edits at 1160 × 820 and 848 × 620. Compare the screen, command state and stored assets. Repeat the gesture and check rejection, focus, recovery and retry through workspace dispatch.

See [navigation and recovery](../142-fit/navigation.md) for paced captures, disk checks and scope. [`TestSpriteOverviewExcludesEdits`](../../../../internal/smsengine/gui/editor/actor_navigation_test.go) checks the route in the workspace.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The overview is specific to the signed board. Its four-pixel frame covers the canvas just like the map inside it. |
| Use and usability | Pass | The inset marker follows the view. All four full tile footprints are reachable, including the one beneath the upper right inset. |
| Undo | Pass | With the view change between edits, Undo removed the appended frame, then tile 1. |
| Redo | Pass | Both edits returned in order. Changing Loop after Undo cleared Redo. |
| Save | Pass | The failed write preserved A. A successful retry saved the part and frame without view state. |
| Discard changes | Pass | Cancel kept the branch. Replacement and close recovered the saved frame on reopen. |
| Runtime calls | Pass | Navigate consumes the inset and limits SpritePan. See the trace below. |
| Package imports | Pass | Direct edges checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The inset marker follows the view. All four full tile footprints are reachable, including the one beneath the upper right inset. |
| Repeated work | Corner presses replace the current view offset. Holding the button does not repeatedly place a part. |
| Undo unit | The two surrounding edits each take one step. |
| Repeated activation | Allow navigation only inside the inset and protect the entire frame from edits. TestActorNavigationHistory checks for unexpected edits across modes. |
| Cancellation and focus | [Capture and focus checks](../142-fit/navigation.md#capture-and-focus) cover Escape, a focus transfer and returning from Entities. |

## Scenarios

### S01 — Overview at 1160 × 820

**Steps** Visit upper left, upper right, lower right, lower left and center. Check that each gem clears the inset.

![Overview at 1160 × 820](S01.gif)

**Result** Pass. The inset marker follows the view. All four full tile footprints are reachable, including the one beneath the upper right inset.

### S02 — Overview at 848 × 620

**Steps** Visit upper left, upper right, lower right, lower left and center. Check that each gem clears the inset.

![Overview at 848 × 620](S02.gif)

**Result** Pass. The inset marker follows the view. All four full tile footprints are reachable, including the one beneath the upper right inset.

### S03 — Original release at 848 × 620

**Steps** At 8× drag tile 1 from empty space to the left frame of the inset. Release and move away.

![Original release at 848 × 620](S03.gif)

**Result** Fail. An eighth part appeared and A became dirty.

### S04 — Retest at 848 × 620

**Steps** At 8× drag tile 1 from empty space to the left frame of the inset. Release and move away.

![Retest at 848 × 620](S04.gif)

**Result** Pass. The ghost clears on the border. Seven parts remain and A stays clean.

## Code and packages

Navigate clamps the target through the host viewport. Handle checks the same frame on a captured release before it can call place.

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) through [updateActors](../../../../internal/smsengine/gui/editor/actors.go) to [the handler](../../../../internal/smsengine/gui/editor/sprites/canvas.go). The [canvas](../../../../internal/frontend/ui/canvas.go) provides the viewport. [History](../../../../internal/smsengine/gui/editor/history.go) observes the asset revision. [Save](../../../../internal/smsengine/gui/editor/assets.go) runs separately. Recordings show visible outcomes and tests inspect state.

```mermaid
sequenceDiagram
    participant Input
    participant Editor
    participant View
    participant History
    Input->>Editor: Press inset or release drag at its edge
    alt Dialog or inline draft owns input
        Editor-->>Input: Keep view unchanged
    else Navigation accepted
        Editor->>View: Navigate consumes the inset and limits SpritePan
        View-->>Editor: Draw Overview result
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
| R01 | Code | Use board.hitsOverview for navigation, releases, status and previews. | sprites | Implemented | [Handler](../../../../internal/smsengine/gui/editor/sprites/canvas.go) and TestSpriteOverviewExcludesEdits. |
| R02 | Workflow | Allow navigation only inside the inset and protect the entire frame from edits. | Sprites | Implemented | The inset marker follows the view. All four full tile footprints are reachable, including the one beneath the upper right inset. |

## File review

**Reviewer notes**

**Feedback log**

Scripted review only. No separate artist endorsement recorded.
