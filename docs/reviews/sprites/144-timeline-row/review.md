# M144 · Timeline row

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationTimeline`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Identify a pose and duration near the end of a long sequence.

## Standard and usability

Compare with [Sound timeline](../../../milestones/108-editor-references.md#visual-review). Start on frame 1. Drag the outer thumb to the bottom and select frame 127. Check the footer. Exercise each intermediate row with the wheel.

Like the Sound timeline, each entry shows position and timing. Here each row also names a pose. Selection pauses playback and displays the edited pose. The last row showed Player marker for three ticks in the desktop fixture.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

After visiting all 127 rows, undoing Earlier returned to clean. This is a view action. It created no history step. The edits on either side remained the Undo and Redo targets. Only confirmed edits persisted. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/animations/editor.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Timeline
    Editor->>Timeline: Handle tests the clipped FrameRow bounds
    alt Click in a gap or outside the clip
        Timeline-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Timeline-->>Editor: Select the row and reset preview ticks without changing the sequence
        Note over Editor,Timeline: No revision or project write
    end
```

```mermaid
flowchart LR
    editor --> animations
    animations --> actorview
    animations --> actor
    actorview --> ui
```
