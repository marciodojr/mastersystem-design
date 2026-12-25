# M143 · Selecting and saving a pose

[Roadmap](../../../roadmaps/v1.22.0.md#143-parts-and-origin) · [Open review tasks](../../../milestones/sprites-control-checklist.md#m143) · [Workspace guide](../../../guides/smsengine-workspace.md#create-sprites-and-entities)

After testing placement, the artist asked for Escape to clear both the brush and the selection, drag selection for placed artwork, and tabs like those in Tiles. The requested save scope is the active pose in the current project. The [M143 review](../143-canvas-bounds/parts.md) covers these controls individually.

## Editing

Press Escape, then drag from empty canvas to select every part the rectangle touches. Drag a selected part to move the set. A stamped group contributes individual parts, so a rectangle can include only part of a group. Clicking with a tile picked still paints. A successful group stamp still selects its parts and releases the stamp. An open menu, focused text field or active drag consumes Escape first.

The [shared tab strip](../../../../internal/frontend/ui/document_tabs.go) appears when a second sprite opens. [Sprite navigation](../../../../internal/smsengine/gui/editor/sprite_tabs.go) keeps the open IDs and view positions outside project history. The dot compares the name, stored origin and ordered parts with the saved sprite. Closing a tab keeps all project edits.

## Saving

**Save sprite** reads the last saved manifest and merges only the active sprite by ID. New sprites can be saved in either order. If the artwork in a referenced slot differs from disk, the [project writer](../../../../internal/smsengine/gui/editor/project/sprite.go) reports the slot and stops before writing. Other pending artwork stays editable. The normal project save remains available.

A single-sprite save can combine two states absent from the undo history. For example, edit Player marker and then Gold coin, but save Gold coin alone. Undoing both edits now leaves Gold coin different from disk. The editor compares the current actor library with the saved copy until the next project save.

## Scripted evidence

[848 × 620 recording](selection-save-848.gif) · [1160 × 820 recording](selection-save-1160.gif)

Using a disposable Pickup Room project and isolated library on Linux Xvfb with X11 EGL, add one tile to Player marker, open Gold coin and add a tile there too. Press Escape and drag across both parts. The tile highlight clears, the selection contains two parts, and both tabs show a dot. Click the disk beside **+**. The status names Gold coin. Switching back shows both parts of Player marker still in memory. Reading the saved manifest at each size found one part in Player marker and two in Gold coin.

- [Workspace tests](../../../../internal/smsengine/gui/editor/sprite_tabs_test.go) cover picking and clearing both sources, reverse box selection, moving a stamped pair, preserving edits across tab closure, saving out of order, failed writes, retry, undo, redo and reopening. A separate discard test keeps an unsaved pose and animation on Cancel, then restores both from disk while retaining the individually saved pose.
- [Storage tests](../../../../internal/smsengine/gui/editor/project/sprite_test.go) compare the saved manifest with the expected project and verify byte-for-byte preservation on missing or changed tile artwork.
- The Tiles and Import reference probe passed at both sizes. The only difference was the blinking caret in the compact disabled Import view.
