# Map workspace review · Project maps

**Implemented in the editor.** The [workspace guide](../../../guides/smsengine-workspace.md#switch-or-create-rooms) covers Project maps, tabs, independent saves, Select and Inspect. The left toolbar shows **Visual**, **Env.** and **Entities** below their icons. The top toolbar and Project maps actions use icon-only buttons with hover hints. The screenshots below the comparison link and the interactive prototype preserve the original proposal, including its text buttons.

[Visual at 1160 × 820](../../../images/frontend/map-1160.png) · [Visual at 848 × 620](../../../images/frontend/map-848.png) · [Environment selection](images/implemented/environment-1160.png) · [Entity selection](images/implemented/entities-848.png)

**[Inspect a map cell](../../../guides/smsengine-workspace.md#inspect-a-map-cell)** with the magnifying glass or **I**. Hover over [artwork](images/implemented/inspect-visual-1160.png), a [solid wall](images/implemented/inspect-env-1160.png) or the [food pickup](images/implemented/inspect-entities-848.png). The sidebar follows the pointer without a placement preview. The [inspection tests](../../../../internal/smsengine/gui/editor/map_inspect_test.go) check that clicks, drags and instance shortcuts leave each layer and its history intact.

These editor captures use a temporary Red Suns project. In Cinder, the selected environment region contains 56 cells, including 7 solid cells. The Entities example contains two supply anchors. The [course checkpoints](../../../../romkit/examples/redsuns/checkpoints/) are unchanged.

**Verification.** The Linux/X11 editor ran under Xvfb with software rendering at 1160 × 820 and 848 × 620. [Workspace tests](../../../../internal/smsengine/gui/editor/map_browser_test.go) exercise card and tab navigation, hover and drag handling, per-map history, independent saves and confirmation before saving the whole project. [Storage tests](../../../../internal/smsengine/gui/editor/project/map_test.go) check shared artwork and palette changes. [Room export tests](../../../../internal/romkit/rombuild/rooms_test.go) compare output bytes after renaming. The interactive comparison below describes the earlier design stage.

## Original proposal before [Lesson 3](../../../roadmaps/v1.24.0.md#157-maps)

**[Open the interactive comparison](preview.html)** in a local checkout. Choose **Env.**, press **Shift+M** and drag across a bridge. Switch to **Entities** and try the same gesture around the hatch and the food. You can also close Shoal’s tab and reopen it from its card. The preview changes selections and views only. It cannot edit or save project data.

![Proposed Map workspace at 1160 by 820. Three tabs sit above the map. A dot marks Shoal as unsaved and the matching card is highlighted below.](images/shoal-1160.png)

[Previous dropdown at 1160 × 820](images/before-1160.png) · [Previous dropdown at 848 × 620](images/before-848.png) · [Cinder](images/cinder-1160.png) · [Shard](images/shard-1160.png)

## Select in the active layer

**Move Select beside Grid in the Map toolbar.** The left rail answers “Which layer am I working on?” The dashed square answers “Am I selecting?” Keep both highlighted while selecting. Give the button a contextual tooltip such as **Select placements (Shift+M)**. This shortcut follows [Tiles](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) and [Sprites](../../../../internal/smsengine/gui/editor/sprites/ui/shortcuts.yaml).

| Active layer | What a box selects by default | What the inspector shows |
|---|---|---|
| Visual | Visible artwork on the Base or Scenery selection target, subject to the current priority filter | Cell count, target and tile actions. Keep the selection target independent of the paint brush. |
| Env. | Environment properties in the box, including Solid. Dragging leaves the brush idle. | Cell count and how many are solid. Moving the selection leaves the bridge artwork in place. |
| Entities | Placements whose anchor cells lie inside the box, regardless of sprite size | Placement count. A box with no anchors has no items to move, copy or delete. |

![At 1160 × 820 the Env. rail button and Select toolbar button are active. The box around Shoal’s west bridge covers 30 cells, 15 of them solid.](images/selection/select-env-1160.png)

![At 848 × 620 the same toolbar button selects two placements on Shoal. The oxygen above the water stays outside the box.](images/selection/select-entities-848.png)

**Try it on Shoal.** In **Env.**, draw a box from (5,11) to (10,15). The west bridge crosses three rows of water and stays walkable. In **Entities**, drag from (2,16) to (28,21). The box includes the spawn and food. Shift-click oxygen at (7,7) to add the third placement. The letters S, F and O mark the sample anchors in this preview.

- **Select and extend.** Click a cell, drag a box or choose **All**. Hold Shift to add. Right-click or **Clear** empties the selection. Escape cancels the current drag or pending paste first, then clears a selection, then exits Select. Pressing the toolbar button or Shift+M again exits directly and restores the active layer’s inspector.
- **Combine layers deliberately.** Keep the active layer checked in **Affected layers**. Add another layer there to move artwork and collision together, for example. Show the combined count before any edit. Changing visibility alone never adds a target. Show tile attributes and in-place tile transforms only when Visual is included. Region transforms can move properties and placement anchors.
- **Switch context.** Changing the rail layer or active map keeps Select on, clears the box and pending paste, and resets the targets to the new active layer alone. Switching maps also clears the clipboard. Closing an inactive tab or resizing preserves the selection.
- **Keep paste predictable.** Record the affected layers at copy or cut time, including Base or Scenery when relevant. If the current targets differ, disable paste and identify the required targets. For example, show **“Copied Base tiles. Select Visual and Base to paste.”** Never enable another layer automatically.

Compare the ordinary [Environment brush](images/selection/env-1160.png) and [Entity brush](images/selection/entities-848.png) with the selection views above. The preview uses Base for Visual. Movement, clipboard operations, transforms and attribute changes are reserved for the editor.

## Open maps

- **Open once.** Start on the primary map. Choosing another card opens a tab beside it. Choosing an open map again focuses its tab and reveals the matching card when the filter permits. Search changes only the bottom list.
- **Switch views.** Keep each open map’s Fit or Edit mode, zoom and pan for the session. A bright top edge identifies the active tab. An unsaved map has a dot on its tab and an asterisk on its card.
- **Close a view.** Hover over a tab to reveal **×**. Closing it keeps the map, its edits and its undo history in the project. Closing the active tab selects the next tab to the right, or the previous one at the end. Closing an inactive tab leaves the canvas alone.
- **Reopen from a card.** With [one map open](images/single/cinder-848.png) the strip disappears and the canvas reclaims the row. Selecting a closed map opens a fresh view in Fit and restores its unsaved marker. Opening another project resets the strip.

## What changes for the author

1. **Create a map.** Start from the [Tiles checkpoint](../../../../romkit/examples/redsuns/checkpoints/02-tiles.json). In an empty project, **Create map** and the browser’s **+** open the same naming dialog. Suggest a default name and show the permanent room ID. Enter creates a blank 32 × 24 map and reveals its card. Escape leaves the project untouched. A new card stays marked until saved.
2. **Choose a planet.** Each card shows a 4∶3 preview, name and ID. Mark the primary map and highlight the active card. Show the active name in the canvas header even if a search hides it. Match names and IDs without switching maps. Escape clears the filter. Show the visible range and total unsaved count. Use the wheel, scrollbar and resize grip for longer lists.
3. **Edit and return.** Select Shoal, zoom in on a bridge, change a collision cell and switch to Cinder. Shoal keeps its asterisk, layers, history and view. Returning to Shoal restores the bridge position. Undo affects Shoal alone. Switching clears transient selections, clipboard and pending paste as it does today. It never writes to disk.
4. **Manage the active map.** The buttons above the cards are **Save map**, **New**, **Duplicate** and **Rename**. Tooltips identify the target. Duplicate copies all layers into an independent room with a new ID and fresh history. Rename changes the display name. Defer deletion until a separate review covers references in game code and exported asset names.

## Keep the canvas usable

![At 848 by 620 the tab arrows reveal hidden maps. Shard is active. Shoal still has unsaved edits and all three project cards remain visible.](images/shard-848.png)

[Compact Cinder](images/cinder-848.png) · [Compact Shoal](images/shoal-848.png)

| Region | Proposed behavior |
|---|---|
| Bottom browser | Start with one 108-pixel row and a 12-pixel gap, as in Sprites. At the default widths there is room for six cards at 1160 and four at 848. Limit resizing so all three rail buttons remain reachable. |
| Open tabs | Reserve 34 pixels above the canvas when two or more maps are open. At the default inspector width, four tabs fit at 1160 and two at 848. When the strip overflows, use the wheel or arrows to browse without switching maps. Reveal the active tab on selection or resize. |
| Canvas | In **Fit**, use tighter spacing and reclaim the unused scrollbar gutters when the strip is visible. The complete 256 × 192 picture still fits at 2× or 1× at the two default sizes. **Edit** restores scrollbars, pan and zoom. |
| Map toolbar | Keep Undo, Redo, Grid and Select in fixed positions across modes. Reserve space to their right for Base, Scenery, Priority 0/1, flips, rotations and Reset. Show those brush controls only while painting Visual. |
| Right inspector | Keep Brush, Visibility and the other tool inspectors. Place tile colors beside the palette shortcut and Skip blanks. Pair the tile set filter with Find group, as Sprites does. The compact preview fits two complete rows of groups. Let the rows wrap and the inspector scroll if it gets narrower. |
| Left rail | Keep Visual, Env. and Entities in place. The highlighted layer stays visible while selecting and switching maps. |

The Visual previews show the grid off and Rocket selected to make the artwork and available tools easy to compare. The new browser should leave the user’s grid and brush choices alone.

## Feasibility and input routing

The existing [region operations](../../../../internal/smsengine/gui/editor/maps/region.go) already capture artwork, properties and placements separately. In a temporary test against the current editor, moving each layer alone and then all three together changed only the requested data. One undo restored each move. Moving Solid onto a pickup failed without changing the map or its history. Copying artwork and then changing the targets to Environment alone still allowed an artwork paste. That last result is why the proposal includes a clipboard check.

1. **Move the command.** The [generator](../../../../internal/uigen/main.go) requires four rail tools and three toolbar actions today. Move `map.tool.selection` from the [rail](../../../../internal/smsengine/gui/editor/maps/ui/view.yaml) to the [toolbar](../../../../internal/smsengine/gui/editor/maps/ui/toolbar.yaml). Update [capabilities](../../../../internal/romkit/mapui/capabilities.go), generator validation and [command registration](../../../../internal/smsengine/gui/editor/maps/module.go) together. Route the button and [shortcut](../../../../internal/smsengine/gui/editor/maps/ui/shortcuts.yaml) to that one command. Disable it without a map or while text, a dialog or a captured gesture owns input.
2. **Remember the layer.** Keep the active rail tool in session state while `SelectCells` handles [canvas gestures](../../../../internal/smsengine/gui/editor/maps/selection.go) and the [selection inspector](../../../../internal/smsengine/gui/editor/maps/ui/inspector.yaml). Set `NoVisual` for Env. and Entities and enable only the matching flag. Reapply these defaults after [switching rooms](../../../../internal/smsengine/gui/editor/maps/rooms.go), which resets the region to artwork today. Toggling or changing targets must leave saved data, history and dirty markers untouched.
3. **Give each gesture one owner.** While selecting, [route input](../../../../internal/smsengine/gui/editor/maps/input.go) to the region only. Suspend paint, placement and single-instance actions. Delete acts once on the region. Backspace and bare M must never remove or move a previously selected instance. Outside Select, keep the current instance shortcuts. On exit restore the chosen brush without resuming a pending move or removal.
4. **Validate before editing.** Count captured placements for Entities, since the current selection count measures cells. Skip empty edits. Reuse the existing transfer and [placement checks](../../../../internal/romkit/tilemap/layers.go) for drags, arrow moves and pastes. Preserve IDs on moves, assign fresh IDs to copies and reject a second spawn, blocked destinations or out-of-bounds moves as a unit. Record one undo entry per successful edit.

## What Save map means

Keep one `smsengine.json` per project. The [room format](../../../rom-development/14-kit-tooling-and-asset-contracts.md#named-rooms) already stores the first map at the top level and additional maps in `rooms`. They share tiles, palettes and entity definitions. Save each card through the existing project file.

| Action | Result |
|---|---|
| **Save map** with edits on Cinder and Shoal | Merge only the active map’s name, Base, Scenery, Environment and placements into the last saved project by stable ID. Preserve every other saved map and unrelated asset. Clear only the active map’s marker after a successful write. |
| **Save map** with a new map or changed shared artwork | Check that all needed assets and room bindings already exist on disk and match the edited map. If saving would also change shared data or add bindings, explain why and offer **Save project**. Leave the project unchanged until the author chooses it. |
| **Save** or **Ctrl+S** | Keep the current whole-project save, including new maps, bindings and shared assets. Reopening starts on the primary map. |

For example, after the first bridge stamp allocates new patterns, show **“Shoal uses new tile patterns. Save the project to include them.”** A later collision-only change can use **Save map**. Never silently save unrelated edits. A failed write must preserve the previous file, all markers and the undo stacks.

## Implementation order

1. **Browser and navigation.** The [Map layout](../../../../internal/smsengine/gui/editor/maps/ui/view.yaml) declares a disabled bottom region. The [generator](../../../../internal/uigen/main.go) currently rejects enabling it. Add the panel capability, [factory and commands](../../../../internal/smsengine/gui/editor/maps/bindings.go), generated definitions and bounds before removing the menu. Reuse the [Sprites card layout](../../../../internal/smsengine/gui/editor/actor_browser.go) and [Tiles browser](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) conventions. Animations uses the bottom row to pick source sprites and lists sequences on the right. Maps should follow Sprites for direct selection.

   Use the shared [document tabs](../../../../internal/frontend/ui/document_tabs.go) for drawing and input, following [Sprites](../../../../internal/smsengine/gui/editor/sprite_tabs.go) and [Tiles](../../../../internal/smsengine/gui/editor/tiles/sheet_tabs.go). Track open views by stable room ID. Route card and tab selection through the same operation. Keep open order, overflow and camera state out of saved projects and edit history.
2. **Identity and previews.** Keep [room selection and creation](../../../../internal/smsengine/gui/editor/maps/rooms.go) in Map. Use the existing room IDs for references and optional project metadata for display names. Fall back to the ID for old projects. The [manifest reader](../../../../internal/romkit/rombuild/project.go) rejects unknown fields, so schema and round-trip tests must accompany saved names. Keep export names and order stable. Cache visible previews of Base and Scenery using the [map renderer](../../../../internal/smsengine/gui/editor/maps/preview.go). Invalidate on layer, artwork, palette or history changes. Keep selection, camera and search in the session.
3. **Contextual selection.** Move the command, preserve the active layer and add the clipboard check together. Verify input routing with both one and several maps open before exposing the toggle.
4. **Independent saves.** Follow the [single-sprite save](../../../../internal/smsengine/gui/editor/project/sprite.go) for the read, merge, validate and [atomic write](../../../../internal/smsengine/gui/editor/project/project.go). Keep storage display-free. The [whole-project save](../../../../internal/smsengine/gui/editor/assets.go) marks every room clean. A map-only save needs its own saved revision and must check [shared patterns allocated by stamps](../../../../internal/smsengine/gui/editor/sheet.go), even when Tiles shows no pending edits.

## Checks before recording the lesson

- Replace dropdown-specific [room tests](../../../../internal/smsengine/gui/editor/map_rooms_test.go) with card and tab clicks at both widths. Cover an empty project, one unnamed map, five existing rooms, overflow, search with no matches, a hidden active card and a rejected creation.
- Open the same map twice, rename it and confirm there is one tab. Close active and inactive tabs with unsaved edits, then reopen from the cards. Check overflow arrows, wheel input, resize, the last remaining view and a project change. A quick second click on **×** must never close a neighboring tab or paint a cell.
- Keep modal dialogs, text fields and captured drags ahead of browser input. Verify that a stroke released over a card cannot switch maps, browser scrolling cannot pan the canvas and typing in Find map cannot modify a selection.
- At both widths, toggle Select by button and keyboard in all three layers. Verify Shift-add, Escape, right-click, empty anchors, multi-layer opt-in and the clipboard mismatch warning. Repeat after a tab switch. Confirm a region Delete never removes a previously focused instance outside the box.
- Edit two maps, save only one, undo and redo across the save point, then reopen a separate copy from disk. Check the saved and unsaved maps independently. Exercise a blocked save, failure and retry. Compare existing project exports before and after browsing or changing a display name.
- Verify the layout and hover targets in the running editor at both sizes. Update the manual, workspace guide, roadmap instructions and references before recording the new workflow.

**Review evidence.** On Linux/X11 under Xvfb at `1b64bc21`, the current editor opened the three-room test copy, switched rooms and saved a fourth room. The focused generator, project, room export, Map and Sprites checks passed, along with the history suite and UI generation check. The proposed screens came from a temporary rendering build using [Lesson 2 artwork](../../../guides/red-suns/02-tile-grids.md) and the [planet plans](../../../games/red-suns/game-design.md#three-planet-maps). These sample layouts illustrate the browser. The game still ships the Cinder prototype. The temporary build used the shared tab strip. At both sizes the HTML comparison passed checks for tab selection, closing and reopening views, unsaved markers and collapsing the strip. The compact view also passed arrow and wheel checks. Independent map saving and the other proposed editor changes remain design work.

**Selection review.** At `cdd4a88c`, focused Map and editor tests passed under Xvfb, as did the display-free generator, interaction and tilemap tests. The temporary layer and clipboard checks above used the existing Go code. Headless Chrome exercised the proposed controls at both sizes and at a scaled width, including keyboard toggling, drag cancellation, Shift-add, layer resets and single-tab alignment. The contextual toolbar itself is a design preview.
