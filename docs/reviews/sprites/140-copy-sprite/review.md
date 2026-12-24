# M140 · Copy sprite

[Checklist](../../../milestones/sprites-control-checklist.md#m140) · [Milestone](../../../roadmaps/v1.22.0.md#140-sprite-library) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted checks and recovery tests.

## Process

Duplicate a multi-part pose. Move one part, then use Move pose to realign the copy without changing the original.

## Starting point

Base `88311863` with the [Find sprite changes](../140-find-sprite/review.md). Use disposable Pickup Room A and Second Room B, clean history and an isolated library. Player marker starts selected. Gold coin uses tile 1 at (0, 0). Blue gem uses tiles 188 and 189.

## Control

Overlapping squares above the cards.

## Expected behavior

Allocate a distinct ID and independent parts. A part drag and Move pose on the copy must leave the source untouched. Browsing alone must never dirty a project or write to disk.

## Validation method

The [library workflow](../140-delete-sprite/lifecycle.md) gives the setup, exact saved values, checks and limitations. Each pair below uses the compact window first. The [shared controls](../../../../internal/smsengine/gui/editor/actorview/ui/library.yaml) supply the commands. Compare the [reference workspaces](../../../milestones/108-editor-references.md#visual-review) at both sizes.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The Entities Duplicate icon and toolbar spacing match. The browser checks selection visibility and the combined library limit before dispatch. The duplicate starts selected. |
| Use and usability | Pass | Searching for new finds the two-part pose. Copy creates an independent ID and reveals it after clearing the filter. |
| Undo | Pass | One Undo removes the copy. Undo of Move pose reverses only the translation. |
| Redo | Pass | Redo restores the same independent duplicate. The later translation is a separate step. |
| Save | Pass | The saved parts on sprite-1 and sprite-2 differ exactly by the two intended moves. |
| Discard changes | Pass | Discard restores moon with its independent offsets. See [replacement and close](../140-delete-sprite/review.md). |
| Runtime calls | Pass | [`TestSpriteLibraryDoubleClick`](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and the recorded input below. |
| Package imports | Pass | Direct imports checked with `go list` and the [frontend audit](../../../../.agents/skills/verify-frontend/scripts/deps.py). |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The duplicate appears beside the source at the end. The new name includes copy. |
| Repeated work | Cloning parts happens once per accepted action. |
| Undo unit | Duplication, renaming and the two drags are four separate steps. |
| Repeated activation | A double-click used to copy the copy. The same gesture now adds one card. Moving a part and then the whole duplicate leaves the source intact. |
| Cancellation and focus | Undo cancels the effect of a committed copy without changing its source. |

## Scenarios

### S01 — Duplicate a search result at 848 × 620

**Steps** Scroll away from New sprite, search for new and click the result. Double-click Copy, undo and redo.

![Duplicate a search result at 848 × 620](S01.gif)

**Result** Pass. The count goes from 21 to 22, back to 21 and then 22. Both cards show two parts and the copy is active.

### S02 — Duplicate a search result at 1160 × 820

**Steps** Scroll away from New sprite, search for new and click the result. Double-click Copy, undo and redo.

![Duplicate a search result at 1160 × 820](S02.gif)

**Result** Pass. The count goes from 21 to 22, back to 21 and then 22. Both cards show two parts and the copy is active.

### S03 — Realign only the duplicate at 848 × 620

**Steps** After renaming the copy moon, move its right part from X = 8 to 16. Enable Move pose and drag the left part one cell left. Undo and redo the whole move.

![Realign only the duplicate at 848 × 620](S03.gif)

**Result** Pass. The first move expands the width to 24. The second keeps that width and shifts both offsets. The saved source stays at 0 and 8 while moon uses −8 and 8.

### S04 — Realign only the duplicate at 1160 × 820

**Steps** After renaming the copy moon, move its right part from X = 8 to 16. Enable Move pose and drag the left part one cell left. Undo and redo the whole move.

![Realign only the duplicate at 1160 × 820](S04.gif)

**Result** Pass. The first move expands the width to 24. The second keeps that width and shifts both offsets. The saved source stays at 0 and 8 while moon uses −8 and 8.

### S05 — Reproduce the extra copy before the fix at 848 × 620

**Steps** Select Blue gem in the original 20 cards. Double-click Copy, undo and redo.

![Reproduce the extra copy before the fix at 848 × 620](S05.gif)

**Result** Fail before the guard. Two copies appeared. Undo removed only the second. S01 and S02 repeat the gesture after the correction.

### S06 — Reproduce the extra copy before the fix at 1160 × 820

**Steps** Select Blue gem in the original 20 cards. Double-click Copy, undo and redo.

![Reproduce the extra copy before the fix at 1160 × 820](S06.gif)

**Result** Fail before the guard. Two copies appeared. Undo removed only the second. S01 and S02 repeat the gesture after the correction.

## Code and packages

[Input](../../../../internal/smsengine/gui/editor/actors.go) routes to the [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). The editor clones the part slice before appending the copy. The [sprite tool](../../../../internal/smsengine/gui/editor/sprites/editor.go) changes the revision for successful edits. [History](../../../../internal/smsengine/gui/editor/history.go) restores selection and parts. [Project save](../../../../internal/smsengine/gui/editor/assets.go) marks changes saved only after a successful write.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant B as Browser
    participant S as Sprites
    participant H as History
    participant P as Project
    W->>B: Copy a visible pose
    B->>S: EditLibrary
    S->>S: Allocate another ID and clone Parts
    opt Revision changed
        S-->>W: Changed
        W->>H: Finish one edit
        W->>P: SaveConfig on explicit Save
        P-->>W: Mark saved or retain dirty edits
    end
```

Selected direct package imports.

```mermaid
flowchart LR
    W["gui/editor"] --> A["editor/actorview"]
    W --> U["frontend/ui"]
    A --> U
    W --> S["editor/sprites"]
    S --> A
    S --> R["romkit/actor"]
    W --> H["smsengine/history"]
    H --> R
    W --> P["editor/project"]
    P --> R
    W --> I["frontend/interaction"]
    U --> I
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Clone the parts and suppress the trailing click on the new selection. | Editor | Implemented | [Regression check](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). |
| R02 | Workflow | Check independence after both individual and whole-pose moves. | Sprites | Implemented | [Compact](S01.gif) and [wide](S02.gif) checks. |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks under Linux Xvfb. No unaided artist session or physical desktop trial. See the linked workflow for the recovery checks and comparison of saved files.
