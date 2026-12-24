# M143 · Canvas bounds

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpriteBoardCapacity`](../../../../internal/smsengine/gui/editor/sprite_parts_test.go)

**Pass on scripted checks.** Fill the last valid cell without clipping it.

## Standard and usability

Like Map, the board has a visible boundary. Sprite offsets are signed and each incoming 8 × 8 footprint must fit.

In a 63-part fixture, undo the addition, disable Snap and use the overview to reach the right edge. Try x = 121, then x = 120.

The first footprint was rejected in full. The second fit and survived a save. Unit tests cover all four edges, legacy +127 overhangs and a multi-cell stamp that straddles an edge.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

The rejected drop and an invalid whole-pose translation added no undo steps. One Undo restored 63 parts and Redo restored 64. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/sprites/canvas.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Sprites
    Workspace->>Sprites: placement calls Sprite.Place with the proposed anchor
    alt Cancelled or invalid operation
        Sprites-->>Workspace: Keep the prior pose and undo position
    else Normal route
        Sprites-->>Workspace: checkFootprint rejects the entire candidate before place commits
        Note over Workspace,Sprites: One step for a changed pose, none for selection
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
