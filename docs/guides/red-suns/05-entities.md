# 5. Bring both supplies back to the rocket

[Course](README.md) · [4. Sprites and animations](04-sprites-and-animations.md) · [Entity controls](../smsengine-workspace.md#edit-entity-definitions) · [Play from the checkpoint](#recover-the-finished-entities)

The astronaut can walk straight past a picture of a cylinder. How do you make him pick it up? Watch the blue cylinder on the right, then look at the two outlines beside the countdown lights.

![The astronaut collects a red ration, slips past the green alien and reaches the blue cylinder. Each item moves to a cargo slot. The arrow-key labels follow the route.](images/05-entities/cargo.gif)

*GET AIR changes to TO HATCH when the cylinder fills the second slot. You can now launch, once you get back to the rocket.*

You already drew the cylinder in [Tiles](02-tiles.md) and named its sprite in [Sprites and animations](04-sprites-and-animations.md). In this lesson you’ll give it a job, put one on each planet and play all three escapes.

| What you edit | What it means | Example |
|---|---|---|
| **Definition** in **Entities** | A reusable description of what something looks like and how the game should treat it. | Oxygen uses the Cylinder sprite and gives one unit of oxygen. |
| **Instance** in **Map → Entities** | One placement of a definition in a room, with its own ID and location. | Pick up the cylinder on Cinder. The one on Shoal is still waiting. |
| **Hitbox** in **Entities** | The rectangle the game uses to check contact. Its position and size are in pixels. | The astronaut’s boots fit inside one 8 × 8 cell. His helmet can overlap the rock above him. |

## Start from the saved poses

Use the [course terminal](README.md#set-up-your-own-copies) at the repository root. Save and close the **poses** project from Lesson 4. If you need that folder, [recover the finished poses](04-sprites-and-animations.md#recover-the-finished-poses) first. Keep the copy where you experimented with a longer frame separate.

```sh
entities=$(mktemp -d "$course/entities.XXXXXX")
cp -R "$poses/cmd" "$poses/smsengine.json" "$entities/"
echo "$entities"
"$course/smsengine" project open --library-dir "$course/library" "$entities"
```

Open **Entities** at the top of the window. Look for **Create your first entity** and an empty **Project entities** browser. If you see the astronaut already, check that you opened your Lesson 4 copy.

## Give the astronaut a starting point

1. Click **+** in the center or **New entity** above the cards. Every new definition starts as **New pickup**.
2. Click the pencil, **Rename entity**. Type `Astronaut` and press **Enter**.
3. In **Definition**, choose **Kind → Player**. The **Pickup** section disappears.
4. Open **Graphic** and type `walk`. Use **↑** or **↓** to highlight **Animation · Walk**, then press **Enter**. Look for the cyan visor on the right and the orange pack on the left. If you chose **Walk left**, reopen **Graphic** and select **Walk**.

![Clicking the plus creates a pickup. The pencil renames it Astronaut. Player hides the reward controls and typing walk finds the two animations. Enter selects Walk.](images/05-entities/define.gif)

*The astronaut has a definition. Used in maps still says zero placements because he has nowhere to land yet.*

### Line up the boots

1. In **Preview**, click **Next frame** on the top toolbar. The feet spread apart. The gold box stays put. The cross marks the origin at its upper-left corner.
2. Click **Hitbox** on the left. The pose freezes. At 8× zoom, drag inside the box 16 screen pixels right and release. **X** should read **2**. You just shifted the collision area without moving a single pixel of the suit.
3. Click **X**, type **0** and press **Enter**. Check **Y = 0**, **Width = 8**, **Height = 8**. If you caught the lower-right resize handle, fix the dimensions the same way. Press **Esc** during a drag to cancel.
4. Return to **Preview**. Click **Save entity**, the disk just above the cards. The dot beside Astronaut disappears. The top **Save** button or **Ctrl+S** saves the entire project. Use **Command+S** on macOS.

![Next frame changes the astronaut’s stride. Hitbox freezes the pose. A left drag shifts X to 2 and typing 0 and Enter centers the box on the boots again.](images/05-entities/hitbox.gif)

*The two strides now share the same contact area. The game checks this square even when the visor is above a wall.*

## Give each pickup a different effect

Click **+** again, use the pencil to name the new pickup **Food** and press **Enter**. Choose **Graphic**, type `ration` and press **Enter**. In **Pickup**, click **Score**. Check **Value** and keep **1**. Repeat with a new definition named **Oxygen**, search for `cylinder` and keep **Coin**.

![With Food open, typing ration filters the graphics. Enter selects the red pack. A click changes the pickup effect from Coin to Score and keeps Value 1.](images/05-entities/pickup.gif)

*The red pack and blue cylinder each fill one slot. The effect tells this game which slot to fill.*

Check your three cards against this table. All three boxes start at **(0, 0)** and measure **8 × 8 pixels**.

| Name | Kind | Graphic | Effect | Value |
|---|---|---|---|---|
| Astronaut | Player | Animation · Walk | — | — |
| Food | Pickup | Sprite · Ration | Score | 1 |
| Oxygen | Pickup | Sprite · Cylinder | Coin | 1 |

Switch tabs to compare the two rewards. Closing a tab with **×** keeps your edits. Reopen it from its card. Press **Ctrl+S**. If you leave both pickups on **Coin**, the game copy will ask for **Score 1**. Select **Food**, change its effect and save again.

## Place the crew on three maps

Switch to **Map** at the top, open **Cinder** from **Project maps** and choose **Entities** on the left. Each pair below is **(column, row)** in **cells**, counting from **(0, 0)** at the upper left. The hatch is the walkable cell immediately below the middle of the rocket.

| Planet | Astronaut | Food | Oxygen |
|---|---|---|---|
| Cinder · main | (4, 14) | (8, 9) | (25, 9) |
| Shoal · room2 | (4, 20) | (27, 18) | (7, 7) |
| Shard · room3 | (4, 14) | (27, 8) | (15, 18) |

1. In **Entity brush**, keep **Place** (the plus) selected. In **Entity library**, choose **Astronaut**. Click the hatch once. A green pin marks the spawn. Placing the player again moves this pin.
2. Click the diamond filter, **Pickup**. Choose **Food** and left-click **(8, 9)**. Choose **Oxygen** and click **(25, 9)**. Look for two gold diamonds. If a cell refuses a placement, inspect it in **Env.** and compare it with the [terrain plan](03-terrain.md) before changing any Solid flags.
3. Press **Ctrl+S**. Open **Shoal** and then **Shard**. On each planet choose **All** in the library, select Astronaut again and repeat with that planet’s coordinates. Save all three maps.

![Cinder’s Entities layer receives the astronaut on the hatch, the ration west of the gap and oxygen east of the patrol. Ctrl+S saves the placements.](images/05-entities/place.gif)

*One pin and two diamonds mark the three anchor cells. Each new room uses the same three cards.*

### Check what will appear

1. Scroll down the right sidebar and expand **Visibility**. If the pointer is over thumbnails, use **Shift+wheel down** to scroll the sidebar. Check **Sprite preview**. Uncheck **Entities** under **Map rendering** to hide the markers.
2. Switch between the three map tabs. Find the boots on each hatch and the two supplies on opposite sides of the terrain. The preview counts six sprite parts, four for the suit and one per pickup. The game adds the moving aliens.
3. Open the top **Entities** workspace, choose **Food** and expand **Used in maps**. Compare the three rows with the Food column above. Repeat for Oxygen. If the list is short, return to the missing map and add that instance.

![Sprite preview reveals the three sprites on Cinder, Shoal and Shard. The Food card lists its three map cells under Used in maps.](images/05-entities/preview.gif)

*Changing Food’s graphic would affect all three instances. Kind and Delete are locked while maps use the definition.*

## Move one ration and prove it

1. Return to **Map → Cinder → Entities**. **Right-click** the ration at **(8, 9)**. Under **Selected instance**, check its ID and location. Press **M** for **Move** and left-click **(10, 9)**.
2. Press **Ctrl+S**, close the editor and reopen the same folder.

   ```sh
   "$course/smsengine" project open --library-dir "$course/library" "$entities"
   ```

3. Check **Entities → Food → Used in maps**. Only Cinder should have changed. The ID can still read `pickup-9-8`. Use **X** and **Y** for the current position. Close the editor.

![A right click selects Food, M starts a move and a left click places the same instance at column 10 on row 9. Ctrl+S saves the change.](images/05-entities/move.gif)

*The spawn and the oxygen stay put. Food keeps the same ID through the move.*

### Make a playable copy

The practice folder still runs the color test. Run these commands to give a **new copy** the [flight scenes](../../../romkit/examples/redsuns/maps/cmd/flight.go), [actor reader](../../../romkit/examples/redsuns/maps/cmd/crew.go) and [escape rules](../../../romkit/examples/redsuns/maps/cmd/game.go). The command reads your saved map and sprite data. It leaves your lesson folder intact.

```sh
flight=$(mktemp -d "$course/escape.XXXXXX")
go run ./romkit/examples/redsuns/maps -entities "$entities/smsengine.json" "$flight/play"
"$course/smsengine" project open --library-dir "$course/library" "$flight/play"
```

If you get a white square, you ran the Lesson 3 probe. Include **-entities** and use a fresh folder. If the command reports a pose or frame error, check [Lesson 4’s animation settings](04-sprites-and-animations.md) and restore the original offsets and holds. Keep the order **Walk**, **Patrol**, **Walk left**.

1. Open **Emulator** and click **Build & Play** (the triangle with a vertical bar). Press **Z** for **Button 1** at **START** and release it. The ship leaves Earth and enters the wormhole.
2. On Cinder, tap **Z** again at the hatch. The empty outlines blink. **GET BOTH** stays on screen.
3. Walk **right 4** cells and **up 5** to the old spot. Both slots should still be empty. Walk **right 2** more. Now the red ration fills the left slot and the message changes to **GET AIR**.
4. Close the playable copy. Reopen **entities** with the command above the move recording. In **Map → Entities**, right-click Food at **(10, 9)**, press **M** and click **(8, 9)**. Save and close. Repeat all three commands under **Make a playable copy**. This time the first four steps right and five up collect the ration.

![Emulator and Build & Play open the Earth scene. Button 1 or Z sends the ship into the wormhole. On Cinder the same button flashes the two empty cargo outlines.](images/05-entities/build.gif)

*The recording uses the restored route. Both versions start with an empty hold. This copy stays silent. [Lesson 6](06-sounds.md) adds the five sound effects to a new copy.*

## Escape from Cinder

Hold one arrow at a time. One cell takes eight frames. Release an arrow to finish the current step. The six lights last about 30 seconds together.

1. From the ration, head right along **row 9**. The alien moves up and down **column 18**. Wait at the gap in column 15 if it is about to cross your path. Follow behind it as it moves away. Reach the cylinder at **(25, 9)**. Check for **TO HATCH**.
2. Walk **down 10**, **left 21** along row 19, then **up 5**. The ridge ends just above your return path.
3. At **1 LAUNCH**, release the arrows and tap **Z**. The next planet appears with six bright lights, two empty outlines and two fresh pickups.

![The astronaut takes the low route back to the hatch. Button 1 or Z launches the rocket, Cinder explodes and the astronaut lands on Shoal with fresh supplies.](images/05-entities/launch.gif)

*The return path stays below the alien’s southern turn. Shoal has a patrol at each bridge.*

### Test the launch rules

| Try this on Cinder | What to look for |
|---|---|
| Collect Food, then retrace your steps to the hatch. Tap **Z**. | **GET AIR** and a blinking right outline. |
| On a fresh landing, go **down 5**, **right 21**, **up 10** to oxygen first. Retrace those steps and tap **Z**. | **GET FOOD** and a blinking left outline. |
| Stand in the patrol lane at **(18, 9)** until the alien touches your boots. | **CAUGHT** and **1 RETRY**. Tap **Z** to restore this planet’s supplies, clock and patrols. |
| Stay at the hatch until the last light blinks and goes out. | **TOO LATE**. Release and press **Z** to try again. |

### Cross the other two planets

Use the [route table](../../games/red-suns/game-design.md#routes-to-test) if you lose your bearings. These distances count cells, starting at each hatch. Pause between directions to watch the aliens.

- **Shoal.** Go right 3 and up 13 for oxygen. Watch the west bridge’s north end. Go right 17 and down 7. Stop on the last plank at **(24, 14)** until the second alien clears the bank below you. Go down 4, right 3 to Food, down 2 and left 23. Launch.
- **Shard.** Go down 4, right 11 to oxygen and down 2. Wait at **(15, 20)** until the vertical patrol turns north and clears your lane. Go right 12. Check the horizontal patrol on row 12 before going up 12 to Food. Return down 2, left 12, up 2, left 7, down 6 and left 4. Watch column 19 again on the way back.

Launch from Shard to see both suns erupt. The rocket comes through the wormhole above Earth. Press **Z** at **HOME** for a new journey.

## Follow the cylinder through the game

You can play without editing Go. To see how the project data reaches the screen, open the three files in **play/cmd**.

1. **Find the instance.** In [crew.go](../../../romkit/examples/redsuns/maps/cmd/crew.go), `loadCrew` reads the three placement records for the current room. On Cinder, `Room1Entities` gives Oxygen the cell **9 × 32 + 25 = 313**. Its definition number points into **Crew**, the exported [actor library](../../rom-development/20-go-rom-contract.md#actor-library-asset).
2. **Read the effect.** In `place`, the graphic tells the game which pattern to draw. The effect byte at `record+1` identifies **Coin** (2). This game calls that effect `oxygen` and stores the position in `airCell`. **Score** (1) follows the same path to `foodCell`. The [copy command](../../../romkit/examples/redsuns/maps/crew.go) checks for one unit of each and the 8 × 8 boxes. The cartridge can then keep one yes-or-no flag per supply.
3. **Fill the hold.** In [game.go](../../../romkit/examples/redsuns/maps/cmd/game.go), `walk` checks the destination’s **Solid** flag through `blocked` in [flight.go](../../../romkit/examples/redsuns/maps/cmd/flight.go). When the boots finish a step on cell 313, `collect` sets `air` and moves the cylinder sprite to **(19, 2)** on the display. The flag prevents a second collection. `objective` selects **GET FOOD**, **TO HATCH** or **1 LAUNCH**, depending on the other flag and your position.
4. **Keep the next room independent.** After a successful launch, `main` calls `visit` for the next planet. Each `land` clears both cargo flags, loads that room’s own three placements and resets the patrols. Retrying calls `land` again for the same planet.

Want to see what changes in the cartridge when you move Food? [Trace the two-cell move through the game code](from-editor-to-go.md#follow-the-bytes-into-the-game).

### Why there’s no alien card

The editor offers **Player** and **Pickup**. The game draws each alien from the two poses in **Patrol** and moves it in code. In **crew.go**, `drawActors` changes the alien pose every 16 frames and picks **Walk left** after a leftward step. In **game.go**, `startPatrols` sets these endpoints. `patrol` advances one pixel every other frame and reverses at each end.

| Planet | First alien | Second alien |
|---|---|---|
| Cinder | (18, 6) to (18, 15) | None |
| Shoal | (5, 11) to (12, 11) | (21, 15) to (28, 15) |
| Shard | (19, 7) to (19, 21) | (22, 12) to (29, 12) |

The `attempt` loop checks `contact` every frame, so walking through an alien head-on still counts. Every 300 frames a light goes out. Contact and expiry take precedence over launch. Only a fresh press at the hatch with both flags set can end the visit successfully.

## Share a copy and move a wall

The shared library can publish palettes, Tile Sets and sounds. Definitions travel with their placements, sprite parts and animations in the project. Send a copy of **smsengine.json** and **cmd/** together. You can omit **build/** and the private library.

1. Close the playable project. Make a separate copy of the restored game.

   ```sh
   share=$(mktemp -d "$course/crew-share.XXXXXX")
   cp -R "$flight/play/cmd" "$flight/play/smsengine.json" "$share/"
   "$course/smsengine" project open --library-dir "$course/library" "$share"
   ```

2. In **Map → Cinder → Env.**, select **Solid**. Choose **Erase** and left-click **(15, 10)**. Choose **Paint** and left-click **(17, 9)**. You moved one cell of the collision wall next to the patrol. The drawing stays put. Check the red hatching and save.
3. Choose **Emulator → Build & Play**. Repeat the trip to the ration and hold **Right**. The boots stop at **(16, 9)**. The alien keeps crossing column 18. To get around the new wall, step down one cell. When the alien clears row 10, go right three cells to column 19, up one and right six to oxygen. If you permanently change the path, update the visible tiles and keep the patrol lane clear.
4. In **Env.**, erase **(17, 9)** and paint **(15, 10)** again. Save and rebuild. The straight path to oxygen works again. The original **entities** folder and **flight/play** copy never changed.

## Recover the finished entities

After [setup](README.md#set-up-your-own-copies), use this checkpoint to inspect the definitions or start the next lesson. It includes the restored ration and original wall.

```sh
entities=$(mktemp -d "$course/entities.XXXXXX")
cp -R romkit/examples/redsuns/starter/cmd "$entities/"
cp romkit/examples/redsuns/checkpoints/05-entities.json "$entities/smsengine.json"
echo "$entities"
"$course/smsengine" project open --library-dir "$course/library" "$entities"
```

Check for **three cards** and **three placements per card**. To play, close the window and [make a playable copy](#make-a-playable-copy). Keep **entities** for Lesson 6, where the ration, oxygen, last light, alien contact and launch each get their own sound.

[Course](README.md) · [4. Sprites and animations](04-sprites-and-animations.md) · [Map controls](../smsengine-workspace.md#work-with-map-layers) · [6. Sounds](06-sounds.md)
