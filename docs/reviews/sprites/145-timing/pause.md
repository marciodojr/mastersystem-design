# M145 · Pause

[Checklist](../../../milestones/sprites-control-checklist.md#m145) · [1160 × 820](holds-1160.gif) · [848 × 620](holds-848.gif) · [Workspace tests](../../../../internal/smsengine/gui/editor/animation_playback_test.go)

**Pass on scripted checks.** The same button changes icon and hint so the next action is visible without adding a separate Stop button like the one in Sound. Repeated Space on tick 2 previously paused at 3. Pause now preserves 2 and the next running update reaches 3. At half speed pausing preserves a pending half tick. Selecting a new frame clears that fraction. Pausing on the last tick also leaves a one-shot on the displayed pose.

This view action leaves history and stored ticks alone. The timing and Loop edits around it provide the recovery checks. See [history, save and discard](workflow.md#recovery) for the shared run.

## Runtime and imports

[Workspace input](../../../../internal/smsengine/gui/editor/actors.go) · [Control implementation](../../../../internal/smsengine/gui/editor/animations/track.go) · [Package boundaries](workflow.md#ownership)

```mermaid
sequenceDiagram
    participant Editor
    participant Animations
    Editor->>Animations: command clears Playing without seeking
    Animations-->>Editor: Deferred Advance returns without consuming a tick
    Note over Editor: No revision or write from this action
```
