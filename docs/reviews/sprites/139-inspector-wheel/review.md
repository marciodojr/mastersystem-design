# M139 · Inspector wheel

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Review procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted checks. Wheel movement stays with the pictures or the surrounding sections, not both.

## Process

Find the last edge-on pose and make it linger without changing a neighboring frame. First browse more artwork without losing the selected pose.

## Starting point

Base `791bc074` plus the local redesign. Disposable [Pickup Room](../../../../romkit/examples/gopickuproom/) and isolated library. For the long timeline, rename gold-coin to “Gold coin with a notched edge facing east” and coin-spin to “Coin spin in the treasure room before collection”. Alternate gold-coin and coin-edge for 20 frames, with frame N lasting N ticks (210 total). Start clean unless continuing a saved run.

## Control

The right panel follows the [Tiles inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go) at 38 logical pixels per notch. Its nested thumbnails use the [same grid](../../../../internal/smsengine/gui/editor/groupgrid/grid.go) as Map and Tiles. An open set list takes precedence. No click or focus is required.

## Expected behavior

Scrolling a long grid moves rows, even at the inspector boundary. At the last row further wheel input stays in that grid. When all thumbnails fit, the surrounding inspector can scroll. The timeline scrolls with the sections. Only selecting a row changes the target.

## Validation method

Linux Xvfb, X11 EGL, normal project window at 848 × 620 and 1160 × 820. Compare visible thumbnails, section headers, canvas framing, selected frame, total ticks, Undo depth and manifest bytes. The [dispatch checks](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) also feed 100 deltas of 0.01. Previously each was truncated to zero; together they now move 38 pixels. Held mouse buttons, horizontal scroll and zoom do not move the outer inspector. Fractional input was injected, not a physical trackpad trial.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | S01–S02 separate thumbnail rows from the outer panel. The shared wheel router handles zoom and drag exclusions. |
| Use and usability | Pass | S03 selects frame 20 and returns to Duration without losing it. |
| Undo | Pass | S03: two undos restore 212 then 210 ticks, with no stop for navigation. |
| Redo | Pass | S03: both edits return; replacing 24 with 25 invalidates the previous redo. |
| Save | Pass | S04: denied write leaves the file intact. Retry and restart recover 217 ticks. |
| Discard changes | Pass | [Replacement](../139-inspector-scrollbar/review.md#s04--replace-the-project) and [close](../139-floating-labels/review.md#s06--close-over-the-title) reach the saved final row by wheel after restart. |
| Runtime calls | Pass | The routing order below matches S01–S04 and the fractional dispatch test. |
| Package imports | Pass | Checked the grid, input, history and storage edges below with go list. |

## Scenarios

### S01 — Browse pictures and sections

**Steps** At 848 × 620 open a disposable [Grimoires](../../../../romkit/examples/grimoires/) copy. Scroll Groups, expand Sprite details, scroll the margin back up, then scroll the pictures to their end. Scroll the margin down. Drag the outer thumb up, switch to Tiles and scroll again.

![Group rows, details and tile rows move independently around South 1](S01.gif)

**Result** Pass. The group and tile grids moved independently. Only the outer scroll moved the sections. South 1 and the file stayed unchanged.

### S02 — Return from the last row

**Steps** At 1160 × 820 try the short group grid, switch to Animations and scroll over the timeline, then in the left margin of the inspector. Select frame 20. Scroll to Playback.

![A complete grid stays still and the long timeline scrolls to Coin edge](S02.gif)

**Result** Pass. The grid already fit. The timeline reached the end without selecting anything until the click. The footer still said frame 20 at Playback, and Later explained why it could not move.

### S03 — Change the two ends

**Steps** At 848 × 620 expand Frame editing, try Earlier on frame 1, then change Duration to 3. Wheel to frame 20, verify its hover label, select it and use the outer track to get back to Frame editing. Set 24 ticks. Undo twice, redo twice, undo once, set 25 instead and try Ctrl+Y.

![The first and last durations change in separate transactions despite scrolling, track clicks and hovering](S03.gif)

**Result** Pass. Earlier did nothing. The totals moved 210 → 212 → 216 → 212 → 210 → 216 after both redos. The new branch stayed at 217. No disk write.

### S04 — Retry and reopen

**Steps** Continue S03. Deny writes on the disposable directory and click Save. Restore access, retry with Ctrl+S, undo and redo across the save point, then restart and wheel to frame 20.

![Permission failure, successful retry, save point crossing and reopened last frame](S04.gif)

**Result** Pass. The denial kept the old bytes and dirty state. Retry saved gold-coin at 3 and coin-edge at 25, with frames 2–19 unchanged. Undo marked 212 dirty; Redo marked 217 clean. Restart showed 25 ticks on frame 20.

## Code and packages

[Workspace routing](../../../../internal/smsengine/gui/editor/actors.go) gives [source pictures](../../../../internal/smsengine/gui/editor/sprites/groups.go) priority over the [inspector](../../../../internal/smsengine/gui/editor/actorview/inspector.go). Both use [CanvasWheelAt](../../../../internal/frontend/interaction/canvas.go). Layout clamps before rounding. Only confirming a valid [duration](../../../../internal/smsengine/gui/editor/animations/editor.go) advances the actor revision used by [history](../../../../internal/smsengine/gui/editor/history.go). [Save](../../../../internal/smsengine/gui/editor/assets.go) reaches [project storage](../../../../internal/smsengine/gui/editor/project/project.go) independently.

```mermaid
sequenceDiagram
    actor User
    participant W as Workspace
    participant G as Picker grid
    participant I as Inspector
    participant A as Animations
    participant H as History
    participant P as Project
    User->>W: Wheel in right panel
    alt Scrollable source pictures
        W->>G: Consume row delta and clamp
    else Margin or timeline
        W->>I: Accumulate pixel offset and clip
    end
    User->>W: Select frame and confirm duration
    W->>H: Begin edit
    W->>A: Validate ticks and update frame
    W->>H: Finish changed revision
    User->>W: Save
    W->>P: Save configuration
    P-->>W: Error keeps dirty state or success marks saved
```

Selected direct imports relative to internal. The editor subpackages are under smsengine/gui/editor. The project, history and actor dependency trees contain neither frontend packages nor Ebitengine.

```mermaid
flowchart LR
    W["smsengine/gui/editor"] --> S["editor/sprites"]
    W --> A["editor/animations"]
    S --> G["editor/groupgrid"]
    S --> V["editor/actorview"]
    A --> V
    V --> I["frontend/interaction"]
    G --> I
    G --> U["frontend/ui"]
    V --> U
    W --> H["smsengine/history"]
    W --> P["editor/project"]
    H --> R["romkit/actor"]
    P --> R
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep subpixel input until layout and clamp before drawing. | Actor view | Implemented | 100 small inputs now equal one notch. |
| R02 | Workflow | Keep wheel routing local and document the margin route. | Sprites | Implemented | S01–S03 and the [guide](../../../guides/smsengine-workspace.md#create-sprites-and-entities). |

## File review

**Reviewer notes**

**Feedback log**

Scripted desktop and dispatch checks only. No unaided artist trial recorded.
