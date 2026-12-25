# M145 · Loop

[Checklist](../../../milestones/sprites-control-checklist.md#m145) · [1160 × 820](loop-1160.gif) · [848 × 620](loop-848.gif) · [Workspace tests](../../../../internal/smsengine/gui/editor/animation_playback_test.go)

**Pass on scripted checks.** Like the Grid toggle, the lit icon indicates an active option. Loop is a project setting. With it enabled, update 12 showed Gold coin. With it off, the preview stopped on Coin edge with the line at 11. The manifest omitted the false loop flag and reopening preserved the one-shot.

Undo restored repetition, Redo restored the one-shot and returning to the save point cleared Unsaved. See [history, save and discard](workflow.md#recovery) for the shared run.

## Runtime and imports

[Workspace input](../../../../internal/smsengine/gui/editor/actors.go) · [Control implementation](../../../../internal/smsengine/gui/editor/animations/track.go) · [Package boundaries](workflow.md#ownership)

```mermaid
sequenceDiagram
    participant Editor
    participant Animations
    Editor->>Animations: command toggles Loop and calls Changed
    Animations-->>Editor: Advance wraps or stops at the last valid tick
    opt Confirmed change
        Editor->>History: Finish one actor revision
        Editor->>Project: Write the actor library on Save
    end
```
