# M144 · Animation name field

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationNameAndDependency`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Correct a bad name in place and keep the entity reference.

## Standard and usability

Compare with [Project sprites](../140-delete-sprite/lifecycle.md). Clear the selected name and confirm. Enter Pivot in the retained field and confirm again. Check the filtered list and the saved pickup.

Blank input used to dismiss the draft. The field now stays open with a reason. It accepts single-line paste, rejects multiline input and clears a filter that would hide the renamed card. The spinning-coin entity still uses coin-spin.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

Before the fix, a blank entry closed the field at [1160 × 820](S03.gif) and [848 × 620](S04.gif).

## Undo, redo, save and discard

Undo restored Coin spin and Redo restored Pivot with the same ID. A successful change took one history step. Rejection preserved the current library and undo position. Save covers the project, including animation edits. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/actors.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Library
    Editor->>Library: EditLine edits the draft and finishActorField trims the result
    alt Blank or cancelled name
        Library-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Library-->>Editor: FinishField changes only the name and reveals the matching card
        Editor->>History: Record the changed actor revision
        Editor->>Project: Write the actor library on Save
    end
```

```mermaid
flowchart LR
    editor --> animations
    animations --> actorview
    animations --> actor
    actorview --> ui
    editor --> history
    history --> actor
    editor --> project
    project --> actor
```
