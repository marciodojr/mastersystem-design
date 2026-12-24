# M140 · Sprite card

[Checklist](../../../milestones/sprites-control-checklist.md#m140) · [Milestone](../../../roadmaps/v1.22.0.md#140-sprite-library) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass in scripted checks.

## Process

Distinguish two truncated names, select the intended pose and clear stale part selection.

## Starting point

Base `88311863` with the [Find sprite changes](../140-find-sprite/review.md). Use disposable Pickup Room A and Second Room B, clean history and an isolated library. Player marker starts selected. Gold coin uses tile 1 at (0, 0). Blue gem uses tiles 188 and 189.

## Control

Thumbnail and two-line caption. Hover then click a card.

## Expected behavior

Only a deliberate selection changes the active ID. Switching poses clears the old part. Browsing alone must never dirty a project or write to disk.

## Validation method

The [library workflow](../140-delete-sprite/lifecycle.md) gives the setup, exact saved values, checks and limitations. Each pair below uses the compact window first. The [shared controls](../../../../internal/smsengine/gui/editor/actorview/ui/library.yaml) supply the commands. Compare the [reference workspaces](../../../milestones/108-editor-references.md#visual-review) at both sizes.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Like Tiles, the card uses a pointer, rollover fill and selected border. The 53 px high target includes caption and thumbnail. The hint expands the shortened name and adds dimensions and part count. |
| Use and usability | Pass | Pickup 13 and 14 have similar shortened captions. The full hint, gem or coin thumbnail, and two versus one part distinguish them. |
| Undo | Pass | Selecting another card between two copies adds no undo entry. |
| Redo | Pass | Redo selects the restored duplicate by its recorded index. |
| Save | Pass | Hover and selection preserve file bytes. The source and edited copy remain separately identifiable. |
| Discard changes | Pass | Browsing leaves A and B byte-identical. No card click persists a new selection to the file. See [replacement and close](../140-delete-sprite/review.md). |
| Runtime calls | Pass | [`TestSpriteBrowserBetweenEdits`](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and the recorded input below. |
| Package imports | Pass | Direct imports checked with `go list` and the [frontend audit](../../../../.agents/skills/verify-frontend/scripts/deps.py). |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The current card has an accent border. Hovering a different pose shows the full caption before selection. |
| Repeated work | Only visible poses get thumbnail draws. |
| Undo unit | Changing a card resets the part index without changing the part list. |
| Repeated activation | Hover keeps Gold coin active. Clicking 14 then 13 changes the canvas and clears the old part. The gap between cards is outside the hit rectangles. |
| Cancellation and focus | Leaving a card without a click changes no selection. |

## Scenarios

### S01 — Tell two similar names apart at 848 × 620

**Steps** Select a part of Gold coin at Edit zoom. Scroll to the bottom. Pause on 13 and 14, select 14 then 13 and hover the canvas title.

![Tell two similar names apart at 848 × 620](S01.gif)

**Result** Pass. The hints expose both suffixes. The canvas changes from a single 8 × 8 part to two parts spanning 14 × 12. The old part has no selection outline.

### S02 — Tell two similar names apart at 1160 × 820

**Steps** Select a part of Gold coin at Edit zoom. Scroll to the bottom. Pause on 13 and 14, select 14 then 13 and hover the canvas title.

![Tell two similar names apart at 1160 × 820](S02.gif)

**Result** Pass. The hints expose both suffixes. The canvas changes from a single 8 × 8 part to two parts spanning 14 × 12. The old part has no selection outline.

## Code and packages

[Input](../../../../internal/smsengine/gui/editor/actors.go) routes to the [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). The browser maps the clicked visible slot back to its library index. The [sprite tool](../../../../internal/smsengine/gui/editor/sprites/editor.go) changes the revision for successful edits. [History](../../../../internal/smsengine/gui/editor/history.go) restores selection and parts. [Project save](../../../../internal/smsengine/gui/editor/assets.go) marks changes saved only after a successful write.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant B as Browser
    participant S as Sprites
    participant H as History
    participant P as Project
    W->>B: Hit test a visible card
    B->>B: Set Sprite and clear Part on change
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
| R01 | Code | Resolve the visible result through its library index and reset Part on a change. | Editor | Implemented | [Regression check](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). |
| R02 | Workflow | Keep full names available on hover alongside dimensions and part count. | Sprites | Implemented | [Compact](S01.gif) and [wide](S02.gif) checks. |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks under Linux Xvfb. No unaided artist session or physical desktop trial. Retained the existing behavior and added regression coverage.
