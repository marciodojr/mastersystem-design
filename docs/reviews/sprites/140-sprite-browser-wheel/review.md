# M140 · Sprite browser wheel

[Checklist](../../../milestones/sprites-control-checklist.md#m140) · [Milestone](../../../roadmaps/v1.22.0.md#140-sprite-library) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass in scripted checks.

## Process

Reach the first and last rows without moving the canvas. Check visibility after copy and delete.

## Starting point

Base `88311863` with the [Find sprite changes](../140-find-sprite/review.md). Use disposable Pickup Room A and Second Room B, clean history and an isolated library. Player marker starts selected. Gold coin uses tile 1 at (0, 0). Blue gem uses tiles 188 and 189.

## Control

Wheel over the bottom cards.

## Expected behavior

Reach both ends without panning the canvas or editing assets. Changes to the list must reveal the new selection. Browsing alone must never dirty a project or write to disk.

## Validation method

The [library workflow](../140-delete-sprite/lifecycle.md) gives the setup, exact saved values, checks and limitations. Each pair below uses the compact window first. The [shared controls](../../../../internal/smsengine/gui/editor/actorview/ui/library.yaml) supply the commands. Compare the [reference workspaces](../../../milestones/108-editor-references.md#visual-review) at both sizes.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | As in the Tiles project browser the wheel acts under the pointer, with the same visible thumb and no extra focus stop. The action row and cards share one scroll range. |
| Use and usability | Pass | Large bursts reach the first and last rows. The canvas stays on pickup 13 at the same zoom. |
| Undo | Pass | After scrolling, Undo restores the deleted copy in S01 and S02. |
| Redo | Pass | Redo removes the duplicate and reveals the surviving end row. |
| Save | Pass | Wheel movement leaves both manifests untouched. Only confirmed edits are saved. |
| Discard changes | Pass | Browsing leaves A and B byte-identical. No wheel input persists to the file. See [replacement and close](../140-delete-sprite/review.md). |
| Runtime calls | Pass | [`TestSpriteBrowserBetweenEdits`](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and the recorded input below. |
| Package imports | Pass | Direct imports checked with `go list` and the [frontend audit](../../../../.agents/skills/verify-frontend/scripts/deps.py). |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The range counter reaches 1–4 or 1–6 at the top and 17–20 or 19–20 at the bottom. |
| Repeated work | Fractional turns accumulate until a row is reached. |
| Undo unit | Wheel turns change only First and the fractional remainder. |
| Repeated activation | At either end more turns leave the range clamped. Copy reveals the appended pose, Delete reveals the last survivor and Undo returns to the copy. |
| Cancellation and focus | Wheel input over the browser does not change canvas pan or zoom. |

## Scenarios

### S01 — Scroll without panning at 848 × 620

**Steps** With 13 selected, wheel eight steps toward the start then eight toward the end. Copy, delete, undo and redo.

![Scroll without panning at 848 × 620](S01.gif)

**Result** Pass. Copy is disabled while the selected pose is offscreen. The end restores the action. The total moves through 20, 21, 20, 21 and 20 with the selected card visible after each edit.

### S02 — Scroll without panning at 1160 × 820

**Steps** With 13 selected, wheel eight steps toward the start then eight toward the end. Copy, delete, undo and redo.

![Scroll without panning at 1160 × 820](S02.gif)

**Result** Pass. Copy is disabled while the selected pose is offscreen. The end restores the action. The total moves through 20, 21, 20, 21 and 20 with the selected card visible after each edit.

## Code and packages

[Input](../../../../internal/smsengine/gui/editor/actors.go) routes to the [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). The browser consumes vertical motion within its bounds. The [sprite tool](../../../../internal/smsengine/gui/editor/sprites/editor.go) changes the revision for successful edits. [History](../../../../internal/smsengine/gui/editor/history.go) restores selection and parts. [Project save](../../../../internal/smsengine/gui/editor/assets.go) marks changes saved only after a successful write.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant B as Browser
    participant S as Sprites
    participant H as History
    participant P as Project
    W->>B: Wheel over project cards
    B->>B: Accumulate wheel and bound First
    B-->>W: View state only
    Note over W,B: No revision or write
    W->>S: Separate Copy command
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
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Accumulate fractional wheel motion inside the browser and bound the result. | Editor | Implemented | [Regression check](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). |
| R02 | Workflow | Keep scrolling separate from selecting or moving a part. | Sprites | Implemented | [Compact](S01.gif) and [wide](S02.gif) checks. |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks under Linux Xvfb. No unaided artist session or physical desktop trial. Retained the existing behavior and added regression coverage.
