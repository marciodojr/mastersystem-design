# Full-set canvas and tile groups

[Open the interactive prototype](full-set.html) · [Tiles tab review](review.md#suggestions) · [Roadmap](../../../roadmaps/v1.19.0.md#115-navigation-and-tile-browser)

[Running workflow](../../../guides/smstile.md#fill-group-and-frame-a-drawing) · [Desktop evidence](review.md#scenarios)

**Design for review.** Open the HTML file locally in a browser. Save and Reopen preview use temporary memory. Reload resets the examples. New drawings start on a 32 × 24 canvas. Use Great hall to try a larger sheet. Project storage, resizing, hardware allocation and animation export remain separate implementation work.

**Draw on a large canvas, save a rectangle, reuse named parts.** The gold dashed line shows exactly what Save includes. Blue identifies the selected group. The status line reports both sizes in tiles.

![Tiles with the Furniture set and Chest group selected at 1160 × 820](design/tiles-1160.png)

![The same selection at 848 × 620](design/tiles-848.png)

## Try the design

| Goal | Steps | Look for |
|---|---|---|
| Keep one tile | Choose **New**, name the set, draw anywhere inside one grid cell, then **Save → Reopen preview**. | One 8 × 8 tile centered on a 32 × 24 work area. |
| Keep gaps | Start another set. Mark a tile and another two columns right and one row down. Undo, Redo, save and reopen. | The saved area grows from 1 × 1 to 3 × 2. All six cells survive, including the four blanks. |
| Define a reusable item | Open **Furniture**, drag a tile rectangle around a drawing and choose **New group**. Give it a name, then try **Zoom to**. | The thumbnail follows edits to the drawing. Overlapping groups can share cells. |
| Decorate a room | Choose **Furniture → Chest → To Map**. Hover over the rug, click, then undo. Compare **Skip blanks** with **Replace all**. | Map lists groups for the chosen set. The preview shows which destination cells will change. |
| Use the complete drawing | Choose **Study → Whole set → To Map**, select **Room · Empty room**, then click the top-left cell. | All 32 × 24 cells match the source. **Great hall** at 40 × 28 exceeds the room and cannot be placed whole. |
| Compare poses | Return to Tiles, choose **Player** and step through **Next pose**. | Four 3 × 4 groups share a foot position so movement between poses is easy to judge. |

| View | 1160 × 820 | 848 × 620 |
|---|---|---|
| Group placement in Map | [Room](design/map-1160.png) | [Room](design/map-848.png) |
| Player position and origin | [Pose](design/pose-1160.png) | [Pose](design/pose-848.png) |
| Set larger than the viewport | [Great hall](design/large-1160.png) | [Great hall](design/large-848.png) |

## Proposed editing rules

- **Canvas.** Start with at least 32 columns and 24 rows. Grow each axis independently to fit the sheet. The first mark sets the saved origin. Painting farther out expands the rectangle in any direction. Rebase group coordinates when the origin moves. Empty workspace around the rectangle costs no cells.
- **Margins.** Preserve the entire imported or previously saved rectangle. Erasing a border keeps its cells. A group can include blank space deliberately. Offer **Set bounds from selection** for an empty room or fixed frame and an explicit trim with a preview. Reject a crop that cuts through a group.
- **Groups.** Always derive **Whole set** from the saved bounds, even for a single tile. A named group has a stable ID, a unique name within its set and a rectangle in sheet coordinates. A 1 × 1 group is valid. Renaming or removing a group leaves the artwork intact. Keep the choice of **This occurrence** and **Shared pattern** when editing repeated art.
- **Placement.** Whole set defaults to **Replace all**. Named groups default to **Skip blanks**, which preserves destination cells under completely blank tiles. A partially drawn tile replaces the entire destination tile. In the prototype all-zero tiles stand in for blanks. Production should distinguish intentional solid palette-zero art from blank cells and import padding.
- **After placement.** Copy the arrangement onto the chosen visual layer in one action. Later regrouping leaves existing rooms in place. Shared pattern edits can still change their appearance. Preserve other layers, collisions and entities. Reject the whole operation if the rectangle or pattern allocation cannot fit.

## Implementation plan

**Screen.** Keep the [Tiles shell](../../../../internal/smsengine/gui/editor/tiles/ui/workspace.yaml), compact icon toolbar and left rail. Adapt the [Palettes list](../../../../internal/smsengine/gui/editor/palettes/ui/view.yaml) for the bottom set browser. The right inspector switches between Colors and Groups. At compact width the set list scrolls horizontally, the inspector scrolls vertically and the center fits the canvas. Retain existing tools through overflow in the editor. The prototype shows the controls needed for this review.

**Operations and state.** Zoom around the pointer, Space-drag to pan and press F to fit. Keep navigation, tool choice, group focus and selections in the view. A pixel or tile selection is a draft. Escape cancels it. Filling it, creating a group or placing a brush each commits one history entry. Invalid names, cancelled inputs and rejected placements leave assets and history unchanged.

Follow the [editor operation model](../../../milestones/110-editor-operations.md) and [scoped command IDs](../../../../internal/romkit/tileui/capabilities.go). Keep `tile.editor.pencil` for strokes. Proposed commands `tile.editor.fill_selection` and `tile.editor.new_group` consume the current selection. The second requires whole tiles. Both the toolbar and inspector should invoke the same group command.

| Interaction | Frontend owner | Display-free responsibility |
|---|---|---|
| Paint and extend | [Tiles canvas](../../../../internal/smsengine/gui/editor/tiles/canvas.go) converts pointer positions to sheet coordinates. | Extend [sheet editing](../../../../internal/romkit/tile/sheet_edit.go) to update bounds, references and changed cells together. |
| Create a group | [Tiles commands](../../../../internal/smsengine/gui/editor/tiles/commands.go) submit the set ID, rectangle and name. | Validate and persist group metadata alongside the [sheet](../../../../internal/romkit/tile/sheet.go). Preserve existing IDs, transforms and legacy trailing padding when opening older projects. |
| Place in Map | [Placement controller](../../../../internal/smsengine/gui/editor/sheet_placement.go) supplies room, layer, origin and blank policy. | Resolve the group and reuse [PlanRegion or PlanSelection](../../../../internal/romkit/tileset/plan.go) for bounds, mask, allocation and the proposed change. |

**Checks before shipping.** Round-trip dense sheets, including left/up expansion, explicit blanks, flips and shared references. Compare old projects before and after open. Count distinct required patterns separately from the 768 cells of a full screen. Verify cancelled and over-budget actions are atomic. Run the [control lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure) at both sizes, including Undo, Redo, Save, Discard and return from Map. The prototype captures are design references only.

## Additions worth considering

1. **Slice into groups** using a frame width, height and name prefix. Preview the row-by-row result before creating the batch in one undoable action.
2. **Create sprites from groups** with a common origin at the feet. Build one [sprite](../../../../internal/romkit/actor/library.go) per pose and let [animation frames](../../../../internal/romkit/actor/animation.go) reference those sprites with their own durations. Keep playback timing out of Tiles.
3. **Show uses** before editing shared patterns. A later filter could hide pose-only groups in Map while still allowing a drawing to serve both purposes.

## File review

Does the saved boundary make it easy to predict what will reopen? When placing furniture, should blank cells preserve the room by default? Which addition would help most with your first sheet?

**Reviewer notes**

## Running editor

[Previous controls with callouts](design/controls.png)

| Grimoires | 1160 × 820 | 848 × 620 |
|---|---|---|
| Sheet and project tile sets | [4 × 4 tile selection](design/browser-1160.png) | [5 × 4 tile selection](design/browser-848.png) |
| Right-click selection | [Clipboard menu](design/clipboard-1160.png) | [Clipboard menu](design/clipboard-848.png) |

Grimoires opens with separate previews for Default Tile Set and Broken pillar. Filter by name or select a card to open a sheet. Drag the grip to reveal more rows. **Set → Resize sheet** changes saved dimensions. Right-click a rectangle for Cut, Copy or Paste. [Hardware pattern review](../../../guides/smstile.md#review-hardware-patterns) is a separate CLI operation.

Both workspaces use **M** for pixels, **Shift+M** for whole tiles and **Ctrl+drag** to toggle a rectangle. Drag either way, move the corner back, then release. **Esc** cancels the drag and restores the previous selection. A second press clears the selection. In Import, use the bucket to fill the selection with the assigned backdrop. In Editor, paint or clear the selected area. Only edits enter the corresponding history.

The [project browser](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) reads the project's oriented sheet pixels and both palette slots. [Editor](../../../../internal/smsengine/gui/editor/tiles/pixels.go) and [Import](../../../../internal/smsengine/gui/editor/import_draft.go) use the same [grid calculation](../../../../internal/edit/grid.go) and [selection drawing](../../../../internal/frontend/ui/selected_cell.go). Each owner keeps its own selection, input bindings and history. Navigation does not create a project edit.

Screenshots were captured with the desktop build on Linux under Xvfb using temporary copies of Grimoires. The saved manifests stayed identical. [Editor tests](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) cover set order, search, stored sheets, switching sets, reverse selection, toggling and the release corner. [Import tests](../../../../internal/smsengine/gui/editor/import_test.go) cover shortcut scope, cancellation, fill and draft history. The interactive HTML above remains a separate design exploration.
