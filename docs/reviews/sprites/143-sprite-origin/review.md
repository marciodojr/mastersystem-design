# M143 · Sprite origin

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpriteHoverReadout`](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go)

**Pass on scripted checks.** Check where the game anchor stays while rearranging artwork.

## Standard and usability

Like the Tiles position footer, the value is read-only. Legacy origin values remain intact when a pose is inspected.

Hover across a shifted pair and click the coordinate footer.

The offset changes with the hovered tile. The anchor stays (0, 0). Clicking the footer opens no field and creates no edit.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Footer clicks preserved the selected part and clean history. Undo and Redo changed the pose, leaving the effective anchor at zero. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/sprites/canvas.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Sprites
    Workspace->>Sprites: CanvasStatus computes the effective offset
    alt A dialog owns input
        Sprites-->>Workspace: Keep the current view and pose
    else Normal route
        Sprites-->>Workspace: The footer lies outside the viewport used by Handle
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
