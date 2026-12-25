# M145 · Ruler

[Checklist](../../../milestones/sprites-control-checklist.md#m145) · [1160 × 820](scrub-1160.gif) · [848 × 620](scrub-848.gif) · [Workspace tests](../../../../internal/smsengine/gui/editor/animation_playback_test.go)

**Pass on scripted checks.** The shared timeline geometry handles horizontal scrolling and half-open blocks. Dragging from tick 2 to 7 selected Coin edge and the line stayed there after changing window focus. A long second block used to shift the timeline between press and release. After correction the requested tick stayed fixed and visible through zoom. See the [long-hold retest](workflow.md#long-holds).

This view action leaves history and stored ticks alone. The timing and Loop edits around it provide the recovery checks. See [history, save and discard](workflow.md#recovery) for the shared run.

## Runtime and imports

[Workspace input](../../../../internal/smsengine/gui/editor/actors.go) · [Control implementation](../../../../internal/smsengine/gui/editor/animations/track.go) · [Package boundaries](workflow.md#ownership)

```mermaid
sequenceDiagram
    participant Editor
    participant Animations
    Editor->>Animations: TrackInput converts pointer position to a clamped tick
    Animations-->>Editor: SeekPreview and follow select the pose without moving the ruler
    Note over Editor: No revision or write from this action
```
