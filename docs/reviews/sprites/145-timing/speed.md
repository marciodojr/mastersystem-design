# M145 · Speed

[Checklist](../../../milestones/sprites-control-checklist.md#m145) · [1160 × 820](speed-1160.gif) · [848 × 620](speed-848.gif) · [Workspace tests](../../../../internal/smsengine/gui/editor/animation_playback_test.go)

**Pass on scripted checks.** Like timeline zoom, the dial changes the view. Both the needle and hint changed through 2×, ½× and 1×. The dispatch checks advanced two ticks per update at double speed and one every other update at half speed. A fresh seek starts a full tick. The saved holds remained 3 and 9.

This view action leaves history and stored ticks alone. The timing and Loop edits around it provide the recovery checks. See [history, save and discard](workflow.md#recovery) for the shared run.

## Runtime and imports

[Workspace input](../../../../internal/smsengine/gui/editor/actors.go) · [Control implementation](../../../../internal/smsengine/gui/editor/animations/track.go) · [Package boundaries](workflow.md#ownership)

```mermaid
sequenceDiagram
    participant Editor
    participant Animations
    Editor->>Animations: command cycles Speed and clears the old fraction
    Animations-->>Editor: Advance converts half ticks into whole preview ticks
    Note over Editor: No revision or write from this action
```
