# The Last Hatchling

[Watch the full playlist on YouTube](https://www.youtube.com/playlist?list=PLKouJZgrvwW4) · Nine lessons in English

[Browse the video course and download the editable projects](https://omg.xyz.br/videos.html). Extract the ZIP and open `index.html`. Each numbered folder contains the project files for that lesson.

Three broken shells lie in the nest. A fourth egg begins to rock. The smallest dinosaur hatches just in time to discover that his brothers and sisters have gone. His parents had to leave him behind.

Pip, a pink axolotl, guides you through building the game in SMS Engine. Each episode adds something to the same game. Keep your project as you go. When a lesson supplies a new starter, open it in a separate folder so you can compare the changes with your work. To reach [the final Go lesson](#episode-9--a-family-reunion), open **Help → Episodes** in Palettes and press **Up** once.

## Episode 1 · Colors for the nest

[Watch episode 1 on YouTube](https://www.youtube.com/watch?v=It--_iXR8ho&list=PLKouJZgrvwW4)

The little dinosaur needs to stand out against the leaves. The [palette comparison](articles/palette-basics/2.md) shows how the very same drawing can look green with Fern or orange with Ember. We want the orange body and a row of bright turquoise plates. We can try that change without losing either starting palette.

1. **Open Palettes.** Create an empty project. Choose **Skip to Palettes** to leave the first-visit guide. You can reopen it with **F1**. The large grid shows the 64 SMS master colors. The two rows underneath are the 16 numbered inks in a single palette.
2. **Find both slots.** Under **Project palettes**, Fern is in slot 0 and Ember is in slot 1. Background tiles can use either slot. Sprites get their colors from slot 1, so keep Fern for the nest and start the dinosaur with Ember. Under **Preview**, switch from **Tile** to **Sprite** to see the sample hatchling. Select Fern and then Ember to compare its colors.
3. **Copy Ember.** Select the Ember card, then the **+** above the cards. Choose **Copy**, replace the suggested name with **Hatchling** and press **Enter**. The new card starts unassigned.
4. **Recolor the plates.** With Hatchling selected, click ink **9**, the second square in the lower row of inks. In the large grid, click the sixth square from the left in the bottom row. Look for **Index 9 · SMS $3D** under **Selected color**. The example dinosaur uses ink 9 for the bright parts of its plates. Changing that one entry recolors all those pixels together.
5. **Assign slot 1.** In **Game palettes**, choose **Assign here** beside row 1. Compare ink 9 in the swatches above the two previews. The gems look identical because they don't use ink 9. Check the dialog says **slot 1**, then choose **Use in slot 1**. This changes the slot in every room.
6. **Save.** Check the cards for **Fern · Slot 0** and **Hatchling · Slot 1**. Ember remains available in the project. If Fern disappeared from slot 0, select Fern and assign it back to row 0 before continuing.

**Ready for Tiles?** The saved project should have three palettes. Hatchling differs from Ember only at ink 9, which changed from `$39` to `$3D`. In Tiles, we'll decide where each ink goes by drawing the egg, the leaves and the hatchling's first meal.

## Episode 2 · The first meal

[Watch episode 2 on YouTube](https://www.youtube.com/watch?v=ky1RFz28GGk&list=PLKouJZgrvwW4)

The hatchling has spotted a ripe berry among the leaves. The broken shell behind him will mark the beginning of the game. You can draw all three objects with six tiles of scenery.

### Set up the sheet

1. Open your project from episode 1. Check that **Fern** is in slot 0 and **Hatchling** is in slot 1.
2. Open **Tiles** and choose **Skip to Tiles** if the guide appears. Above **Project tile sets**, click **+**. Select the new sheet and use the pencil in that same bottom row to name it **Nest**. Press **Enter**.
3. Hold your pointer near the middle of the canvas and tap **+** until the zoom reads **20×**. The blue boundaries enclose 8 × 8 pixels. If you don’t see the fine lines, enable **Grid** on the top toolbar.
4. Choose **Background**, check that **Painting** shows **0 · Fern**, then press **B** for the one-pixel pencil. The bottom pencil renames a sheet. The top pencil draws.

Find a rectangle three tiles across and two tiles high. Leave the left four tiles for the shell. Draw the berry in the upper right and the leaves directly below it. The thick lines mark tile boundaries. Each small square uses the ink label from **Painting**. Leave blank squares at ink 0, shown as dots in the text patterns below.

![Six tiles on the Nest sheet, with the broken shell on the left and the berry above the leaves on the right. The finished patterns appear at 01:32, 01:45 and 02:18 in the video.](nest-ink-guide.png)

### Berry and leaves

Leave two rows for the stem. Select dark red ink **7**. Starting on row three, draw centered horizontal strokes of **4, 6, 8, 8, 6 and 4** pixels. The rounded silhouette is recognizable even at the size of a single tile.

Use ink **8** to paint the orange center. Leave a red shadow on the right. Put a single white pixel of ink **1** in the third column of row four. Finish the stem with greens **4** and **5**. In the tile below it, draw two leaves with the same greens. Use the lighter ink along the sunlit edges.

```text
Berry       Leaves
...4.55.    .....555
..4554..    ....5554
..7777..    55..5444
.781877.    5554444.
78888877    4544.4..
78888777    .4444...
.788777.    ...4....
..7777..    ...4....
```

### Broken shell

Draw the shell across the four tiles on the left. Use cream ink **B** for the whole silhouette first. Start with three uneven points and shorten the lower rows to round off the bottom. Add a white rim with **1**, yellow shading with **A**, a brown base with **C** and orange spots with **8**. Each space below marks a tile boundary. Skip the blank line when counting rows.

```text
........ ........
........ ........
........ ........
........ ........
........ ....1...
..1....1 ...1B...
..11..1B 1..1BB..
.1B1C1BB B11BBBB.

.1BBB118 8BBBBAB.
.1B88BB8 8BBBBAA.
.1B88BBB BBBBAAA.
..BBBBBB BBBBAA..
..BBBBB8 8BAAAA..
...AABB8 8AAAA...
....AAAA AAAC....
......CC CC......
```

### Keep the pieces together

1. Press **Shift+M** to select whole tiles. Drag from the top-left tile of the shell to its bottom-right tile. In **Groups**, check that the preview shows **2 × 2 tiles**. If the fruit is in the preview, move the right edge of the selection one tile left.
2. Click **Create group**, type **Shell** and press **Enter**. Leave **Pose only** off so you can use the shell in Maps.
3. Press **Esc** to clear the selection. Select only the berry tile and create **Berry**. Repeat for **Leaves**. Each of these previews should show **1 × 1 tile**.
4. Choose **Save**. Look for three new thumbnails in **Groups**. The two leaves stay together as one brush, and all four pieces of the shell will travel together.

When you reopen the project, choose **Nest** in the bottom row. At 1×, the entire drawing is only 24 pixels wide. Point at the shell and tap **+** to inspect it again.

The berry is artwork at this point. Later, an entity will make it collectible. Next, open [Sprites](articles/sprite-basics/1.md) to learn how a pose gives the hatchling a way to reach it.

## Episode 3 · Out of the shell

[Watch episode 3 on YouTube](https://www.youtube.com/watch?v=XZjUvzp9SjQ&list=PLKouJZgrvwW4)

The berry is barely a few steps away. Three drawings will get our hatchling running, but he’ll need four frames to finish a stride. The trick is to use the same pose twice.

### Get the Cast sheet ready

Unzip the episode project. From **Welcome → Open project**, choose **Start → The Last Hatchling**. It contains the palettes and Nest sheet from the last episode, plus a new sheet called **Cast**. The **Finished** folder gives you a separate copy to check your work against.

![Nine poses in Cast sheet order. The first row has two running strides and a passing pose. Jump, Hatch, two masked swimming poses and two larger dinosaurs follow.](cast-poses.png)

If you’re working in your own episode 2 project, use the [96 × 80 pixel Cast artwork](cast.png) as a reference. The sheet has 12 columns and 10 rows of tiles. Use **Hatchling** in slot 1. Choose **Shift+M** in Tiles and make the nine groups shown above. Start each row at tile columns 1, 5 and 9, counting from the left. Start the rows at 1, 4 and 7, counting from the top. Each small dinosaur fills a 3 × 3 selection. Each large dinosaur fills 4 × 4. Keep the empty corners in the selection and mark each group **Pose only**. Save before continuing.

1. In **Tiles**, select **Cast** in the bottom row. Look for three small orange dinosaurs across the top of the sheet.
2. Choose **Review sprite patterns** at the bottom right. If that button is missing, save and reopen the project through Welcome. The review assigns the drawings to pattern slots the sprite hardware can use.
3. Check for **Cast · 120 cells**. In the supplied starter project, the sheet takes slots 1 through 120. Choose **Apply allocation** and **Save**. If the review says the patterns are already allocated, close it and continue.

### Turn a group into a pose

1. Open **Sprites**. In **Sprite source**, select **Groups**, then open **All tile sets** and choose **Cast**.
2. Select **Run A**, the first thumbnail. Click **+** beside **Project sprites** at the bottom. Clicking the canvas stamps the group onto the current sprite. The plus creates a separate pose.
3. Check for **24 × 24** and **8 parts**. One of the nine cells is entirely transparent, so the editor can skip it. Press **Esc** to hide the blue selection borders. Notice the grid showing through between his feet. Ink 0 is transparent. The other inks come from slot 1, including the turquoise plates we chose in Palettes.
4. Choose **Passing**, then **+**. Repeat with **Run B**. Leave the parts where they are so the three drawings share the same [origin](articles/sprite-basics/2.md).

### Build the run

1. Choose **Animations** on the left. Click the **Run A** card and Shift-click **Run B**. The little numbers should put **Passing** second.
2. Click the arrow next to the bottom **+**. Click **Template** twice to reach **Walk**. The four previews should read **Run A → Passing → Run B → Passing**. His feet come together between strides, including when the sequence loops back to the start.
3. Replace **New animation** with **Run** and click **Generate**. Press **Space** to play. Watch the feet. The dinosaur runs in place because the animation controls the drawing. The game will move him across the screen.
4. Pause with **Space**. Click the first timeline block and Shift-click the last. Check that all four are blue. If **Frame** is hidden, collapse **Animation** and **Animations** on the right.
5. Click **Duration**, replace 8 with **5** and press **Enter**. The cycle now takes 20 ticks instead of 32. Play it again to compare, pause and click **Save** at the top.

### Hatch once, swim and give chase

Return to **Sprites** on the left. Use the same group and **+** steps for **Jump**, **Hatch**, **Swim A**, **Swim B**, **Chase A** and **Chase B**. The project should have nine poses. Go back to **Animations**.

For **Hatch**, click **Hatch** first, hold **Ctrl** and click **Jump**, then **Passing**. Open the generator with the arrow. Leave **Template** at **None**. Click **Playback** to switch **Loop** to **Once**. Name the sequence **Hatch** and choose **Generate**. Press **Space**. He pops out of the shell and stays on his feet after landing.

For **Swim**, type **Swim** in **Find sprite** and press **Enter**. Click **Swim A**, then Shift-click **Swim B**. Open the generator, keep **Loop**, name it **Swim** and click **Generate**. Replace the search with **Chase** and repeat with the two larger dinosaurs. Use **Save** at the top to keep all four animations.

| Animation | Frames in order | Ticks per frame | Playback |
| --- | --- | --- | --- |
| Run | Run A, Passing, Run B, Passing | 5 | Loop |
| Hatch | Hatch, Jump, Passing | 8 | Once |
| Swim | Swim A, Swim B | 8 | Loop |
| Chase | Chase A, Chase B | 8 | Loop |

**Ready for Entities?** Clear the search and expand **Animations** to see the four names. Keep **Jump** as a pose you can reuse over rocks. The diving mask is part of the swimming artwork. A later game rule will require the hatchling to collect it before swimming. In [Entities](articles/entity-basics/1.md), we’ll give him a hitbox so the game can tell when he reaches the berry.

## Episode 4 · A hungry pursuer

[Watch episode 4 on YouTube](https://www.youtube.com/watch?v=SEW8PZ8Y2WY&list=PLKouJZgrvwW4)

The hatchling runs past a berry. His tail brushes it, but the rest of him misses. Should he get ten points? We’ll draw a rectangle around his body so he has to get closer to collect his meal. The big dinosaur will have a different rectangle. We want the player to watch those jaws.

### Get the supplies ready

Unzip the episode 4 project and choose **Welcome → Open project → Start → The Last Hatchling**. The starter keeps all four animations from Sprites. It adds two sprites, **Fruit** and **Goggles**, and a **Rock** group for the next lesson. **Finished** contains a separate copy with all four entity definitions. If you’re continuing in your own project, use the [Supplies ink charts](#draw-the-supplies-in-your-own-project) below first.

Open **Entities** and choose **Skip to Entities** if the guide appears. A [definition](articles/entity-basics/1.md) combines a role, a picture and an area for testing contact. You’ll make a single Berry definition here. Later in Maps, you can place as many berries as the path needs.

![The four gold hitboxes around Hatchling, Berry, Mask and Pursuer. A white cross marks each origin. Both dinosaurs have room to swing their tails outside the box.](entity-boxes.png)

### Give the hatchling a body

1. Under **Project entities**, select **Player**. Click the pencil above the cards, replace the name with **Hatchling** and press **Enter**. Leave **Kind** set to **Player**.
2. Open **Graphic** and type **Run**. The first two results, **Run A** and **Run B**, are still pictures. Choose **Animation · Run**. Press **Play** at the top. The feet move while the little gold square stays in place.
3. Choose **Hitbox** on the left to freeze a pose. The cross is the origin. The gold box begins there, down near the tail. Click **X**, replace 0 with **6** and press **Enter**. The box moves six pixels right. Set **Y** to **−12** to move it twelve pixels up.
4. Set **Width** to **14** and **Height** to **20**. Press **Enter** after each number. Return to **Preview** and use the right arrow above the canvas to step through the poses. Check that the chest stays inside the box and the tail tip stays outside. Click **Save**.

### Decide when a berry counts

Select **Gem**, click the pencil and rename it **Berry**. Keep **Pickup** selected. Under **Graphic**, search for **Fruit** and press **Enter**. The original 8 × 8 box fits the whole sprite. Under **Pickup**, choose **Score** and set **Value** to **10**. Press **Enter** and save.

For this game, [contact](articles/entity-basics/2.md) requires the two boxes to share some area. Imagine sliding the berry toward the hatchling from behind. The tip of his tail can touch the fruit while the two boxes are still apart. When the right edge of the berry reaches the left edge of the body, the boxes share a line. Move the berry one more pixel and they share a strip one pixel wide. That’s the first position worth ten points. We’ll write this test in Go.

![The turquoise berry box moves toward the gold player box. The score stays at zero until a one-pixel strip overlaps, then increases by ten.](berry-contact.gif)

### Fit the diving mask

Click **+** above the entity cards. Use the pencil to name the new pickup **Mask**. Choose **Sprite · Goggles** under **Graphic**. The square covers only one lens. Increase **Width** to **16** and keep **Height** at **8**. Leave both offsets at **0**. Choose **Score**, set **Value** to **0** and save. The reward will be the ability to swim. The Go lesson will connect this pickup to the **Swim** animation.

### Mark the start of the chase

1. Select **Mask**. Click the overlapping squares beside **+** to copy it. Rename the copy **Pursuer**. It inherits the zero score.
2. Open **Graphic**, type **Chase** and choose **Animation · Chase**. In **Hitbox**, enter **8**, **−18**, **22** and **26** for X, Y, Width and Height. Check both frames in **Preview**. The box should reach the jaws and leave the tip of the tail free.
3. Click **Save**. Compare the four cards with the table. Each definition should show **0 placements** under **Used in maps**.

| Definition | Kind | Graphic | X | Y | Width | Height | Reward |
| --- | --- | --- | ---: | ---: | ---: | ---: | --- |
| Hatchling | Player | Animation · Run | 6 | −12 | 14 | 20 | Start point |
| Berry | Pickup | Sprite · Fruit | 0 | 0 | 8 | 8 | Score 10 |
| Mask | Pickup | Sprite · Goggles | 0 | 0 | 16 | 8 | Score 0 |
| Pursuer | Pickup | Animation · Chase | 8 | −18 | 22 | 26 | Score 0 |

Entities offers two kinds, **Player** and **Pickup**. We’re using a pickup to mark a spawn point for our own game. Assigning **Chase** animates the picture. To make the dinosaur pursue the player, the game will check the definition ID before it handles collection. For the supplied project, we’ll use `entity-2` to start the chase, `entity-1` to enable swimming and `default-gem` to award points. If you made your own definitions, check their IDs. The score alone can’t distinguish the mask from the pursuer.

### Draw the supplies in your own project

Skip this section if you used the episode 4 starter. To add the same artwork to your episode 3 project, make a sheet named **Supplies** in Tiles. Work in the top-left 3 × 3 tiles. Each character below is one pixel. A dot means ink 0, D means 13 and E means 14. Spaces separate tiles.

Use **Hatchling** in slot 1 for the top row. The first tile is **Fruit**, a version of the Nest berry drawn with sprite inks. The two tiles to its right form **Goggles**.

```text
...8.99. ......22 22222...
..8998.. ..222289 999982..
..3333.. .2888991 1199982.
.341433. 28899891 19989822
34444433 28998289 99888222
34444333 .2888222 88822...
.344333. ..222... 222.....
..3333.. ........ ........
```

Use **Fern** in slot 0 for **Rock**. Start directly below Fruit and select two tiles across and two down. Leave the rightmost column of the sheet empty below the goggles.

```text
......22 222.....
.....211 111D....
....211E EEED2...
...21EEE DDDDD2..
..21EEDD DDDDD2..
..2EEDDD DDDDDD2.
.2EEDDDD DDDD332.
.2EDDDDD DDD33332
.2DDDDD3 DD333332
2DDDDD33 33333222
2DDD3333 33322232
2DD33323 33322232
2D333222 32222222
23332222 22222222
22222222 22222222
22222222 22222222
```

Use **Shift+M** to select each rectangle and **Create group** to name it. Mark **Fruit** and **Goggles** as **Pose only**. Leave **Rock** visible in Maps. Save the sheet and use **Review sprite patterns** to allocate it as in episode 3. In **Sprites → Groups**, select **Supplies**. Select **Fruit** and click **+** to create a sprite. Repeat for **Goggles** and save. Now follow the steps above in Entities.

**Ready for Maps?** Keep the finished project. We’ll lay a path from the nest to the caves, use the rock as terrain and [place the first berry](articles/entity-placement/1.md) where the hatchling can reach it.

## Episode 5 · From caves to the coast

[Watch episode 5 on YouTube](https://www.youtube.com/watch?v=powGpkDXQr8&list=PLKouJZgrvwW4)

There’s a rock between the hatchling and the mouth of the cave. He can see it, but how will the game know he has to jump? In Maps, the picture of the rock and the cells that block his path are separate. We’ll use both to build a route from the nest to a rocket.

### Start a room

Unzip the episode 5 project. Choose **Welcome → Open project → Start → The Last Hatchling**. It keeps the four definitions from Entities and adds seven background sheets in Fern, the palette in slot 0. **Finished** contains all seven rooms for comparison. If you want to use your own episode 4 project, the **Backgrounds** folder contains the original 256 × 192 PNGs. Import each in Tiles at its original size with Fern and use the sheet names in the table below.

1. Choose **Maps** and skip the guide if it appears. Click **+** at the right of **Project maps**. Name the first room **Nest** and press **Enter**. Its permanent ID is `main`.
2. The grid is 32 columns wide and 24 rows high. Each cell is eight pixels square. A [map address](articles/map-basics/1.md) gives the column first and the row second, counting from zero. The top left is **(0, 0)** and the bottom right is **(31, 23)**.
3. In **Visual**, choose the lower plane on the top toolbar for **Base**. In **Brush**, choose the palm trees. Look for **Whole set**, **Meadow** and **32 × 24 tiles**. A sheet this size fills the entire room with one click.

![Room plan showing the seven backgrounds with the player and pickup addresses in each room. The path runs from Nest through Cave, Desert, Beach, Reef and Volcano to Rocket.](maps-route.png)

### Give the rock a solid edge

1. Choose the upper plane for **Scenery**. Select **Shell** from the Nest sheet. Set the upper-left corner of its preview at **(1, 18)** and click. The pieces sit on the grass with a column to spare on the left. The meadow shows through the empty corners because ink 0 on [Scenery](articles/map-basics/2.md) reveals Base.
2. Select **Rock** from Supplies. Center its two-by-two outline above the grass so its upper-left cell is **(15, 18)**. Click to stamp it. You now have a picture of an obstacle.
3. Choose **Env.** on the left and check for **Solid · paint**. Drag across the first row of grass from **(0, 20)** to **(31, 20)**. Inspect the red stripes at both ends. Fill any gaps with a click. This single solid row forms the floor.
4. Paint all four cells of the rock. Use columns **15** and **16**, rows **18** and **19**. Keep the space above them clear. If you paint too much, choose **Erase** in the environment brush. It removes the flag and leaves the picture intact.

### Place the player and food

Choose **Entities** on the left side of Maps. In **Entity library**, choose **Hatchling**. Click **(4, 19)** just to the right of the shell. The marker represents the start point. The origin we used in episode 4 puts the hatchling’s feet on the grass.

Select **Berry** and click **(11, 18)** and **(23, 18)**. Press **I** and point at the first berry. Look for **X 11**, **Y 18** and **Berry**. Click to pin the details. The second berry shares the same definition and has its own [placement](articles/entity-placement/1.md). Press **Esc** to leave Inspect, then **Save** at the top.

### Continue through the cave and desert

Choose **+** beside **Project maps** again. Name this room **Cave**. The two tabs above the canvas let you switch between open rooms. Select **Visual** and the lower plane again. Check the target before you stamp **Cavern**. If you accidentally paint the whole screen on Scenery, undo the stroke, select Base and try again.

Paint the solid floor on row **20**. Return to **Entities**, place **Hatchling** at **(2, 19)** and add the two berries from the plan. In **Find entity**, type **Pursuer** and choose the large dinosaur. Place its marker at **(25, 19)**. Save. Clear the search to see all definitions again.

Create **Desert** and choose **Dunes** for Base. Repeat the rock and floor steps from Nest. This time, place a third berry over the rock. The three berries trace a jump. A player who follows the food can discover the route without a sign.

![Design illustration of the hatchling jumping over the desert rock. The three berries at (10, 18), (16, 15) and (23, 18) form an arc.](desert-jump.gif)

### Keep the mask within reach

Make a room called **Beach**. Stamp **Shore** on Base. Paint the floor along the sand and place the start and berry. Search for **Mask** and place it on dry land at **(20, 19)**. Verify it with **I**. If the mask were in the next room, the hatchling would already need to swim to get it.

Create **Reef** and stamp the underwater background. Use the same floor and start. Place the three berries in a rising and falling line. In **Volcano**, the second **Pursuer** marker will tell our code where to introduce a fire dinosaur. In **Rocket**, the launch pad and rocket are part of the background.

### Check the seven rooms

Every room has a solid floor at row **20** and one player start. Use **(4, 19)** in Nest and **(2, 19)** everywhere else. The table gives anchor cells for entities and upper-left cells for scenery.

| Room | Base sheet | Berry cells | Other placements |
| --- | --- | --- | --- |
| Nest | Meadow | (11, 18), (23, 18) | Shell (1, 18), Rock (15, 18) |
| Cave | Cavern | (12, 18), (19, 18) | Pursuer (25, 19) |
| Desert | Dunes | (10, 18), (16, 15), (23, 18) | Rock (15, 18) |
| Beach | Shore | (10, 18) | Mask (20, 19) |
| Reef | Reef | (9, 14), (15, 9), (24, 14) | — |
| Volcano | Crater | (10, 18), (18, 18) | Pursuer (25, 19) |
| Rocket | Launch | — | — |

Use **Save** at the top or **Ctrl+S** (**Command+S** on macOS) to save all rooms. Check for seven maps and **0 unsaved**. Type **Beach** in **Find map**, open the card and inspect the mask again. Press **Esc** in the search field to clear the filter. The cards cover the whole project. The tabs only show the rooms you have open.

**Ready for Sounds?** Keep this project. The video and GIF illustrate the planned movement. The project still has the starter Go program, so **Build & Play** shows its plain screen. Later, we’ll connect the rooms and require the mask in Go. The example game uses fixed positions for the ground and rocks. Moving a Solid flag alone won’t move a collision in the game. First, we’ll make a warning sound for the fire dinosaur.

## Episode 6 · Into the volcano

[Watch episode 6 on YouTube](https://www.youtube.com/watch?v=niZtqjaB-Q8&list=PLKouJZgrvwW4)

Smoke rises behind a rock. By the time the hatchling sees a fire dinosaur, it may be too late to jump. A short call can give the player a head start. Later, when the last rocket leaves Earth, the player should hear the engine climb even as the ship disappears off the screen.

### Listen to the starting sound

Open the project you saved in Maps. If you have the episode 6 archive, unzip it and open **Start → The Last Hatchling**. **Finished** contains both effects for comparison. In **Sounds**, choose **Skip to Sounds** if the first-visit guide appears, then select **Editor**.

1. Select **Effect 1** in the bottom row and press **Space**. The starter plays one steady beep for about half a second. Click **Rename**, type **FireCall** as one word and press **Enter**.
2. Follow the [timeline](articles/sound-basics/2.md) from left to right. Each column lasts a number of frames. The [four rows](articles/sound-basics/1.md) play together. We’ll use Tone 1 for the voice and Noise for the rasp. Leave Tone 2 and Tone 3 on **Hold** for both effects.
3. Click the number beside **Frames**, type **6** and press **Enter**. Change **Period** on Tone 1 from **254** to **380**. Keep **Attenuation** at **4**. A longer period lowers the [pitch](articles/sound-basics/3.md). Raising attenuation makes a channel quieter. At **0** it’s loudest and at **15** it’s silent.

### Make the warning call

Beside Noise, click **Hold** to switch to **Update**. Choose **White**, set the rate to **64** and set attenuation to **8**. Press **Space** again. The beep has become a short, rough burst.

Click **Add step** below the tracks for each new column. It copies the duration and starts every channel on **Hold**. The striped edge means the channel continues its previous setting. Click **Hold** on Tone 1 in each new column to enter its two values. For Noise, switch to **Update** only in step 3.

| FireCall step | Frames | Tone 1 period | Tone 1 attenuation | White noise rate | Noise attenuation |
| --- | ---: | ---: | ---: | ---: | ---: |
| 1 | 6 | 380 | 4 | 64 | 8 |
| 2 | 6 | 250 | 4 | Hold | Hold |
| 3 | 12 | 530 | 7 | 64 | 11 |
| 4 | 6 | 530 | 15 | Hold | Hold |

**Why does the last step sound different?** The period stays at 530 but attenuation reaches 15. That silences the tone. Noise carries on at 11 for the last six frames. The whole call lasts 30 frames, about half a second.

### Hear each part

Click **S** beside Noise and press **Space**. Listen for the hiss getting quieter. Click **S** again to restore the mix. Choose **Piano Roll** above the tracks. The three blue bars go up and then down. Only the orange bar reaches the end. Return to **PSG Timeline** to edit, then **Save**.

![The playhead crosses four steps in each example. The blue call rises, drops and stops before the orange noise. All four launch pitches climb. The numbers below the bars are frame counts.](sound-steps.gif)

### Give the rocket a rising engine sound

Click **Add effect** above the cards, name the new effect **Liftoff** and press **Enter**. Check that **FireCall** still has its own card. Set up the first column below, including white noise. Use **Duplicate** below the tracks for the next three columns. It copies both updates, so changing the next pitch leaves the previous column untouched.

| Liftoff step | Frames | Tone 1 period | Tone 1 attenuation | White noise rate | Noise attenuation |
| --- | ---: | ---: | ---: | ---: | ---: |
| 1 | 12 | 900 | 8 | 64 | 6 |
| 2 | 12 | 640 | 6 | 32 | 5 |
| 3 | 12 | 400 | 5 | 16 | 5 |
| 4 | 24 | 240 | 10 | 16 | 10 |

Solo **Tone 1** with its **S** button and press **Space**. Count four pitches. The last one lasts twice as long as each earlier pitch. Turn solo off and listen again for the exhaust. In **Piano Roll**, look for a staircase with a wide last step. The full effect lasts 60 frames, about one second.

### Save and compare

Return to **PSG Timeline**, leave **Loop preview** off and click **Save**. Select each card and press **Space**. If one layer is missing, check the **M** and **S** buttons on all four rows. If you can hear both sounds but they seem the same size in the waveform, **Peak fit** scales each picture to its own loudest point. Compare the attenuation settings and listen at the same volume.

**Ready for Emulator?** Keep this project. Both effects are available in Sounds. The existing Go asset named `Effect` follows the rename to FireCall. Liftoff is saved in the sound library and still needs an export binding. The jump and launch in the video illustrate the plan. **Build & Play** still runs the plain starter screen until we add the game code.

## Episode 7 · Escape from Earth

[Watch episode 7 on YouTube](https://www.youtube.com/watch?v=8jnp7jk_g9w&list=PLKouJZgrvwW4)

The hatchling clears the fire dinosaur, lands safely and leaves his lunch behind. Is the jump wrong, or is the berry in the wrong place? Repeat the jump with one small change to the map. The berry counter in the top left will tell you whether it worked.

![The same jump at reduced speed. The berry on row 18 stays on the ground. The one on row 12 disappears into the counter.](volcano-jump.gif)

### Open the playable checkpoint

Unzip the Episode 7 project pack. In SMS Engine, choose **Open project** and open **Start → The Last Hatchling**. Keep **Finished** for comparison. This copy of the Sounds project includes a Go program, the graphics for the flight and a second sound binding named `LaunchSound`. The game starts in Volcano so you can test the jump straight away. It skips the earlier rooms for now.

Choose **Emulator** and **Skip to Emulator** if the guide appears. Hover over the controls to find [Build & Play](articles/build-and-play/1.md). Click it once. Look for two berries on the ground and a fire dinosaur on the right. A solid green screen usually means you opened the earlier project with the starter program. Check the folder before editing any art.

### Learn the route

1. **Find the danger.** Hold the right arrow without jumping. Listen for FireCall. The hatchling runs into the dinosaur. Release the arrow when you see **CAUGHT**. Press **Z** to try again or click **Restart** while the emulator is running.
2. **Check the controls.** Move a few steps, release the arrow and click **Pause**. Find the tip of the hatchling’s nose. Click **Play**. His nose should be in the same place. **Restart** takes you back to the start of the loaded game.
3. **Jump on the call.** Click **Restart**, then hold **Right**. Tap **Z** just after the warning begins, as the hatchling picks up the first berry. Keep moving right through the jump. Release the arrow when you land and click **Pause** before you leave the room. One berry appears in the corner. The other is still on the ground.

### Change one placement

1. In **Maps**, type **Volcano** in **Find map**. Click the map card, then choose **Entities** on the left.
2. Press **I** and point at the second berry. Read the coordinates in **Inspect**. They should be **X 18, Y 18**. Press **Esc** to leave Inspect.
3. Right-click that berry to select it. Press **M** for Move. Go straight up six cells and click once. Press **I** and hover over it again. Look for **X 18, Y 12**. The placement keeps its original ID when you move it. Read the coordinates above the name.
4. Press **Esc** and click **Save**. Return to **Emulator**. The old game is still paused. [Build & Play](articles/emulator-basics/3.md) puts the saved map into a new ROM. Click it and look for the berry above the slope.
5. Repeat the same jump. Two berries should appear in the upper left. If the berry stays on the ground, check the saved row and rebuild. If the berry is high enough but you get caught, try jumping a little earlier.

### Fly through the gaps

Keep moving right until the hatchling reaches the rocket. At **Z LAUNCH**, release the arrow and tap **Z**. Listen for the rising pitches of Liftoff. Three arrows below the rocket mark the lanes. Each new press moves you one lane.

Try staying in the middle for the first pair of asteroids. At **IMPACT**, press **Z** to retry just the flight. You can practise each move without repeating the volcano.

| When the pair appears | Where the gap is | What to press |
| --- | --- | --- |
| First pair | Left lane | Tap **Left** once and release. |
| Second pair | Middle lane | Once the first pair passes, tap **Right** and release. |
| Third pair | Right lane | After the second pair passes, tap **Right** again. Stay there. |

**ORBIT CLEAR** means you made it past all three pairs. Press **Z** to replay from Volcano, or pause to check your work. Keep the saved project with the berry on row 12. In Logs, you’ll track down a build error and test the rocket’s guns against a much larger threat.

## Episode 8 · The comet test

[Watch episode 8 on YouTube](https://www.youtube.com/watch?v=pDuDeFr5dq4&list=PLKouJZgrvwW4)

A comet is heading for the hatchling’s rocket. You have two new guns to test, but the builder can’t find part of the game. The clue is one extra letter. Use Logs to find it, then prove the fix by firing from two different lanes.

Unzip the Episode 8 pack and open **Start → The Last Hatchling**. This copy of the Emulator project adds the comet, twin shots, sound effects and a shortcut to the fight. The build error in **Start** is deliberate. Keep **Finished** for comparison. Leave your Episode 7 project as it is.

![A failed build points to cmd/comet.go. The starter has an extra s. After the rename, All levels reveals the successful build.](comet-build.gif)

### Read the failure

1. In **Emulator**, skip the first-visit guide if necessary. Hover over the hammer and click **Build** once. It checks the project without starting the game. The status bar says the build failed.
2. Choose **Logs**, then **Skip to Logs** if the guide opens. Press **End**. Find the [latest build entry](articles/log-basics/3.md). The time identifies this attempt. **ERROR** gives its level. **[BUILD]** identifies the source.
3. Open the level menu at the upper right. With all five levels checked, click **All levels** to clear them. Check **Error** and press **Esc**. The other messages are hidden. If you started with a different selection, leave just **Error** checked.
4. Follow the message through any line breaks. The [missing file](articles/build-errors/3.md) is at the end of the path, just before the reason for the failure. On this project, look for `cmd/comet.go`. The folder before `cmd` and the wording of the error can vary by computer.
5. To keep a copy, use **Ctrl+A** and **Ctrl+C**. This copies the visible entries. Check any paths for private information before sharing them. Choose **All levels** and press **Esc** to restore the surrounding messages.

### Check the spelling and rebuild

In your file manager, open the project’s `cmd` folder. Show file extensions if they’re hidden. Compare the two names.

| Where to look | File name |
| --- | --- |
| Latest build error | `comet.go` |
| Start project on disk | `comets.go` |

Rename `comets.go` to `comet.go`. Remove just the **s** before the dot. Keep the file in `cmd` and leave its contents unchanged.

Click **Emulator → Build** again. In **Logs**, press **End** and find **ROM generated**. Compare its time with the earlier error. Set the filter to **Error** again. The old failure is still visible, even though the last build succeeded. Restore **All levels** to see both attempts. If the newest attempt failed, read that message and check that you renamed the file in the project you opened.

### Test the guns

In **Emulator**, choose **Build & Play**. There are five hearts in the upper left. They belong to the comet. The two buttons change jobs when you leave the start screen.

| On screen | Z | X |
| --- | --- | --- |
| Z COMET · X VOLCANO | Start the comet test | Start the longer route at Volcano |
| LEFT · X FIRE · RIGHT | No action | Hold to fire pairs of shots |
| IMPACT or COMET CLEAR | Return to the start screen | No action |

1. **Watch an impact.** Press **Z** and leave the guns alone. The comet descends until it reaches the rocket’s height. At **IMPACT**, tap **Z** to return to the start screen.
2. **Try a miss.** Tap **Z** again, then tap **Left** once. Hold **X** briefly. The blue shots pass to the left of the comet. All five hearts remain.
3. **Line up the guns.** Release **X**. Tap **Right** once and wait for the rocket to reach the middle lane. Hold **X** again. Each pair that hits takes one heart. After five hits the comet breaks apart and **COMET CLEAR** appears. If you run out of time, press **Z** twice, releasing it between taps, and fire from the middle.

### Check the longer route

Press **Z** to return to the start screen and **X** to begin at Volcano. Jump on the warning call, collect both berries and launch. Dodge the three pairs of asteroids with **Left**, **Right**, **Right**, releasing each key between waves. At the comet screen, tap **Z** and try the guns again.

Keep the corrected project for the Go lesson. The hatchling has cleared the route through space. His brothers and sisters are still waiting on the new planet.

## Episode 9 · A family reunion

[Watch episode 9 on YouTube](https://www.youtube.com/watch?v=oE9ptBkcMMs&list=PLKouJZgrvwW4)

The last egg rocks gently between three empty shells. Hatch it, run across the meadow and jump the rock. You should reach a cave. Instead, you’re looking at the egg again. The game knows how to play every room, but it only knows how to visit two of them.

In this lesson you’ll edit one Go file to connect the rooms, decide when the dinosaur can swim and choose where each retry begins. You’ll finish by landing on the planet where his family fled.

![The hatchling repeats the meadow, escapes the cave, tests the mask, swims, launches, fires at the comet and finds three siblings.](family-reunion.gif)

### Start with a short game

1. Unzip `09-go-project.zip`. In SMS Engine, choose **Open project** and pick **Start → The Last Hatchling**, the folder containing `smsengine.json`. Leave **Finished** untouched for comparison. Both contain the art, maps, effects and corrected comet code from the earlier lessons, plus the new rooms and ending. Keep your earlier projects separately.
2. Choose **Emulator → Build & Play**. Tap **Z** and wait for the story to finish. Hold **Right**. Take the first berry, tap **Z** at the rock and keep running past the second berry. When the egg reappears, pause the game.
3. In your file manager, open the starter project’s `cmd` folder. Open `main.go` in a code editor. Leave the six other Go files in place.

The game enters `main` and calls `loadGraphics()` once. The next line, `for {`, starts a loop without a stopping condition. Each pass calls `hatch()` and `meadow()`. Go ignores the two comment lines beginning with `//`. At the closing brace, the loop starts again. That explains the second egg.

### Give the cave its own retry

Replace the two comments below `meadow()` with one line.

```go
for !cave() {}
```

Calling `cave()` plays a whole attempt. If the larger dinosaur catches you, the game waits for **Z** and returns `false`. The exclamation mark reverses that answer. Now the condition is true, so Go runs the empty loop body and checks the condition again. That check calls `cave()` a second time. Escape and the function returns `true`, which makes the loop stop.

Save `main.go` in the code editor. Switch to SMS Engine and choose **Emulator → Build & Play** after each change. In the cave, stop after the first berry. At **CAUGHT**, tap **Z**. You should restart in the cave. Hold **Right** all the way across this time. The egg returns after the cave because you haven’t connected the desert yet.

### Make the diving mask matter

After the cave loop, still inside the outer loop, add three lines.

```go
desert()
beach()
reef()
```

The beach checks the exit before it lets the player enter the water. Look for `canDive` near the top of `main.go`. It currently says `return false`, which would strand even a well-equipped swimmer. Replace that line with the one below.

```go
return mask && berries > 0
```

The mask is a `bool`, a yes or no answer. The berry count is a `uint8`, a whole number from 0 to 255. The comparison `berries > 0` asks whether you have any food. The `&&` operator requires both answers to be true. The beach starts its own count, so the three desert berries don’t count toward this check.

| What you carry to the right edge | What appears | How to continue |
| --- | --- | --- |
| Berry only | GO BACK FOR THE MASK | Walk left to the blue mask. |
| Mask only | GO BACK FOR FOOD | Walk back to the berry. |
| Mask and berry | Z ENTER THE REEF | Tap **Z** to dive. |

Save and build again. Take all three desert berries, jumping at the rock. On the beach, take the berry and deliberately jump over the mask. Check the message, go back for the mask and return to the edge. Underwater, use the arrow keys to collect the first berry low, the second high and the third low again. Reaching the exit with fewer than three lets you swim back for the others. With all three, the game returns to the nest.

### Connect the last five calls

After `reef()`, add a retry loop for `volcano()`. Put `pad()` after that loop so the rocket waits for a successful escape. Give `flight()` and `comet()` separate loops. A collision with an asteroid repeats the flight. An impact during the fight repeats only the comet. Finally, `reunion()` waits for **Z** before the outer loop starts another game.

Here is the complete `cmd/main.go`. A Go formatter may put the empty braces on separate lines. Both forms do the same thing.

```go
package main

// The reef needs both the diving mask and a meal.
func canDive(mask bool, berries uint8) bool {
	return mask && berries > 0
}

func main() {
	loadGraphics()
	for {
		hatch()
		meadow()
		for !cave() {
		}
		desert()
		beach()
		reef()
		for !volcano() {
		}
		pad()
		for !flight() {
		}
		for !comet() {
		}
		reunion()
	}
}
```

Save and choose **Build & Play**. If the build fails, open **Logs**, press **End** and read the newest build error. Compare the named line and the line above it with **Finished → The Last Hatchling → cmd → main.go**. Check the capital **D** in `canDive`, both ampersands and the two closing braces at the bottom. Save your correction and build again.

### Bring the family together

1. **From egg to reef.** Take two meadow berries, outrun the cave dinosaur and collect three berries in the desert. Pick up the beach berry and diving mask. Swim for all three reef berries.
2. **Volcano.** Hold **Right**. When the warning call sounds, tap **Z** to jump over the charging fire dinosaur. If it catches you, tap **Z** again to retry.
3. **Launch.** Run to the rocket. Tap **Z** when prompted. Tap **Left** for the first gap, **Right** to return to the middle and **Right** again for the last gap. Release the key between taps.
4. **Comet.** At **Z FACE THE COMET**, tap **Z**. Stay in the middle lane and hold **X**. The five hearts belong to the comet. Each successful volley removes one. To test the retry, withhold fire until **IMPACT**, tap **Z** to reset the encounter and tap **Z** again to start it.
5. **A new planet.** Watch the rocket land beside three small dinosaurs. The empty shells belonged to the hatchling’s brothers and sisters. Wait for **Z PLAY AGAIN**, then tap **Z** to return to the nest.

### Make the first jump your own

In a copy of **Finished**, open **Maps** and move one meadow berry a single cell along the ground. Keep it on the player’s path. Save the map, build again and try the jump. The game reads the berry’s position from the map each time the room starts. To see how that works, look at `meadow()` in `cmd/trail.go` and follow the call to `walk`.

## Series at a glance

| Episode | Length | Workspace | What you’ll build |
| --- | --- | --- | --- |
| 01 · Colors for the nest | 2:27 | Palettes | Choose the nest and hatchling colors. Save the two active slots. |
| 02 · The first meal | 3:11 | Tiles | Draw the berry, leaves and broken shell on the Nest sheet. Save the three groups. |
| 03 · Out of the shell | 4:57 | Sprites | Make nine poses. Animate the run, hatch, swim and chase. |
| 04 · A hungry pursuer | 4:45 | Entities | Fit hitboxes to the player, berry, mask and pursuer. Mark where the chase will begin. |
| 05 · From caves to the coast | 5:41 | Maps | Build seven rooms. Paint solid ground and place the diving mask on the beach before the reef. |
| 06 · Into the volcano | 4:59 | Sounds | Give the fire dinosaurs a warning call and the rocket its takeoff sound. |
| 07 · Escape from Earth | 4:19 | Emulator | Play through the hazards, launch the rocket and test steering between asteroids. |
| 08 · The comet test | 4:16 | Logs | Locate a build error, fix it and retest the rocket’s guns against the approaching comet. |
| 09 · A family reunion | 6:15 | Go programming | Connect the game rules and ending in Go. Collect food, jump over obstacles and escape the bigger dinosaurs. Require the mask before swimming. Destroy the giant comet before it hits the rocket. Land on the planet where the other dinosaurs fled and reunite the hatchling with his brothers and sisters. |

Open **Help → Episodes** in any workspace to see where it fits. Choose **Back to steps** to continue reading. The [illustrated tutorials](README.md) work offline throughout the series.
