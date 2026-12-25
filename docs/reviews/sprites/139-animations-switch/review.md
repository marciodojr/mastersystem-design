# M139 · Animations switch

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Sprites switch](../139-sprites-switch/review.md) · [Tab and recovery](../139-sprites-tab/review.md)

**Review status** Pass after retest. [S04](#s04--tell-the-source-from-the-current-frame) shows the final source label. These are scripted checks, not a first-time artist observation.

## Process

Extend Coin spin with Blue gem. Before appending anything, identify the source sprite, the animation being edited and the currently selected frame. Return to the pose without losing a field or silently committing it.

## Starting point

Base `791bc074` plus the local redesign. Linux Xvfb, X11 EGL, private settings and library, disposable [Pickup Room](../../../../romkit/examples/gopickuproom/) copies. Start clean with Gold coin and Coin edge at eight ticks each. In S03, edit Gold coin first. S04 uses the saved S03 project; S05 starts without actors, placements or their asset declarations.

## Control

Second icon-and-name button on the left, [Animations](../../../../internal/smsengine/gui/editor/animations/ui/inspector.yaml). Compare with the [Tiles rail](../../../../internal/smsengine/gui/editor/tiles/ui/modes.yaml). Both use [ToolButtonBounds](../../../../internal/frontend/ui/toolbar.go) and the shared [button renderer](../../../../internal/frontend/ui/action_icons.go). No shortcut. A pending name or duration blocks the other mode; Enter confirms and Esc cancels. Search is not a pending edit.

## Expected behavior

The mode change reveals the timeline and animation browser. It must not replace a frame, start playback or create an undo step. Create and Add frame use the chosen sprite, not necessarily the pose in the preview.

## Validation method

Paced window captures with the pointer ring, real clicks and keys. Follow the [tab checks and commands](../139-sprites-tab/review.md#fixtures-and-checks). [Dispatch tests](../../../../internal/smsengine/gui/editor/actor_controls_test.go) exercise both sizes, button boundaries, pending input and cross-mode history. The [group workflow](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) also switches with search focused.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | S02 and S04 show the same fixed-size target and active highlight at 848 × 620 and 1160 × 820. The inactive mode explains a field lock. |
| Use and usability | Pass | S02–S05 distinguish Blue gem from the displayed Gold coin, including the empty-library recovery. |
| Undo | Pass | S02 reverses the append from Sprites. S05 takes exactly two Undos for two creations. |
| Redo | Pass | S02 restores frame three. [Return S04](../139-sprites-switch/review.md#s04--branch-and-replace) checks that selecting a new source does not itself consume Redo and appending the new frame replaces the old branch. |
| Save | Pass | S03 verifies refusal, retry in the other mode, crossing the save point and the reopened frame ID. |
| Discard changes | Pass | S02 covers close. [Return S04](../139-sprites-switch/review.md#s04--branch-and-replace) confirms the surviving animation selection after cancellation and fresh selection in B. |
| Runtime calls | Pass | S02–S05 and the dispatch tests support the trace below. |
| Package imports | Pass | Checked the direct edges below with go list and the dependency audit. |

### Interaction checks

Switch immediately; expensive work is not scheduled. Reselecting the active mode during playback does not stop it. A blocked click leaves the text in place. Only creation, confirmation or an actual frame change advances the project revision.

## Scenarios

### S01 — Identify the new frame before clicking

**Steps** At 1160 × 820 choose Blue gem, switch to Animations and hover Add frame. Select Coin edge, visit Entities and return.

![Generic source hint and stopped timeline returning in preview state](S01.gif)

**Result** Fail before the fix. The hint said “selected sprite” but the visible browser listed animations. Visiting Entities also advanced the preview counter, turning a stopped selection into a preview. The file stayed unchanged.

### S02 — Pending names and an eight-tick append

**Steps** At 848 × 620 try switching during a Blue gem rename. Cancel with Esc and retry. Inspect Create and Add frame, append, undo from Sprites and redo from Animations. Try leaving a pending animation name. Cancel it, switch back, request close and cancel. Check history, discard on close and reopen.

![Disabled switch explains the field; Blue gem becomes the third frame and is discarded on close](S02.gif)

**Result** Pass. Both disabled buttons explained Enter and Esc. Both source hints identified Blue gem. Frame three lasted eight ticks, and the total became 24. Cancellation preserved history. The original two frames returned on reopen and the manifest was byte-identical.

### S03 — Confirm the source on disk

**Steps** At 1160 × 820 after extending Gold coin, choose Blue gem and append a frame. After the [two-edit round trip](../139-sprites-switch/review.md#s03--reverse-a-frame-then-a-pose), deny directory writes and press Ctrl+S. Restore access, switch to Sprites and click Save. Undo, change modes, redo and restart.

![The selected source, denied save, successful retry and reopened third frame](S03.gif)

**Result** Pass. The denied write left the manifest unchanged. Retry stored tile 2 at (8, 0) on Gold coin and appended `blue-gem` for eight ticks to `coin-spin`. Undo showed two frames and Unsaved. Redo restored all three and the clean state without writing again. The reopened third frame shows Blue gem.

### S04 — Tell the source from the current frame

**Steps** At 1160 × 820 choose Blue gem in the saved project. Hover Animations, switch and hover Add frame. Select Coin edge, play, double-click the active mode 145 ms apart, visit Map and return.

![Frame source Blue gem beside a timeline editing another pose; playback pauses on leaving](S04.gif)

**Result** Pass. The final rail hint explicitly says “Frame source: Blue gem”. Add frame names Blue gem while the current frame is Gold coin. The active-mode clicks left playback running. Returning from Map showed Play, not Pause, and retained editing frame two. No file change.

### S05 — Empty project and retry

**Steps** At 848 × 620 switch with no sprites, try Create animation, return and create a sprite from tile 1. Switch again, create the animation and undo both creations across modes.

![Creation is disabled until a sprite exists and then identifies the source](S05.gif)

**Result** Pass for switching. Both destinations were available throughout. The disabled action said “Create a sprite first”; retry created one eight-tick frame. Two Undos restored the empty state. The browser caption also says “No matches” without a query; distinguish this from a failed search in the M140 and M144 search reviews.

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes to [updateActors](../../../../internal/smsengine/gui/editor/actors.go). The field branch returns before mode handling. [Create](../../../../internal/smsengine/gui/editor/actor_browser.go) and [Add frame](../../../../internal/smsengine/gui/editor/animations/editor.go) resolve the selected sprite when invoked. [History](../../../../internal/smsengine/history/history.go) compares revisions. [Restore](../../../../internal/smsengine/gui/editor/history.go) restores selections, not the visible mode. [Save](../../../../internal/smsengine/gui/editor/assets.go) only marks the actor version saved after [SaveConfig](../../../../internal/smsengine/gui/editor/project/project.go) succeeds.

```mermaid
sequenceDiagram
    actor User
    participant W as Workspace
    participant V as Actor view
    participant A as Animations
    participant H as History
    participant P as Project
    User->>W: Click Animations
    W->>H: Begin Sprites checkpoint
    alt Field open
        W->>V: Keep draft and current mode
    else Switch allowed
        W->>V: Select mode and reveal animation
    end
    W->>H: Finish unchanged on release
    User->>W: Click Add frame
    W->>H: Begin Sprites checkpoint
    W->>A: Check source and capacity
    opt Available
        A->>V: Append selected ID and advance revision
    end
    W->>H: Finish only if changed
    User->>W: Undo or Redo in either mode
    W->>H: Restore Sprites
    H-->>W: Apply validated checkpoint
    W->>P: Save on explicit request
    P-->>W: Success marks saved, failure keeps edits
```

```mermaid
flowchart LR
    W["smsengine/gui/editor"] --> A["editor/animations"]
    W --> V["editor/actorview"]
    W --> H["smsengine/history"]
    W --> P["editor/project"]
    A --> V
    A --> U["frontend/ui"]
    V --> U
    A --> R["romkit/actor"]
    H --> R
    P --> R
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep entity ticks separate from the animation playhead. | Actor view | Implemented | S01 and [return S02](../139-sprites-switch/review.md#s02--keep-both-views-and-the-selected-frame); two-size tick regression. |
| R02 | Workflow | Identify the frame source without switching back to check it. | Animations | Implemented | S02–S05 show Create, Add frame and the final rail hint. |
| R03 | Workflow | Explain why a field blocks a mode click. | Actor view | Implemented | S02 shows the disabled state, recovery keys and retry in both directions. |

## File review

**Reviewer notes**

**Feedback log**

Scripted retest only. No unaided result recorded.
