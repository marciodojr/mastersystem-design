# M139 · Inspector scrollbar

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Review procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted checks. Dragging across the project browser now reaches the end of a long animation.

## Process

Grab the outer thumb and take the shortest route to Coin edge, even if the pointer leaves the inspector. Return to the controls and edit only that frame.

## Starting point

Base `791bc074` plus the local redesign. Disposable [Pickup Room](../../../../romkit/examples/gopickuproom/) and isolated library. For the long timeline, rename gold-coin to “Gold coin with a notched edge facing east” and coin-spin to “Coin spin in the treasure room before collection”. Alternate gold-coin and coin-edge for 20 frames, with frame N lasting N ticks (210 total). Start clean unless continuing a saved run.

## Control

The outer track uses the [shared scrollbar](../../../../internal/frontend/ui/scrollbar.go) and the same eight-pixel target width as the [project browser](../../../../internal/smsengine/gui/editor/actor_browser.go). The adjacent thumbnail track scrolls pictures, not sections. A track click centers the thumb at the pointer, clamped to the ends, rather than moving a fixed page.

## Expected behavior

Capture the pointer until release or cancellation. Never select a card by dragging into it. Leave no active drag when the track vanishes. A partially hidden button accepts input and offers a label only on the visible pixels.

## Validation method

Linux Xvfb, X11 EGL, normal project window at 848 × 620 and 1160 × 820. Compare the track ends, frame footer, active card and file bytes. [Dispatch checks](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) grab both the picker and inspector, release over the browser, test both sides of the exact clip boundary and check cancellation by Esc, dialog, tab change and resize. The checks assert clean state and no Undo entry.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | S02–S03 use the shared track jump and thumb offset at both sizes. S05 checks clipping. |
| Use and usability | Pass | S01 failed; S02–S03 reach frame 20 without selecting another asset. S07 distinguishes the two tracks. |
| Undo | Pass | S04 returns directly to 25 ticks. [Wheel S03](../139-inspector-wheel/review.md#s03--change-the-two-ends) also crosses a track jump between two edits. |
| Redo | Pass | S04 restores 29. The alternate 25-tick branch in Wheel S03 survives Ctrl+Y. |
| Save | Pass | [Wheel S04](../139-inspector-wheel/review.md#s04--retry-and-reopen) retries a denied save after the track jump. The saved frame is still coin-edge, not the first visible row. |
| Discard changes | Pass | S04 checks both projects. [Close](../139-floating-labels/review.md#s06--close-over-the-title) also discards a duration reached via the upper track. |
| Runtime calls | Pass | S01–S06 and the two-size dispatch checks match the capture and release paths. |
| Package imports | Pass | Verified the view, scrollbar, history and project imports with go list. |

## Scenarios

### S01 — Lose the thumb over the browser

**Steps** At 848 × 620 grab the Animation inspector thumb near the top, move directly into blank space in the project browser and release there.

![The pointer reaches the browser but Playback stays visible and frame 20 is missing](S01.gif)

**Result** Fail before the fix. The browser consumed movement and release before the inspector could handle them. No write.

### S02 — Drag through the lower edge

**Steps** Repeat S01. Hover and select the last row, click halfway up the free track and then at its top.

![The bottom of the timeline is reachable and the upper track returns to Playback](S02.gif)

**Result** Pass. The last row became visible while still dragging. Only the click selected frame 20. The track moved the panel, not the selection.

### S03 — Drag in the wide window

**Steps** At 1160 × 820 drag from the thumb into the browser, release and select the last row. Click inside the thumb, then above it.

![The wider inspector still reaches frame 20 and returns to the first section](S03.gif)

**Result** Pass. The grab did not jump, the upper track did, and Coin edge remained selected. No dirty state or write.

### S04 — Replace the project

**Steps** Continue [Wheel S04](../139-inspector-wheel/review.md#s04--retry-and-reopen) at 848 × 620. Select frame 20, click the upper track, open Frame editing and change 25 to 29. Request Second Room through Enter path, cancel and back out. Undo and redo. Repeat, discard and reopen Pickup Room.

![Replacement cancellation retains 29 ticks while confirmed discard restores 25](S04.gif)

**Result** Pass. Cancel kept the last frame editable. Undo restored 217 total ticks and Redo restored 221. Second Room opened clean; reopening the original showed 25 on the last frame. Both files were byte-identical to their saved versions.

### S05 — Straddle the clip

**Steps** At 848 × 620 drag until only the bottom of Play remains visible. Click just above the clip, then on the remaining pixels. Pause.

![Only the visible strip of Play offers a label and starts the preview](S05.gif)

**Result** Pass. No hint or playback above the clip. Just inside, the action label appeared and playback started. Pause stopped it without a write.

### S06 — Cancel and grab again

**Steps** Press Esc in mid-drag, continue moving into the browser, then release. Drag again, move focus to another X11 window, release there and return. Hover the rail and click the lower track.

![The inspector stops moving after Escape and resumes normal input after focus returns](S06.gif)

**Result** Pass. No further scrolling after Esc. Hovering Sprites worked on return, and the track reached frame 20 without selecting it.

### S07 — Distinguish the two tracks

**Steps** At 1160 × 820 choose Tiles, scroll the thumbnails, then enlarge the project browser until the outer track appears. Drag the outer thumb towards the top toolbar, release and hover the inner track.

![The outer track appears next to the shortened tile picker after the browser grows](S07.gif)

**Result** Pass. The rightmost track moved the sections, not the tile row. The other track offered its own hint after release. No part was added.

## Code and packages

[updateActors](../../../../internal/smsengine/gui/editor/actors.go) now routes captured navigation ahead of hovered surfaces. [Inspector](../../../../internal/smsengine/gui/editor/actorview/inspector.go) uses [CanvasScroll](../../../../internal/frontend/ui/canvas_scroll.go), and the [picker](../../../../internal/smsengine/gui/editor/sprites/groups.go) uses its own grid drag. [Focus loss](../../../../internal/smsengine/gui/editor/workspace.go) and [dialogs](../../../../internal/smsengine/gui/editor/workspace_dialog.go) clear navigation. [History](../../../../internal/smsengine/gui/editor/history.go) records a confirmed duration, not a drag; [open](../../../../internal/smsengine/gui/editor/assets.go) replaces the project only after confirmation.

```mermaid
sequenceDiagram
    actor User
    participant W as Workspace
    participant I as Inspector
    participant U as CanvasScroll
    participant H as History
    participant P as Project
    User->>W: Press thumb or free track
    W->>H: Begin candidate checkpoint
    W->>I: Handle press
    I->>U: Grab offset or center
    User->>W: Drag beyond panel
    W->>I: Route to captured inspector before browser
    I->>U: Clamp position
    User->>W: Release over browser
    W->>I: Release capture
    W->>H: Finish unchanged revision
    User->>W: Confirm new frame duration
    W->>H: Record changed revision
    alt Cancel replacement
        W-->>User: Keep edit and history
    else Discard
        W->>P: Read requested project without saving old one
    end
```

Selected direct imports relative to internal. The editor subpackages are under smsengine/gui/editor. The project, history and actor dependency trees contain neither frontend packages nor Ebitengine.

```mermaid
flowchart LR
    W["smsengine/gui/editor"] --> V["editor/actorview"]
    W --> S["editor/sprites"]
    S --> G["editor/groupgrid"]
    S --> V
    V --> U["frontend/ui"]
    G --> U
    U --> I["frontend/interaction"]
    W --> H["smsengine/history"]
    W --> P["editor/project"]
    H --> R["romkit/actor"]
    P --> R
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Prioritize captured navigation and clear stale grabs. | Workspace | Implemented | S01–S03, S06 and dispatch assertions. |
| R02 | Workflow | Match the project track width and make the outer jump discoverable. | Actor view | Implemented | S02 and S07 show the shared track hint and distinct targets. |

## File review

**Reviewer notes**

**Feedback log**

Scripted desktop and dispatch checks only. No unaided artist trial recorded.
