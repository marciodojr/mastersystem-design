# M145 · Frame preview

[Checklist](../../../milestones/sprites-control-checklist.md#m145) · [1160 × 820](return-1160.gif) · [848 × 620](return-848.gif) · [Workspace tests](../../../../internal/smsengine/gui/editor/animation_playback_test.go)

**Pass on scripted checks.** The shared sprite canvas retained the crosshair and game palette. Switching to Sprites showed the independent Player marker selection. Returning showed the paused coin pose. The Entities round trip also preserved the tick. The [pixel checks](workflow.md#preview) compare each pose with its own reference.

This view action leaves history and stored ticks alone. The timing and Loop edits around it provide the recovery checks. See [history, save and discard](workflow.md#recovery) for the shared run.

## Runtime and imports

[Workspace input](../../../../internal/smsengine/gui/editor/actors.go) · [Control implementation](../../../../internal/smsengine/gui/editor/animations/align.go) · [Package boundaries](workflow.md#ownership)

```mermaid
sequenceDiagram
    participant Editor
    participant Animations
    Editor->>Animations: drawPose renders the aligned sprite for the selected frame
    Animations-->>Editor: drawTrack places the line and drawActors labels the same pose
    Note over Editor: No revision or write from this action
```
