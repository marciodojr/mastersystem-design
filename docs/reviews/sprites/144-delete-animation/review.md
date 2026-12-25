# M144 · Delete animation

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationBrowser`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Protect a pickup while removing an unused sequence.

## Standard and usability

Compare with [Project sprites](../140-delete-sprite/lifecycle.md). Try deleting Coin spin, then create and delete a spare. Undo and redo the deletion. Repeat with two filtered matches.

The old compact warning clipped the dependency. The shared sprite warning now shows spinning-coin. Deleting a filtered match selects the next match or the preceding one. Removing the only match clears the filter. A second rapid click leaves the new selection intact.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

Before the fix, the compact warning clipped the entity ID at [1160 × 820](S03.gif) and [848 × 620](S04.gif).

## Undo, redo, save and discard

Undo restored the deleted match. A blocked deletion preserved Redo. A successful change took one history step. Rejection preserved the current library and undo position. Save covers the project, including animation edits. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/animations/editor.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Library
    Editor->>Library: EditLibrary calls Library.RemoveAnimation to check entity references
    alt Referenced by an entity
        Library-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Library-->>Editor: Remove only an unused ID and reveal the next matching card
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
