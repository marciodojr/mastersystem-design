# Edit, build, and play in smsengine

Use the workspace to edit graphics and sound, build the cartridge, and play it in one window. Edit Go sources under `cmd/` or `internal/` in your code editor. [Install SMS Engine](https://omg.xyz.br/install.html) or [build the tools](../../CONTRIBUTING.md#build-and-test-shared-playback).

For a guided start, choose **Set up Red Suns** and follow the [seven lessons](https://omg.xyz.br/tutorials.html). The app includes the practice projects and recovery checkpoints.

In v1.29.0, click **Help** or press **F1** in any workspace. Pick a tutorial and open a numbered step to read its [illustrated article](workspace-help/README.md) offline. [Skip the first visit or reopen a guide](../user-manual.md#workspace-help) without leaving your project.

## Open a working copy of an example

From the kit checkout, copy any folder from `romkit/examples/` and open the copy. The pickup demo is a complete project with graphics, sound, and Go code.

```sh
mkdir -p romkit/build
demo=$(mktemp -d romkit/build/workspace-demo.XXXXXX)
cp -R romkit/examples/gopickup/. "$demo/"
# EGL_PLATFORM=x11
romkit/build/bin/smsengine project open "$demo"
```

Run the full example in the same shell so `$demo` contains the folder created by `mktemp`. Relative paths resolve from the directory where you launch the built executable. If the documented Wayland startup crash occurs, prefix the launch command with `EGL_PLATFORM=x11`. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance)

To start fresh, run `smsengine project open path/to/new-folder`. Pass `.` explicitly to use the current directory. SMS Engine reads the project manifest (`smsengine.json`) or creates a starter manifest and Go source file. Each example stores its editable assets and ROM asset bindings in that file. The editors load the saved assets when you open it.

New empty projects assign **Fern** to game slot **0** and **Ember** to **1**. The blank tile sheet uses the same pair. The starter manifest exports slot 0 as `Palette` and slot 1 as `SpriteColors`. See [Palette basics](workspace-help/README.md#palettes) for the effect of changing a slot.

If you have an older project with separate editor files, use a migrated example as the configuration template and move your sources under `cmd/` or `internal/`. Copy the editable tile and sound data into the matching fields of `smsengine.json`. The engine leaves legacy files in place. [Configuration format](smsengine-workspace.md#project-configuration)

In [Escape the Red Suns](red-suns/README.md), build the game assets in six lessons or [play the finished three-planet game](../../romkit/examples/redsuns/README.md#escape-all-three-planets). [Trace a pickup from Map to Go](red-suns/from-editor-to-go.md) to see how the editor, build and game work together.

Follow [Hear the last light](red-suns/06-sounds.md) to create five effects in Sound, inspect a silent gap in Piano Roll, publish to a private library and connect each sound to a game event.

## Paint one tree in two seasons

Use the [two starter projects](../../internal/romkit/rombuild/testdata/trees/) to share a tree through a private library. The source tree uses index 1 for the trunk and 2 for leaves. The scene starts with a blank map and two named palettes. Both projects use version 3. For older projects, [convert a copy first](../rom-development/14-kit-tooling-and-asset-contracts.md#convert-a-version-2-project).

From the repository root, run these commands in one shell after building the tools.

```sh
trees=$(mktemp -d)
cp -R internal/romkit/rombuild/testdata/trees/. "$trees/"
romkit/build/bin/smsengine project open --library-dir "$trees/library" "$trees/source"
```

1. In **Tiles → Tile colors**, check that **Tree** uses **Forest** for slot 0.
2. In **Tiles → Library → Publish**, select **Tree** and check the two strips under **Artwork palettes**.
3. With **Tree** selected, choose **Review publication**, then **Confirm publication**. Close the window.

Open the destination from the same shell.

```sh
romkit/build/bin/smsengine project open --library-dir "$trees/library" "$trees/scene"
```

4. In **Tiles → Library → Browse**, select **Tree**. The warning identifies slot 0 because Forest differs from Summer. Choose **Import set and open in Editor**. Tiles displays Forest. Map still uses Summer and Autumn.
5. In **Map**, select the tree in **Brush**. Open **Use tile colors**. Paint one cell with **0 · Summer** and its neighbor with **1 · Autumn**. For the verification scene, use row 8 and columns 9 and 10, counting from zero. **Save**, then choose **Emulator → Build & Play**. The left tree is green and the right tree is orange.
6. In **Palettes → Editor**, select **Autumn** in the bottom browser, choose index 2 and click red in the first row of master colors (SMS `$03`). **Save**, close and reopen the scene with the same command. Choose **Build & Play** again. Only the right tree’s leaves turn red. In a game with sprites, any sprite pixel using index 2 also follows Autumn because sprites share slot 1.

To compare the desktop ROM with a display-free build, close the window and run the following commands. A successful `cmp` prints nothing.

```sh
romkit/build/bin/smsengine-cli rom build -o "$trees/cli.sms" "$trees/scene/smsengine.json"
cmp "$trees/scene/build/game.sms" "$trees/cli.sms"
```

## Edit and save

Resize or maximize the workspace using your desktop's window controls. Tiles, Map, and Play use the available window space. Use **Grid** to show or hide the grid over the map canvas.

Across editor canvases, use the wheel to scroll vertically, **Shift+wheel** to scroll horizontally and **Ctrl+wheel** (**Command+wheel** on macOS) to zoom at the pointer. Scrolling stops at the content edges. An axis that already fits stays still. The Sound timeline keeps all tracks visible, so use **Shift+wheel** to move through time.

1. The workspace opens on **Palettes** in v1.29.0. To draw, open **Tiles** and choose **Editor** in the left rail to paint in the center, adjust the palette on the right, or select and reorder tiles in the bottom strip. **Pixel grid** is available at **20× zoom and above**. Zooming out hides the lines and disables the button. Zoom back in to restore your previous setting. **Tile boundaries** works independently. Use **Ctrl+wheel** (**Command+wheel** on macOS) over the Tiles canvas to zoom. In an overflowing preview, the wheel scrolls vertically and **Shift+wheel** scrolls horizontally. Choose **Set → New tile set** in the bottom browser to create a named collection with a blank tile. Select a tile and choose **Set → Rename tile set** to rename its collection or **Set → Duplicate tile set** to make an editable copy of every tile in that collection. Press **Enter** to confirm the name or **Esc** to cancel. Open **Sounds** to select, edit, and preview a named effect.
2. Select **Save** or press **Ctrl+S** to write project edits to `smsengine.json`. Finish editing an active field before using the shortcut. Save any Go changes separately in your code editor.
3. Open **Emulator**, choose **Build & Play**, and press **Z** in the pickup demo to recolor the gem and trigger the chime.

The secondary toolbar follows the active workspace panel. Use **Undo** and **Redo** for edits in Palettes, Tiles, Sprites, Entities, Maps and Sounds. Emulator and Logs show disabled history buttons. If restoring an edit would overwrite changes in another panel or remove a dependency it now uses, the workspace reports the conflict.

One paint drag in Tiles or Map counts as one edit. In Sound, the same applies to changing a step duration or dragging a slider. Saving keeps your history. **Unsaved** clears when you return to the saved state and no other edits are pending. Making a new edit after **Undo** replaces the redo branch in that editor.

Swapping or removing tile slots clears Map, Sprites and Entities history and the Map clipboard. Undoing or redoing a change to the slot sequence also clears them. Use **Undo** in Tiles to restore the artwork and its affected references together.

The status bar shows the project name, build progress, and the latest result or diagnostic. **Unsaved** stays visible until you save or discard changes. **ROM loaded** indicates that an emulator session is available, including when a later build fails.

Open **Logs** for timestamped messages and structured fields. **TRACE** identifies detailed execution events. **DEBUG** shows measurements and internal details without replacing the status. **INFO** records operations and lifecycle events, **WARN** identifies recoverable problems, and **ERROR** reports failed operations.

Use the dropdown on the right of the secondary toolbar to toggle individual levels. For example, clear **All levels**, then check **Debug** and **Error** to see just those two levels. The list updates after each click. Press **Esc** or click outside the menu to close it. Checking **All levels** restores every entry. The filter changes which lines you see and copy. It leaves the status bar and stored messages unchanged.

Scroll using the wheel, the scrollbar, **Page Up**, or **Page Down**. **Home** jumps to the start and **End** jumps to the latest message. Drag over log text to select it. Press **Ctrl+C** or **Command+C** to copy, and **Ctrl+A** or **Command+A** to select all entries visible under the current filter. Long entries wrap to the available width.


In the desktop app, **Open folder** returns to [Welcome](../user-manual.md#start-sms-engine-from-a-desktop-package). Select a recent project or choose **Open project** (**Open folder** in v1.24.0). Selecting an empty folder offers to create a named project inside it. You can cancel without creating anything.

When you launch a project from the command line, **Open folder** opens the picker directly. On Linux, the Zenity directory picker starts in the current project folder. Select the folder containing `smsengine.json`. Choosing an empty directory creates a new project. Cancel the picker to resume editing. If prompted to discard edits after choosing a folder, **Cancel** returns directly to the editor. **Discard changes** opens the selected project.

If the desktop picker is unavailable, the built-in browser opens in your current project. Click a folder to browse inside it. A double-click enters just one level. Choose **Up** to move one level toward the filesystem root. Once there, **Up** is disabled and pressing **Enter** again keeps your place. If the parent cannot be read, the current list stays open so you can retry. Double-clicking **Open folder** opens the browser once.

From any directory, choose **Cancel** or press **Esc** once to return to your current project. Your selected part or frame, unsaved edits and undo history stay in place. An unfinished name or duration remains editable. The next time you open the browser, it starts in the current project folder.

In long lists, the footer shows the visible folder range and the total. Use the wheel to scroll or move focus with **Tab**, **Shift+Tab** and the up and down arrow keys. If scrolling moves the focused row out of view, the outline moves to the nearest visible row. Resizing keeps the same folder in view. Press **Enter** or **Space** to activate the outlined control. The **Open folder** button at the bottom always uses the directory shown at the top, even when a child row has focus. From **Up**, press **Shift+Tab** once to focus that button, then press **Enter** or **Space**.

If the directory disappears before you click **Open folder**, the browser keeps the list open for retry. If it disappears while the discard prompt is open, the editor shows the path error and keeps your edits. Press **Esc** to resume editing or restore the directory and try again.

Choose **Enter path** to edit the directory shown at the top. From **Up**, press **Shift+Tab** twice and **Space** to reach it by keyboard. The path field also appears if the selected project cannot open.

- **Ctrl+A** selects the whole path. Type to replace the selection or press **Backspace** to clear it. **Ctrl+C** copies the selection. **Ctrl+V** or **Shift+Insert** pastes a single path. On macOS use **Command** in place of **Ctrl**.
- Use **Left**, **Right**, **Home** and **End** to move the caret. Hold **Shift** to select text. **Backspace** deletes before the caret and **Delete** removes the next character.
- Click **Open** or press **Enter**. Check the destination before choosing **Discard changes**. Cancelling that question returns to the typed path. Press **Esc** again to resume editing. If opening fails, correct the path or repair the project and retry.

Closing the window also protects unfinished names and frame durations. **Cancel** resumes the edit. **Discard changes** exits and leaves the last saved project on disk.

## Build, restart, and recover

**Build** reads the saved project, generates the cartridge assets under `build/assets/`, and writes `build/game.sms`. It leaves the current session intact.

| Emulator state | Play / Pause | Build & Play | Restart |
|---|---|---|---|
| Before playback | Play the last build | Build and start from reset | Disabled |
| Playing | Pause the game and audio | Disabled | Reset the loaded ROM |
| Manually paused | Resume or load a newer build | Build and start from reset | Disabled |

The dimmed frame and **Paused** indicator stay visible until you choose **Play** or start a fresh session. Switching tabs or returning focus preserves a manual pause. If the window simply lost focus while playing, playback resumes automatically.

After **Build** or **Build & Play**, open **Log** and look for **Cartridge payload measured** to see code, assets, and free space before the cartridge header. The available payload is 32,752 bytes. Code includes the reset and runtime routines. The asset count includes generated patterns and on-cartridge metadata.

If a build fails, open **Log** for the diagnostic. Map errors identify the zero-based row and column, asset errors name the relevant binding, and an oversized payload reports how many bytes to remove. The workspace keeps the last successful ROM and play session. Fix the source or asset error, save any edits, pause any running session and choose **Build & Play** again.

Play the saved ROM outside the workspace with the following command.

```sh
romkit/build/bin/smsengine rom play "$demo/build/game.sms"
```

If a build reports that a generated asset must be a regular file, check the named path under `build/assets/`. Move any folder or symbolic link occupying that filename to a safe location, then rebuild.

## Play and edit Pickup Room

Build the commands using the [shared playback setup](../../CONTRIBUTING.md#build-and-test-shared-playback). From the checkout, copy the starter game into its own project folder.

```sh
mkdir -p romkit/build
room=$(mktemp -d romkit/build/pickup-room.XXXXXX)
cp -R romkit/examples/gopickuproom/. "$room/"
romkit/build/bin/smsengine project open "$room"
```

Use the arrow keys to move. Clear the room by collecting all seven pickups. The score counter is at the bottom left and the coin counter is at the bottom right. Each pickup plays a short chime. **ROOM CLEAR** appears between the counters after the last pickup. Use **Restart** to start again.

1. Open **Map** and enable the **Entities** and **Collision** overlays. Choose the **Entities** tool.
2. Right-click the spinning coin at row 10, column 13 to select it. Press **M**, then click row 10, column 14 to move it. Press **Delete** to remove a selected placement. Coordinates are zero-based. Save the change.
3. Open **Emulator** and choose **Build & Play**, or choose **Build** and then **Play**. Move right along row 11 to collect both gems, then up at column 14 to collect the relocated coin.
4. Collect the other four coins at row 8, columns 6 and 22, and row 19, columns 22 and 23. Row 11 is an open east–west route. Approach the lower-right coins by moving south along column 22. To check collision, approach the lower-left trunk at row 19, column 6, from row 20 and press Up.
5. Open the same saved cartridge with `smsengine rom play` from the same shell.

```sh
romkit/build/bin/smsengine rom play "$room/build/game.sms"
```

[Linux window startup guidance](../user-manual.md#linux-runtime-guidance)

## Switch or create rooms

Open a working copy of Grimoires. In **Map**, click **forest** under **Project maps** at the bottom. Click the **village** tab above the canvas to return. The cards list the whole project. The tabs show the maps you have open. A single open map uses the full canvas height.

- Type part of a name or ID in **Find map**. The active map stays on screen even if its card is hidden. Press **Esc** in the field to reset the filter. Scroll over the cards or drag the grip above them to see more. Use the arrows or wheel over a crowded tab strip to browse open maps.
- Choose a tab to restore its zoom and position. Hover and click **×** to close the view. Reopen the card to start in **Fit** with its edits and history intact. Each map has its own **Undo** and **Redo**. Switching maps clears the selection, pending paste and clipboard.
- A dot on the tab and an asterisk on the card mark unsaved edits. The count beside the search field includes hidden maps. Reopening the project starts on the primary map.

Hover over the four icons on the right of **Project maps** to identify their actions. They appear in this order.

| Icon | Action |
|---|---|
| Disk | **Save map** writes the active map’s name, artwork, properties and placements to the project file. Other maps keep their unsaved edits. If the map needs new bindings, patterns, colors or entity definitions, the editor offers to save the whole project. Press **Esc** to leave the file untouched. |
| Plus | **New map** opens a naming dialog for a blank 32 × 24 map. The permanent room ID appears above the field. The first unnamed room uses `main` and later rooms receive IDs such as `room2`. Press **Enter** to create or **Esc** to cancel. |
| Overlapping squares | **Duplicate map** copies all layers and placements into a new room with its own ID and history. Artwork and entity definitions are shared across the project. |
| Pencil | **Rename map** changes the display name. Existing references and exported asset names keep working. |

Use the application **Save** button or **Ctrl+S** (**Command+S** on macOS) to save all rooms and shared assets. A new room stays pending until saved even if you undo every stroke. If a tile is still in use, the removal warning names the rooms to edit first.

Saving the project adds the [export bindings](../rom-development/14-kit-tooling-and-asset-contracts.md#named-rooms) for new rooms. For older projects, [split combined room assets](../rom-development/room-asset-migration.md) before opening the project. After saving, [refresh the Go declarations](#resolve-manifest-assets-in-your-editor) and connect the exits in game code. Choosing a room in Map leaves the game’s starting location unchanged.

## Paint a room

Copy the [Pickup Room project](../../romkit/examples/gopickuproom) to a writable directory and open the copy with `smsengine project open`.

1. Open **Map** and choose a picture in **Brush** on the right. Hover for the group name. Filter by tile set or use **Find group**. Scroll to browse and use **Ctrl+wheel** (**Command+wheel** on macOS) to resize the pictures. **Grid** toggles picture borders. Move the pointer over the room to see the translucent group centered on the grid. Click to place it where the outline appears. Drag to repeat it. Release to finish a stroke, or press **Esc** during the drag to cancel.
2. Select **Save**. Reopen the folder and select **Map** to check the saved room.
3. Open **Emulator** and choose **Build & Play** to see the room in the cartridge. Move with the arrow keys to collect coins and hear the pickup chime. [How the room defines gameplay](#place-obstacles-and-pickups)

Tile and palette edits also affect the map. Reordering tiles preserves the artwork in painted cells. For another project, use **Create map** in the Map tab and save it. To draw that map in your own ROM, add a `tilemap` asset such as `{"name":"Room","type":"tilemap","path":"build/assets/room.bin"}` to the manifest. Initialize Mode 4, upload the palette and patterns to their matching slots, and call `sms.UploadTilemap(Room)`. See the [sample source](../../romkit/examples/gopickuproom/cmd/main.go).

To get more tiles, open **Tiles**, select **Generator** in the left rail, choose a candidate in the bottom strip, then select **Add selected** in the inspector. This appends patterns and preserves the colors in artwork already in use. If the shared palette runs out of slots, the editor uses the nearest available colors for the new tiles. Switch directly to **Map** to paint with the selected new tile, or switch to **Sound** to work on effects. Changes stay in memory as you switch tabs. **Save** writes the project changes so the next build can use them.

### Transform a map cell

Select **Visual** and choose a group. Click a picture or press Left and Right while pointing at the pictures to browse. The preview shows the artwork on the left and the name, source set and dimensions on the right. Use the icons to the right of **Select** in the top toolbar to choose a layer and priority, then flip, rotate or reset the entire group. A quarter turn swaps the displayed width and height. The **Use tile colors** dropdown preserves the slot of each tile in the group. **Mixed** indicates both slots. Choose a named slot to override the entire group for new placements. The preview updates immediately. Existing placements keep their slots. The Palettes icon opens the displayed slot, or slot 0 for a mixed group. Returning from another tab keeps your selection. **Reset** restores the source orientation and palettes. **Skip blanks** preserves destination cells beneath all-zero tiles. Right-click a painted cell of matching base artwork to pick the largest matching group. An unmatched cell leaves the brush unchanged.

Use **Undo** and **Redo** on the Map toolbar to step through map edits. Press **Ctrl+Z** to undo or **Ctrl+Shift+Z** or **Ctrl+Y** to redo. On macOS, use **Command** in place of **Ctrl**. A paint drag or selection move counts as one edit. History is kept for the open project and resets when tile slots are reordered.

A map opens in **Fit**. Click the pencil in the canvas header for **Edit** at 4× or the corner brackets to fit the whole map again. Use **Ctrl+wheel** (**Command+wheel** on macOS) to zoom toward or away from the pointer from **1× to 8×**. The wheel alone scrolls vertically. Drag the scrollbars, drag with the middle mouse button or hold **Space** and drag with the left button to pan. The canvas header shows map dimensions and zoom. The status line shows the active tool and hovered cell. Hold **Shift** while scrolling to move horizontally.

Use **Visibility** in the right sidebar to toggle artwork, collision, entity markers, priority, palette, and sprite preview independently of the editing tool.

Set **Priority** to **1** before painting to draw a cell's nonzero pixels in front of sprites. On the Map toolbar, the filled lower plane selects Base and the filled upper plane selects Scenery. Switching groups preserves this target. The down and up arrows show priority behind or in front of sprites. Hover for a description. The enlarged brush and painted cells show the selected bank. Right-click a cell to pick up its palette and priority along with its orientation.

| Orientation | Manifest value | Native on SMS | Build output |
|---|---|---|---|
| Original | Omitted or `""` | Yes | Original pattern, no flags |
| Flip H | `flip-horizontal` | Yes | Original pattern with horizontal flip bit 9 |
| Flip V | `flip-vertical` | Yes | Original pattern with vertical flip bit 10 |
| 90° clockwise | `rotate-90` | No | Quarter-turn pattern, normally without flip bits |
| 180° | `rotate-180` | Yes | Original pattern with both flip bits |
| 270° clockwise | `rotate-270` | No | Quarter-turn pattern, normally with both flip bits |
| Flip across the top-left to bottom-right diagonal | `flip-diagonal` | No | Diagonal reflection pattern, normally without flip bits |
| Flip across the top-right to bottom-left diagonal | `flip-antidiagonal` | No | Diagonal reflection pattern, normally with both flip bits |

A map entry can be an existing zero-based tile index such as `3`, or an object such as `{"tile":3,"transform":"rotate-90"}`. Each cell stores its orientation independently. For quarter turns and diagonal reflections, the builder reuses equivalent patterns where possible and appends any needed patterns to the exported `tiles` asset. Opposite quarter turns can share one generated pattern, as can the two diagonal reflections. Source tiles retain their indices and artwork. A build that needs more than 448 background patterns reports the cell that would exceed the limit.

Cell objects can also include `"palette":1` and `"priority":true`. Both use native name-table flags. The Pickup Room sample defines a distinct Palette 1. To change the map colors, [assign the two slots under Palettes → Game palettes](use-asset-library.md#edit-and-share-palettes). If any exported cell selects Palette 1, `UploadTilemap` loads those colors into the CRAM bank shared with sprites. For a game with sprites, declare a `palette1` asset such as `SpriteColors` and call `sms.UploadSpritePalette(SpriteColors)` during initialization. This also loads the sprite colors when every background cell uses slot 0.

When combining scenery with the base layer, the builder first looks for a bank that preserves the visible indices and colors. If neither bank fits, it can use an identical color at another nonzero index in the generated pattern. It leaves the original tiles intact. If the build reports a palette conflict, assign both layers the same slot or adjust the palette entries at the reported cell.

In Go ROM code, upload the built patterns in order using `sms.TileCount` and `sms.UploadTile` before calling `sms.UploadTilemap`. This loads any patterns added during the build. [Pickup Room source](../../romkit/examples/gopickuproom/cmd/main.go)

### Work with map layers

Choose **Visual**, **Env.** or **Entities** on the left toolbar. Use **Visibility** on the right to inspect other layers while you edit.

| Tool | What you edit |
|---|---|
| **Visual** | Choose **Base** or **Scenery** on the toolbar. Use **Scenery** to replace tree tiles in Pickup Room. Right-click in that mode to erase scenery. |
| **Env.** | Choose **Paint** to add Solid or **Erase** to remove just Solid. Right-click a cell to view it in **Cell inspector**. **Clear all properties** removes every stored flag on the inspected cell. |
| **Entities** | Search the project library by name or filter by kind. Pick a thumbnail and click the map to place it. Use **Move** or **Remove** for existing instances. |

#### Inspect a map cell

Choose a layer, then press **I** or click the magnifying glass beside **Select** on the top toolbar. The layer stays highlighted. Point at a cell and read its coordinates and details on the right. You can move across the map with no brush preview and no risk of stamping a group, changing a collision cell or placing an entity.

| Layer | What Inspect shows |
|---|---|
| **Visual** | Base and Scenery thumbnails, tile numbers, transforms, palette slots and priorities. |
| **Env.** | All property flags on the cell, including Solid, with their combined hexadecimal value. |
| **Entities** | The name, thumbnail, type and ID of each placement anchored at the cell. A spawn and a pickup can share an anchor. Empty cells show that no entity is present. |

Click a cell to pin its details while you move the pointer away. Click another cell to change the pin. Click the pinned cell again or right-click on the map to resume live inspection. Switching layers or maps keeps Inspect on and clears the pin.

**Esc**, **I** or the magnifying glass returns to the brush. Inspect clears the selected instance and cancels any pending move, duplicate or paste. In **Env.**, the last pinned cell remains available in **Cell inspector** when you return to editing. Inspection leaves the project and undo history unchanged.

#### Select a region

Toggle **Select** with the dashed square beside **Grid** or press **Shift+M**. The layer stays highlighted. Click a cell or drag a box. Hold **Shift** to add cells. Check the selection summary before you edit.

- **Visual** selects visible artwork on **Base tiles** or **Scenery**. Selection and painting remember separate artwork targets.
- **Env.** selects properties and counts solid cells. Moving collision alone leaves the art in place.
- **Entities** counts placements whose anchor cells are inside the box. A sprite edge crossing the box does not include that placement.

The active layer stays checked under **Affected layers**. Add another layer there to move both together. Switching layers or maps keeps Select active and resets its targets to the new layer. **Esc** cancels a drag or pending paste first, then clears a selection, then exits Select. Right-click to clear, or press **Shift+M** to return directly to the brush.

In **Env.**, expand **Brush settings** for a continuous cell stroke, a box, a line or a connected fill. Release the mouse over the map to commit a box or line. Fill follows adjacent cells with the same Solid state. Painting skips occupied entity cells. Use **Overlay opacity** to adjust the red hatch.

In **Entities**, scroll over the thumbnails to browse. Hold **Shift** while scrolling to move the inspector instead. Right-click a map cell to select a placement, then right-click again to cycle through overlaps. Press **M** and click a destination to move the instance. **Duplicate** creates another pickup with a new ID when you click an empty destination. Press **Delete** or **Backspace** to remove the selected placement. **Placement settings** controls previews, names and hitboxes. Placement snaps to the 8 × 8 pixel grid.

For both placements and selections, edit **X** or **Y** and press **Enter** to move to a zero-based column or row. Press **Esc** to cancel a field or pending destination.

In **Select**, the dashed outline marks the selection. Drag it or use the arrow keys to move. **Ctrl+A** selects all, **Ctrl+C** copies and **Ctrl+X** cuts. With only artwork enabled, copy one or more tiles, select a destination in the same layer and press **Ctrl+V** or click **Paste**. The copied shape replaces visible artwork starting at the top-left corner of the destination selection. Click a cell inside the copied block without dragging to start an overlapping paste there. The clipboard keeps the original tiles even where the two areas overlap. To preview placement first, press **Ctrl+V** before selecting a destination, then click to place. For multi-layer selections, **Ctrl+V** prepares a paste and **Ctrl+D** prepares a duplicate. Click the new top-left cell to commit. **Delete** removes the affected data. **Clear** drops the selection. Use **Command** instead of **Ctrl** on macOS. Paste requires the same affected layers and artwork target used for the copy. Hover over a disabled **Paste** to check which targets to restore. The clipboard belongs to this map. Undo a cut to recover the source without pasting.

Choose **Tiles in place** to change each selected tile's orientation. Choose **Region** to flip or rotate the positions of all affected cells around the selection's top-left bounds. Sprites retain their orientation. Moves preserve instance IDs. Copies create new IDs. Drag from any selected cell, including onto another cell inside the selection. The move replaces visible destination artwork on the chosen layer and clears only the part of the source left behind. Undo restores both areas. Duplicates and multi-layer pastes stop at occupied artwork. Conflicting placements, a second spawn and out-of-bounds destinations also block the operation. Priority filters protect hidden artwork. The Visibility checkboxes do not choose which layers to edit.

For one cell, **Tile attributes** highlights the current **Palette** and **Priority** values. Choose **0** or **1** to stage a change. The row label shows the original value until you click **Apply attributes**. Choose the original value again to cancel that row’s change. Apply before selecting a different cell or switching between **Base tiles** and **Scenery**.

For multiple cells, each row starts on **Keep**. A **mixed** label means the selection contains both values. Leave **Palette** on **Keep** and choose **Priority → 1**, for example, to raise all selected tiles without changing any palette assignments. Click **Apply attributes** to commit the edit.

Expand **Visibility** at the bottom of the sidebar. SMS Engine remembers whether the section is open. Under **Priority art**, choose **All**, **P0**, **P1**, or **None** to filter artwork by priority. Both priorities are visible by default. The separate **Priority** overlay marks high-priority artwork. The sprite preview still uses the full composed background for sprite occlusion.

The overlays show solid cells with red hatching and borders, the spawn with a green pin, pickups with golden diamonds, priority with purple corners, and palettes with blue or orange corners. Enable **Entities** to locate pickups that the hardware hides. Visibility changes only the editor display.

Placing a spawn moves the previous spawn. A spawn and a pickup can share a cell. A cell can hold one pickup. To put an entity on a solid cell, first clear Solid in the Environment tool. Changing the artwork leaves collision and entities in place.

On the SMS, the builder flattens the Visual layer's base tiles and optional scenery into one Mode 4 background. Scenery color index zero reveals the base tile. The result has one palette bank and one priority bit. If one palette cannot represent both artwork components, choose compatible colors and rebuild.

For earlier maps, [separate the layers and assign actor definitions](../rom-development/project-format-migration.md#separate-map-layers) before opening the project. Use ordinary background priority to choose where a pickup appears. [Go ROM asset formats](../rom-development/20-go-rom-contract.md#sms-operations-and-assets)

### Place obstacles and pickups

A **Solid** cell blocks movement. A **Player Spawn** sets the starting position. A **Pickup** references a reusable definition with artwork, a hitbox, and a collection effect. The example removes each collected pickup from the scene, plays a chime, and updates the relevant counter. Solid is the environmental property implemented by Pickup Room. Other supported property bits can be stored and inspected for future gameplay code.

### Create sprites and entities

Try [Keep the astronaut’s boots planted](red-suns/04-sprites-and-animations.md) for a guided example of creating poses from tile groups, aligning them and timing a walk in both directions.

In **Sprites**, **Animations**, and **Entities**, use **Ctrl+wheel** (**Command+wheel** on macOS) over the canvas to zoom in or out from **1× to 8×**. The wheel scrolls vertically and **Shift+wheel** scrolls horizontally. Pan with the middle button or hold **Space** and drag with the left button, even over a part. Release the mouse to stop. An axis that fits stays centered. **Grid** toggles the guides for Sprites and Animations together. The two modes keep separate zoom and pan positions. Entities keeps its own view settings.

In the Sprites tab, use the left rail to choose **Sprites** or **Animations**. Select poses in the bottom browser or choose a sequence in the **Animations** panel on the right. Scroll through cards or drag the center handle above them to show more rows. The browser’s Copy, Rename and Delete actions require a visible card. The top animation toolbar acts on the sequence named above the preview. Click a right-hand section title to open or close it. Scroll outside the thumbnails to reach other sections.

Opening a second sprite shows the same tab strip as the Tiles editor. Select a tab to return to its Fit or Edit view, zoom and pan. Scroll over the strip or use the arrows when more tabs are open than fit. A dot marks changes to that sprite. Click **×** on hover to close the tab and keep the edits in memory. Select its card to reopen it. Opening another project resets the tabs.

**Save sprite** is the disk just left of **+** in **Project sprites**. Hover to check the active name, even when a filter hides its card. The button saves that sprite’s name and parts to the current project. Other sprites, deletions, animations, tile edits and other project changes stay pending. For example, edit two sprites and save the second. Its dot clears, the first keeps its dot, and discarding the remaining changes keeps the second sprite on disk. Undo and Redo still follow edit order across sprites.

If the pose depends on a new or changed tile, the status bar identifies the slot. Save the whole project with **Save** or **Ctrl+S** to include its artwork, or return the tile to its saved state before retrying **Save sprite**.

Use **Find sprite** or **Find animation** to search any part of a name, regardless of case. The canvas keeps the current asset until you click another card. **Selection filtered** means the active card is hidden. **No matching sprites** means every card is hidden, while **No sprites yet** means you need to create the first pose.

Press **Enter** to keep the filter and leave the field. Press **Esc** with the field focused to clear it and reveal the selected card. Search adds no project history. Leave the field before using Undo or Redo.

To make a variant, select a tile and click **Create** for one 8 × 8 part at (0, 0), or select an existing card and click **Copy**. The copy has its own ID and part positions. Its parts still use the same tile artwork. **Create** and **Copy** clear the sprite search and show the new card.

**Rename** selects the sprite name. Use **Ctrl+C** to copy the selection and **Ctrl+V** or **Shift+Insert** to paste one line. A paste that would exceed 96 characters leaves the selection intact. **Enter** on a blank name keeps the field open for correction. A confirmed rename clears the filter if it would hide the renamed sprite.

**Delete sprite** checks animation frames and entities first. If blocked, read the ID in the status bar or open **Log** for the full message. After a successful deletion, the next matching card becomes active, or the previous one if you removed the last in the list. Removing the only match clears the filter. **Undo** restores the deleted pose.

Returning from another tab reveals the selected card unless the search excludes it. A pending name or frame duration stays in the field, not in the saved project. Press **Enter** to apply it or **Esc** to cancel before using the other mode. Switching between Sprites and Animations preserves each canvas position and zoom. Both use the same Undo and Redo history, so you can undo a frame change from Sprites and then undo the preceding pose edit.

To save a new frame with a different duration, enter the duration, press **Enter**, then press **Ctrl+S**. While you are typing the duration, **Ctrl+S** skips the save. Clicking **Save** instead, or saving from another tab, writes the new frame with its last confirmed duration. Return to Sprites to finish the draft. A search is different: **Ctrl+S** saves without clearing your filter.

If a save fails, check folder access and try again. The previous file stays intact and the confirmed edits remain unsaved. After a successful save, repeating **Save** without another edit does not rewrite the file.

For example, move a part, then append a frame. **Undo** (Ctrl+Z) removes the frame first and then reverses the move. **Redo** (Ctrl+Shift+Z or Ctrl+Y) restores the move first. The open timeline scrolls to a restored frame when needed. Neither command changes modes. Leave the search field or confirm or cancel an unfinished edit before using history. A new edit after Undo replaces the old Redo path; confirming an unchanged name or duration does not.

A drag is a preview until you release the button. **Esc** or switching to another window cancels the preview and keeps Redo available. If you save during a drag, only earlier committed changes reach disk. Release to finish the move, then save again to keep it. Undoing back to the saved version clears the unsaved indicator if nothing else has changed.

When the right panel is too short, scroll over a heading or the panel margin. The outer scrollbar moves all sections together. A thumbnail grid has its own scrollbar. In Animations the timeline stays below the canvas, and its wheel scrolls through the sequence. Playback updates the selected block, preview and inspector together.

1. In **Sprites**, choose a source on the right:
   - **Groups** lists [named tile rectangles](smstile.md#fill-group-and-frame-a-drawing) from every tile set, including **Pose only** groups hidden in Map. Choose a set from **All tile sets**, then use **Find group** to filter by group name. **Esc** in the field clears the query and reveals the selected group. Switching to another set clears a stamp that does not belong to it. Select a thumbnail, then click **+** in **Project sprites** to create a pose without a starter tile. To stamp it on the current sprite, hover over the canvas to check the preview and click. The pointer anchors the bottom-left **cell**, even if it is empty. Fully transparent group cells leave existing parts untouched. **Esc** clears the stamp when no field is focused. After a successful stamp or **+**, the editor switches to **Edit**, selects the added and replaced parts and clears the stamp. Click a thumbnail to stamp again. A rejected placement keeps the stamp ready.
   - **Select parts** (dashed square, **Shift+M**) lets you reorganize placed tiles. Drag a box from empty space to select all the 8 × 8 parts it touches. Hold **Ctrl** (**Command** on macOS) while clicking a part or dragging a box to toggle membership. Drag any selected part to move the set. Click an unselected part to select it alone. **Esc** clears the picked tile or group and any selected parts together. You can immediately drag from empty space to select parts from tiles and stamped groups. A drag, open menu or focused field takes the first **Esc**. With the pointer on the canvas, **Delete** removes the selection in one step if at least one part will remain. Right-click cancels an active drag and never deletes a part.
   - **Tiles** selects one 8 × 8 pattern. Choose a tile set from the list to see its project tiles. If the current pattern is not in that set, the first tile becomes active. Click a thumbnail to change the next placement without replacing an existing part. Click **+** to start a sprite with that pattern or click the canvas to paint it. Above slot 255 the same pixels must exist in slots 0–255. To replace a part, choose a thumbnail and click the matching cell. Its offset and position in the part list stay the same.
   - For **Tiles** and **Groups**, the editor compares each incoming part’s top-left offset with the existing parts. **Snap** rounds the pointer down to the grid cell. With Snap off, aim at the exact pixel. If several parts share that offset, the last one in the list is replaced. A partial overlap adds a part and preserves the others. For example, the Blue gem’s sparkle at (6, −4) stays in place when you replace the gem at (0, 0). Dragging an occupied part moves it. **Select parts** lets you click without painting.
   - In either picker, scroll over the pictures or drag the scrollbar. **Ctrl+wheel** (**Command+wheel** on macOS) zooms the pictures independently of the canvas. The Grid button toggles thumbnail borders. Scroll over an open set list for more options. Choose **All tile sets** to browse across sets. Groups and Tiles remember their set selections separately.
   - **Fit** shows the entire 256 × 256 pixel board. Its center is the fixed game anchor (0, 0). X increases to the right and Y down. Hover over a part to see the offset of its top-left corner in the footer. **Edit** centers the anchor and zooms in. Click inside the overview to visit a distant part. Releasing a tile or part over the overview or its border cancels the drop. Click **Edit** again to return to the origin.
   - Drag one part or enable **Move pose** (four arrows in the top toolbar) to move everything together. For example, line up a character’s feet with the cross in every pose without moving its entity hitbox. **Grid** only changes the guides. **Snap** (magnet) places on the grid and moves in eight-pixel steps. Turn it off to move by one pixel. **Esc** cancels a drag. Each completed move or stamp takes one Undo. Choosing Groups or Tiles returns to individual placement.
   - Every 8 × 8 part you place or move must fit the board. Its top-left offset can be −128 through +120 on either axis. The editor rejects the whole operation rather than trimming a group or moving it to the nearest edge. Older sprites keep their appearance, including existing overhangs. The **Sprite details** header shows the part count. Expand it for pattern cost and read-only colors. Two copies of tile 3 and one of tile 1 using two distinct slots give three parts, two patterns and 64 bytes. Hover a swatch to identify its ink. The upper-right **Game · Map 1** menu follows slot 1. Choosing another palette temporarily previews it in Sprites. Choose **Map 1** or leave Sprites to restore the game colors. Tiles → Sprite uses the tile set’s palette, which may differ. The parts share tile artwork, but changing the source group's layout later does not rearrange them.
   - Check the part count and peak per scanline. The hover estimate includes the current sprite but not other objects in the room. More than eight parts on one line can cause missing pixels. Replacements use existing slots. A stamp fails as a unit for an empty group, more than 64 resulting parts, a part crossing the board edge or artwork without an exact match in slots 0–255 in the displayed orientation. No patterns are allocated automatically.
2. Choose **Animations** on the left. In **Project sprites** at the bottom, pick one pose, Shift-click a range or Ctrl-click individual poses. Click **+** (**Create animation**) beside the list to create a loop with one eight-tick frame per pose in numbered order. Click the adjacent **▾** for templates, other patterns or durations, then choose **Generate**.
   - Drag cards to a block edge or the ruler to insert at the green line. Drop past the last block to append. Drop on a block’s center to change the artwork in the outlined frames while preserving timing, offsets and events. Drag blocks to reorder them and their right edges to resize them. Each sequence has 1–127 frames and up to 65,535 VBlank ticks.
   - Align the poses using **Animation** and **Frame** on the right. **Onion** shows neighboring poses. Press Space to play or pause, scrub on the ruler and check **Loop** before saving.
   - Close the timeline with **×** beside the zoom buttons. Click a sequence in **Animations** on the right to reopen it. **Copy** creates an independent sequence. Reassign entities before deleting their animation. For direction sets, templates, event markers and hardware warnings, see [Composing animations](animation-workspace.md).
3. In **Entities**, click **+** in **Project entities** and use the pencil to name the pickup. [Choose its graphic, hitbox and reward](#edit-entity-definitions). Create one definition for each combination of appearance and behavior you want to reuse.
4. In **Map**, select the **Entities** tool and choose the new definition. Place several instances on separate cells. Each placement shares the definition and has its own ID and collection state. Save before building.

Use **Sprite preview** to check the initial pose against Palette 1 and background priority. Enable **Entities** to locate instances obscured by the background. The map estimates initial sprite count and peak sprites per scanline. Play the ROM to see timed animation and actual VDP behavior.

Existing maps open with default Player and Gem definitions and keep their placement coordinates. Saving persists the definitions and their references. The Pickup Room sample consumes an `actorlib` asset. Other games can keep their existing code or opt into the asset and use their own runtime logic to handle its supported records.

#### Edit entity definitions

Open **Entities** to change a player or pickup everywhere it appears. To move a single instance, use [Map → Entities](#work-with-map-layers).

In [Bring both supplies back to the rocket](red-suns/05-entities.md), set the astronaut’s hitbox, place the same two pickups on three planets and follow the oxygen cylinder from a saved placement to the cargo display.

![The Astronaut definition with its Walk animation paused, a gold collision box and the Hitbox tool selected.](../reviews/entities/project-entities/images/implemented/hitbox-848.png)

1. Click a **Project entities** card or **+** to create a pickup. Use **Find entity** to narrow the cards by name. **Esc** clears the search. A second open definition reveals tabs above the canvas. Each keeps its own zoom and pan. Hover a tab and click **×** to close the view. Click the card again to resume editing.
2. In **Definition**, choose **Player** or **Pickup**. Click **Graphic** and type part of a sprite or animation name. Use the wheel or **↑** and **↓** to browse. Click a thumbnail or press **Enter** to select. **Esc** cancels. Choose **No graphic** to clear the artwork.
3. In **Preview**, use the top arrows to compare poses or press **Play** and **Pause**. The frame number and duration in ticks appear above the canvas. Change the timing in **Animations**. The cross marks the origin. Use the target icon to center it.
4. Click **Hitbox** to freeze the current pose. Drag the gold outline to move the collision box, or drag its lower-right handle to resize it. Release over the canvas to commit one undoable change. Press **Esc** during a drag to cancel. For precise edits, type a number and press **Enter**. **X** and **Y** measure pixels from the origin (−128 to 127). **Width** and **Height** accept 1 to 255 pixels.
5. For a pickup, set **Effect** to **Score** or **Coin** and enter a **Value** from 0 to 65535. The game decides what to do with that reward.

Expand **Used in maps** to see every placement, including unsaved changes. Each pair gives the **column and row in map cells**. While any map uses the definition, its kind and the delete action are locked. Use the overlapping squares to duplicate it with a new ID and no placements. Renaming keeps the original ID.

A dot marks unsaved changes. The disk above the cards saves only the selected definition. If that would conflict with saved maps or requires unsaved artwork, the editor offers to save the whole project. Press **Esc** to cancel or **Enter** to save everything. Use **Save** at the top or **Ctrl+S** for the whole project, including deletions.

### Put a tree in front of the player

Paint the tree with **Visual**. Enable **Priority** for the parts of the tree that cover the player. The SMS hides overlapping sprite pixels wherever a high-priority tile has a nonzero color index. Its color-zero pixels leave the sprites visible. Use **Env.** to decide where the player can walk. Solidity and priority are separate.

Try the four trees in [Pickup Room](../../romkit/examples/gopickuproom). Turn on **Entities**, **Collision**, and **Priority** to inspect the example, then select **Save**, open **Emulator**, and choose **Build & Play**. Approach each tree from below. Use the open center aisle to reach the lower pair. Map coordinates below are zero-based.

| Tree | How to check it |
|---|---|
| A, upper left | Walk up into the trunk at row 8, column 6. Listen for the hidden coin's chime, step out, and return to verify it stays collected. |
| B, upper right | Walk up into the pale trunk at row 8, column 22. The coin and player appear in front of the tree. |
| C, lower left | Walk up toward the trunk at row 19, column 6. It blocks movement. Repaint that trunk scenery tile with **Priority** off and rebuild to verify it stays solid. |
| D, lower right | Walk up into the trunk at row 19, column 22, then right to column 23. A sliver of the left coin shows through the edge of the priority trunk. The right coin draws in front. Both play the chime when collected. |

The player starts at row 11, column 10. Move right to collect the two blue gems at columns 11 and 12, which award 100 score each. At column 13, move up to collect the spinning coin. It advances every eight VBlank ticks and increments the coin counter. Score is shown at the bottom left and coins at the bottom right.

Pickup Room uses hardware sprites with up to 64 slots and eight sprites per scanline. Excess pickups remain collectible if no slot fits their composition. Map placement uses tile cells, and sprite parts and hitboxes use pixel offsets. [Pickup Room source](../../romkit/examples/gopickuproom/cmd/main.go)

### Make a coin turn in place

Start with a [fresh copy of Pickup Room](../../romkit/examples/gopickuproom/README.md#run-the-example). Older copies keep their original playback code.

1. In **Sprites → Tiles**, select pattern 1 and click **+** in **Project sprites**. Click **Copy**. With **Snap** on, pick pattern 190 and click the same cell on the copy. Hover over each pose to check that its part starts at (0, 0). If you see two parts, undo the placement and aim at the cell just below and right of the center cross.
2. Switch to **Animations**. Search for **New sprite** in **Project sprites**, click the face and Shift-click the edge. Check the numbered order and click **+**. Set **Frame → Duration** to 3 on the face and 9 on the edge. Leave **Loop** on. Press Space to preview and pause. The bottom of the coin should stay still.
3. In **Entities**, select **Spinning Coin** and choose the new animation under **Graphic**. Its placement at row 10, column 13 now uses the turn. In **Map → Entities**, remove the coin at row 19, column 22 and place **Spinning Coin** there. Leave the tree artwork in place.
4. Click the top **Save** to keep all these edits. Reopen the project and check the first pose in Map. Choose **Emulator → Build & Play** to see both coins turning. Walk right three cells and up one for the first coin. Approach tree D from below for the second. Watch the counter even when the trunk covers most of the coin.

## Project configuration

Copy the [screen-fill sample](../../romkit/examples/gofill) to a new directory and edit `cmd/main.go`. A version 3 manifest lists project-relative `.go` files in one `package main` with one parameterless `func main()`. Import `github.com/marciodojr/mastersystem-design/romkit/sms` for the kit's hardware operations. The builder generates the reset entry, initializes work RAM, and halts when `main` returns. See the [Go source subset](../rom-development/20-go-rom-contract.md#accepted-language) for supported types, statements, and operations.

A project stores the editable `tiles`, `palettes`, `sound`, and effect-name bindings in `smsengine.json`. Its `assets` array names generated outputs such as `{"name":"LevelTiles","type":"tiles","path":"build/assets/tiles.bin"}`. Use unique Go identifiers for the names. **Save** updates the configuration and **Build** encodes the saved assets. The types `tiles`, `palette`, and `psg` match the [editor export formats](../rom-development/14-kit-tooling-and-asset-contracts.md#asset-interfaces). Each name becomes a typed constant that you pass to the matching SMS operation. [Editor support for asset names](#resolve-manifest-assets-in-your-editor)

New projects start with **Default Tile Set**. Saved projects require a `tiles.catalog` object with set names, set IDs, and a tile ID and set ID for each pattern slot. The shared palette and pattern array still determine the encoded ROM assets. Map base and scenery cells store stable tile IDs. The workspace and ROM builder resolve those IDs against the current catalog, so reordering patterns preserves existing artwork.

In **Tiles**, search **Project tile sets** by name and open a sheet. In **Map**, use **All tiles** to filter by set. Changing the filter preserves existing map cells.

In Tiles, choose **Set → Remove tile set**. Confirm with **Enter** or cancel with **Esc**. Check dependencies before removing the collection. To clear part of a drawing, select it on the sheet and press **Delete**. For allocation and cleanup, [review hardware patterns](smstile.md#review-hardware-patterns).

For a PSG entry named `Chime`, add `"effects": {"Chime": "Pickup"}` to bind it to the editable effect named `Pickup` in `sound`. The [pickup project configuration](../../romkit/examples/gopickup/smsengine.json) shows the tile, palette, and two effect bindings together.

The builder fills unused bytes with `$FF` and writes the export SMS header and checksum. The program and its assets must fit before the reserved header at `$7FF0`.

## Resolve manifest assets in your editor

The Go examples with assets include `manifest_assets.go`. It declares the names from `smsengine.json` as typed Go constants, so Go tools can resolve names such as `GemTiles` and `Chime`. Enable the `smsrom` build tag in your editor to include the sample and its declarations. For VS Code with the Go extension, add this to your workspace settings. [gopls build flags](https://go.dev/gopls/settings#buildFlags)

```json
{
  "gopls": {
    "buildFlags": ["-tags=smsrom"]
  }
}
```

For a new version 3 project, or when changing asset names, types, or order, regenerate the file beside your Go source. For example, from the repository root, run:

```sh
go run ./cmd/smsengine-cli project declarations romkit/examples/gopickup/smsengine.json > romkit/examples/gopickup/cmd/manifest_assets.go
```

Keep the generated file out of the manifest's `sources` list. The ROM compiler already declares the asset names internally and binds them to the ROM data. The declaration command reads only the manifest, so it works before you export the assets.
