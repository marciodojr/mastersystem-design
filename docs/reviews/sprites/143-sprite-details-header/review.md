# M143 · Sprite details header

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpritePartWorkflow`](../../../../internal/smsengine/gui/editor/sprite_parts_test.go)

**Pass on scripted checks.** Check cost without giving up the picker.

## Standard and usability

The shared expansion header uses the same hit area and plus or minus marker as Import. The compact summary avoids truncating the count.

Collapse Sprite details if open. Add a second part and expand it again.

The compact header now shows the live part count. Hover identifies pattern cost and preview colors. Opening reveals the counts and read-only swatches. Wide mode keeps the extra Colors label.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Opening and closing between two placements added no steps. Undo returned to two copies of pattern 3 and Redo restored the third part. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/actorview/inspector.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Inspector
    Workspace->>Inspector: Inspector.Handle toggles the clicked section
    alt A dialog owns input
        Inspector-->>Workspace: Keep the current view and pose
    else Normal route
        Inspector-->>Workspace: InspectorScreen draws the current summary inside the clip
        Note over Workspace,Inspector: View state only, no actor revision or write
    end
```

```mermaid
flowchart LR
    editor --> actorview
    editor --> sprites
    sprites --> actorview
    actorview --> ui
    editor --> history
    history --> actor
```
