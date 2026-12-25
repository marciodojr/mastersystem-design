# M145 · Previous

[Checklist](../../../milestones/sprites-control-checklist.md#m145) · [1160 × 820](steps-1160.gif) · [848 × 620](steps-848.gif) · [Workspace tests](../../../../internal/smsengine/gui/editor/animation_playback_test.go)

**Pass on scripted checks.** The previous-step action follows the Sound keyboard convention. From Coin edge, Previous selected Gold coin and showed 3 ticks. Repeating Left stayed on frame one. Stepping pauses without changing the order of the poses.

This view action leaves history and stored ticks alone. The timing and Loop edits around it provide the recovery checks. See [history, save and discard](workflow.md#recovery) for the shared run.

## Runtime and imports

[Workspace input](../../../../internal/smsengine/gui/editor/actors.go) · [Control implementation](../../../../internal/smsengine/gui/editor/animations/track.go) · [Package boundaries](workflow.md#ownership)

```mermaid
sequenceDiagram
    participant Editor
    participant Animations
    Editor->>Animations: Left or Previous clamps the preceding index at zero
    Animations-->>Editor: focus selects the start of the previous block
    Note over Editor: No revision or write from this action
```
