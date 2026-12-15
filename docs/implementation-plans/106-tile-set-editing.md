# Edit a Tile Set as a drawing

**Proposal for [v1.17.0, milestone 106](../roadmaps/v1.17.0.md#106-edit-the-assembled-artwork)** · [Current Tile Editor](../guides/smstile.md#arrange-tiles) · [Artwork import](concept-art-import.md)

An artist opens the pillar fragment in **Tiles**, draws a crack across the join between two stones and checks it at game size. They can do this before placing the fragment in a room. Reopening the project should bring back the same drawing, even when the importer stored a single pattern for several orientations.

## What changes for the artist

| Task | Available today | Proposed change |
|---|---|---|
| See several tiles together | Drag a rectangle in the bottom browser or use **Size** to arrange consecutive tiles in the filtered set. | Open an import as a complete **Sheet**. Offer **Patterns** for the existing browser and individual pattern editing. |
| Find the part to fix | The browser follows catalog order and wraps with the available width. | Keep the original rows and columns fixed. Click a cell to locate its pattern and highlight all uses in the sheet. |
| Edit a detail | Pencil, fill, shapes and pixel selections already cross tile boundaries. | Use those tools across repeated, mirrored and rotated cells in the orientation shown. Show the scope of a change before painting. |
| Check the result | **Region** previews the current selection. Map shows placed artwork. | Keep a live 1× preview beside the enlarged canvas. Preview the entire selection in Map before placing it. |

## Proposed workflow

1. **Open the drawing.** After import, fit the sheet in the central canvas. For a set without a layout, keep the existing editor and offer **Arrange as sheet**. Let the artist choose a column count, preview the result and save the arrangement without moving ROM slots. Unused cells in the last row are visibly empty and cannot be painted.
2. **Navigate like Map.** Reuse [Map navigation](../guides/smsengine-workspace.md#transform-a-map-cell) for pointer-centered zoom, pan and scroll. Keep Fit, pixel grid and tile boundaries accessible. Show sheet dimensions, zoom, hovered cell, pixel coordinates, palette slot and stable tile ID. Put transform and usage details in the inspector. Resizing the window or filtering the browser must preserve the drawing and selection.
3. **Select a region.** Drag a rectangle of cells on the sheet to work on a prop. Outline the editable area and show its dimensions in tiles and pixels. A 2 × 2 fragment gives a 16 × 16 pixel canvas. Use the existing pixel selection tool for finer work inside it. Make the active selection unit visible. A click on a thumbnail still opens the familiar single-pattern view.
4. **Correct the artwork.** Draw through a seam in one gesture. Fill stops at the selected boundary. Copy and paste the visible pixel rectangle, including across a flipped edge. Show the result at 1× with the chosen palette. Esc cancels the gesture. Undo restores the whole stroke.
5. **Try it in a room.** Send the selected cells to Map as one placement preview, preserving relative positions, transforms and palettes. Show the target layer, affected cells and remaining pattern slots. Cancel returns to the same sheet selection. Confirm places the block as one edit. Keep collision, entities and unrelated layers untouched.

## Make shared edits predictable

For a test case, show the same asymmetric pattern four times in a square, once in each combination of horizontal and vertical flips. Ask the artist to chip only the upper-right corner. They should never need to calculate a flipped pixel address or find a free ROM slot.

| Scope in Sheet | Result |
|---|---|
| **This occurrence** (default) | Paint only the touched sheet cells. Reuse an equivalent pattern when possible. Otherwise allocate a new pattern only where sharing must be broken. Leave other occurrences and existing room placements unchanged. Use the Map preview to replace a previous placement explicitly. |
| **Shared pattern** | Highlight linked cells and list known uses in other sheets, rooms and sprites before committing. Apply the inverse transform to the stroke so every use displays the correction in its own orientation. Warn that numeric references in game code may be outside the project’s reference list. |

If a shared stroke assigns two indices to the same stored pixel, show the conflict and offer to retry locally. Keep the original state until the conflict is resolved. Show the cost of splitting or reusing a pattern before committing. If the complete export would exceed 448 slots, explain how many slots are missing and leave the artwork, references and history untouched.

## Implementation boundaries

- Carry the [import layout](../roadmaps/v1.17.0.md#100-convert-artwork-into-a-tile-set) into the saved project using stable tile IDs, transforms and palette slots. Resolve portable set-relative references on import. Validate deletion, duplication, reordering and missing references. Keep existing projects without sheets usable. Sheet metadata stays out of the ROM.
- Extend the [Tile Editor](../../internal/smsengine/gui/editor/tiles/ui/modes.yaml) and its [pixel tools](../../internal/smsengine/gui/editor/tiles/pixels.go). The current rectangle addresses filtered slots directly. A sheet also needs the transform and palette of each occurrence. Use the [Map editor](../../internal/smsengine/gui/editor/maps/ui/workspace.yaml) for placement and the workspace for history. Keep sheet selection, zoom and scrolling out of project edits.
- Share layout resolution, pixel edits, optimization and capacity checks in display-free ROM Kit code. Record corrections in sheet coordinates so the [CLI skills](../roadmaps/v1.17.0.md#104-create-tile-set-skills) can reproduce the reviewed result. Detect edits since the last import before regenerating. Never silently overwrite a correction.

## How to verify usability

Give someone unfamiliar with the feature a set-only import and ask them to fix a seam, change one repeated corner, place the fragment and reopen the project. Record where they hesitate, whether they can predict which copies will change and whether they switch to an external tool. Revisit any step that requires finding slot numbers or reconstructing the drawing by hand.

- Test an ordinary set, an incomplete last row and a sheet larger than the viewport. Verify that changing browser width leaves the same cells under edit.
- Exercise all eight orientations, both palette slots, duplicate colors, local and shared strokes, cancellation, capacity failure and undo/redo across a split. Compare indexed pixels and IDs after save and reopen without the source image.
- Run the [frontend checks](../../.agents/skills/verify-frontend/SKILL.md) through the normal workspace. Capture the sheet at 1× and enlarged, its Map preview and the resulting placement. Compare the corrected CLI and workspace exports. Check the existing [multi-tile tests](../../internal/smsengine/gui/editor/tiles/redesign_test.go) and single-pattern workflow for regressions.
