# M139 · Redo

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Review procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted retest. Only a committed change replaces Redo. A restored frame is brought into view once.

## Process

Recover a mistakenly removed animation edit, then replace it deliberately with a different pose. Distinguish cancelling a preview or confirming the original value from actually changing the project.

## Starting point

Base `791bc074` plus the local redesign. Isolated copies of [Pickup Room](../../../../romkit/examples/gopickuproom/) and a private library. Gold coin (gold-coin) has one part, tile 1 at (0, 0). Coin spin (coin-spin) starts with gold-coin and coin-edge for eight ticks each. Start clean unless continuing another scenario.

## Control

Second curved arrow, Ctrl+Shift+Z or Ctrl+Y. Both modes use the [shell bindings](../../../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml), [history buttons](../../../../internal/smsengine/gui/editor/shell/toolbar.go) and [toolbar bounds](../../../../internal/smsengine/gui/editor/editor_toolbar.go). The pair stays before Grid, centered with the other tools as in Tiles. Sprites has two additional toggles, so the pair moves when switching modes.

## Expected behavior

Restore exactly one undone edit at a time. Preserve the branch across navigation, cancellation and unchanged inputs. After a real edit the old branch must be inaccessible. Reveal the restored frame in the open timeline without locking scrolling or switching modes.

## Validation method

Linux Xvfb with X11 EGL at 848 × 620 and 1160 × 820. Compare part offsets, frame IDs, durations, selection, available commands, unsaved status and the saved manifest. The [regression tests](../../../../internal/smsengine/gui/editor/sprite_history_test.go) compare the stack state after confirming both names and a numerically equivalent duration (08), restoring from the other mode and manually scrolling away again. The draw test checks that only active gestures request an update on focus loss in Sprites.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | S02 and S05 compare the disabled hint and both shortcuts with the button. S04 verifies the restored selection. |
| Use and usability | Pass | S01, S03 and S08 retain original failures. S02, S04 and S09 repeat those tasks successfully. |
| Undo | Pass | S05 follows [Undo S03](../139-undo/review.md#s03--reverse-a-frame-then-a-part). S06 reverses a saved append and a drag in order. |
| Redo | Pass | S02, S04 and S05 exercise both keyboard routes and the button. S09 preserves the branch on focus loss. |
| Save | Pass | S06 verifies failed write, successful retry, the saved version and restart. The replacement frame is blue-gem, not gold-coin. |
| Discard changes | Pass | S07 checks cancelled and confirmed replacement. [Undo S05](../139-undo/review.md#s05--cancel-close-and-keep-editing) checks Redo after cancelling close and fresh state after discard. |
| Runtime calls | Pass | The tests and S01–S09 distinguish a preview, no-op, restore and genuine branch. |
| Package imports | Pass | Compared the direct edges with go list. The project, actor, edit and history dependencies exclude frontend and Ebitengine. |

## Scenarios

### S01 — Lose redo without changing duration

**Steps** At 848 × 620 append Gold coin. Undo, open Duration on frame 1, confirm the existing 8 and try Ctrl+Y.

![Confirming the same eight ticks marks the project unsaved and disables Redo](S01.gif)

**Result** Fail before the fix. The confirmed value advanced the actor revision. Redo was gone although the saved data had not changed.

### S02 — Confirm the original value

**Steps** Repeat S01. Try Ctrl+Y and the button with Duration open, then press Enter and Ctrl+Y. Undo again, confirm 12 instead and try Ctrl+Shift+Z.

![An unchanged duration preserves the third frame for Redo, while a genuine change removes it](S02.gif)

**Result** Pass. The field kept focus. Confirming 8 left the project clean, and Ctrl+Y restored frame 3. Confirming 12 after Undo left two frames and 20 ticks; the old third frame could not return.

### S03 — Restore a hidden frame

**Steps** Use the [20-frame fixture](../139-inspector-wheel/review.md#starting-point) at 848 × 620. Append Gold coin and scroll back to Playback. Click Undo and press Ctrl+Y.

![The footer reports frame 21 but the timeline row remains below the clip](S03.gif)

**Result** Fail before the fix. The data returned but the selected row remained invisible. No write.

### S04 — Reveal the restored row

**Steps** Repeat S03. Switch to Sprites and undo. Check Animations, return to Sprites, use the Redo button and inspect Animations again.

![The timeline scrolls between frame 1 and frame 21 on direct and cross-mode restores](S04.gif)

**Result** Pass. The restored row became visible in both routes. The frame count changed between 20 and 21. Manual scrolling was still possible; the project file was untouched.

### S05 — Replace the third frame

**Steps** Continue [Undo S03](../139-undo/review.md#s03--reverse-a-frame-then-a-part) at 848 × 620. Use Ctrl+Shift+Z in Sprites, then the Redo button in Animations. Undo only the append, select Blue gem in Sprites, append and try Ctrl+Y and the button.

![Redo restores the moved coin and original third frame but cannot replace the new blue frame](S05.gif)

**Result** Pass. Redo restored X=8 and then the third Gold coin frame. The new branch kept Blue gem at frame 3 and the same 24 total ticks. No write.

### S06 — Retry the save

**Steps** Continue S05. Deny write access to the disposable directory and click Save. Restore access and retry with Ctrl+S. Undo the append and move, redo the move with the button and the frame with Ctrl+Y. Restart and check both modes.

![A failed save and retry followed by two undos, two redos and a fresh load](S06.gif)

**Result** Pass. Failure preserved the original bytes and Unsaved. Retry stored tile 1 at (8, 0) and the sequence gold-coin, coin-edge, blue-gem at eight ticks each. Only the second Redo regained the saved version. Restart agreed.

### S07 — Replace after undo

**Steps** Reopen S06. Move Gold coin to X=16, append it, undo the append and request Second Room via Enter path. Cancel, back out and click Redo. Undo twice and redo twice from Sprites. Repeat replacement and discard, then reopen Pickup Room.

![The fourth frame returns after Cancel but not after confirmed replacement](S07.gif)

**Result** Pass. Cancel kept Redo available. The fourth frame and X=16 were recoverable until discard. Second Room started with no Undo; the original reopened at X=8 with Blue gem last and no Redo. Neither file changed.

### S08 — Lose focus during a preview

**Steps** At 848 × 620 move Gold coin right by 8, undo, then drag toward X=16. Focus another X11 window, release there and return. Try Ctrl+Y.

![The interrupted move commits unexpectedly and removes the available Redo](S08.gif)

**Result** Fail before the focus fix. The editor slept before the cancellation update. When it resumed, the release committed a different move and cleared Redo.

### S09 — Cancel before sleeping

**Steps** Repeat S08 on the same clean fixture. Compare the part offset and Redo availability before and after returning.

![The coin returns to zero on focus loss and Ctrl+Y restores the original eight-pixel move](S09.gif)

**Result** Pass. Returning showed (0, 0) clean, not the preview at (16, 0). Ctrl+Y restored (8, 0). The file stayed unchanged.

## Code and packages

[Workspace input](../../../../internal/smsengine/gui/editor/workspace.go) handles the same command for both shortcuts and the toolbar. [Drawing](../../../../internal/smsengine/gui/editor/draw.go) allows focus-loss cancellation while a gesture is active. [Sprite names](../../../../internal/smsengine/gui/editor/sprites/editor.go) and [animation fields](../../../../internal/smsengine/gui/editor/animations/editor.go) now skip unchanged values before advancing the revision. [History](../../../../internal/smsengine/history/history.go) records only changed revisions. [Restore](../../../../internal/smsengine/gui/editor/history.go) requests a one-time [timeline reveal](../../../../internal/smsengine/gui/editor/actors.go); [saving](../../../../internal/smsengine/gui/editor/assets.go) writes the library, not the selection or branch.

```mermaid
sequenceDiagram
    actor User
    participant W as Workspace
    participant H as History
    participant E as Editor
    participant P as Project
    User->>W: Confirm field after Undo
    W->>E: Validate and compare value
    alt Same name or ticks
        W->>H: Finish unchanged, retain Redo
    else New value
        E-->>W: Advance actor revision
        W->>H: Record edit and clear Redo
    end
    User->>W: Redo shortcut or button
    alt Available
        W->>H: Restore next transaction
        H->>W: Prepare and apply validated checkpoint
        W->>E: Restore selection and reveal frame once
    else Blocked or empty
        W-->>User: Keep current data
    end
    User->>W: Save
    W->>P: Write current library
```

Selected direct imports relative to internal. Editor subpackages are under smsengine/gui/editor. The history callback into the workspace is not a reverse import.

```mermaid
flowchart LR
    W["smsengine/gui/editor"] --> S["editor/shell"]
    S --> V["editor/view"]
    V --> I["frontend/interaction"]
    W --> A["editor/animations"]
    W --> G["editor/sprites"]
    A --> B["editor/actorview"]
    G --> B
    B --> U["frontend/ui"]
    W --> H["smsengine/history"]
    H --> D["edit"]
    H --> R["romkit/actor"]
    W --> P["editor/project"]
    P --> R
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Skip identical values and cancel interrupted previews before sleep. | Actor editors and workspace | Implemented | S01–S02, S08–S09 and dispatch tests. |
| R02 | Workflow | Reveal the restored frame without switching modes or following the selection continuously. | Animations | Implemented | S03–S04 and manual scroll regression. |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks only. No unaided artist trial recorded.
