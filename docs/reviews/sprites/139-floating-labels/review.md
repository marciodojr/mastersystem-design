# M139 · Floating labels

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Review procedure](../../../roadmaps/v1.22.0.md#how-to-review-a-control) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted checks. Full names are available on the canvas. A captured gesture or dialog suppresses the labels behind it.

## Process

Identify the selected coin, the playing pose and the edit target. Understand why a frame cannot move earlier, then make a valid timing change.

## Starting point

Base `791bc074` plus the local redesign. Disposable [Pickup Room](../../../../romkit/examples/gopickuproom/) and isolated library. For the long timeline, rename gold-coin to “Gold coin with a notched edge facing east” and coin-spin to “Coin spin in the treasure room before collection”. Alternate gold-coin and coin-edge for 20 frames, with frame N lasting N ticks (210 total). Start clean unless continuing a saved run.

## Control

The [shared hint renderer](../../../../internal/frontend/ui/hint.go) follows the same paint order, disabled suffix and toolbar placement as Tiles. The [shortcut bindings](../../../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml) supply keyboard labels. The [rail and browser](../../../../internal/smsengine/gui/editor/actor_browser.go) and [animation actions](../../../../internal/smsengine/gui/editor/animations/ui/inspector.yaml) supply context. No hover edits the project.

## Expected behavior

One label at a time, with a complete name or a useful action. Explain unavailable actions. Respect the inspector clip and the active gesture. The animation footer identifies the image shown, while the editing frame remains explicit.

## Validation method

Linux Xvfb, X11 EGL, normal project window at 848 × 620 and 1160 × 820. Compare each hovered target with its caption, active state and action. [Frame tests](../../../../internal/smsengine/gui/editor/animations/editor_test.go) exercise missing animations and sprites, a single frame or pose, both ordering limits, 127 frames and the 65,535-tick boundary. [Clipping and cancellation](../139-inspector-scrollbar/review.md#s05--straddle-the-clip) check the neighboring pixels and gesture lifetime.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | S02–S04 show one label, toolbar alignment and shortcut text at both widths. |
| Use and usability | Pass | S01 failed. S02–S05 show the complete identity, disabled reason and recovery. |
| Undo | Pass | [Wheel S03](../139-inspector-wheel/review.md#s03--change-the-two-ends) checks names between two edits: two undos return directly to 210 ticks. |
| Redo | Pass | S06 restores the 28-tick change after cancellation. Wheel S03 also checks branching after hovering the last row. |
| Save | Pass | [Wheel S04](../139-inspector-wheel/review.md#s04--retry-and-reopen) verifies Save availability on denial, retry and crossing the save point. The reopened row label agrees with disk. |
| Discard changes | Pass | S06 checks close. [Replacement](../139-inspector-scrollbar/review.md#s04--replace-the-project) hides the rail hint and restores the original row label after reopening. |
| Runtime calls | Pass | S02–S06 follow cursor capture, disabled guards, modal reset and final drawing below. |
| Package imports | Pass | Checked direct UI, editor, history and storage imports with go list. |

## Scenarios

### S01 — Lose the name and show a stray label

**Steps** At 848 × 620 open Frame editing and hover Earlier on frame 1. Move to the shortened title. Drag the project divider over Sprites.

![Earlier gives no reason, the title gives no full name and a rail hint appears mid-drag](S01.gif)

**Result** Fail before the fix. Earlier described an impossible move; the shortened title had no label. The divider showed a hint for a destination the pointer could not activate.

### S02 — Check the compact view

**Steps** Select the last frame, return to Frame editing, hover Earlier, the canvas title, footer and animation card. Drag the divider across Sprites, hold and release.

![The animation name and Coin edge appear separately and the rail hint waits for release](S02.gif)

**Result** Pass. Earlier was available. The card and title identified the same animation. The rail label appeared only after release.

### S03 — Check the wide view

**Steps** Repeat S02 at 1160 × 820. Drag far enough to reduce the visible inspector height.

![The wide title, card and footer offer one label each before resizing](S03.gif)

**Result** Pass. The divider kept the resize gesture even over the rail. The section layout adapted without changing frame 20 or the project.

### S04 — Read the icons

**Steps** In Sprites at 848 × 620 hover the shortened pose title, Undo, Redo, Grid, Snap and Move pose. Check Create, Copy, Rename and Delete above the cards, then Save and Open folder.

![The long pose name, toolbar shortcuts, sprite actions and unavailable Create and Save hints](S04.gif)

**Result** Pass. The title named the full pose. Undo, Redo and Save included their shortcuts. The magnet and arrows described different operations. Create explained that a group or Tiles was needed. Neither hovering nor leaving changed the file.

### S05 — Recover from a disabled action

**Steps** Use a copy without actor or placement data. Try Play. Create a sprite from a tile and an animation from that sprite. Inspect Remove, Earlier and Next frame sprite. Append a frame and hover Remove again.

![The empty animation and single-frame controls explain their requirements before Remove becomes available](S05.gif)

**Result** Pass. Play requested an animation. With one frame, Remove said to keep one, Earlier identified the first frame and cycling required another sprite. A second frame enabled Remove. No save.

### S06 — Close over the title

**Steps** Continue from the saved 25-tick last frame in [Wheel S04](../139-inspector-wheel/review.md#s04--retry-and-reopen). Select it, use the upper track and change Duration to 28. Hover the title while requesting close. Cancel, undo, redo, close again and discard. Restart and hover frame 20.

![The modal hides the title hint, cancellation restores it and restart shows the saved 25 ticks](S06.gif)

**Result** Pass. No underlying label appeared over either prompt. Cancel kept the 28-tick edit. Undo restored 25, Redo restored 28. Discard left the saved bytes unchanged and the reopened hint read Coin edge for 25 ticks.

## Code and packages

[Draw](../../../../internal/smsengine/gui/editor/draw.go) scopes [cursor state](../../../../internal/frontend/ui/cursor.go) to one frame. [Actors](../../../../internal/smsengine/gui/editor/actors.go) supplies the full title and displayed frame name, then captures active drags. [Animation rendering and input](../../../../internal/smsengine/gui/editor/animations/editor.go) share one rejection reason. A modal resets underlying feedback before the deferred hint pass. [History](../../../../internal/smsengine/gui/editor/history.go) and [storage](../../../../internal/smsengine/gui/editor/assets.go) only see the associated edit, not its hover text.

```mermaid
sequenceDiagram
    actor User
    participant W as Workspace
    participant A as Actor controls
    participant U as Shared UI
    participant H as History
    participant P as Project
    User->>W: Hover control or caption
    W->>U: Track cursor for this draw
    W->>A: Render current selection
    A->>U: Offer full name or disabled reason within clip
    alt Active drag
        W->>U: Capture cursor and suppress hints
    else Dialog
        W->>U: Reset underlying cursor before dialog controls
    end
    W->>U: Draw at most one label
    User->>A: Try disabled action
    A-->>User: Reject without change
    User->>W: Confirm valid duration
    W->>H: Record edit
    User->>W: Save
    W->>P: Save actor library without view state
```

Selected direct imports relative to internal. The editor subpackages are under smsengine/gui/editor. The project, history and actor dependency trees contain neither frontend packages nor Ebitengine.

```mermaid
flowchart LR
    W["smsengine/gui/editor"] --> S["editor/shell"]
    W --> A["editor/animations"]
    W --> U["frontend/ui"]
    A --> V["editor/actorview"]
    A --> U
    V --> U
    U --> I["frontend/interaction"]
    W --> H["smsengine/history"]
    W --> P["editor/project"]
    H --> R["romkit/actor"]
    P --> R
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Use the same disabled reason for clicks and labels. | Animations | Implemented | S05 and the focused rejection and recovery tests. |
| R02 | Workflow | Reveal complete names and suppress unrelated hover during navigation. | Workspace | Implemented | S01–S04 and S06. |

## File review

**Reviewer notes**

**Feedback log**

Scripted desktop and dispatch checks only. No unaided artist trial recorded.
