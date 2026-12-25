# M145 · Duration

[Checklist](../../../milestones/sprites-control-checklist.md#m145) · [1160 × 820](holds-1160.gif) · [848 × 620](holds-848.gif) · [Workspace tests](../../../../internal/smsengine/gui/editor/animation_playback_test.go)

**Pass on scripted checks.** The Frame expansion uses the same panel button as Offset. The narrow first block has room for the pose alone. The footer gives its three ticks and the inspector changes to 9 t on the second pose. Opening Duration at tick 2 used to advance to frame two. The retest opened 3 for frame one. Confirming 03 left history unchanged.

Opening the field only pauses. The [duration field](duration-field.md) owns confirmation and rejection. See [history, save and discard](workflow.md#recovery) for the shared run.

## Runtime and imports

[Workspace input](../../../../internal/smsengine/gui/editor/actors.go) · [Control implementation](../../../../internal/smsengine/gui/editor/animations/editor.go) · [Package boundaries](workflow.md#ownership)

```mermaid
sequenceDiagram
    participant Editor
    participant Animations
    Editor->>Animations: Handle opens the duration field on the visible pose
    Animations-->>Editor: Pause before the pending update can cross a boundary
    Note over Editor: No revision or write from this action
```
