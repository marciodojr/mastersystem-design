# M144 · Frame editing header

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationTurn`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Get to the frame tools at minimum size.

## Standard and usability

Compare with [Sprite details](../143-sprite-details-header/review.md). Check the selected frame duration, toggle Frame editing and reopen it. Compare compact and wide layouts.

The shared Expansion showed the selected frame duration when collapsed. The compact layout opened with the section folded. Expanding brought the tools into view. The same frame stayed selected.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Expanding did not change the three-tick pose. This is a view action. It created no history step. The edits on either side remained the Undo and Redo targets. Only confirmed edits persisted. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/actorview/inspector.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Inspector
    Editor->>Inspector: Inspector.Handle records the explicit expansion choice
    alt Header outside the clip
        Inspector-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Inspector-->>Editor: Inspector.Layout exposes the controls or the selected tick summary
        Note over Editor,Inspector: No revision or project write
    end
```

```mermaid
flowchart LR
    editor --> actorview
    editor --> ui
    actorview --> ui
    ui --> interaction
```
