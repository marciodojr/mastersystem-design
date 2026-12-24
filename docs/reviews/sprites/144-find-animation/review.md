# M144 · Find animation

[Checklist](../../../milestones/sprites-control-checklist.md#m144) · [Fixture and results](../144-timeline-row/workflow.md) · [`TestAnimationBrowser`](../../../../internal/smsengine/gui/editor/animation_library_test.go)

**Pass on scripted checks.** Find a turn without changing the current sequence.

## Standard and usability

Compare with [Project sprites](../140-delete-sprite/lifecycle.md). In Coin spin, filter for zz, clear with Escape and try turn. Compare with a project containing poses and no animations.

The browser distinguished an empty library from zero matches. Like Find sprite, the filter kept the active ID and blocked Copy, Rename and Delete on a hidden card. Escape cleared the field and returned focus.

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

Empty animation library and first creation at [1160 × 820](S03.gif) and [848 × 620](S04.gif).

## Undo, redo, save and discard

Search left Coin spin selected. This is a view action. It created no history step. The edits on either side remained the Undo and Redo targets. Only confirmed edits persisted. See the [shared run](../144-timeline-row/workflow.md#recovery) for the saved data, failed write, retry, Cancel, Discard and reopen checks.

## Runtime and imports

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) enters [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The [control path](../../../../internal/smsengine/gui/editor/actor_browser.go) uses the shared [history boundary](../../../../internal/smsengine/gui/editor/history.go). The package diagram shows relevant direct imports checked with `go list`.

```mermaid
sequenceDiagram
    participant Editor
    participant Browser
    Editor->>Browser: Search.Update filters the card indices without changing the active ID
    alt No matches
        Browser-->>Editor: Leave the stored sequence unchanged
    else Accepted input
        Browser-->>Editor: Escape clears the query and requests reveal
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
