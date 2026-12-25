# M143 · Select parts

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpriteEditPlacedParts`](../../../../internal/smsengine/gui/editor/sprite_source_test.go)

**Pass on scripted checks.** Reorganize artwork from several placements.

## Standard and usability

The Tiles selection icon and Shift+M enter the tool. Ctrl or Command toggles membership. Successful stamps start with their placed parts selected.

Press Escape and drag a box from empty space across both parts. Drag a selected part to move the pair.

The box reports the pending count. On release both outlines stay selected. Either part can be the handle. A reverse box also selects separate tiles from a group.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

The drag restored both parts and mask on Undo and Redo. Toggle-click and toggle-box produced distinct masks. Deleting every part was refused. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/sprites/selection.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Sprites
    Workspace->>Sprites: Handle starts a box or a translation
    alt Cancelled or invalid operation
        Sprites-->>Workspace: Keep the prior pose and undo position
    else Normal route
        Sprites-->>Workspace: boxSelection intersects each footprint and MoveParts applies one delta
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
