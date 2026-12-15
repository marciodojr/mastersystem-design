# 106. Edit the assembled artwork

**In progress** · [Roadmap](../roadmaps/v1.17.0.md#106-edit-the-assembled-artwork) · [Design and usability exercise](../implementation-plans/106-tile-set-editing.md) · [Illustrated guide](../guides/smstile.md#edit-a-saved-sheet)

Milestone 105 supplies the import review and saved layout. This milestone extends Tiles to edit those layouts and send a selected block to Map. It also lets an artist arrange an existing set without needing a source image.

## Implementation

- [ROMKit](../../internal/romkit/tile/sheet_edit.go) resolves stable IDs into displayed pixels. Local strokes preserve existing slots, reuse matching patterns and split occurrences as needed. Shared edits map pixels back through each transform and reject conflicting writes. The workspace checks live rooms, generated patterns and sprite references.
- [Sheet editing](../../internal/smsengine/gui/editor/tiles/sheet.go) uses the existing pixel tools, navigation and Tiles history. The 1× preview follows the active cell for large drawings. [Placement](../../internal/smsengine/gui/editor/sheet_placement.go) uses the Map viewport and a private room preview. Applying records one Map history entry.
- [Recipe export](../guides/import-tile-sets.md#export-sheet-corrections) compares the saved drawing with a matching original conversion. It records the displayed corrections independently of hardware slot order.

## Verification

In a disposable copy of the pickup room example on Linux under Xvfb, imported the 4 × 3 orientation fixture with palette 1 and exact sampling. The sheet initially used three patterns. Drew a four-pixel white line across the join at x = 6–9, y = 5. The local stroke added two patterns. Placing at column 14, row 10 changed 12 base cells. The project used 203 editable patterns and one generated pattern, leaving 244 slots.

Reopened the saved drawing at 1160 × 820 and resized to 848 × 620. Checked the shared confirmation for seven linked sheet cells and seven room cells, cancelled it, selected a 2 × 1 block and cancelled its Map preview. Arranged 198 existing patterns into eight columns with two empty positions in the final row.

[Enlarged drawing and 1× preview](../images/tiles-sheet.png) · [Placement preview](../images/tiles-sheet-preview.png) · [Applied placement](../images/tiles-sheet-placed.png)

The CLI inspected the saved sheet, exported four corrections and replayed them against the clean project. The two preview PNGs matched byte for byte. Existing project IDs and pattern order are separate from this comparison.

[ROMKit tests](../../internal/romkit/tile/sheet_edit_test.go) exercise all eight orientations, both palette slots, reordering, reuse and conflicting writes. [Tile tests](../../internal/smsengine/gui/editor/tiles/sheet_test.go) cover cancellation, capacity rejection, selection, copy and paste, shared confirmation and incomplete rows. [Workspace tests](../../internal/smsengine/gui/editor/sheet_test.go) cover seam and placement undo, redo, invalid destinations and reopening after deleting the temporary source.

## Remaining evidence

Run the design exercise with a first-time user. Record whether they discover Sheet, predict which copies change, correct one mirrored corner, place their selection and reopen it without help. The desktop walkthrough above was performed during development. Milestone 107 remains pending.
