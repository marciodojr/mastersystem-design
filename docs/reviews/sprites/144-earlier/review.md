# M144 · Earlier

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationTimeline`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Move a longer hold toward the beginning.

## Standard and usability

Compare with [Sound timeline](../../../milestones/108-editor-references.md#visual-review). Move Gold coin toward the first row. Try Earlier at the first row and compare history.

The complete frame moved one position with its 11 ticks. The first row disabled Earlier. The original false dirty flag did not recur. Like the Sound timeline, order and timing stay together.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Undo returned the 127th frame to the end. A successful change took one history step. Rejection preserved the current library and undo position. Save covers the project, including animation edits. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/animations/editor.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Timeline
    Editor->>Timeline: Handle checks for a preceding frame
    alt First frame
        Timeline-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Timeline-->>Editor: Swap both Frame values and follow the moved row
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
