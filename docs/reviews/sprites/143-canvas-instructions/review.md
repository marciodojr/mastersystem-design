# M143 · Canvas instructions

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpritePartRemoval`](../../../../internal/smsengine/gui/editor/sprite_parts_test.go)

**Pass on scripted checks.** Predict the next action before clicking.

## Standard and usability

The shared canvas status line replaces editing instructions while text owns input, as in other workspace fields.

Move off the canvas with Tiles armed, toggle Move pose and open Rename.

The footer distinguishes paint and drag, moving the whole pose and confirming or cancelling text. The selection footer names Delete. A live box shows the proposed count.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

A focused name field consumed input. The next valid removal after cancellation was the first undo step. Hover and hints kept Redo available. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/sprites/canvas.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Sprites
    Workspace->>Sprites: drawActors supplies the mode instructions
    alt A dialog owns input
        Sprites-->>Workspace: Keep the current view and pose
    else Normal route
        Sprites-->>Workspace: CanvasStatus prioritizes the field and live preview over the fallback
        Note over Workspace,Sprites: View state only, no actor revision or write
    end
```

```mermaid
flowchart LR
    editor --> sprites
    sprites --> actorview
    sprites --> actor
    sprites --> ui
    sprites --> interaction
    editor --> history
    history --> actor
```
