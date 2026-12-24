# M140 · Sprite browser scrollbar

[Checklist](../../../milestones/sprites-control-checklist.md#m140) · [Milestone](../../../roadmaps/v1.22.0.md#140-sprite-library) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass in scripted checks.

## Process

Reach the last card by thumb and track. Switch workspaces and return to a visible selection.

## Starting point

Base `88311863` with the [Find sprite changes](../140-find-sprite/review.md). Use disposable Pickup Room A and Second Room B, clean history and an isolated library. Player marker starts selected. Gold coin uses tile 1 at (0, 0). Blue gem uses tiles 188 and 189.

## Control

Vertical thumb and track at the right of the card row.

## Expected behavior

Reach the last row and restore the selected card when returning from another tab. Browsing alone must never dirty a project or write to disk.

## Validation method

The [library workflow](../140-delete-sprite/lifecycle.md) gives the setup, exact saved values, checks and limitations. Each pair below uses the compact window first. The [shared controls](../../../../internal/smsengine/gui/editor/actorview/ui/library.yaml) supply the commands. Compare the [reference workspaces](../../../milestones/108-editor-references.md#visual-review) at both sizes.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The right edge uses the same 8 px track, shared scrollbar geometry and drag handling as artwork browsing in Tiles. It has no separate keyboard focus or caption. |
| Use and usability | Pass | Track and thumb scroll the row independently of the selected sprite. Returning to Sprites reveals pickup 14. |
| Undo | Pass | Thumb travel between copies adds no intermediate step. |
| Redo | Pass | Redo reveals the copy even after dragging to the end. |
| Save | Pass | Track position is transient. Reopen A and use the saved IDs to locate the poses. |
| Discard changes | Pass | Browsing leaves A and B byte-identical. Scroll position cannot change the reopened parts. See [replacement and close](../140-delete-sprite/review.md). |
| Runtime calls | Pass | [`TestSpriteBrowserBetweenEdits`](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and the recorded input below. |
| Package imports | Pass | Direct imports checked with `go list` and the [frontend audit](../../../../.agents/skills/verify-frontend/scripts/deps.py). |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The thumb position and range change together. A page away from the selected card disables Rename. |
| Repeated work | The track maps directly to a bounded row. |
| Undo unit | Track clicks and thumb drags are view state. |
| Repeated activation | Releasing beyond the track ends the drag. Scrolling away disables actions on the offscreen selection. A tab round trip returns it to view. |
| Cancellation and focus | The thumb releases outside the track. Returning from Tiles reveals the active pose. |

## Scenarios

### S01 — Return to the last pose at 848 × 620

**Steps** Start on the last row. Press the top of the track, then drag the thumb down and release below the track. Click pickup 14, page to the start, visit Tiles and return.

![Return to the last pose at 848 × 620](S01.gif)

**Result** Pass. Both ends are reachable. The first row appears without selecting Player marker. The same last card is highlighted on return.

### S02 — Return to the last pose at 1160 × 820

**Steps** Start on the last row. Press the top of the track, then drag the thumb down and release below the track. Click pickup 14, page to the start, visit Tiles and return.

![Return to the last pose at 1160 × 820](S02.gif)

**Result** Pass. Both ends are reachable. The first row appears without selecting Player marker. The same last card is highlighted on return.

## Code and packages

[Input](../../../../internal/smsengine/gui/editor/actors.go) routes to the [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). The shared track converts pointer travel into whole rows. The [sprite tool](../../../../internal/smsengine/gui/editor/sprites/editor.go) changes the revision for successful edits. [History](../../../../internal/smsengine/gui/editor/history.go) restores selection and parts. [Project save](../../../../internal/smsengine/gui/editor/assets.go) marks changes saved only after a successful write.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant B as Browser
    participant S as Sprites
    participant H as History
    participant P as Project
    W->>B: Track press or captured thumb drag
    B->>B: CanvasScroll.Update sets First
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
| R01 | Code | Use the shared scroll capture and clamp the first row after a resize. | Editor | Implemented | [Regression check](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). |
| R02 | Workflow | Keep the selected pose when paging through other rows. | Sprites | Implemented | [Compact](S01.gif) and [wide](S02.gif) checks. |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks under Linux Xvfb. No unaided artist session or physical desktop trial. Retained the existing behavior and added regression coverage.
