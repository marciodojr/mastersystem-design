# M143 · Save sprite

[Checklist](../../../milestones/sprites-control-checklist.md#m143) · [Fixture, history and disk checks](../143-canvas-bounds/parts.md) · [`TestSpriteSaveAndDiscardRemainingEdits`](../../../../internal/smsengine/gui/editor/sprite_tabs_test.go)

**Pass on scripted checks.** Keep just one pose from a set of experiments.

## Standard and usability

The shared Save icon sits beside Create in Project sprites. Its hover text names the active pose. Shell Save and Ctrl+S retain project scope.

Change Player marker and Gold coin. Deny a write, retry Gold coin, undo, redo, cancel close, discard on close and reopen.

Gold coin reopened with two parts and Player marker with one. The failed write kept both edits and the original file. Saving a sprite whose referenced tile has changed is blocked until the art matches or the project is saved.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Undo marked the saved pose dirty again. Redo cleared only its dot. Replacement Cancel kept the other pose and animation. Discard recovered both from disk. See the [shared recovery run](../143-canvas-bounds/parts.md#recovery) for the manifest comparison, failed write, retry, Cancel and Discard paths.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes input through [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control implementation](../../../../internal/smsengine/gui/editor/project/sprite.go) and [history boundary](../../../../internal/smsengine/gui/editor/history.go) supply the paths below. Package arrows show relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Workspace
    participant Storage
    Workspace->>Storage: clickCards calls saveActiveSprite for a dirty pose
    alt A draft, an unchanged pose, a dependency or a write error
        Storage-->>Workspace: Keep history and all pending edits
    else Normal route
        Storage-->>Workspace: SaveSprite merges one ID and updates the baseline only after a successful rename
        Note over Workspace,Storage: Only the active pose reaches the manifest
    end
```

```mermaid
flowchart LR
    editor --> project
    project --> rombuild
    project --> actor
    editor --> actorview
    actorview --> actor
    editor --> history
    history --> actor
```
