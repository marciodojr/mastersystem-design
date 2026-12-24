# M144 follow-up · Bottom browser tabs

[Picker review and checks](review.md) · [Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Tests](../../../../internal/smsengine/gui/editor/animation_picker_test.go)

**Pass on scripted checks.** Select Animations on the rail. Filter the bottom list for spin. Switch the bottom tab to Sprites, search for gem, pick Blue gem and switch back and forth.

The tabs use the same card browser and resize handle. Coin spin stayed open while each tab kept its own query and scroll position. The search field lost focus on switching. Switching to Tiles and returning retained the picker.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

No history step or project write. Undo returned directly to the prior frame edit. See the [saved sequence and discard check](review.md#recovery).

## Runtime and imports

```mermaid
sequenceDiagram
    participant Workspace
    participant Browser
    Workspace->>Browser: BrowserTab identifies which list received the click
    Browser-->>Workspace: Set PickingFrame without changing the active document or frame
    Note over Workspace,Browser: No project revision or write
```

```mermaid
flowchart LR
    editor --> actorview
    editor --> ui
    actorview --> interaction
```
