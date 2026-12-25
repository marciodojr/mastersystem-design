# M145 · Last

[Checklist](../../../milestones/sprites-control-checklist.md#m145) · [1160 × 820](steps-1160.gif) · [848 × 620](steps-848.gif) · [Workspace tests](../../../../internal/smsengine/gui/editor/animation_playback_test.go)

**Pass on scripted checks.** Last mirrors First. Its hover label names the last frame. On the two-pose turn, End selected Coin edge at the start of its hold. Play began at 3. A completed one-shot instead rested at 11 and the next Play began at zero.

This view action leaves history and stored ticks alone. The timing and Loop edits around it provide the recovery checks. See [history, save and discard](workflow.md#recovery) for the shared run.

## Runtime and imports

[Workspace input](../../../../internal/smsengine/gui/editor/actors.go) · [Control implementation](../../../../internal/smsengine/gui/editor/animations/track.go) · [Package boundaries](workflow.md#ownership)

```mermaid
sequenceDiagram
    participant Editor
    participant Animations
    Editor->>Animations: End or Last calls focus on the final index
    Animations-->>Editor: Play starts at Animation.Start for that frame
    Note over Editor: No revision or write from this action
```
