# M144 · Remove

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationFrameLimits`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Drop a frame without deleting its pose.

## Standard and usability

Compare with [Sound timeline](../../../milestones/108-editor-references.md#visual-review). Remove the middle row, then the last. Try the only remaining row. Test removal of the first separately.

The successor took the selected position, or the previous row when removing the last. Like the last-part guard in Sprites, the last frame stayed protected and the hover label explained why.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Undo restored the middle frame and the saved copy retained all three rows. A successful change took one history step. Rejection preserved the current library and undo position. Save covers the project, including animation edits. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/animations/editor.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Timeline
    Editor->>Timeline: Handle rejects removal of the only frame
    alt Only one frame
        Timeline-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Timeline-->>Editor: Delete the selected row and clamp the selected position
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
