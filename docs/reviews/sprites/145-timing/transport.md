# M145 · Transport

[Checklist](../../../milestones/sprites-control-checklist.md#m145) · [1160 × 820](transport-1160.gif) · [848 × 620](transport-848.gif) · [Workspace tests](../../../../internal/smsengine/gui/editor/animation_playback_test.go)

**Pass on scripted checks.** The [Sound toolbar](../../../../internal/smsengine/gui/editor/sound/ui/toolbar.yaml) keeps playback controls accessible. The same icon sizing and gaps work above the animation ruler with all four sections closed. The Loop arrow shows repetition independently of the Play or Pause glyph. Closing the timeline removes the controls and reopening it restores access.

This view action leaves history and stored ticks alone. The timing and Loop edits around it provide the recovery checks. See [history, save and discard](workflow.md#recovery) for the shared run.

## Runtime and imports

[Workspace input](../../../../internal/smsengine/gui/editor/actors.go) · [Control implementation](../../../../internal/smsengine/gui/editor/animations/track.go) · [Package boundaries](workflow.md#ownership)

```mermaid
sequenceDiagram
    participant Editor
    participant Animations
    Editor->>Animations: Layout.ControlBounds and ActionAt use the strip outside the inspector clip
    Animations-->>Editor: Dispatch only a visible control
    Note over Editor: No revision or write from this action
```
