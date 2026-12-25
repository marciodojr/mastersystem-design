# M144 · Next frame sprite

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationFrameLimits`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Change the artwork on one frame without changing its timing.

**Superseded.** The [direct picker](../144-frame-picker/review.md) replaced cycling after this review. The steps below document the earlier behavior.

## Standard and usability

Compare with [Sound timeline](../../../milestones/108-editor-references.md#visual-review). Hover over Next frame sprite, change Gold coin to Blue gem and undo. Cycle through the six poses and test a one-pose library.

The hint names the next pose. Only the selected frame changed. The last pose wraps to the first and one pose disables cycling. Reaching the sixth pose from the first took five edits. A direct chooser would reduce that cost in a large library.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Undo returned Blue gem to Gold coin without changing its duration. A successful change took one history step. Rejection preserved the current library and undo position. Save covers the project, including animation edits. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/animations/editor.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Timeline
    Editor->>Timeline: Handle checks for another pose and resolves nextSprite
    alt Only one pose
        Timeline-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Timeline-->>Editor: Replace only the selected frame sprite ID and retain ticks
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
