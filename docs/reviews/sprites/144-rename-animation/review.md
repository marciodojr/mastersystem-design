# M144 · Rename animation

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationNameAndDependency`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Identify the pickup sequence before changing its name.

## Standard and usability

Compare with [Project sprites](../140-delete-sprite/lifecycle.md). Filter for spin. Hover over the pencil, open Rename, type Abort and press Escape.

The hover label included Coin spin. The shared text field selected its name. Like Rename sprite, Escape restored the original without adding a history step.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Escape discarded the draft. This is a view action. It created no history step. The edits on either side remained the Undo and Redo targets. Only confirmed edits persisted. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/animations/editor.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Library
    Editor->>Library: EditLibrary opens the selected name in a draft
    alt No visible target
        Library-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Library-->>Editor: Select all text and keep the active ID until confirmation
        Note over Editor,Library: No revision or project write
    end
```

```mermaid
flowchart LR
    editor --> animations
    animations --> actorview
    animations --> actor
    actorview --> ui
```
