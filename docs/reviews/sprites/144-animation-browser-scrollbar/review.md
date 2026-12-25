# M144 · Animation browser scrollbar

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationBrowser`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Reach the last sequence without changing the canvas.

## Standard and usability

Compare with [Project sprites](../140-delete-sprite/lifecycle.md). Click the lower track, return to the start and drag the thumb down. Switch tabs and come back.

The same CanvasScroll used in Sprites reached the final row by either route. Releasing the thumb ended capture. Returning from Tiles revealed the active matching card.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

A tab change revealed the selected match again. This is a view action. It created no history step. The edits on either side remained the Undo and Redo targets. Only confirmed edits persisted. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/actor_browser.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Browser
    Editor->>Browser: CanvasScroll.Update handles track clicks and thumb drags
    alt No overflow
        Browser-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Browser-->>Editor: Clamp First to available rows and release capture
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
