# M143 · Patterns and bytes

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpriteSourceBank`](../../../../internal/smsengine/gui/editor/sprite_source_test.go)

**Pass on scripted checks.** Estimate pattern storage independently of part count.

## Standard and usability

The estimate follows ROMKit encoding. Like Tiles usage, it measures pattern data. It cannot predict remaining scene-wide sprite capacity.

Compare two different tiles, undo, repeat the marker and add the other pattern again.

Two copies of tile 3 use one slot and 32 bytes. Adding tile 1 gives three parts, two patterns and 64 bytes. A high project slot mapped to the same low slot counts once.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Undo and Redo changed the footprint from 64 to 32 bytes and back. The saved project retained the original tile indices. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/sprites/editor.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Sprites
    Workspace->>Sprites: Render requests PatternSummary for the active pose
    alt A dialog owns input
        Sprites-->>Workspace: Keep the current view and pose
    else Normal route
        Sprites-->>Workspace: SpriteSlot resolves each reference before counting distinct encoded slots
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
