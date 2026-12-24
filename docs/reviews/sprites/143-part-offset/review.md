# M143 · Part offset

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpriteHoverReadout`](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go)

**Pass on scripted checks.** Read a position without changing the target.

## Standard and usability

The footer follows Tiles hover feedback. The readout uses signed coordinates relative to the sprite anchor.

Hover over both overlapping tiles and then empty background. Compare the footer while dragging.

The footer follows the topmost footprint and shows its effective coordinates. Empty selection space gives selection instructions. In placement mode empty space shows a dash.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

A legacy pose reported negative Y values without rewriting its origin. Hovering over a different part before Delete did not change the selected part restored by Undo. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/sprites/canvas.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Sprites
    Workspace->>Sprites: CanvasStatus maps the cursor through board.point
    alt A dialog owns input
        Sprites-->>Workspace: Keep the current view and pose
    else Normal route
        Sprites-->>Workspace: partAt and Sprite.Offset read the displayed part or preview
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
