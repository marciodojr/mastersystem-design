# 3. Make a bridge safe to cross

[Course](README.md) · [2. Tiles](02-tiles.md) · [Map controls](../smsengine-workspace.md#work-with-map-layers) · [Finished checkpoint](#recover-the-finished-maps)

Two gold bridges span the water on Shoal. From the south bank they look identical. What happens if you leave one square of water solid under the planks? You can step onto the bridge, but you’ll stop halfway across.

| Cinder · find the gap | Shoal · cross both bridges | Shard · change lanes |
|---|---|---|
| ![Lava surrounds a dark island with four glowing calderas and a broken basalt ridge.](images/03-maps/cinder.png) | ![Two gold bridges join sandy islands among palms and blue waves.](images/03-maps/shoal.png) | ![Two crystal walls divide a fractured ice shelf above a starry void.](images/03-maps/shard.png) |

*These are the three finished rooms in the [map flight](#fly-your-maps). The white square stands in for the astronaut’s boots. You’ll use it to try the routes before adding any characters.*

A **room** is one screen of your game. In this project each room is a planet. It has 32 columns and 24 rows of 8 × 8 pixel cells. Read **(X,Y)** as **(column,row)**. Start at **(0,0)** in the upper left. Moving right increases X. Moving down increases Y. The last cell is **(31,23)**.

The three buttons on the left show different information at the same coordinates.

| View | At the center of the east bridge, (24,13) |
|---|---|
| **Visual** | Base holds the water. Scenery adds the planks above it. The game combines both drawings into one background. |
| **Env.** | The cell has no **Solid** flag. The game checks this flag before letting the boots move. |
| **Entities** | No one starts here. Leave this layer empty until Lesson 5, when you’ll place the astronaut and supplies. |

## Open a working copy

Use the [course setup](README.md#set-up-your-own-copies) and the terminal from Lesson 2. Close the editor after saving. `art` should point to the original project with **World** and **Crew** and [Crew allocated](02-tiles.md#make-the-poses-available-to-sprites). If you need that starting point, [recover the finished sheets](02-tiles.md#recover-the-finished-sheets) and close the window. To try the bridges immediately, [recover the three maps](#recover-the-finished-maps).

```sh
maps=$(mktemp -d "$course/maps.XXXXXX")
cp -R "$art/cmd" "$art/smsengine.json" "$maps/"
echo "$maps"
```

Keep the printed path. In this lesson, **Save** means the disk in the top bar or **Ctrl+S**. Use Command for Ctrl on macOS. **Save map** is a different disk at the bottom.

## Bring in Terrain

Each planet has a different outline. You’ll draw all three with one new Tile Set, **Terrain**. It uses Dusk and Suit from Lesson 1. The following steps bring in just the artwork from the finished lesson. To [draw all 128 tiles](03-terrain.md#draw-terrain) yourself, go straight to step 3, then use the grids in place of step 4.

1. To use the supplied art, open a separate copy of the finished lesson.

   ```sh
   sourceArt=$(mktemp -d "$course/terrain.XXXXXX")
   cp -R romkit/examples/redsuns/starter/cmd "$sourceArt/"
   cp romkit/examples/redsuns/checkpoints/03-maps.json "$sourceArt/smsengine.json"
   "$course/smsengine" project open --library-dir "$course/library" "$sourceArt"
   ```

2. In **Tiles → Editor**, select **Terrain**. Follow [the publication steps](02-tiles.md#publish-both-sets) for just this set. Check **16 × 8** and **61 groups**, then confirm and close the window. If Terrain is already in your course library, skip publication.
3. Open your own maps project.

   ```sh
   "$course/smsengine" project open --library-dir "$course/library" "$maps"
   ```

4. In **Tiles → Library → Browse**, choose **Terrain** and click **Import set and open in Editor**. Save. Check for lava, palms and ice on the new sheet. The rooms are still yours to build.

## Make the first room

1. Open **Map**. At the bottom, under **Project maps**, hover over the plus until **New map** appears. Click it. Check **Room ID main**.
2. Type `Cinder` in **Display name** and press **Enter**. The new card reads **Cinder** and **main · Primary**. The asterisk marks an unsaved change.
3. Click **Save map** just left of the plus. At **Save the whole project?**, press **Enter**. The first room now belongs to the project. **Esc** would leave it unsaved.

![New map opens the name field. The keys spell Cinder, Enter creates the primary room and Save map offers to save the whole project.](images/03-maps/cinder-map.gif)

*New map assigns the ID. Save map asks for a project save because the room is new. The asterisk disappears.*

The **name** is for you. **Rename map** changes it. The **ID** connects the room to its exported data and stays the same. Start with a fresh Lesson 2 copy if the plus offers `room2` before you’ve made Cinder.

## Stamp the sky

Use this recipe on **each** blank planet. Complete Cinder first. Come back here for Shoal and Shard.

1. Choose **Visual**. On the top toolbar, choose the filled lower plane, **Base**, and the down arrow marked **0**. Hover for the tooltips. Turn on **Grid** if you need cell boundaries.
2. In **Brush**, check **Use tile colors**. Choose **World** in **All tile sets** or leave all sets visible. Type part of a group name in **Find group**, then click its picture. Hover to check the name. Clear the search to see the other groups. The recordings use the unfiltered pictures.
3. With a World group selected, the color control reads **Tile colors · 0 · Dusk**. Later, selecting **Lagoon** from Terrain switches to **1 · Suit**. If you see **Placement**, open the control and choose the first option to follow the tiles again. This affects your next stamp. Repaint any cells you placed with the wrong colors.
4. Move onto the canvas. **The coordinates in the tables give the upper left of the outline.** The pointer sits near the center. For a 3 × 3 group starting at (3,11), point at (4,12). For an 8 × 4 group at (0,0), aim at the grid intersection four cells right and two down. Check all edges before clicking.
5. Left-click once for one stamp. For a run, hold the left button, drag straight along the row or column and release at the last stamp. The brush repeats by its full width or height. Press **Esc** during a bad stroke or **Ctrl+Z** just after it.

**Priority** controls what will cover the astronaut. At 0 the boots can appear in front of the drawing. At 1 the background’s nonzero pixels can hide part of a sprite. Keep 0 throughout, including on Scenery. Movement still depends on **Env.**

| World group on Base | Placement on all three planets |
|---|---|
| **Red suns** | Once at (0,0). Leave the remaining sky black except for the instruments below. |
| **CINDER**, **SHOAL** or **SHARD** | The matching name at (9,1). Use the eight-tile name strip, not the small orbit picture. |
| **Light** and **Hold** | Six Lights across columns 9–14 on row 2. One Hold each at (17,2) and (19,2). |
| **1 LAUNCH** | Once at (22,1). This is the instruction for the map flight. |

## Cut a gap on Cinder

1. Switch to **Terrain**. Follow the [coastline key and Cinder plan](03-terrain.md#read-a-coastline) to fill the lower 20 rows with lava, stamp the dark island over it and add the four glowing calderas. Keep the narrow path below the ridge open.
2. Switch back to **World**. Choose **Ridge** and click (15,5) and (15,10). These are the tops of two separate rocks.
3. Choose **Basalt face**. Stay in column 15 and drag down rows 6–7, then 11–17. Finish with **Ridge base** at (15,8) and (15,18). Leave row 9 open. You should see another way across below the last rock.

![Base is active. Two Ridge clicks, two Basalt face drags and two Ridge base clicks leave a single gap in column 15.](images/03-maps/ridge-art.gif)

*Base keeps the ridge with the ground. Releasing each drag finishes a separate stroke.*

### Park the rocket

Build the same five-cell-wide pad on each planet. On **Base**, work across columns 2–6 using **Terrain**. Get **Ash** and **Hatch** from **World**. Each entry is one cell.

| Cinder and Shard Y | Shoal Y | X = 2 | 3 | 4 | 5 | 6 |
|---|---|---|---|---|---|---|
| 11 | 17 | Mat left | Pad top | Pad top | Pad top | Mat right |
| 12 and 13 | 18 and 19 | Rail left | Ash | Ash | Ash | Rail right |
| 14 | 20 | Pad left | Dock | Hatch | Dock | Pad right |

1. Choose **Scenery**, the filled upper plane beside Base. Pick **World → Rocket**. Its preview should show a window and two fins.
2. On Cinder, center it at **(4,12)**. Click once. The footprint runs from (3,11) through (5,13), leaving the cyan hatch visible immediately below. Press **Ctrl+S**.
3. Press **I** for **Inspect** and hover over a fin. Check the separate Base and Scenery previews and priority 0. Press **Esc** to return to painting. If the rocket covers the hatch, undo the stamp and try again.

![The pointer hovers over Scenery and Rocket. A left click centered on (4,12) adds nine tiles, then Ctrl+S saves the project.](images/03-maps/rocket.gif)

*Scenery adds the whole rocket in one click. Save includes any new tile patterns used by the stamp.*

### Tell the boots where to stop

1. Choose **Env.** on the left. In **Environment brush**, choose the pencil, **Paint**, and check **Solid · paint**. Use **Cell** under **Brush settings** for these strokes. If the red hatching is hidden, expand **Visibility** and enable **Collision**.
2. Use the [Cinder grid](03-terrain.md#cinder) again. Trace the `~` runs row by row, including all of rows 4 and 23. These **219 lava cells** stop the boots at the shoreline. Keep the numbered edges clear.
3. Paint all four **Caldera** rectangles, each four across and two down. Paint the rocket from (3,11) through (5,13), including all four corners. Keep the hatch and side rails clear. You now have **219 lava + 32 caldera + 9 rocket = 260 solid cells**.
4. Deliberately drag straight from **(15,5) to (15,18)**. Save. You now have **274 solid cells**. The red hatching crosses the gap, even though the artwork shows a path.

![Env. shows solid lava, calderas and rocket. Paint and a left drag cover the full ridge, including the opening.](images/03-maps/solid.gif)

*Paint marks all 14 cells Solid. The red line across the opening is the mistake to look for.*

5. With **Env.** still highlighted, press **Shift+M** for **Select**, the dashed square beside Grid. Drag the same 14-cell column. Check **Selection · Environment** and **14 cells · 14 solid**. Under **Affected layers** leave only Environment highlighted.
6. Press **Shift+M** again. Click **Erase** in Environment brush, then left-click **(15,9)**. The red square disappears. The ground remains.
7. Press **I**. Hover over the gap for **None** (`0x0000`), then one cell down for **Solid** (`0x0001`). Press **Esc** and save.

![Shift+M selects only environment data. Erase opens (15,9), then I inspects the gap and the rock below it before saving.](images/03-maps/gap-fix.gif)

*Select counts the barriers. Erase removes one Solid flag. Inspect lets you check both sides without painting.*

**Count the whole room.** In Env., press **Shift+M**, then **Ctrl+A**. Expect **768 cells · 273 solid**. Press **Shift+M** to leave Select. Check (14,9), (15,9), (16,9) and the same three columns on row 19. All six cells should be clear. A correct total alone can hide a misplaced wall.

## Open Shoal beside Cinder

1. Click **New map** under **Project maps**. Check `room2`, type `Shoal` and press **Enter**. With two rooms open you get tabs above the canvas.
2. Click **Save map**, read the prompt and press **Enter** to include the new room and its exports. Click the **Cinder** tab, then **Shoal**. The cards at the bottom list all rooms. The tabs show only open views. Closing a tab leaves its map in the project.
3. Choose **Visual → Base** and repeat the [sky and instruments](#stamp-the-sky) with **SHOAL**.

![New map assigns room2. The keys spell Shoal. Save map and Enter save both rooms, then the Cinder tab restores the finished ridge.](images/03-maps/new-map.gif)

*New map adds a card and a tab. Save map offers a whole-project save. The Cinder tab returns to the first planet.*

### Lay two bridges

1. On **Base**, follow the [Shoal plan](03-terrain.md#shoal). Cover the playfield with **Lagoon**, then shape two islands with **Ochre** and **Surf**. Add the palms, coral and other details. Check that three rows of water separate the islands at both crossings.
2. Build the [landing pad](#park-the-rocket) on rows 17–20. Check the hatch at (4,20). In **Scenery**, center **World → Rocket** at (4,18).
3. Choose **World → Bridge**. Click **(7,13)**, then **(24,13)**. Each bridge spans rows 12–14 and touches sand at both ends. Save. Use **Inspect** at (24,13) to see Lagoon on Base and Bridge on Scenery.
4. In **Env. → Paint**, trace all 305 `~` cells on the plan, including the planks. Paint the nine rocket cells in columns 3–5, rows 17–19. Use **Erase** from (7,12) to (7,14), then from (24,12) to (24,14). Leave both sand banks clear.
5. Count the whole room with **Shift+M**, then **Ctrl+A**. Expect **308 solid** from 305 water cells plus nine for the rocket minus six for the crossings. Press **Shift+M** again and save.

## Thread the crystal walls on Shard

1. Use **New map** again. Check `room3`, type `Shard` and press **Enter**. Save the project. Return to **Visual → Base** and repeat the [sky and instruments](#stamp-the-sky) with **SHARD**. Follow the [Shard plan](03-terrain.md#shard) to stamp a star field, cut two holes in the outline of the ice shelf and add the distant spires. Return to **World** for the walls.
2. Build each vertical section from the table. Place **Crystal tip** at the first row, **Crystal foot** at the last and **Crystal** on every row in between. In the final two-cell section the tip sits directly on the foot.

   | Column | Sections, including both ends | Leave clear |
   |---|---|---|
   | 10 | 5–7, 9–17, 19–22 | Rows 8 and 18 |
   | 21 | 5–9, 11–19, 21–22 | Rows 10 and 20 |

3. Drag **Spur** from (11,14) to (17,14). Leave columns 18–20 open around its end.
4. Build the [landing pad](#park-the-rocket) on rows 11–14. Check the hatch at (4,14). Switch to **Scenery** and center **World → Rocket** at (4,12).
5. In **Env.**, trace all 235 `~` cells, including the holes in the ice. Paint the nine rocket cells, the 32 wall cells and the seven cells of the spur. Leave the fine surface cracks walkable. Count **283 solid**. Leave Select and save.
6. Inspect each opening and its two neighbors on the same row. Check columns 9–11 on rows 8 and 18, then columns 20–22 on rows 10 and 20. All twelve cells should say **None**.

## Reopen and test one bridge

Choose **Save**, close the workspace and reopen the same folder.

```sh
"$course/smsengine" project open --library-dir "$course/library" "$maps"
```

1. Cinder opens first. Click the **Shoal** and **Shard** cards, then the **Shoal** tab. In **Env.**, use **Shift+M**, **Ctrl+A** and **Shift+M** to check the 308 solid cells and return to the brush.
2. Click the magnifying glass, **Inspect**. Start at (6,13) in the water and look for **Solid**. Move down column 7 from row 11 through 15, then repeat in column 24. All ten cells, including both approaches, must show **None**. If the values stop following the pointer, right-click the map to release a pin.

![Project maps opens Shoal and Shard. The Shoal tab restores both bridges. Select counts 308 solid cells and Inspect checks both banks and every plank.](images/03-maps/bridges.gif)

*Select checks the total. Inspect follows the pointer from solid water onto the two open crossings.*

3. Press **Esc**. Choose **Paint** and click **(24,13)** once. Click **Save map**. This time the disk saves just Shoal. You should see one hatched plank in the east bridge. Switch to Cinder and Shard, then back to Shoal. Only Shoal has the new obstacle.
4. Choose **Erase**, click (24,13) again and use **Save map**. Inspect the restored crossing. In **Visual**, the water and planks are still there. In **Env.**, the middle is clear.

![Paint blocks the east bridge. Save map writes Shoal. Switching tabs checks the other planets, then Erase and Save map restore the crossing.](images/03-maps/test-bridge.gif)

*Save map keeps this repair local to Shoal. If the room needs a new binding or unsaved shared artwork, it offers to save the whole project instead.*

**Try a detour.** Temporarily close only the west bridge. From the cylinder on the north bank, trace a path to the ration without crossing a red square. Which bridge must you use? Undo the stroke before saving.

## Reserve the landings

With **Inspect** active, choose **Entities** and hover over the following cells. No placement should be anchored there yet. Switch to **Env.** and make sure all nine are clear. Keep the coordinates for Lesson 5.

| Room | Hatch and starting cell | Food | Oxygen |
|---|---|---|---|
| Cinder · `main` | (4,14) | (8,9) | (25,9) |
| Shoal · `room2` | (4,20) | (27,18) | (7,7) |
| Shard · `room3` | (4,14) | (27,8) | (15,18) |

## Fly your maps

The practice program still draws color strips. Save and close the workspace. From the repository root, make a playable copy with the [flight program](../../../romkit/examples/redsuns/maps/cmd/main.go). Keep `maps` for the next lesson.

```sh
flight=$(mktemp -d "$course/flight.XXXXXX")
go run ./romkit/examples/redsuns/maps "$maps/smsengine.json" "$flight/play"
"$course/smsengine" project open --library-dir "$course/library" "$flight/play"
```

1. Choose **Emulator → Build & Play**. At Earth press and release **Button 1** (**Z**). Watch the rocket enter the wormhole. On Cinder a white square covers the hatch. Try moving up. The rocket stops you.
2. Tap an arrow or the D-pad to move one cell. Hold to keep moving. Start at the hatch and follow each route below. `R4` means four cells right, `U5` means five up, `L` goes left and `D` goes down. Stop at the two supply coordinates and finish back at the hatch.
3. Press and release **Z** to leave each surface. The small planet below the rocket flashes and explodes. After Shard both suns erupt and the rocket returns to Earth. At **HOME**, press **Z** for the opening again.

| Planet | Route | What to watch |
|---|---|---|
| Cinder | `R4 U5 R17 D10 L21 U5` | 62 steps. Go out through the gap and return below the ridge. |
| Shoal | `R3 U13 R17 D11 R3 D2 L23` | 72 steps. Go north on the west bridge and south on the east bridge. |
| Shard | `D4 R11 D2 R12 U12 D2 L12 U2 L7 D6 L4` | 74 steps. Use the lower openings going out and the upper ones coming back. |

The square checks terrain only. You can launch from anywhere during this exercise. The lights stay full and the flight is silent. If a step fails, inspect the destination in **Env.** in your original maps, fix it and save. Repeat the three commands to fly a fresh copy.

**How does the game know where to go?** The [copy command](../../../romkit/examples/redsuns/maps/main.go) puts Ink samples and Crew first, then keeps all 272 World patterns in sheet order. This includes pictures used only in space. The Terrain patterns follow World. The game loads both palettes on landing so the water can use Suit while the beach uses Dusk. In [the game](../../../romkit/examples/redsuns/maps/cmd/main.go), `main` calls `surface` for Cinder, Shoal and Shard in order. `surface` loads `Room1Tilemap`, `Room2Tilemap` or `Room3Tilemap`. The `blocked` function reads the matching Environment export at `row × 32 + column`. Clicking a different tab in Map changes your editing view. The flight order lives in Go.

## Share a working copy

Palettes, Tile Sets and sounds can go into the [shared library](../use-asset-library.md). Rooms travel with their project. The three rockets reuse one group. Editing its tiles can affect all three planets, while changing one bridge’s Solid flag affects just its room.

1. Save the whole playable project and close it. Copy the manifest and the entire source directory together. The manifest carries the rooms, palettes, tiles and groups. Generated files in `build/` can be rebuilt.

   ```sh
   share=$(mktemp -d "$course/share.XXXXXX")
   cp -R "$flight/play/cmd" "$flight/play/smsengine.json" "$share/"
   "$course/smsengine" project open --library-dir "$course/library" "$share"
   ```

2. Check for three cards under **Project maps**, then choose **Emulator → Build & Play**. You should see Earth. Share that folder with the other reader. They can open it with their own library.

## Recover the finished maps

After [setup](README.md#set-up-your-own-copies), use this fresh copy to start at the [bridge check](#reopen-and-test-one-bridge) or [fly the finished routes](#fly-your-maps).

```sh
maps=$(mktemp -d "$course/maps.XXXXXX")
cp -R romkit/examples/redsuns/starter/cmd "$maps/"
cp romkit/examples/redsuns/checkpoints/03-maps.json "$maps/smsengine.json"
echo "$maps"
"$course/smsengine" project open --library-dir "$course/library" "$maps"
```

In the next lesson the astronaut’s boots will occupy that white square. Keep **Crew** in your maps project so you can build both walking directions from the original poses.

[Course](README.md) · [2. Tiles](02-tiles.md) · [Room exports](../../rom-development/14-kit-tooling-and-asset-contracts.md#named-rooms) · [Next lesson plan · Sprites and animations](../../roadmaps/v1.24.0.md#158-sprites-and-animations)
