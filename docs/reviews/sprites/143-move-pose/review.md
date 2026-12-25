# M143 · Move pose

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpriteFixedBoardControlsAndHistory`](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go)

**Pass on scripted checks.** Move a whole pose while keeping relative spacing.

## Standard and usability

The four-arrow toolbar action uses the common drag lifecycle. Its scope is the entire pose, independent of the previous selection.

Enable Move pose with Snap off and drag the second tile three pixels left and seven up.

Both offsets change by the same delta. The marker stays fixed. A move that pushes just one part outside the board rejects the entire operation.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

### Recovery

Watch Undo, Redo, a new branch, failed write, retry, close and reopen at [1160 × 820](S03.gif) and [848 × 620](S04.gif). Check the saved offsets in the [shared results](../143-canvas-bounds/parts.md).

## Undo, redo, save and discard

A whole-pose shift took one Undo. Redo applied the same delta. Escape and an invalid edge move added zero steps. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/sprites/canvas.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Sprites
    Workspace->>Sprites: movement requests Sprite.Move with index −1
    alt Cancelled or invalid operation
        Sprites-->>Workspace: Keep the prior pose and undo position
    else Normal route
        Sprites-->>Workspace: MoveParts validates all new footprints before Handle installs the pose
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
