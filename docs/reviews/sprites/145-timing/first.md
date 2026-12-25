# M145 · First

[Checklist](../../../milestones/sprites-control-checklist.md#m145) · [1160 × 820](steps-1160.gif) · [848 × 620](steps-848.gif) · [Workspace tests](../../../../internal/smsengine/gui/editor/animation_playback_test.go)

**Pass on scripted checks.** The first-frame icon uses the same bounds as Previous and describes its destination. Home and First stopped playback, returned the line to zero and selected Gold coin. The next Play showed the full initial tick. The half-speed retest included a restart with half a tick pending.

This view action leaves history and stored ticks alone. The timing and Loop edits around it provide the recovery checks. See [history, save and discard](workflow.md#recovery) for the shared run.

## Runtime and imports

[Workspace input](../../../../internal/smsengine/gui/editor/actors.go) · [Control implementation](../../../../internal/smsengine/gui/editor/animations/track.go) · [Package boundaries](workflow.md#ownership)

```mermaid
sequenceDiagram
    participant Editor
    participant Animations
    Editor->>Animations: Home or First calls focus on index zero
    Animations-->>Editor: SeekPreview clears completion and fractional time
    Note over Editor: No revision or write from this action
```
