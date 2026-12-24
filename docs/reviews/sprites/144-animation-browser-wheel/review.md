# M144 · Animation browser wheel

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationBrowser`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Return to the last animation after inspecting a pose.

## Standard and usability

Compare with [Project sprites](../140-delete-sprite/lifecycle.md). Wheel to the end, select Turn 30, visit Sprites, return and delete the spare sequence.

As in Project sprites, the wheel stayed in the card list. The last matching row remained visible on return. Deleting its final card selected the previous entry and clamped the list.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Undo restored the deleted sequence. This is a view action. It created no history step. The edits on either side remained the Undo and Redo targets. Only confirmed edits persisted. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/actor_browser.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Browser
    Editor->>Browser: Accumulate wheel motion in Browser and update First
    alt List at its boundary
        Browser-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Browser-->>Editor: Reveal the active match when the mode changes
        Note over Editor,Browser: No revision or project write
    end
```

```mermaid
flowchart LR
    editor --> actorview
    editor --> ui
    actorview --> ui
    ui --> interaction
```
