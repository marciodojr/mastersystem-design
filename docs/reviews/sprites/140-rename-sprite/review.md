# M140 · Rename sprite

[Checklist](../../../milestones/sprites-control-checklist.md#m140) · [Milestone](../../../roadmaps/v1.22.0.md#140-sprite-library) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted checks and recovery tests.

## Process

Open the name field on a referenced sprite. Check the target and that opening alone does not commit.

## Starting point

Base `88311863` with the [Find sprite changes](../140-find-sprite/review.md). Use disposable Pickup Room A and Second Room B, clean history and an isolated library. Player marker starts selected. Gold coin uses tile 1 at (0, 0). Blue gem uses tiles 188 and 189.

## Control

Pencil above the project cards.

## Expected behavior

Select the current name without changing a frame or entity reference. Cancel must resume the same pose. Browsing alone must never dirty a project or write to disk.

## Validation method

The [library workflow](../140-delete-sprite/lifecycle.md) gives the setup, exact saved values, checks and limitations. Each pair below uses the compact window first. The [shared controls](../../../../internal/smsengine/gui/editor/actorview/ui/library.yaml) supply the commands. Compare the [reference workspaces](../../../milestones/108-editor-references.md#visual-review) at both sizes.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The shared pencil uses the same square bounds, spacing and hover label as Entities. Only a visible target can open the inline editor. |
| Use and usability | Pass | Rename selects the existing caption. Opening or typing leaves the selected card unchanged until Enter. |
| Undo | Pass | Opening the pencil adds nothing. A confirmed rename reverts in one step. |
| Redo | Pass | Redo brings back moon and its unchanged parts. |
| Save | Pass | The stored caption changes under the same sprite ID. Opening and cancelling leave disk alone. |
| Discard changes | Pass | The confirmed name remains moon after discarded removal. See [replacement and close](../140-delete-sprite/review.md). |
| Runtime calls | Pass | [`TestSpriteNameRetryAndReferences`](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and the recorded input below. |
| Package imports | Pass | Direct imports checked with `go list` and the [frontend audit](../../../../.agents/skills/verify-frontend/scripts/deps.py). |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The inline text highlights the existing name while the card still shows the committed caption. |
| Repeated work | The pencil selects the existing caption without a project write. |
| Undo unit | The first project step occurs at a changed confirmation. |
| Repeated activation | The pencil opens one draft even on a double-click. The [referenced pose check](../140-sprite-name-field/review.md) cancels Gold coin after a focus round trip. |
| Cancellation and focus | Esc keeps the old card and the draft cannot retarget another pose. |

## Scenarios

### S01 — Keep the copy in view at 848 × 620

**Steps** Find copy and click the pencil. Replace the selection with moon. Compare the card before and after Enter, undo and redo.

![Keep the copy in view at 848 × 620](S01.gif)

**Result** Pass. The card keeps its old name until confirmation. The filter clears to reveal moon and history switches between the two names on the same duplicate.

### S02 — Keep the copy in view at 1160 × 820

**Steps** Find copy and click the pencil. Replace the selection with moon. Compare the card before and after Enter, undo and redo.

![Keep the copy in view at 1160 × 820](S02.gif)

**Result** Pass. The card keeps its old name until confirmation. The filter clears to reveal moon and history switches between the two names on the same duplicate.

## Code and packages

[Input](../../../../internal/smsengine/gui/editor/actors.go) routes to the [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). The pencil starts the draft. Only FinishField can change a caption. The [sprite tool](../../../../internal/smsengine/gui/editor/sprites/editor.go) changes the revision for successful edits. [History](../../../../internal/smsengine/gui/editor/history.go) restores selection and parts. [Project save](../../../../internal/smsengine/gui/editor/assets.go) marks changes saved only after a successful write.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant B as Browser
    participant S as Sprites
    participant H as History
    participant P as Project
    W->>B: Rename a visible card
    B->>S: EditLibrary rename
    S-->>W: Select current name
    W->>W: EditLine in focused draft
    alt Escape or blank
        W->>W: Cancel or retain draft
    else Confirm valid change
        W->>S: FinishField under same ID
    end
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
    W --> D["editor/shell"]
    D --> U
    D --> I["frontend/interaction"]
    D --> X["jezek/xgb"]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | After confirmation clear a filter only when it would hide the renamed pose. | Editor | Implemented | [Regression check](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). |
| R02 | Workflow | Keep the same ID and selected card while editing the caption. | Sprites | Implemented | [Compact](S01.gif) and [wide](S02.gif) checks. |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks under Linux Xvfb. No unaided artist session or physical desktop trial. See the linked workflow for the recovery checks and comparison of saved files.
