# M144 follow-up · Frame sprite card

[Picker review and checks](review.md) · [Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Tests](../../../../internal/smsengine/gui/editor/animation_picker_test.go)

**Pass on scripted checks.** Choose a visible Blue gem card. Compare the open sprite tabs and running preview before and after. Scroll down to the second of two identically named coins.

The card uses the same pose thumbnail and dimensions as Project sprites. Picking it recorded the sprite ID without opening a document. The second coin stayed selected after an earlier index was removed. Offscreen and deleted sources could not change a frame.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

No history step or project write. Undo returned directly to the prior frame edit. See the [saved sequence and discard check](review.md#recovery).

## Runtime and imports

```mermaid
sequenceDiagram
    participant Workspace
    participant Browser
    Workspace->>Browser: clickCards resolves the matching visible card
    Browser-->>Workspace: Keep its ID in view state and leave sprite tabs alone
    Note over Workspace,Browser: No project revision or write
```

```mermaid
flowchart LR
    editor --> actorview
    editor --> ui
    actorview --> interaction
```
