# Project entities

The [Entities workspace](../../../guides/smsengine-workspace.md#edit-entity-definitions) now opens reusable definitions from cards and tabs. Compare the astronaut’s strides in **Preview**, pause on either frame with **Hitbox** and check every planet that uses the definition. Move individual instances in [Map → Entities](../../../guides/smsengine-workspace.md#work-with-map-layers).

![The running editor at 1160 × 820 with Astronaut, Food and Oxygen open. The astronaut uses Walk, and the inspector lists Cinder, Shoal and Shard.](images/implemented/player-1160.png)

## Desktop comparison

| Window | Before | Approved preview | Running editor |
|---|---|---|---|
| 1160 × 820 | [Definition list](images/before-1160.png) | [Player](images/pilot-1160.png) | [Astronaut](images/implemented/player-1160.png) · [Empty project](images/implemented/empty-1160.png) |
| 848 × 620 | [Definition list](images/before-848.png) | [Hitbox](images/box-848.png) · [Pickup](images/food-848.png) | [Hitbox](images/implemented/hitbox-848.png) · [Pickup](images/implemented/food-848.png) · [Graphic search](images/implemented/graphic-848.png) · [All placements](images/implemented/uses-848.png) |

![In the running compact editor, the gold hitbox surrounds the astronaut’s boots. The lower-right handle resizes it.](images/implemented/hitbox-848.png)

The desktop captures use the Linux editor under Xvfb with X11 EGL and software rendering. The empty project uses a copy of the [Lesson 4 checkpoint](../../../../romkit/examples/redsuns/checkpoints/04-sprites-and-animations.json). The populated copy adds the definitions and planned placements described below. The checkpoint itself is unchanged.

Checked first creation, switching cards and tabs, filtering for both Walk animations, moving the box two pixels left, saving that definition and revealing all three Food placements in the compact inspector. The desktop uses the shared canvas scrollbars and shows the close button on tab hover. The target button centers the origin. Newly opened graphics start framed on the first pose.

[Editor tests](../../../../internal/smsengine/gui/editor/entity_workspace_test.go) cover both sizes, hidden controls, playback, canceled and committed drags, numeric limits, tab overflow, undo across rooms, the save prompt and reopening. [Storage tests](../../../../internal/smsengine/gui/editor/project/entity_test.go) check insertion order, independent saves, saved placement conflicts and dependencies on animations, sprites, patterns and the sprite palette.

## Original proposal

**[Open the clickable comparison](preview.html)** locally to try the approved design offline. **Current** shows the editor before the redesign. **Proposal** runs the interactive mockup. Save actions affect the sample in memory. Reset restores that sample. Switching samples starts fresh.

### Try the design

1. **Check both strides.** Choose **Astronaut**. Step forward with the rightmost toolbar icon. The boots spread apart while the gold 8 × 8 box stays in place. Play and pause **Walk**. Hover the canvas to read pixel coordinates relative to the white cross. A normal drag in **Preview** leaves the box alone.
2. **Adjust the box.** Choose **Hitbox** on the left. The animation pauses on the current frame. Drag the box one drawing pixel right. **X** changes from 0 to 1. Drag the lower-right handle to resize. Press **Esc** mid-drag to cancel, or release and use **Undo**. A drag makes one edit. Entering a number and pressing **Enter** gives the same precision at any zoom.
3. **Compare the supplies.** Select **Food**. Its graphic is **Ration** and its effect is **Score**, value **1**. **Oxygen** uses **Cylinder** and **Coin**, value **1**. The [game rules](../../../games/red-suns/game-design.md#where-the-game-rules-live) give those two effects their meaning. Player definitions have no Pickup section.
4. **Find every use.** Expand **Used in maps** on Food. Check Cinder (8, 9), Shoal (27, 18) and Shard (27, 8). These are map cells in **column, row** order. The hitbox above uses pixels. To try a different Kind, duplicate Food. The copy has its own ID and no placements.
5. **Check save scope.** Change Food’s value and the astronaut’s X. Close the astronaut tab and open it again from the card. Both edits remain. Click the disk above the cards. Only the astronaut’s dot clears. The top disk or **Ctrl+S** saves the sample project together.
6. **Try the first visit.** Choose **Start from Lesson 4**. Click **+**, use the pencil to rename the new pickup **Astronaut**, select **Player** and open **Graphic**. Search for `Walk` and choose **Animation · Walk**. Keep (0, 0) and 8 × 8. The first definition uses the entire canvas height until another tab opens.

The sample combines [Lesson 4 artwork](../../../../romkit/examples/redsuns/checkpoints/04-sprites-and-animations.json), the [Cinder definitions](../../../../romkit/examples/redsuns/complete-game/smsengine.json) and [planned locations](../../../games/red-suns/game-design.md#three-planet-maps) on all three planets. The actual checkpoint still contains no entities.

### Design rationale

The [previous editor](images/before-1160.png) used a 174 px list of names with four text buttons. **Hitbox 8×8** hid offsets in an unlabeled four-number input. Animation ran continuously. Readers had to try deleting a definition or changing its kind to discover the first blocking placement.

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

### Implementation notes

- **Views.** Reuse `ui.LayoutArtworkRows`, [actor cards](../../../../internal/smsengine/gui/editor/actor_browser.go), [sprite tab behavior](../../../../internal/smsengine/gui/editor/sprite_tabs.go) and [inspector expansions](../../../../internal/smsengine/gui/editor/actorview/inspector.go). [actorLayout](../../../../internal/smsengine/gui/editor/actors.go) uses the dedicated browser and inspector slots in [State](../../../../internal/smsengine/gui/editor/actorview/state.go). The browser must read definitions even if the last Sprites mode was Animations.
- **Operations.** Keep regions and bindings in the [Entities manifest](../../../../internal/smsengine/gui/editor/entities/ui/workspace.yaml). Reuse [library actions](../../../../internal/smsengine/gui/editor/actorview/ui/library.yaml) and the existing graphic selection by ID. Route numeric input and drag completion to the same [SetHitbox operation](../../../../internal/smsengine/gui/editor/entities/editor.go). Use the [editor operation pattern](../../../milestones/110-editor-operations.md). A view change, search, tab switch, preview tick or camera motion must leave the project, history and exported bytes unchanged.
- **Drafts and history.** Freeze the displayed pose on entering Hitbox. Capture the original rectangle once, preview whole-pixel changes and commit on release. Escape, focus loss or a workspace switch cancels a pending edit. Validate X and Y from −128 to 127, dimensions from 1 to 255 and Value from 0 to 65535 against the [actor contract](../../../../internal/romkit/actor/library.go). A rejected edit keeps the original data. Text focus and open menus consume their own keys. Both kinds of edit use the existing Entities history.
- **References.** The workspace owns the cross-room lookup. Report all uses and disable Delete and Kind with a reason while any placement refers to the ID. Recheck with `prepareEntityChange` at commit. Its success path clears stale room history, so drawing a lock must use a separate read-only query. A change to the graphic, hitbox or reward applies to every use. Placement IDs and coordinates remain intact.
- **Saving.** Model Save entity on [SaveSprite](../../../../internal/smsengine/gui/editor/project/sprite.go). Merge the selected ID into the persisted manifest and validate the result, including saved placements and the full graphic dependency chain. When unsaved maps, animations, sprites, patterns or palettes are needed, explain the dependency and offer a whole-project save. Escape cancels. Persist deletions with the project. Keep storage display-free and preserve the actor format, build outputs and runtime rules.

### Prototype verification

Captured the existing Linux editor at `dc0eeddc` under Xvfb with X11 EGL and software rendering using a private copy of Cinder. Checked the HTML prototype in Chrome at both sizes. Exercised playback, preview safety, a canceled drag, moving and resizing, numeric rejection, undo and redo, the picker, filtered cards, tab overflow, the two save scopes, copying a locked pickup, deletion and creating a player from an empty library. Also checked pointer coordinates after scaling the page to a 680 px browser window.

The display-free interaction, actor and editor project tests passed. Focused desktop tests for actor controls, pan and zoom, graphic selection, animated pickup, placement, sprite tabs, browser routing and text focus passed under Xvfb. These establish the existing behavior. The mockup has no file access or running map editor.
