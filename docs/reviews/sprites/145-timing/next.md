# M145 · Next

[Checklist](../../../milestones/sprites-control-checklist.md#m145) · [1160 × 820](steps-1160.gif) · [848 × 620](steps-848.gif) · [Workspace tests](../../../../internal/smsengine/gui/editor/animation_playback_test.go)

**Pass on scripted checks.** The right arrow matches Sound step navigation. Next selected Coin edge with its nine ticks. A repeated Right stopped at the end even with Loop on. Space then began at tick 3. The move-later button remains a separate edit.

This view action leaves history and stored ticks alone. The timing and Loop edits around it provide the recovery checks. See [history, save and discard](workflow.md#recovery) for the shared run.

## Runtime and imports

[Workspace input](../../../../internal/smsengine/gui/editor/actors.go) · [Control implementation](../../../../internal/smsengine/gui/editor/animations/track.go) · [Package boundaries](workflow.md#ownership)

```mermaid
sequenceDiagram
    participant Editor
    participant Animations
    Editor->>Animations: Right or Next clamps the next index at the final frame
    Animations-->>Editor: focus selects the start of the next block
    Note over Editor: No revision or write from this action
```
