# Map workspace review · Project maps

**Design proposal before [Lesson 3](../../../roadmaps/v1.24.0.md#157-maps).** Replace the Room dropdown with a searchable **Project maps** browser across the bottom. Keep each map in the project and let the author save the active map independently. This review leaves the editor and the course projects unchanged.

**[Open the interactive comparison](preview.html)** in a local checkout. Choose a window size, compare the dropdown with the cards, then click Cinder, Shoal and Shard. Only the comparison controls and card selection work in the preview. The asterisk on Shoal illustrates an unsaved edit.

![Proposed Map workspace at 1160 by 820. Shoal is active and unsaved. Both bridges, the tile picker and all three planet cards fit on screen.](images/shoal-1160.png)

[Current dropdown at 1160 × 820](images/before-1160.png) · [Current dropdown at 848 × 620](images/before-848.png) · [Cinder](images/cinder-1160.png) · [Shard](images/shard-1160.png)

## What changes for the author

1. **Create a map.** Start from the [Tiles checkpoint](../../../../romkit/examples/redsuns/checkpoints/02-tiles.json). In an empty project, **Create map** and the browser’s **+** open the same naming dialog. Suggest a default name and show the permanent room ID. Enter creates a blank 32 × 24 map and reveals its card. Escape leaves the project untouched. A new card stays marked until saved.
2. **Choose a planet.** Each card shows a 4∶3 preview, name and ID. Mark the primary map and highlight the active card. Show the active name in the canvas header even if a search hides it. Match names and IDs without switching maps. Escape clears the filter. Show the visible range and total unsaved count. Use the wheel, scrollbar and resize grip for longer lists.
3. **Edit and return.** Select Shoal, zoom in on a bridge, change a collision cell and switch to Cinder. Shoal keeps its asterisk, layers, history and view. Returning to Shoal restores the bridge position. Undo affects Shoal alone. Switching clears transient selections, clipboard and pending paste as it does today. It never writes to disk.
4. **Manage the active map.** The buttons above the cards are **Save map**, **New**, **Duplicate** and **Rename**. Tooltips identify the target. Duplicate copies all layers into an independent room with a new ID and fresh history. Rename changes the display name. Defer deletion until a separate review covers references in game code and exported asset names.

## Keep the canvas usable

![Compact proposal at 848 by 620. Shard is active, Shoal is still marked and two whole rows of tile groups are visible.](images/shard-848.png)

[Compact Cinder](images/cinder-848.png) · [Compact Shoal](images/shoal-848.png)

| Region | Proposed behavior |
|---|---|
| Bottom browser | Start with one 108-pixel row and a 12-pixel gap, as in Sprites. At the default widths there is room for six cards at 1160 and four at 848. Limit resizing so all four rail buttons remain reachable. |
| Canvas | Open new views in **Fit**. At the default inspector width the complete 256 × 192 picture fits at 2× or 1×. **Edit** restores each map’s pan and zoom. Keep one active canvas and use the cards for switching. A second document strip would take space from the compact canvas. |
| Visual toolbar | Keep Undo, Redo and Grid centered with Base, Scenery, Priority 0/1, flips, rotations and Reset beside them. Show brush actions only in Visual. Keep their existing disabled states and tooltips. |
| Right inspector | Keep Brush, Visibility and the other tool inspectors. Place tile colors beside the palette shortcut and Skip blanks. Pair the tile set filter with Find group, as Sprites does. The compact preview fits two complete rows of groups. Let the rows wrap and the inspector scroll if it gets narrower. |
| Left rail | Keep Visual, Env., Entities and Select in place. Preserve the selected tool when switching maps. |

The previews show the grid off and Rocket selected to make the artwork and available tools easy to compare. The new browser should leave the user’s grid and brush choices alone.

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
2. **Identity and previews.** Keep [room selection and creation](../../../../internal/smsengine/gui/editor/maps/rooms.go) in Map. Use the existing room IDs for references and optional project metadata for display names. Fall back to the ID for old projects. The [manifest reader](../../../../internal/romkit/rombuild/project.go) rejects unknown fields, so schema and round-trip tests must accompany saved names. Keep export names and order stable. Cache visible previews of Base and Scenery using the [map renderer](../../../../internal/smsengine/gui/editor/maps/preview.go). Invalidate on layer, artwork, palette or history changes. Keep selection, camera and search in the session.
3. **Independent saves.** Follow the [single-sprite save](../../../../internal/smsengine/gui/editor/project/sprite.go) for the read, merge, validate and [atomic write](../../../../internal/smsengine/gui/editor/project/project.go). Keep storage display-free. The [whole-project save](../../../../internal/smsengine/gui/editor/assets.go) marks every room clean. A map-only save needs its own saved revision and must check [shared patterns allocated by stamps](../../../../internal/smsengine/gui/editor/sheet.go), even when Tiles shows no pending edits.

## Checks before recording the lesson

- Replace dropdown-specific [room tests](../../../../internal/smsengine/gui/editor/map_rooms_test.go) with card clicks at both widths. Cover an empty project, one unnamed map, five existing rooms, overflow, search with no matches, a hidden active card and a rejected creation.
- Keep modal dialogs, text fields and captured drags ahead of browser input. Verify that a stroke released over a card cannot switch maps, browser scrolling cannot pan the canvas and typing in Find map cannot modify a selection.
- Edit two maps, save only one, undo and redo across the save point, then reopen a separate copy from disk. Check the saved and unsaved maps independently. Exercise a blocked save, failure and retry. Compare existing project exports before and after browsing or changing a display name.
- Verify the layout and hover targets in the running editor at both sizes. Update the manual, workspace guide, roadmap instructions and references before recording the new workflow.

**Review evidence.** On Linux/X11 under Xvfb at `1b64bc21`, the current editor opened the three-room test copy, switched rooms and saved a fourth room. The focused generator, project, room export, Map and Sprites checks passed, along with the history suite and UI generation check. The proposed screens came from a temporary rendering build using [Lesson 2 artwork](../../../guides/red-suns/02-tile-grids.md) and the [planet plans](../../../games/red-suns/game-design.md#three-planet-maps). These sample layouts illustrate the browser. The game still ships the Cinder prototype. The HTML comparison was checked at both sizes. Independent map saving and the other proposed editor changes remain design work.
