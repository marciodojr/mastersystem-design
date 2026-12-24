# M143 · Snap

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpriteFixedBoardControlsAndHistory`](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go)

**Pass on scripted checks.** Change the step size independently of the grid.

## Standard and usability

The magnet uses the shared icon button beside Grid. Grid changes the guides. Snap changes placement and translation.

With a tile ready, turn Snap off, paint at a negative offset, turn it back on and paint to the left.

An unsnapped top left stays off-grid. A new snapped placement rounds down to the containing cell. Moving rounds the delta to whole cells and preserves existing sub-cell offsets.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Grid stayed hidden during a one-pixel move. Undo restored the old offset and Redo reapplied it. A snapped seven-pixel drag moved eight. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/sprites/editor.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Sprites
    Workspace->>Sprites: Click toggles State.Snap
    alt A dialog owns input
        Sprites-->>Workspace: Keep the current view and pose
    else Normal route
        Sprites-->>Workspace: placement snaps the anchor and movement rounds the delta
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
