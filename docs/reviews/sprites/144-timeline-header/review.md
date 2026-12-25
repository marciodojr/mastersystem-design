# M144 · Timeline header

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationTimeline`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Recover a distant selected frame after folding the timeline.

## Standard and usability

Compare with [Sprite details](../143-sprite-details-header/review.md). Select frame 127, return to the header, collapse and reopen it.

The collapsed header read 127 of 127. Reopening previously left the selected row offscreen. A one-time reveal now restores that row without locking manual scroll or changing playback.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

The 127th frame remained selected during playback. This is a view action. It created no history step. The edits on either side remained the Undo and Redo targets. Only confirmed edits persisted. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/actorview/inspector.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Inspector
    Editor->>Inspector: Inspector.Handle toggles the Timeline expansion
    alt Timeline remains collapsed
        Inspector-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Inspector-->>Editor: The next actorLayout reveals the selected row once
        Note over Editor,Inspector: No revision or project write
    end
```

```mermaid
flowchart LR
    editor --> actorview
    editor --> ui
    actorview --> ui
    ui --> interaction
```
