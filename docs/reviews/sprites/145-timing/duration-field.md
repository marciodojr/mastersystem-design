# M145 · Duration field

[Checklist](../../../milestones/sprites-control-checklist.md#m145) · [1160 × 820](duration-1160.gif) · [848 × 620](duration-848.gif) · [Workspace tests](../../../../internal/smsengine/gui/editor/animation_playback_test.go)

**Pass on scripted checks.** Like Rename, the field now keeps an invalid draft open. Zero previously closed the field with a generic warning. The corrected field selects the draft and reports the allowed range. Esc left the three-tick hold intact. Retrying with 4 widened the first block and Undo restored 3. The automated limit checks include a two-frame selection.

Invalid, cancelled and equal values preserve Redo. A changed duration branches once. The saved holds survived reopening. See [history, save and discard](workflow.md#recovery) for the shared run.

## Runtime and imports

[Workspace input](../../../../internal/smsengine/gui/editor/actors.go) · [Control implementation](../../../../internal/smsengine/gui/editor/animations/editor.go) · [Package boundaries](workflow.md#ownership)

```mermaid
sequenceDiagram
    participant Editor
    participant Animations
    Editor->>Animations: FinishField checks whole ticks and the remaining budget per selected frame
    Animations-->>Editor: Keep rejected text selected or commit a validated copy
    opt Confirmed change
        Editor->>History: Finish one actor revision
        Editor->>Project: Write the actor library on Save
    end
```
