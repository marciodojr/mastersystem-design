# M144 follow-up · Picking sprites in Animations

[Approved comparison](../144-next-frame-sprite/picker.md) · [User guide](../../../guides/smsengine-workspace.md#create-sprites-and-entities) · [Checklist](../../../milestones/sprites-control-checklist.md#m144)

The bottom browser replaces **Next frame sprite**. Playback, Frame editing and Timeline stay on the right. The original cycling review remains as a baseline. In the six-pose example, reaching a distant sprite used to require stepping through up to five edits. Searching and picking now make zero edits. Replacing the frame makes one.

| Control | Procedure | Implementation |
| --- | --- | --- |
| [Browser tabs](tabs.md) | Keep the animation open and switch only the card list. | [Shared bounds](../../../../internal/smsengine/gui/editor/actorview/layout.go) |
| [Find sprite](search.md) | Filter names, check unavailable actions and clear with Escape. | [Search and scrolling](../../../../internal/smsengine/gui/editor/actorview/browser.go) |
| [Sprite card](card.md) | Choose a source independently of the sprite editor. | [Project cards](../../../../internal/smsengine/gui/editor/actor_browser.go) |
| [Replace frame](replace.md) | Change a reference without moving the row or changing its hold. | [Frame operations](../../../../internal/smsengine/gui/editor/animations/editor.go) |
| [Add frame](../144-add-frame/review.md) | Append an eight-tick row from the bottom browser. | [Button definitions](../../../../internal/smsengine/gui/editor/animations/ui/inspector.yaml) |

## Desktop comparison

[1160 × 820](S01.gif) · [848 × 620](S02.gif)

The Linux X11 desktop runs used Xvfb with X11 EGL, separate Pickup Room copies and isolated libraries. The recordings show sampled steps. In each, open the bottom Sprites tab, filter for gem, choose Blue gem, replace the first row and append a new row. Return to Animations and reopen the picker, save, undo and redo the append and return to the original sprite document. The search stayed in place and all three rows fit at compact width. The first compact run truncated the hidden-selection message. The final version uses the caption font to measure the shorter prompt.

## Recovery

The original Coin spin used Gold coin for 12 ticks and Coin edge for eight. The saved manifest contained `blue-gem` for 12, `coin-edge` for eight and `blue-gem` for eight. The project files were identical to the originals until Save.

[Picker tests](../../../../internal/smsengine/gui/editor/animation_picker_test.go) check that selecting keeps the preview running and leaves the active document, open tabs and history intact. Add and Replace pause on the resulting row. Undo followed by Redo restores the replacement. Creating a sequence uses the chosen sprite. Undoing creation before saving leaves only the original sequence with the new artwork. Reopening resets the picker.

[Turn and limit tests](../../../../internal/smsengine/gui/editor/animation_library_test.go) now exercise the bottom buttons. A failed save retains the reordered copy. Retry persists the complete actor library. Cancel preserves a pending deletion and replacing the project discards it. Reopening recovers the saved sequence. The 127-frame and 65,535-tick ceilings still guard appending.

## Verification

- The focused editor and animation tests passed under Xvfb. The full uncached Go run passed in all 42 packages with tests. Five display-free packages passed separately with CGO disabled.
- The generated UI check, Go vet and build passed. The frontend dependency check found 16 direct and four indirect Ebitengine imports, with none added by tests.
- The Tiles and Import desktop comparison passed at both sizes. Two text fields differed by the allowed 34 pixels for the blinking caret. All other comparisons were identical.
