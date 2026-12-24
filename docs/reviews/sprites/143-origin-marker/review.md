# M143 · Origin marker

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpriteFootAlignment`](../../../../internal/smsengine/gui/editor/sprite_parts_test.go)

**Pass on scripted checks.** Keep a contact point planted through a two-frame turn.

## Standard and usability

Sprites draws a fixed cross. Animations and Entities use the shared composition renderer with the same origin subtraction.

Align the marker with Snap on for one pose and off for a second pose one pixel to the right. Save and inspect both frames in Animations and Entities.

The lower marker occupies (0, −8) through (7, −1) in each pose. The upper tile changes. The anchor and hitbox stay fixed at the frame boundary and on loop.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

### Entity playback

[1160 × 820](S03.gif) · [848 × 620](S04.gif). Compare the two shapes above the same marker and stationary hitbox. Each picture samples a different pose. Timing is checked in the test at the frame boundaries.

## Undo, redo, save and discard

View changes added no edits. After save and reopen, both paths resolved the same ID and bounds at ticks 0, 39, 40, 79 and 80. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/actorview/state.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Preview
    Workspace->>Preview: FrameAt and Library.Graphic resolve the current sprite
    alt A dialog owns input
        Preview-->>Workspace: Keep the current view and pose
    else Normal route
        Preview-->>Workspace: DrawSpriteComposition places the stored origin on the viewport anchor
        Note over Workspace,Preview: View state only, no actor revision or write
    end
```

```mermaid
flowchart LR
    editor --> animations
    editor --> entities
    animations --> actorview
    entities --> actorview
    actorview --> actor
    actorview --> ui
    editor --> history
    history --> actor
```
