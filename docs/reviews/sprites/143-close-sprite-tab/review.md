# M143 · Close sprite tab

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpriteTabsSaveOnlyActive`](../../../../internal/smsengine/gui/editor/sprite_tabs_test.go)

**Pass on scripted checks.** Hide a pose without discarding work.

## Standard and usability

Tiles and Sprites share the hover cross and dirty dot. The tab closes a view. Project deletion has its own button.

Close Gold coin while Player marker is active. Close Player marker, then reopen it from the bottom browser.

The first close keeps the active pose. The second selects the next tab. Player marker reopens with two parts. A single remaining document gives the row back to the canvas.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Closing kept the unsaved Hero rename. Saving after reopening it cleared the remaining project flag. Undo and Redo still crossed the previous edit. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/sprite_tabs.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Tabs
    Workspace->>Tabs: TabStrip.Show invokes the Close callback
    alt A dialog owns input
        Tabs-->>Workspace: Keep the current view and pose
    else Normal route
        Tabs-->>Workspace: Choose a neighbor if needed and forget the closed camera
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
