# M144 · Animation library and timeline

[Roadmap](../../../roadmaps/v1.22.0.md#144-animation-library-and-timeline) · [18 control reviews](../../../milestones/sprites-control-checklist.md#m144) · [Workspace tests](../../../../internal/smsengine/gui/editor/animation_library_test.go)

All 18 controls passed scripted checks at 848 × 620 and 1160 × 820. The review used disposable Pickup Room projects, an isolated library and a separate Tiles project. The GIFs show sampled desktop states with a pointer indicator. They do not measure playback speed. There was no new unaided artist session or console test.

## Library

[Find animation](../144-find-animation/review.md) used a library of 31 sequences. Coin spin stayed selected when the filter hid it. A zero-result filter and a library without animations showed different messages. In the empty animation fixture the pickup used Gold coin directly. Removing its definition would have left a dangling map placement, which project validation rejected during setup.

- [Browser resize](../144-animation-browser-resize/review.md), [scrollbar](../144-animation-browser-scrollbar/review.md), [wheel](../144-animation-browser-wheel/review.md) and [card](../144-animation-card/review.md) use the same browser as Sprites. With four or six cards per row, Turn 30 was reachable by thumb, track and wheel. The automated check switched to Tiles and back, resized the window around the selected card and checked both height limits. During playback a new card reset the tick and editing frame on press. The next update advanced playback.
- [Create](../144-create-animation/review.md) uses the selected sprite. Without a sprite, the command stayed disabled. With Player marker, it made one eight-tick frame and enabled Loop. [Copy](../144-copy-animation/review.md) kept the pose IDs but separated the frame storage. Rapid repeat clicks on Create, Copy and Delete no longer affect a second card.
- [Rename](../144-rename-animation/review.md) identifies its target on hover. [The name field](../144-animation-name-field/review.md) keeps an invalid draft open, accepts single-line paste and reveals the renamed card. Saving Pivot preserved the ID `coin-spin` and the reference from `spinning-coin`.
- [Delete](../144-delete-animation/review.md) previously clipped the pickup ID on the compact footer. It now shows the direct dependency warning. In the filtered test, removing `turn-17` left `turn-29` selected. Deleting the only match cleared the filter. Undo restored the deleted entry. Rejection preserved Redo.

## Order and duration

The desktop copy check and the automated composition check started from the same three named poses. The test also created the original through the browser and named the copy Turn back. Inspect [Frame editing](../144-frame-editing-header/review.md), [Add frame](../144-add-frame/review.md), [Earlier](../144-earlier/review.md), [Later](../144-later/review.md), [Next frame sprite](../144-next-frame-sprite/review.md) and [Remove](../144-remove/review.md).

| Saved sequence | First | Second | Third | Total |
| --- | --- | --- | --- | ---: |
| Turn | Player marker × 3 | Gold coin × 11 | Blue gem × 18 | 32 ticks |
| Turn copy in the desktop exercise | Gold coin × 17 | Player marker × 3 | Blue gem × 18 | 38 ticks |
| Turn back in the editor test | Gold coin × 11 | Gold coin × 17 | Blue gem × 18 | 46 ticks |

The desktop exercise undid the sprite change before editing the hold. The automated test kept the change on the middle row. The original frame slice remained unchanged in both runs. Appending from the middle used the pose selected in Sprites and put the new eight-tick frame last. Removing the middle selected its successor. Removing the last selected its predecessor.

**Remaining usability cost.** Cycling from the first to the sixth pose takes five edits. The hint now previews the next pose, including wraparound. A direct chooser like the Entities graphic menu is worth evaluating for large libraries. The approved [frame picker follow-up](../144-frame-picker/review.md) replaced cycling with direct selection.

## Long timeline

The [row](review.md) and [header](../144-timeline-header/review.md) checks revisit the original [M139 findings](../139-inventory/review.md). The desktop sequence repeated the three poses through frame 127 for a total of 1,347 ticks. The final row was Player marker for three ticks. The narrow card previously clipped the total. It now shortens the frame unit when needed, with full words on hover. The widest numeric case, 127 frames and 65,535 ticks, fits the minimum card width.

The input test assigned each row its one-based index in ticks and cycled through the six sprite IDs. It selected every row using the wheel and actual hit bounds. Closing and reopening Timeline during playback revealed the last selection once. Manual scrolling remained available. Moving the last frame earlier and back kept its pose and 127 ticks together.

At frame one, Earlier added no history. At frame 127, Later and Add frame preserved Redo. One remaining frame disabled Remove. One available pose disabled cycling. At 65,527 ticks an append reached exactly 65,535. Another append was blocked. See also the [availability tests](../../../../internal/smsengine/gui/editor/animations/editor_test.go).

## Recovery

[Wide desktop run](../144-later/S03.gif) · [Compact desktop run](../144-later/S04.gif)

1. Select Gold coin in row two and move it earlier. Undo, redo, undo again and move it later. The new order is Player marker, Blue gem, Gold coin with durations 3, 18 and 11. No project write has occurred.
2. Deny write access to the disposable project directory and save. The original manifest stays intact. Restore access and retry. The manifest now holds the reordered durations. Undo once more, cancel the close prompt, then close and discard. Reopening shows the saved order.
3. In `TestAnimationTurn`, undo an append, remove the middle frame and verify the old Redo branch is gone. Undo the removal. Force a failed write using the manifest file as the root and retry with the real directory. Compare the entire saved actor library. Delete the spare copy, cancel close, then discard by switching projects. Reopen the original and compare the library again. The copy is back and the history is empty.

## Checks and limits

Linux X11 with Xvfb and X11 EGL. The tests and GIFs use the normal workspace dispatch and desktop project opening paths. Repeated captures corrected missed inputs, a compact resize that hit its height limit and a wide click on the exclusive bottom edge of the last row. The long timeline was recorded again after the card caption fix. The other recordings predate that final change.

Focused editor and animation tests, five CGO-disabled package checks, generated UI verification, dependency inspection, vet, build and the full uncached Go test suite passed. The neighboring Tiles and Import visual probe passed. Only the allowed blinking caret differed, by 34 pixels at compact width.
