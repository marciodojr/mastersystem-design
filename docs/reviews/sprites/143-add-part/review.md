# M143 · Add part

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpriteBoardCapacity`](../../../../internal/smsengine/gui/editor/sprite_parts_test.go)

**Pass on scripted checks.** Place the final available part and retry an over-budget operation.

## Standard and usability

The press previews a tile like a movable Tiles placement. A group stamp remains one operation, including its occupied cells.

Start with 63 parts. Press on empty canvas, drag to the next cell, release and try a 65th part.

The ghost followed the pointer. Only the release added a part. The next placement produced a warning and kept the pose at 64. A matching cell can still be replaced at capacity.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

The failed 65th placement left the last successful edit on top. Undo and Redo crossed 63 and 64. The saved order survived reopening. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/sprites/canvas.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Sprites
    Workspace->>Sprites: Handle tracks an empty tile press until release
    alt Cancelled or invalid operation
        Sprites-->>Workspace: Keep the prior pose and undo position
    else Normal route
        Sprites-->>Workspace: Sprite.Place returns the new pose and a mask including bit 63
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
