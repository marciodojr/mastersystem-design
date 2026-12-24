# M139 · Undo

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Review procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted retest. A save during a part drag no longer makes the move impossible to undo.

## Process

Move a coin, add it to the turn, then undo just the new frame. Inspect the pose before reversing the move. Recover the saved position even when saving during the second drag.

## Starting point

Base `791bc074` plus the local redesign. Isolated copies of [Pickup Room](../../../../romkit/examples/gopickuproom/) and a private library. Gold coin (gold-coin) has one part, tile 1 at (0, 0). Coin spin (coin-spin) starts with gold-coin and coin-edge for eight ticks each. Start clean unless continuing another scenario.

## Control

First curved arrow or Ctrl+Z. Both modes use the [shell bindings](../../../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml), [history buttons](../../../../internal/smsengine/gui/editor/shell/toolbar.go) and [toolbar bounds](../../../../internal/smsengine/gui/editor/editor_toolbar.go). The pair stays before Grid, centered with the other tools as in Tiles. Sprites has two additional toggles, so the pair moves when switching modes.

## Expected behavior

Each released move is one edit. The next change in Animations is a separate edit. Undo works in either mode without changing modes. A preview, selection, search or cancelled name is not an edit. An empty stack or active text field must not consume history.

## Validation method

Linux Xvfb with X11 EGL at 848 × 620 and 1160 × 820. Compare part offsets, frame IDs, durations, selection, available commands, unsaved status and the saved manifest. The [dispatch tests](../../../../internal/smsengine/gui/editor/sprite_history_test.go) include eight pointer updates per drag, a shortcut on release, a click on the last pixel of Undo and an Esc cancellation. They compare the saved asset, dirty flag and both stack directions.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | S03 and S04 show the empty and focused hints, shortcut and disabled state. The button and keyboard share the same guard. |
| Use and usability | Pass | S01 reproduced a lost edit. S02 recovers exactly the saved offset. S03 separates the frame from the move. |
| Undo | Pass | S03 and S05 use the toolbar and Ctrl+Z across the rail, starting from different modes. |
| Redo | Pass | S02 restores both moves. [Redo S05](../139-redo/review.md#s05--replace-the-third-frame) branches after undoing the append. |
| Save | Pass | S02 verifies the held preview was not written. [Redo S06](../139-redo/review.md#s06--retry-the-save) undoes across the save point after denial and retry. |
| Discard changes | Pass | S05 cancels and confirms close. [Redo S07](../139-redo/review.md#s07--replace-after-undo) checks replacement with an undone append. |
| Runtime calls | Pass | The dispatch and save tests distinguish capture, commit and restoration below. |
| Package imports | Pass | Checked direct edges with go list. History, edit, actor and project have no frontend or Ebitengine dependencies. |

## Scenarios

### S01 — Lose the second move

**Steps** At 1160 × 820 use Edit and drag Gold coin from X=0 to 8. Begin another drag to 16. Press Ctrl+S before release, release and press Ctrl+Z.

![The coin remains at 16 and the status reports a conflicting undo](S01.gif)

**Result** Fail before the fix. Disk held X=8. Saving had finished the pending checkpoint early. The untracked move to 16 no longer matched the previous transaction, so Undo was rejected.

### S02 — Return to the save point

**Steps** Repeat S01 on a clean copy. Undo twice, then redo with the toolbar and Ctrl+Shift+Z. Restart without writing again.

![The preview at 16 is reversible through the saved 8 and original 0 positions](S02.gif)

**Result** Pass. Undo returned to 8 clean, then 0 dirty. Redo returned to 8 clean, then 16 dirty. The file contained tile 1 at (8, 0), also visible after restart.

### S03 — Reverse a frame then a part

**Steps** At 848 × 620 try the empty Undo button and Ctrl+Z. In Edit move Gold coin right by 8 px, then append it to Coin spin. From Sprites click Undo. Inspect Animations, press Ctrl+Z and return to Sprites.

![Removing the third frame leaves the coin displaced until the second undo](S03.gif)

**Result** Pass. The first Undo restored two frames but left X=8. The next returned the pose to (0, 0) and cleared Unsaved. No mode switch or write occurred from either command.

### S04 — Protect unfinished text

**Steps** At 1160 × 820 move the coin right by 8 px. Type Test in Rename. Try Ctrl+Z and click Undo. Cancel, search for Gold and repeat. Clear the search.

![Rename and search keep their text while project Undo explains how to leave the field](S04.gif)

**Result** Pass. Both routes left the pose at 8. The cancelled draft and search added no history. Continue with S05.

### S05 — Cancel close and keep editing

**Steps** Append Gold coin. Undo the append from Animations with the button, then the move from Sprites with Ctrl+Z. Restore both with Ctrl+Y and Ctrl+Shift+Z. Cancel close, undo and redo the append, then close with Discard changes and reopen.

![A cancelled close retains both commands and discard returns the original coin and two frames](S05.gif)

**Result** Pass. The first two undos reached the clean starting point with no stop for the fields. Cancelling close preserved the stack. After discard, the coin was at zero and the timeline had two frames. The file bytes matched the original.

## Code and packages

The [workspace](../../../../internal/smsengine/gui/editor/workspace.go) begins a [history transaction](../../../../internal/smsengine/history/history.go) on press. [Sprite movement](../../../../internal/smsengine/gui/editor/sprites/canvas.go) changes the pose only on release. [Save](../../../../internal/smsengine/gui/editor/assets.go) writes the committed position without ending an active preview. [Restore](../../../../internal/smsengine/gui/editor/history.go) checks the [expected library and room references](../../../../internal/smsengine/history/conflict.go) before moving the [history cursor](../../../../internal/edit/history.go). Selection returns with the data; playback stops.

```mermaid
sequenceDiagram
    actor User
    participant W as Workspace
    participant H as History
    participant E as Editor
    participant P as Project
    User->>W: Press and drag a part
    W->>H: Begin with committed pose
    W->>E: Preview move
    User->>W: Save while holding
    W->>P: Save committed pose only
    User->>W: Release
    W->>E: Apply valid translation and advance revision
    W->>H: Finish one move
    User->>W: Undo button or Ctrl+Z
    alt Text focus, drag or empty history
        W-->>User: No project change
    else Available
        W->>H: Restore previous checkpoint
        H->>W: Validate and prepare restore
        W->>E: Apply pose, selection and saved position
    end
```

Selected direct imports relative to internal. Editor subpackages are under smsengine/gui/editor. The history callback into the workspace is not a reverse import.

```mermaid
flowchart LR
    W["smsengine/gui/editor"] --> S["editor/shell"]
    S --> V["editor/view"]
    V --> I["frontend/interaction"]
    W --> A["editor/actorview"]
    W --> G["editor/sprites"]
    G --> A
    A --> D["edit"]
    W --> H["smsengine/history"]
    H --> D["edit"]
    H --> R["romkit/actor"]
    W --> P["editor/project"]
    P --> R
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Preserve the drag checkpoint when saving the committed pose. | Workspace | Implemented | S01–S02 and the release-tick test. |
| R02 | Workflow | Explain empty history and how to leave focused fields. | Toolbar | Implemented | S03–S04. |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks only. No unaided artist trial recorded.
