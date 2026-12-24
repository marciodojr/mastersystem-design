# M143 · Move part

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpritePartWorkflow`](../../../../internal/smsengine/gui/editor/sprite_parts_test.go)

**Pass on scripted checks.** Correct one pixel while retaining an overlap.

## Standard and usability

Like a Tiles selection move, pressing begins a preview and releasing inside commits. Escape or loss of focus cancels.

Disable Snap. Grab the second tile three pixels from its left edge and move one pixel left.

The tile moves from x = 8 to 7. The pointer stays at the same local pixel. Moving across zero, leaving the canvas and losing window focus have separate checks.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

### Focus loss

Begin a drag, focus another X11 window, then release and try again. The preview cancels before the retry. [1160 × 820](S03.gif) · [848 × 620](S04.gif)

## Undo, redo, save and discard

Undo changed x = 7 to 8 and Redo returned it to 7. After undoing past Save, a drag across zero to −4 cleared Redo. Discard recovered 7. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/sprites/canvas.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Sprites
    Workspace->>Sprites: Handle remembers the grabbed pixel
    alt Cancelled or invalid operation
        Sprites-->>Workspace: Keep the prior pose and undo position
    else Normal route
        Sprites-->>Workspace: movement sends the delta to MoveParts and commits on a valid release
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
