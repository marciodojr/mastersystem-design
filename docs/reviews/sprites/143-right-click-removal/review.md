# M143 · Right-click removal

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpritePartRemoval`](../../../../internal/smsengine/gui/editor/sprite_parts_test.go)

**Disabled at the artist’s request. Pass covers the absence of destructive behavior.** Avoid deleting artwork while inspecting a location.

## Standard and usability

The artist requested removal of this shortcut. Tiles and Map use secondary clicks for context-specific operations. A distant selection must never be destroyed here.

With tile 1 armed, right-click blank space, the marker and the placed coin. Repeat with an explicit selection.

All clicks leave the composition and selection intact. Right-click during a drag cancels its preview. Delete is the only part-removal command.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

### Before the fix

On `b56e83a9`, a secondary click over empty canvas removed the selected coin. See [1160 × 820](S03.gif) and [848 × 620](S04.gif). The artist chose to disable secondary-click removal entirely. The regression check covers selection mode and an armed tile. [Delete](../143-delete-key/review.md) remains available.

## Undo, redo, save and discard

Right-clicking an overlap, the selected part and blank space added no step and preserved Redo. The next Delete removed the selection. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/sprites/canvas.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Sprites
    Workspace->>Sprites: Handle treats a secondary press during a drag as cancellation
    alt Active preview
        Sprites-->>Workspace: Cancel the gesture and retain the committed parts
    else Normal route
        Sprites-->>Workspace: Idle right-click bypasses deletion and startsEdit creates no removal checkpoint
        Note over Workspace,Sprites: No change to parts, disk or redo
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
