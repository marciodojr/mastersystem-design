# M144 · Animation card

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationBrowser`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Compare two sequences while the preview is running.

## Standard and usability

Compare with [Project sprites](../140-delete-sprite/lifecycle.md). Play Coin spin. Switch to Turn 01 and back. Check the card, timeline and preview status together.

Like a sprite card, the outline followed the current asset. Switching kept playback running and reset both editing frame and preview tick to zero on press. The thumbnail shows the first pose. On a narrow card the frame suffix contracts to f when needed. Hover shows full units.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

## Undo, redo, save and discard

Switching while playing restarted the preview on the new asset. This is a view action. It created no history step. The edits on either side remained the Undo and Redo targets. Only confirmed edits persisted. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/actor_browser.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Browser
    Editor->>Browser: clickCards changes the active animation and resets the inspector
    alt No different card selected
        Browser-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Browser-->>Editor: Start the new sequence at frame one and preserve Play state
        Note over Editor,Browser: No revision or project write
    end
```

```mermaid
flowchart LR
    editor --> actorview
    editor --> ui
    actorview --> ui
    ui --> interaction
```
