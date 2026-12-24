# M144 · Add frame

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationFrameLimits`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Know which pose will be appended from the middle of a sequence.

**Location update.** Add frame now lives in the [bottom Sprites tab](../144-frame-picker/review.md). The original inspector check follows.

## Standard and usability

Compare with [Sound timeline](../../../milestones/108-editor-references.md#visual-review). Select Gold coin in row two of Turn. Read Add frame, click, undo and redo. Try again at the frame and tick ceilings.

The hint named Player marker in the desktop run. Add appended an eight-tick frame at the end and selected it. The source is the pose chosen in Sprites. An exact total of 65,535 ticks passed. The next append and frame 128 were blocked.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

The 127-frame limit at [1160 × 820](S03.gif) and [848 × 620](S04.gif).

## Undo, redo, save and discard

Undo restored the middle selection. A subsequent Remove cleared Redo. A successful change took one history step. Rejection preserved the current library and undo position. Save covers the project, including animation edits. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/animations/editor.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Timeline
    Editor->>Timeline: Handle checks source, frame count and total duration
    alt Frame or tick limit reached
        Timeline-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Timeline-->>Editor: Append one eight-tick frame and reveal the new last row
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
