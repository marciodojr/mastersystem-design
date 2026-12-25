# M144 · Copy animation

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationTurn`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Try a different order and timing without changing the source.

## Standard and usability

Compare with [Project sprites](../140-delete-sprite/lifecycle.md). Copy Turn. Move the middle frame to the end and then to the front. Set its duration to 17 and compare the two cards.

Copy follows Copy sprite. Turn retained 3, 11 and 18 ticks. The copy held 17, 3 and 18 ticks, shared the pose IDs and had a separate frame slice. A rapid second press made one copy.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Changing the copy left Turn intact after reopening. A successful change took one history step. Rejection preserved the current library and undo position. Save covers the project, including animation edits. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/animations/editor.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Library
    Editor->>Library: EditLibrary clones the frame slice and allocates a new ID
    alt No visible source or library full
        Library-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Library-->>Editor: Select the copy at its first frame with preview stopped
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
