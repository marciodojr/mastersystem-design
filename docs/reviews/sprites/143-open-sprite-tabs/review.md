# M143 · Open sprite tabs

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpriteTabOverflowAndFrameSource`](../../../../internal/smsengine/gui/editor/sprite_tabs_test.go)

**Pass on scripted checks.** Switch between poses and return to a changed one without losing the view.

## Standard and usability

Tiles uses the same document strip. Recalculate the visible range on resize, while keeping ordinary wheel scrolling independent of the selected ID.

Add a part to Player marker. Open the other visible cards until the tab strip overflows. Scroll back and choose Player marker.

The selected tab and browser card follow the same ID. The dot stays with Player marker. Its Edit view returns with the extra part. The last open pose stays visible after a wide window shrinks.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Undo of Delete reopened the renamed copy. Redo pruned it. After Undo, Add frame took the restored ID for eight ticks and cleared Redo. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/sprite_tabs.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Tabs
    Workspace->>Tabs: TabStrip.Show routes selection to selectSprite
    alt A dialog owns input
        Tabs-->>Workspace: Keep the current view and pose
    else Normal route
        Tabs-->>Workspace: syncSpriteTabs saves the old camera and reveals the new ID
        Note over Workspace,Tabs: View state only, no actor revision or write
    end
```

```mermaid
flowchart LR
    editor --> ui
    editor --> actorview
    editor --> actor
    ui --> interaction
    editor --> history
    history --> actor
```
