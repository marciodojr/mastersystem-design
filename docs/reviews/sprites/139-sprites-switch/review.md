# M139 · Sprites switch

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Animations switch](../139-animations-switch/review.md) · [Tab and recovery](../139-sprites-tab/review.md)

**Review status** Pass after retest. The two modes share project history, not canvas position or playback. Scripted observations only.

## Process

Inspect the edge of a large pose, check the animation, then return to the exact region being edited. Correct the last frame without changing the earlier pose edit.

## Starting point

Base `791bc074` plus the local redesign. [Pickup Room](../../../../romkit/examples/gopickuproom/) in a private project and library. Start clean on Gold coin or Blue gem. Coin spin has two eight-tick frames. See [desktop setup and checks](../139-sprites-tab/review.md#fixtures-and-checks).

## Control

First icon-and-name button on the left, [Sprites](../../../../internal/smsengine/gui/editor/sprites/ui/inspector.yaml), not the top tab. Uses the [Tiles rail](../../../../internal/smsengine/gui/editor/tiles/ui/modes.yaml) button bounds, selected fill and pointer hint. No keyboard alias. Enter or Esc resolves pending input before switching.

## Expected behavior

Show the selected source pose, not whichever image was playing. Retain the pose zoom and pan, pause the animation and leave project data, history and disk alone. Reselecting the current mode must not reset its view.

## Validation method

Compared the overview rectangle, pose and frame names, playback button, dirty state and saved manifest. The [two-size dispatch tests](../../../../internal/smsengine/gui/editor/actor_controls_test.go) check button edges, selected parts and frames, wheel routing, mode-local pan and the exact paused tick. Before the fix, the timeline unexpectedly inherited (420, −390). The scripted desktop runs below used X11 EGL under Linux Xvfb.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | S02–S03 show the fixed-size icon and name at both widths. [Pending fields](../139-animations-switch/review.md#s02--pending-names-and-an-eight-tick-append) explain disabled input. |
| Use and usability | Pass | S02 keeps the edge view without losing the preview. S03 returns to the chosen source, not the animated image. |
| Undo | Pass | S03 reverses the append from Sprites and placement from Animations, in that order. |
| Redo | Pass | S03 restores them in order; S04 replaces a discarded frame branch. |
| Save | Pass | [Animations S03](../139-animations-switch/review.md#s03--confirm-the-source-on-disk) retries from Sprites after a denied write, preserving the part and frame but not running playback. |
| Discard changes | Pass | S04 checks replacement from both modes. [Animations S02](../139-animations-switch/review.md#s02--pending-names-and-an-eight-tick-append) cancels close from Sprites and discards from Animations. |
| Runtime calls | Pass | S02–S04 and the dispatch tests support the trace below. |
| Package imports | Pass | Verified the selected direct imports with go list. Project, history and actor dependency trees exclude frontend and Ebitengine. |

### Interaction checks

The click updates the rail and canvas together. Navigation and transport do not advance the edit revision. Repeated clicks in the same mode do not pause or reset playback; [Animations S04](../139-animations-switch/review.md#s04--tell-the-source-from-the-current-frame) distinguishes reselecting from leaving. A pending field owns input until confirmed or cancelled.

## Scenarios

### S01 — Lose the preview at the edge

**Steps** At 848 × 620 choose Blue gem, use Edit and move the overview to the upper right. Switch to Animations, play and return to Sprites. Reopen Animations.

![The inherited pan leaves the animation empty and the preview resumes without a Play click](S01.gif)

**Result** Fail before the fix. The timeline identified Gold coin, but no image was visible. Playback resumed on return. No edit or write occurred.

### S02 — Keep both views and the selected frame

**Steps** Repeat S01. Check the small overview box on returning to Sprites. Reopen Animations, select Coin edge, visit Entities and return.

![The coin is centered, the pose stays panned, and the stopped frame survives Entities](S02.gif)

**Result** Pass. The pose retained its upper-right 6× view. The animation opened centered, paused on leaving and stayed paused on return. Selecting frame two exited preview; Entities no longer changed it to a preview. The file was unchanged.

### S03 — Reverse a frame then a pose

**Steps** At 1160 × 820 add tile 2 at (8, 0) on Gold coin. Choose Blue gem, append it to Coin spin and play. Switch to Sprites, use toolbar Undo and inspect the timeline. Press Ctrl+Z and inspect Gold coin. Redo with Ctrl+Shift+Z in Sprites and the button in Animations.

![The appended gem and extra coin part undo and redo separately across modes](S03.gif)

**Result** Pass. Sprites showed Blue gem at 8×. The first Undo left the two-part coin and two original frames. The second restored the one-part coin and clean state. Redo restored the part, then the third frame. Neither command changed modes. [Save and reopen](../139-animations-switch/review.md#s03--confirm-the-source-on-disk) continued this run.

### S04 — Branch and replace

**Steps** At 848 × 620 append Blue gem, switch to Sprites, undo and choose Gold coin. Append it and try Ctrl+Y. Start replacement from Sprites and cancel. Undo from Animations and redo from Sprites. Inspect the timeline, replace with B, then reopen the original project.

![The gold frame replaces the blue branch, survives cancellation and disappears after discard](S04.gif)

**Result** Pass. The third frame stayed Gold coin, not Blue gem. Cancel kept the branch editable. B started in a fresh session; the original reopened with two frames. Both files remained byte-identical.

## Code and packages

[updateActors](../../../../internal/smsengine/gui/editor/actors.go) checks fields before rail clicks. It pauses on an actual change, clears Move pose and requests a [card reveal](../../../../internal/smsengine/gui/editor/actor_browser.go). Each [viewport](../../../../internal/smsengine/gui/editor/actor_viewport.go) uses its own pan and zoom. [Entities](../../../../internal/smsengine/gui/editor/entities/editor.go) reads its own preview counter. [History](../../../../internal/smsengine/gui/editor/history.go) restores the actor snapshot only after [conflict checks](../../../../internal/smsengine/history/history.go). [Dialog routing](../../../../internal/smsengine/gui/editor/shell/dialog.go) calls [open](../../../../internal/smsengine/gui/editor/assets.go) only on confirmation.

```mermaid
sequenceDiagram
    actor User
    participant W as Workspace
    participant V as Actor view
    participant H as History
    participant S as Shell
    participant P as Project
    User->>W: Click Sprites in rail
    W->>H: Begin Sprites checkpoint
    alt Field active
        W->>V: Keep field, no mode change
    else Leaving Animations
        W->>V: Pause, reveal sprite and restore pose viewport
    end
    W->>H: Finish with unchanged revision
    User->>W: Undo append from Sprites
    W->>H: Restore shared transaction
    H-->>W: Apply previous frames and selections
    User->>S: Request another project
    alt Cancel
        S-->>W: Keep views and history
    else Confirm discard
        S->>W: Open requested directory
        W->>P: Read configuration without saving previous project
    end
```

```mermaid
flowchart LR
    W["smsengine/gui/editor"] --> S["editor/shell"]
    W --> G["editor/sprites"]
    W --> A["editor/animations"]
    W --> E["editor/entities"]
    G --> V["editor/actorview"]
    A --> V
    E --> V
    V --> U["frontend/ui"]
    W --> H["smsengine/history"]
    W --> P["editor/project"]
    H --> R["romkit/actor"]
    P --> R
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Separate pose and animation viewport coordinates and zoom. | Actor view | Implemented | S01–S02 and the pan and wheel tests at both sizes. |
| R02 | Workflow | Pause on leaving the preview and keep the selected frame. | Animations | Implemented | S02 and the exact tick assertion. Full timing and Restart remain M145 checks. |

## File review

**Reviewer notes**

**Feedback log**

Scripted retest only. No unaided result recorded.
