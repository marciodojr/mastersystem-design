# M145 · Play

[Checklist](../../../milestones/sprites-control-checklist.md#m145) · [1160 × 820](transport-1160.gif) · [848 × 620](transport-848.gif) · [Workspace tests](../../../../internal/smsengine/gui/editor/animation_playback_test.go)

**Pass on scripted checks.** Sound offers playback from a selected step. Here Space and the triangle start at the active frame or paused tick. The icon and hint switch to Pause. Previously a range stayed selected until the first frame change. Now the first update targets one frame even on an immediate pause. Ctrl+A during playback pauses before selecting all.

This view action leaves history and stored ticks alone. The timing and Loop edits around it provide the recovery checks. See [history, save and discard](workflow.md#recovery) for the shared run.

## Runtime and imports

[Workspace input](../../../../internal/smsengine/gui/editor/actors.go) · [Control implementation](../../../../internal/smsengine/gui/editor/animations/track.go) · [Package boundaries](workflow.md#ownership)

```mermaid
sequenceDiagram
    participant Editor
    participant Animations
    Editor->>Animations: command starts from the selection or paused position
    Animations-->>Editor: Advance and IndexAt follow the active frame
    Note over Editor: No revision or write from this action
```
