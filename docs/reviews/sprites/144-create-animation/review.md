# M144 · Create animation

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationEmptyAndFilteredDelete`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Start a sequence from the intended pose.

## Standard and usability

Compare with [Project sprites](../140-delete-sprite/lifecycle.md). Choose Player marker in Sprites and return. Hover over Create, use it and check both the first row and Loop. Repeat with no source pose.

Like Create sprite, the hint names its source. The first frame used Player marker for eight ticks with Loop on. A project without sprites offered a reason and made no edit. A rapid second press created no duplicate.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Undo removed the new ID and Redo restored it. A successful change took one history step. Rejection preserved the current library and undo position. Save covers the project, including animation edits. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/animations/editor.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Library
    Editor->>Library: EditLibrary builds the first frame from SelectedSprite
    alt Missing sprite or library full
        Library-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Library-->>Editor: Append a new ID and reset playback, filter and scroll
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
