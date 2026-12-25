# M143 · Delete key

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpritePartRemoval`](../../../../internal/smsengine/gui/editor/sprite_parts_test.go)

**Pass on scripted checks.** Remove a selection safely and keep one part.

## Standard and usability

Like Tiles, Delete acts on selected content. The pointer must be inside the editing viewport. A sprite must retain one part.

Select the marker and right-click the coin. Move over blank canvas and press Delete. Select the last tile and try Delete again. Undo.

Only the selected marker disappears. The last tile remains with an explanation. A field, the footer and a cleared selection block deletion.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Undo restored the sparkle and its selection. Redo removed only that part. A different Delete branched and Save sprite preserved the remaining sparkle. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/sprites/selection.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Sprites
    Workspace->>Sprites: Handle chooses the selection mask or single selected part
    alt Cancelled or invalid operation
        Sprites-->>Workspace: Keep the prior pose and undo position
    else Normal route
        Sprites-->>Workspace: deleteParts checks the remaining count before filtering in draw order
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
