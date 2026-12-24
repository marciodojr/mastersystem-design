# M144 follow-up · Find frame sprite

[Picker review and checks](review.md) · [Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Tests](../../../../internal/smsengine/gui/editor/animation_picker_test.go)

**Pass on scripted checks.** Try a missing name, then gEm. With the source hidden try Add frame and Replace frame. Press Escape in the focused field.

The same Search control as Find sprite matched case-insensitively. Neither button changed the sequence with the source hidden. Escape cleared this query and retained the chosen sprite. The compact hint now fits the caption width.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

No history step or project write. Undo returned directly to the prior frame edit. See the [saved sequence and discard check](review.md#recovery).

## Runtime and imports

```mermaid
sequenceDiagram
    participant Workspace
    participant Browser
    Workspace->>Browser: Search.Update filters the source cards by name
    Browser-->>Workspace: Keep the active animation, preview and selected source intact
    Note over Workspace,Browser: No project revision or write
```

```mermaid
flowchart LR
    editor --> actorview
    editor --> ui
    actorview --> interaction
```
