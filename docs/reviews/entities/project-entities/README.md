# Entities workspace proposal

**Design review before [Lesson 5](../../../roadmaps/v1.24.0.md#159-entities).** Give reusable definitions the same home as sprites and maps. Pick the astronaut from a card, compare his two strides over one hitbox and see which planets use him. Keep placement and movement of individual instances in [Map → Entities](../../../guides/smsengine-workspace.md#work-with-map-layers).

**[Open the clickable comparison](preview.html)** in a local browser. The page works offline. Choose **Current** for a capture of the existing editor or **Proposal** for the interactive design. Both sizes use the actual workspace header. Save actions change only the sample in memory. Reset restores the current sample. Switching samples starts fresh.

![Proposed 1160 × 820 workspace. The Astronaut tab is open above the canvas. Definition, Hitbox and Used in maps appear at right, with three Project entities cards below.](images/pilot-1160.png)

[Current 1160 × 820](images/before-1160.png) · [Current 848 × 620](images/before-848.png) · [Pickup at 1160 × 820](images/food-1160.png) · [Empty project](images/empty-1160.png)

## Try the design

1. **Check both strides.** Choose **Astronaut**. Step forward with the rightmost toolbar icon. The boots spread apart while the gold 8 × 8 box stays in place. Play and pause **Walk**. Hover the canvas to read pixel coordinates relative to the white cross. A normal drag in **Preview** leaves the box alone.
2. **Adjust the box.** Choose **Hitbox** on the left. The animation pauses on the current frame. Drag the box one drawing pixel right. **X** changes from 0 to 1. Drag the lower-right handle to resize. Press **Esc** mid-drag to cancel, or release and use **Undo**. A drag makes one edit. Entering a number and pressing **Enter** gives the same precision at any zoom.
3. **Compare the supplies.** Select **Food**. Its graphic is **Ration** and its effect is **Score**, value **1**. **Oxygen** uses **Cylinder** and **Coin**, value **1**. The [game rules](../../../games/red-suns/game-design.md#where-the-game-rules-live) give those two effects their meaning. Player definitions have no Pickup section.
4. **Find every use.** Expand **Used in maps** on Food. Check Cinder (8, 9), Shoal (27, 18) and Shard (27, 8). These are map cells in **column, row** order. The hitbox above uses pixels. To try a different Kind, duplicate Food. The copy has its own ID and no placements.
5. **Check save scope.** Change Food’s value and the astronaut’s X. Close the astronaut tab and open it again from the card. Both edits remain. Click the disk above the cards. Only the astronaut’s dot clears. The top disk or **Ctrl+S** saves the sample project together.
6. **Try the first visit.** Choose **Start from Lesson 4**. Click **+**, use the pencil to rename the new pickup **Astronaut**, select **Player** and open **Graphic**. Search for `Walk` and choose **Animation · Walk**. Keep (0, 0) and 8 × 8. The first definition uses the entire canvas height until another tab opens.

The sample combines [Lesson 4 artwork](../../../../romkit/examples/redsuns/checkpoints/04-sprites-and-animations.json), the [Cinder definitions](../../../../romkit/examples/redsuns/cinder/smsengine.json) and [planned locations](../../../games/red-suns/game-design.md#three-planet-maps) on all three planets. The actual checkpoint still contains no entities.

## What changes

The [current editor](../../../../internal/smsengine/gui/editor/entities/editor.go) uses a 174 px list of names, four text buttons at its foot and a stack of property controls. **Hitbox 8×8** hides the offsets until the reader opens an unlabeled four-number input. The animation runs continuously. An attempt to delete a placed definition or change its kind reports the first blocking placement.

| Region | Proposed behavior |
|---|---|
| Left rail | Keep the 88 px rail and labeled icons from [Sprites](../../sprites/139-sprites-tab/implemented/edit-1160.png). **Preview** is safe for inspecting the canvas. **Hitbox** enables direct manipulation. Player and Pickup are properties of a definition, so changing modes cannot change the kind. |
| Top toolbar | Use `ui.IconOnly` with hover hints for Undo, Redo, Grid, Center on origin, Previous frame, Play or Pause, and Next frame. Keep the transport disabled for stills, missing graphics and Hitbox mode. Frame controls preview an existing animation. Timing stays in Animations. |
| Center | Use [document tabs](../../../../internal/frontend/ui/document_tabs.go) keyed by definition ID. A card opens or focuses a view. Close hides the view and keeps edits. Hide the strip for one view. Keep zoom and pan per definition. Show the graphic, scale, frame hold and collision bounds. Keep Grid, the origin and the hitbox visually distinct. |
| Right inspector | **Definition** shows a stable ID, Kind and a searchable Graphic picker. Include **No graphic**, named sprites and animations with thumbnails. Keep Up, Down, Enter and Esc. **Hitbox** exposes X, Y, Width and Height. **Pickup** shows Effect and Value only when applicable. **Used in maps** lists live references, including unsaved placements, without switching tools. |
| Bottom browser | Mirror [Project maps](../../maps/project-maps/README.md). Provide **Find entity**, a result count, a draggable divider and thumbnails with name, kind and graphic. Use icon-only Save entity, New, Duplicate, Rename and Delete. Filtering leaves open tabs intact. Copying a definition never copies its instances. |

### Compact layout

![At 848 × 620 Hitbox pauses Walk, adds a corner handle and shows all four numeric fields.](images/box-848.png)

![At 848 × 620 Food has Score selected, Value 1 and a collapsed Used in maps section with three placements.](images/food-848.png)

The proposal keeps the left rail and the initial 108 px browser height at both sizes. The inspector narrows from 380 to 294 px. Six cards per row become four. The preview drawing area with tabs goes from 620 × 396 to 394 × 196 px. More tabs reveal navigation arrows. A long name truncates with its full name on hover.

At 848 × 620 the Pickup controls share one row. **Used in maps** starts closed with the count visible. Opening it scrolls the inspector independently. The [graphic picker](images/picker-848.png) has its own search and scroll region. Preserve explicit section choices on resize. Keep clipped controls out of hit testing.

## Boundaries for implementation

- **Views.** Reuse `ui.LayoutArtworkRows`, [actor cards](../../../../internal/smsengine/gui/editor/actor_browser.go), [sprite tab behavior](../../../../internal/smsengine/gui/editor/sprite_tabs.go) and [inspector expansions](../../../../internal/smsengine/gui/editor/actorview/inspector.go). [actorLayout](../../../../internal/smsengine/gui/editor/actors.go) currently takes a separate list path for Entities. [State](../../../../internal/smsengine/gui/editor/actorview/state.go) has only two browser and inspector slots. Allocate dedicated entity state before routing the third view through shared layout. The browser must read definitions even if the last Sprites mode was Animations.
- **Operations.** Keep regions and bindings in the [Entities manifest](../../../../internal/smsengine/gui/editor/entities/ui/workspace.yaml). Reuse [library actions](../../../../internal/smsengine/gui/editor/actorview/ui/library.yaml) and the existing graphic selection by ID. Route numeric input and drag completion to the same proposed `entity.set_hitbox` operation in Entities. Use the [editor operation pattern](../../../milestones/110-editor-operations.md). A view change, search, tab switch, preview tick or camera motion must leave the project, history and exported bytes unchanged.
- **Drafts and history.** Freeze the displayed pose on entering Hitbox. Capture the original rectangle once, preview whole-pixel changes and commit on release. Escape, focus loss or a workspace switch cancels a pending edit. Validate X and Y from −128 to 127, dimensions from 1 to 255 and Value from 0 to 65535 against the [actor contract](../../../../internal/romkit/actor/library.go). A rejected edit keeps the original data. Text focus and open menus consume their own keys. Both kinds of edit use the existing Entities history.
- **References.** The workspace owns the cross-room lookup. Report all uses and disable Delete and Kind with a reason while any placement refers to the ID. Recheck with `prepareEntityChange` at commit. Its success path clears stale room history, so drawing a lock must use a separate read-only query. A change to the graphic, hitbox or reward applies to every use. Placement IDs and coordinates remain intact.
- **Saving.** Model Save entity on [SaveSprite](../../../../internal/smsengine/gui/editor/project/sprite.go). Merge the selected ID into the persisted manifest and validate the result, including saved placements and the full graphic dependency chain. When unsaved maps, animations, sprites, patterns or palettes are needed, explain the dependency and offer a whole-project save. Escape cancels. Persist deletions with the project. Keep storage display-free and preserve the actor format, build outputs and runtime rules.

## Verification and decision

Captured the existing Linux editor at `dc0eeddc` under Xvfb with X11 EGL and software rendering using a private copy of Cinder. Checked the HTML prototype in Chrome at both sizes. Exercised playback, preview safety, a canceled drag, moving and resizing, numeric rejection, undo and redo, the picker, filtered cards, tab overflow, the two save scopes, copying a locked pickup, deletion and creating a player from an empty library. Also checked pointer coordinates after scaling the page to a 680 px browser window.

The display-free interaction, actor and editor project tests passed. Focused desktop tests for actor controls, pan and zoom, graphic selection, animated pickup, placement, sprite tabs, browser routing and text focus passed under Xvfb. These establish the existing behavior. The mockup has no file access or running map editor.

**Review decision.** The recommended layout separates safe Preview from direct Hitbox editing and keeps the map list read-only. After layout approval, compare the running editor with both sizes, test empty and crowded projects, and verify canceled drags, hidden controls, independent saves, dependency rejection and undo across multiple rooms. Check the same artwork and placements after reopening. Record Lesson 5 against the approved running editor.
