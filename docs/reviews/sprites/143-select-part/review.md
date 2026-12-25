# M143 · Select part

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpritePartRemoval`](../../../../internal/smsengine/gui/editor/sprite_parts_test.go)

**Pass on scripted checks.** Choose one of two overlapping parts without painting.

## Standard and usability

Like the foreground object in a Map stack, a single click targets one part. Sprites tests 8 × 8 footprints in reverse draw order.

Clear the brush and overlap the tile at x = 7 with the marker. Click the shared strip, then the exposed marker.

The later part wins the shared pixel. The next click selects the marker alone. Snap changes neither hit test nor draw order.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Clicking Blue gem at (6, 1) selected only the sparkle. Undo of Delete restored its selection. Selecting the gem and deleting it instead cleared Redo. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/sprites/selection.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Sprites
    Workspace->>Sprites: beginSelection calls partAt with the unsnapped point
    alt A dialog owns input
        Sprites-->>Workspace: Keep the current view and pose
    else Normal route
        Sprites-->>Workspace: setSelection updates the mask and the current part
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
