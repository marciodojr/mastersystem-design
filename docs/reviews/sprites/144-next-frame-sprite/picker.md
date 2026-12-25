# Finding a sprite in Animations

[Interactive comparison](picker.html) · [M144 cycling check](review.md) · [Existing browser](../../../../internal/smsengine/gui/editor/actor_browser.go) · [Frame actions](../../../../internal/smsengine/gui/editor/animations/editor.go)

**Approved bottom browser.** See the [implemented picker and checks](../144-frame-picker/review.md). The design comparison remains available below.

**Original proposal.** Keep the left mode button on Animations. Add **Animations** and **Sprites** tabs to the resizable bottom browser. Enter through Animations, then remember the last browser tab during the session. The study starts on Sprites so the proposed controls are visible.

| Layout | 1160 × 820 | 848 × 620 |
| --- | --- | --- |
| Bottom browser | Six named sprite cards across with playback, editing and timeline in view. Switch tabs to browse another sequence. | Four cards across. All three example frames and playback remain visible. |
| Right Sprites expansion | Ten poses visible at once while the animation list remains open. Frame editing starts folded. | Four thumbnails and one partly visible timeline row. Scroll the inspector or fold Sprites to reach more rows. |

For assembling a walk, filter for **West**, append the poses in order and keep the filter between edits. To fix a single row, select it in Timeline, choose a pose and use **Replace frame 2**. The number follows the selected row. Both layouts replace the cycling button with direct selection.

## Proposed behavior

- The bottom browser reuses the [sprite cards, search, scroll and resize](../140-delete-sprite/lifecycle.md). Keep the active animation, preview, timeline and animation filter intact while browsing sprites. The **+** in the Animations tab still creates a new sequence. Its hint names the chosen starting sprite. Start with the current sprite when available.
- Keep a source sprite ID, query and scroll position in the Animations view. Browsing never changes the active sprite document, project data or history. Escape clears the focused search. A hidden or missing source disables both frame actions.
- The [animation editor](../../../../internal/smsengine/gui/editor/animations/editor.go) owns Add frame and Replace frame. Add appends eight ticks and reveals the new last row. Replace changes only the selected row's sprite ID. Replacing with the same ID is disabled. Both actions keep the picker available. Each successful command adds one Undo step. Retain the 127-frame and 65,535-tick limits for appending.
- The comparison uses existing Grimoires walking poses. The browser, timeline selection, append, replace, undo and layout switches operate on an in-memory example. Project commands, resizing the bottom browser, playback and timing controls remain static.

## Verification

The local study passed search, zero matches, selection without edits, replacing a 12-tick frame, appending an eight-tick frame, undo and Escape in both layouts at both sizes. The bottom tab switch preserved the query. This was the design-stage check.

See the [desktop recordings](../144-frame-picker/review.md#desktop-comparison) and [recovery checks](../144-frame-picker/review.md#recovery) for the implemented browser.
