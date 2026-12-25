# M140 · Sprite browser resize

[Checklist](../../../milestones/sprites-control-checklist.md#m140) · [Milestone](../../../roadmaps/v1.22.0.md#140-sprite-library) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass in scripted checks.

## Process

Drag the handle to reveal another row. Check limits and selection after resizing the window.

## Starting point

Base `88311863` with the [Find sprite changes](../140-find-sprite/review.md). Use disposable Pickup Room A and Second Room B, clean history and an isolated library. Player marker starts selected. Gold coin uses tile 1 at (0, 0). Blue gem uses tiles 188 and 189.

## Control

Top center grip on Project sprites. Press, drag vertically and release.

## Expected behavior

Fit another row while keeping the selected pose visible. Clamp both ends and keep the canvas usable. Browsing alone must never dirty a project or write to disk.

## Validation method

The [library workflow](../140-delete-sprite/lifecycle.md) gives the setup, exact saved values, checks and limitations. Each pair below uses the compact window first. The [shared controls](../../../../internal/smsengine/gui/editor/actorview/ui/library.yaml) supply the commands. Compare the [reference workspaces](../../../milestones/108-editor-references.md#visual-review) at both sizes.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Like the Tiles project browser, the center handle has a vertical resize cursor and a drag hint. Its 72 × 10 hit area straddles the edge, clear of the text field. |
| Use and usability | Pass | Dragging preserves the selected ID as the number of complete rows changes. |
| Undo | Pass | Resize and shrink between copies. Two undos remove the copies in order. |
| Redo | Pass | Redo of the first copy reveals it with two rows showing. |
| Save | Pass | The saved pose has no browser height. The part edit survives reopening. |
| Discard changes | Pass | Browsing leaves A and B byte-identical. Height is outside the project. See [replacement and close](../140-delete-sprite/review.md). |
| Runtime calls | Pass | [`TestSpriteBrowserBetweenEdits`](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and the recorded input below. |
| Package imports | Pass | Direct imports checked with `go list` and the [frontend audit](../../../../.agents/skills/verify-frontend/scripts/deps.py). |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The grip shows a resize cursor and hover instruction. A complete new row appears as soon as it fits. |
| Repeated work | Layout recomputes rows from the available height. |
| Undo unit | Changes to the grip and window size are view state. |
| Repeated activation | The handle keeps the drag outside the row until release. The minimum leaves a complete thumbnail and the maximum reserves 240 px above. |
| Cancellation and focus | Release ends resize even outside the grip. |

## Scenarios

### S01 — Make room for more poses at 848 × 620

**Steps** Select pickup 14 on the last row. Hover the grip, pull it up 60 px, then past each limit. Switch window sizes and back before the final capture.

![Make room for more poses at 848 × 620](S01.gif)

**Result** Pass. The second row exposes earlier poses. The range contracts to the last row and pickup 14 stays selected. The intervening window resize is outside the fixed-size recording.

### S02 — Make room for more poses at 1160 × 820

**Steps** Select pickup 14 on the last row. Hover the grip, pull it up 60 px, then past each limit. Switch window sizes and back before the final capture.

![Make room for more poses at 1160 × 820](S02.gif)

**Result** Pass. The second row exposes earlier poses. The range contracts to the last row and pickup 14 stays selected. The intervening window resize is outside the fixed-size recording.

## Code and packages

[Input](../../../../internal/smsengine/gui/editor/actors.go) routes to the [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). The grip owns a captured drag before the canvas gets navigation events. The [sprite tool](../../../../internal/smsengine/gui/editor/sprites/editor.go) changes the revision for successful edits. [History](../../../../internal/smsengine/gui/editor/history.go) restores selection and parts. [Project save](../../../../internal/smsengine/gui/editor/assets.go) marks changes saved only after a successful write.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant B as Browser
    participant S as Sprites
    participant H as History
    participant P as Project
    W->>B: Grip press and vertical drag
    B->>B: Set Height and recompute visible rows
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
| R01 | Code | Keep row count and selection in the browser across window changes. | Editor | Implemented | [Regression check](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). |
| R02 | Workflow | Reserve the canvas and one complete row at the two limits. | Sprites | Implemented | [Compact](S01.gif) and [wide](S02.gif) checks. |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks under Linux Xvfb. No unaided artist session or physical desktop trial. Retained the existing behavior and added regression coverage.
