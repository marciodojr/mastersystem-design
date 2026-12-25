# M143 · Dimensions and parts

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpritePartWorkflow`](../../../../internal/smsengine/gui/editor/sprite_parts_test.go)

**Pass on scripted checks.** Tell how far a pose extends across empty cells.

## Standard and usability

Like the Tiles size caption, dimensions use artwork pixels. The sprite card separately counts parts, including overlapping ones.

Place a tile beside the marker and another one beyond a gap to its left.

The header grows from 16 × 8 to 32 × 8 while the card reaches three parts. A one-pixel overlap reduces the corresponding three-part test pose from 24 to 23 pixels wide.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Undo of the one-pixel overlap restored 24 × 8. Redo and reopening restored 23 × 8. Translation of a whole pose leaves its dimensions unchanged. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/actors.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Browser
    Workspace->>Browser: drawActors reads Sprite.Bounds for the active pose
    alt A dialog owns input
        Browser-->>Workspace: Keep the current view and pose
    else Normal route
        Browser-->>Workspace: drawActorBrowser presents the card dimensions and part count
        Note over Workspace,Browser: View state only, no actor revision or write
    end
```

```mermaid
flowchart LR
    editor --> actor
    editor --> actorview
    editor --> ui
    actorview --> ui
    editor --> history
    history --> actor
```
