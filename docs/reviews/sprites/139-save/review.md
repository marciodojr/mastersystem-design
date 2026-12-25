# M139 · Save

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Review procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted retest. Save now distinguishes an unfinished field from the changes written to the project.

## Process

Move a coin, start renaming it, then save just the move. Finish the name separately. Add a frame, change its duration and recover from a failed write without losing the timing or the saved pose.

## Starting point

Base `791bc074` plus the local redesign. Use disposable [Pickup Room](../../../../romkit/examples/gopickuproom/) copies, a private library and a second project named Second Room. Gold coin (gold-coin) starts with tile 1 at (0, 0). Coin spin (coin-spin) loops over gold-coin and coin-edge for eight ticks each. S03 continues S02, S05 continues S04 and S06 reopens S03. Otherwise start clean.

## Control

Compare [Tiles Save](../../tiles/114-save/review.md). The same [shell action](../../../../internal/smsengine/gui/editor/shell/ui/actions.yaml) sits immediately left of Open folder. Both modes share the [76 × 50 button and 4 px gap](../../../../internal/smsengine/gui/editor/shell/config.go), the [enabled hand and disabled arrow](../../../../internal/frontend/ui/draw.go) and [Ctrl+S binding](../../../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml). The icon, label and hint fit both widths. The exception to shortcut dispatch is a focused edit field, not a search.

## Expected behavior

Save writes confirmed edits once. Pending text alone should neither enable Save nor be lost. Explain when the shortcut did nothing and when a click saved only earlier edits. Keep the last good file on failure, preserve the edit for retry and retain history on success. Cancel keeps the draft; discard returns to the last successful save.

## Validation method

Linux Xvfb with X11 EGL, 848 × 620 and 1160 × 820. Compare manifest bytes, inode and modification time for clean repeats and failed writes. Inspect the saved sprite, frame references and tick counts and reopen in a fresh process. Deny writes only on the disposable project directory. Use the built-in browser for S06.

The [dispatch tests](../../../../internal/smsengine/gui/editor/sprite_save_test.go) exercise both name fields with selected text, the first and last pixels of Save, failure and retry, a suspended duration, search focus and history. They compare the reloaded actor library with the confirmed library. The [status test](../../../../internal/frontend/ui/status_test.go) checks long paths and multibyte names. Both passed, as did the editor suite, history, edit, shared UI, interaction, uigen and ROMKit actor tests, generation check and editor/UI vet.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | S02–S05 compare the shared control, clean state, focused draft and search at both sizes. |
| Use and usability | Pass | S01 exposed ambiguous feedback. S02, S04 and S07 distinguish a skipped shortcut from an excluded field. |
| Undo | Pass | S03, S05 and S06 cross the saved position without rewriting it. |
| Redo | Pass | S03 returns to the saved name and then branches. S05 returns to 12 ticks. |
| Save | Pass | S02–S06 cover pointer and keyboard, clean repeats, denied writes, retry and restart. [Undo S02](../139-undo/review.md#s02--return-to-the-save-point) verifies the saved position excludes a held preview. |
| Discard changes | Pass | S02–S03 cancel and confirm close. S06 cancels and confirms replacement. |
| Runtime calls | Pass | Dispatch tests and the disk checks distinguish the focus guard, edit boundary and successful write below. |
| Package imports | Pass | Direct imports checked with go list. Project, history, edit and actor have no frontend or Ebitengine dependencies. |

## Scenarios

### S01 — Save with a name still open

**Steps** At 848 × 620 choose Edit, move Gold coin to X=8, type Sun coin in Rename without pressing Enter, hover Save, press Ctrl+S, then click Save. Request close and cancel.

![Ctrl+S is advertised but silently skipped, then Save reports success beside an unfinished name](S01.gif)

**Result** Fail before the fix. Ctrl+S left the file unchanged. The click wrote X=8 under Gold coin and reported only “Project saved”. The draft survived, but neither the hint nor the result explained which name was on disk.

### S02 — Save the move only

**Steps** On a fresh copy try clean Save and Ctrl+S. Repeat S01. Click Save again with only the draft left, then cancel close.

![The hint and footer distinguish a skipped shortcut from saving the move without the pending name](S02.gif)

**Result** Pass. Clean attempts did not replace the file. The shortcut explained how to confirm or cancel. The button wrote tile 1 at (8, 0) under Gold coin, named the excluded field and became unavailable. Cancelling close brought back Sun coin in the field.

### S03 — Save and branch from the name

**Steps** Press Enter and Ctrl+S. Repeat both save routes. Undo, redo, undo, then confirm Star coin and try Redo. Cancel close, undo and redo that branch, close with discard and reopen.

![The saved name is Sun coin, the new branch is Star coin and reopening restores Sun coin at X=8](S03.gif)

**Result** Pass. Undo to Gold coin was dirty; Ctrl+Y to Sun coin was clean. Star coin replaced the previous Redo path. Repeats and discard left the Sun coin file unchanged. The ID remained gold-coin.

### S04 — Retry with a suspended duration

**Steps** At 1160 × 820 in Animations, try both clean routes, append Gold coin, type 12 in Duration and press Ctrl+S. Deny directory writes and click Save. Restore access, switch to Tiles, hover Save, press Ctrl+S and return to Sprites.

![The failed click keeps the edit available and saving from Tiles excludes the pending duration](S04.gif)

**Result** Pass. The blocked shortcut and permission error left two frames on disk. Retry saved three frames at 8, 8 and 8 ticks and identified the excluded duration. The third frame stayed selected with 12 still in the field.

### S05 — Retry from search

**Steps** Confirm 12. Search for Coin in the browser. Deny writes, press Ctrl+S, restore access and retry. Repeat Ctrl+S and click Save. Continue typing “ spin”, leave search, undo, redo with Ctrl+Shift+Z and reopen.

![A failed keyboard save and retry keep search active; the reopened third frame lasts 12 ticks](S05.gif)

**Result** Pass. Failure retained the 24-tick file. Retry wrote 28 ticks without moving focus. Clean repeats did not replace the file. Undo returned to 24 dirty, Redo to 28 clean. Reopening showed gold-coin at 12 ticks on frame three.

### S06 — Replace after a saved append

**Steps** At 848 × 620 append Sun coin to Coin spin and click Save. Change frame three to 19 ticks. Choose Second Room, cancel replacement and leave the browser. Undo, redo, choose Second Room again, discard and reopen the first project.

![Cancel preserves the 19-tick edit and its history while discard restores the saved eight-tick frame](S06.gif)

**Result** Pass. The first save kept the references gold-coin, coin-edge, gold-coin. Cancel preserved the 35-tick turn. Undo reached 24 clean, Redo reached 35 dirty. Replacement left both files unchanged. The reopened turn had three eight-tick frames.

### S07 — Return from another window

**Steps** At 848 × 620 move Gold coin to X=8, type Night coin without confirming and transfer X11 focus to another window and back. Try Ctrl+S, cancel the name with Esc, press Ctrl+S again, close and reopen.

![The draft survives loss of focus; cancelling it allows the move alone to be saved](S07.gif)

**Result** Pass. Returning did not confirm the name or bypass the shortcut guard. After Esc the shortcut saved Gold coin at (8, 0). Close required no discard.

## Code and packages

[Input dispatch](../../../../internal/smsengine/gui/editor/workspace.go) checks focus before forwarding a shortcut. The [shell](../../../../internal/smsengine/gui/editor/shell/shell.go) uses the same rectangles for drawing and clicks. The [workspace action](../../../../internal/smsengine/gui/editor/shell.go) checks [confirmed edits separately from discard protection](../../../../internal/smsengine/gui/editor/workspace_dialog.go). The [save path](../../../../internal/smsengine/gui/editor/assets.go) snapshots the library, not the active or suspended field. Only after [manifest replacement](../../../../internal/smsengine/gui/editor/project/project.go) does it mark actor versions and history saved. The [status bar](../../../../internal/frontend/ui/status.go) shortens the path before cutting the field name.

```mermaid
sequenceDiagram
    actor User
    participant W as Workspace
    participant H as History
    participant P as Project
    User->>W: Release move or confirm duration
    W->>H: Finish one edit
    User->>W: Start another field, then try Save
    alt Shortcut with focused draft
        W-->>User: Save skipped, confirm or cancel first
    else No confirmed edits
        W-->>User: No write
    else Button or allowed shortcut
        W->>P: Save confirmed library and project assets
        P->>P: Validate, write temporary file, close and rename
        alt Write failed
            P-->>W: Error
            W-->>User: Keep edit, draft and previous save point
        else File replaced
            W->>H: Mark saved without clearing history
            W-->>User: Report destination and any excluded field
        end
    end
```

Selected direct imports relative to internal. The workspace owns draft semantics; the shared UI only fits and displays the resulting text.

```mermaid
flowchart LR
    W["smsengine/gui/editor"] --> S["editor/shell"]
    S --> U["frontend/ui"]
    S --> I["frontend/interaction"]
    U --> I
    W --> A["editor/actorview"]
    A --> D["edit"]
    W --> H["smsengine/history"]
    H --> D
    H --> R["romkit/actor"]
    W --> P["editor/project"]
    P --> R
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Workflow | Explain how to include a draft instead of advertising a blocked shortcut. | Workspace | Implemented | S01–S02, S04 and S07. |
| R02 | Code | Name the excluded field even on another tab or with a long path. | Workspace and shared UI | Implemented | S02 and S04, plus the status test. |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks only. No unaided artist trial recorded. The replacement scenario checks saved data, not the separate native chooser review.
