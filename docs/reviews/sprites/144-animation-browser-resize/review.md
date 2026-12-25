# M144 · Animation browser resize

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationBrowser`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** See a second row without losing the current animation.

## Standard and usability

Compare with [Project sprites](../140-delete-sprite/lifecycle.md). Pull the top handle up. Try both limits and change the window width with the last item selected.

The shared sprite browser grip exposed two rows. Drag capture stopped on release. The editor retained at least 240 pixels above the browser and a minimum browser height of 100. The active matching card stayed visible after reflow.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

The selected matching card survived both height limits. This is a view action. It created no history step. The edits on either side remained the Undo and Redo targets. Only confirmed edits persisted. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/actor_browser.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Browser
    Editor->>Browser: handleActorBrowser captures the grip and clamps browser height
    alt Pointer released
        Browser-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Browser-->>Editor: actorCards recomputes columns and reveals the selected row after resize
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
