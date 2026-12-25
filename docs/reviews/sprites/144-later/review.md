# M144 · Later

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationTurn`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Move the selected hold to the end.

## Standard and usability

Compare with [Sound timeline](../../../milestones/108-editor-references.md#visual-review). Move Gold coin from the middle to the end, try Later again, then undo. Repeat on a long timeline.

Gold coin retained its 11 ticks. The last row disabled Later. The next Undo reversed the successful move. Scrolling to the controls and moving a distant row revealed its destination.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

Failed write, retry and discard at [1160 × 820](S03.gif) and [848 × 620](S04.gif).

## Undo, redo, save and discard

A blocked Later preserved Redo. A successful change took one history step. Rejection preserved the current library and undo position. Save covers the project, including animation edits. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/animations/editor.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Timeline
    Editor->>Timeline: Handle checks for a following frame
    alt Last frame
        Timeline-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Timeline-->>Editor: Swap both Frame values and reveal the later position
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
