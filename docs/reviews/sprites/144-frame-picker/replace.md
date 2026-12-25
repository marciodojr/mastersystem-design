# M144 follow-up · Replace frame

[Picker review and checks](review.md) · [Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Tests](../../../../internal/smsengine/gui/editor/animation_picker_test.go)

**Pass on scripted checks.** Select row one and pick Blue gem. Check the button number and replace Gold coin. Repeat the action with the same pose. Compare the next row and the saved durations.

The button shows the one-based target row. Replacement retained 12 ticks and paused on the edited pose. Coin edge kept eight ticks. The repeat was disabled. As with a single-cell sprite replacement, one Undo restored the prior artwork.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Undo restored Gold coin and Redo reapplied Blue gem. A repeat added no step. See the [saved sequence and discard check](review.md#recovery).

## Runtime and imports

```mermaid
sequenceDiagram
    participant Workspace
    participant Browser
    Workspace->>Browser: Check that the selected sprite card is visible
    Browser->>Animations: EditFrame validates the source and selected row
    Animations->>State: Update the sprite ID, pause and reveal the frame
    State-->>Workspace: Changed advances the actor revision
    Workspace->>Project: Save the library on explicit Save
```

```mermaid
flowchart LR
    editor --> actorview
    editor --> ui
    actorview --> interaction
    editor --> animations
    animations --> actor
    editor --> history
    editor --> project
```
