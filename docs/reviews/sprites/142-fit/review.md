# M142 · Fit

[Checklist](../../../milestones/sprites-control-checklist.md#m142) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Pass on scripted checks. No unaided artist trial.

## Process

Inspect the four corner gems together with the player’s anchor.

## Starting point

With the M142 changes on `796091f3`, open a disposable Pickup Room A with its own library under Linux Xvfb. Start with saved player-marker, pattern 3 at the origin, clean history and no pending text. Add distant parts to the fixture for edge checks. Use a separate project B in the replacement test.

## Control

Fit in the board header. Sprites only. Animations uses a separate preview. Compare with [Map](../../../../internal/smsengine/gui/editor/maps/viewport.go) and the [shared canvas](../../../frontend-guide.md#shared-editor-canvas).

## Expected behavior

Show the complete 256 × 256 board and both axes without changing the pose. Keep asset IDs, offsets, frames, history and disk unchanged during navigation. An active name or duration field owns input until confirmation or cancellation.

## Validation method

Exercise the control between edits at 1160 × 820 and 848 × 620. Compare the screen, command state and stored assets. Repeat the gesture and check rejection, focus, recovery and retry through workspace dispatch.

See [navigation and recovery](../142-fit/navigation.md) for paced captures, disk checks and scope. [`TestActorNavigationHistory`](../../../../internal/smsengine/gui/editor/actor_navigation_test.go) checks the route in the workspace.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | This header button reserves axis label space around the board. Map has no fixed sprite origin to label. |
| Use and usability | Pass | The whole board fits with signed X and Y labels, a center cross and no overview. Repeating Fit leaves the same projection. |
| Undo | Pass | With the view change between edits, Undo removed the appended frame, then tile 1. |
| Redo | Pass | Both edits returned in order. Changing Loop after Undo cleared Redo. |
| Save | Pass | The failed write preserved A. A successful retry saved the part and frame without view state. |
| Discard changes | Pass | Cancel kept the branch. Replacement and close recovered the saved frame on reopen. |
| Runtime calls | Pass | Click sets Fit and clears SpritePan. See the trace below. |
| Package imports | Pass | Direct edges checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The whole board fits with signed X and Y labels, a center cross and no overview. Repeating Fit leaves the same projection. |
| Repeated work | Fit assigns the same view on each press. A negative zoom wheel at Fit cannot shrink it again. |
| Undo unit | The two surrounding edits each take one step. |
| Repeated activation | Use Fit to compare edge parts before a move. TestActorNavigationHistory checks for unexpected edits across modes. |
| Cancellation and focus | [Capture and focus checks](../142-fit/navigation.md#capture-and-focus) cover Escape, a focus transfer and returning from Entities. |

## Scenarios

### S01 — Fit at 1160 × 820

**Steps** From a distant corner choose Fit and repeat it.

![Fit at 1160 × 820](S01.gif)

**Result** Partial. The recording starts in Fit. It shows an unchanged repeated press. S03 verifies the return from a corner.

### S02 — Fit at 848 × 620

**Steps** From a distant corner choose Fit and repeat it.

![Fit at 848 × 620](S02.gif)

**Result** Pass. The whole board fits with signed X and Y labels, a center cross and no overview. Repeating Fit leaves the same projection.

### S03 — Return from the top left at 1160 × 820

**Steps** Open Edit, jump to the corner and choose Fit.

![Return from the top left at 1160 × 820](S03.gif)

**Result** Pass. The whole board fits with signed X and Y labels, a center cross and no overview. Repeating Fit leaves the same projection.

### S04 — Navigation between two edits at 1160 × 820

**Steps** Place a tile, review the board, add a frame, undo twice and redo twice. Deny Save, restore access, save and undo once. Cancel close, discard on close and reopen A.

![Navigation between two edits at 1160 × 820](S04.gif)

**Result** Pass. The saved eighth part is tile 1 at (8, 0). Coin spin ends with player-marker for eight ticks. Discard keeps the saved third frame.

## Code and packages

Click handles fit. The board uses the smaller available scale and skips the scrollbars.

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) through [updateActors](../../../../internal/smsengine/gui/editor/actors.go) to [the handler](../../../../internal/smsengine/gui/editor/sprites/editor.go). [Layout](../../../../internal/smsengine/gui/editor/actorview/layout.go) supplies matching draw and hit bounds. The [canvas](../../../../internal/frontend/ui/canvas.go) provides the viewport. [History](../../../../internal/smsengine/gui/editor/history.go) observes the asset revision. [Save](../../../../internal/smsengine/gui/editor/assets.go) runs separately. Recordings show visible outcomes and tests inspect state.

```mermaid
sequenceDiagram
    participant Input
    participant Editor
    participant View
    participant History
    Input->>Editor: Fit header press
    alt Dialog or inline draft owns input
        Editor-->>Input: Keep view unchanged
    else Navigation accepted
        Editor->>View: Click sets Fit and clears SpritePan
        View-->>Editor: Draw Fit result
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
| R01 | Code | Keep the projection and its inverse together in sprites/canvas.go. | sprites | Implemented | [Handler](../../../../internal/smsengine/gui/editor/sprites/editor.go) and TestActorNavigationHistory. |
| R02 | Workflow | Use Fit to compare edge parts before a move. | Sprites | Implemented | The whole board fits with signed X and Y labels, a center cross and no overview. Repeating Fit leaves the same projection. |

## File review

**Reviewer notes**

**Feedback log**

Scripted review only. No separate artist endorsement recorded.
