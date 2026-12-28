# 4. Keep the astronaut’s boots planted

[Course](README.md) · [3. Maps](03-maps.md) · [Sprite controls](../smsengine-workspace.md#create-sprites-and-entities) · [Animation controls](../animation-workspace.md) · [Finished checkpoint](#recover-the-finished-poses)

Picture the white square you steered across Shoal in [Lesson 3](03-maps.md#fly-your-maps). The astronaut is twice as wide. If you put his left boot where the square starts, his whole body will lean to one side. How can he turn around without jumping sideways?

![Four astronaut strides face right and left above two aliens, a ration pack and a cylinder. Each gold box marks the same size contact cell.](images/04-sprites-and-animations/crew.svg)

*The gold dot marks the origin. The square stays put as the boots spread apart. The alien and both supplies fit in one square each.*

A **sprite** is a drawing you can move independently of the map. In SMS Engine you arrange 8 × 8 tile **parts** to make a still **pose**. The astronaut takes four parts. Each alien pose takes one. An **animation** is a list of frames. Each frame points to a pose and says how long to show it. The same pose can appear in several frames without copying its pixels.

You’ll make eight poses, two walks and a patrol. Keep the ration pack and oxygen cylinder still. You’ll give them pickup behavior in Lesson 5.

## Open a copy of your maps

Use the [course folders](README.md#set-up-your-own-copies) and terminal from Lesson 3. Save the whole project and close the editor. Start from **maps**, the project with three rooms, before you made the separate flight demo. If you skipped Maps, [recover the finished maps](03-maps.md#recover-the-finished-maps) and close the window.

```sh
poses=$(mktemp -d "$course/poses.XXXXXX")
cp -R "$maps/cmd" "$maps/smsengine.json" "$poses/"
echo "$poses"
"$course/smsengine" project open --library-dir "$course/library" "$poses"
```

Keep the path printed by `echo`. Throughout this lesson, **Save** means the disk at the top of the window or **Ctrl+S**. Use Command for Ctrl on macOS. The **Save sprite** disk at the bottom saves one pose. Use the top disk to include the animations and shared artwork.

## Make the first pose

1. Click **Sprites** at the top. Choose **Sprites** on the left, then **Groups** under **Sprite source** on the right.
2. Open **All tile sets** and choose **Crew**. Hover over the first miniature until you see **Stride A**. The [eight Crew groups](02-tile-grids.md#crew) marked **Pose only** in Tiles are available here even though Map hides them.
3. Click **Stride A**. Check for a 2 × 2 group and four parts. Click **+** in **Project sprites** at the bottom. Hover first to check **Create sprite from Stride A**. Clicking the canvas would stamp onto the active pose.
4. Look for **Stride A** in the bottom row. The editor switches to **Edit** and selects all four parts. Keep them selected for the next step.

![Sprites opens the group picker. Left clicks choose Crew, Stride A and the plus in Project sprites. Four parts appear together.](images/04-sprites-and-animations/crew.gif)

*The new sprite takes the group’s name. Its four parts reference the original Crew tiles.*

Leave the upper-right palette on **Game · Map 1**. This shows the game’s slot 1, **Suit**, from [Lesson 1](01-palettes.md#fill-in-both-palettes). Look for a cyan visor on the right, an orange pack on the left and clear space around the helmet. Expand **Sprite details** to see four patterns and 128 bytes. The slashed swatch is transparent ink **0**. Ink **1** draws solid black. If the colors look wrong, restore **Map 1** and check **Palettes → Game palettes**. A temporary preview choice doesn’t change the game.

If creation fails with a pattern warning, the editor needs the exact tile orientation in slots **0–255**. Return to [allocating Crew](02-tiles.md#make-the-poses-available-to-sprites) or recover the Maps checkpoint. Check both left-facing groups too.

## Center the boots

The **origin** is the cross at **(0,0)**. In this game it represents the top-left corner of the 8 × 8 cell used for movement and contact. Each part has an **offset** from that point to its own top-left pixel. X increases rightward and Y increases downward.

1. Hover over the lower-left part. Below the canvas, read **Part offset (0, 0)**. The group starts with that whole tile to the right of the cross.
2. Hover over the magnet in the top toolbar. If **Snap** is highlighted, click it once to turn it off. Snap would move the parts in eight-pixel steps.
3. With all four parts selected, hold the left mouse button on the lower-left part. Drag straight left by **four drawing pixels**, half a tile. At 8× zoom that’s 32 screen pixels. Stop when the offset reads **(−4, 0)**. Release the mouse.
4. Press **Esc** to clear the selection. Hover over each part and compare the offsets below. Save.

![Snap turns off. A left drag moves the four selected parts left together. The mouse releases, Esc clears the selection and Ctrl+S saves the pose.](images/04-sprites-and-animations/boots.gif)

*The cross now cuts through the lower-left tile. The helmet stays eight pixels above the boots.*

| Part in the drawing | Before the drag | After the drag |
|---|---|---|
| Helmet, left | (0, −8) | (−4, −8) |
| Helmet, right | (8, −8) | (4, −8) |
| Boots, left | (0, 0) | (−4, 0) |
| Boots, right | (8, 0) | (4, 0) |

**Only one boot moved?** Press **Ctrl+Z**. Turn on **Move pose** in the top toolbar, check that Snap is off and drag again. **Move pose** moves every part together. Turn it off afterward. If the drag is still in progress, **Esc** cancels it.

## Assemble the remaining seven poses

Choose each group in **Crew** and click the bottom **+** once. Work down the table so the pairs end up next to each other. Repeat the four-pixel drag on each new astronaut. Leave every single-tile pose where it starts, at **(0,0)**. Save when the eight cards are present.

| Sprite and group | Crew top-left tile | Pattern slots in reading order | What to check |
|---|---|---|---|
| Stride A | (0,0) | 17, 18, 22, 23 | Facing right, feet close together |
| Stride B | (2,0) | 19, 20, 24, 25 | Facing right, feet apart |
| Alien A | (4,0) | 21 | Raised antennae |
| Alien B | (4,1) | 26 | Lower body position |
| Ration | (4,2) | 31 | Red pack with a white label |
| Cylinder | (4,3) | 36 | Blue tank with a cap |
| Stride left A | (0,2) | 27, 28, 32, 33 | Facing left, feet close together |
| Stride left B | (2,2) | 29, 30, 34, 35 | Facing left, feet apart |

The course checkpoint and [finished game](../../../romkit/examples/redsuns/README.md#what-you-can-edit) both keep Crew in pattern slots 17–36. Choose by group name. Scroll over **Project sprites** to see hidden cards or drag the handle above them upward.

**Check the mirror.** Compare Stride A with Stride left A, then compare the two B poses. [Lesson 2](02-tile-grids.md#crew-row-2) supplies both complete mirror images. A pixel at X becomes **7 − X** about the middle of the boot cell. For example, the column at −4 moves to 11. The left and right tiles trade places and the pixels inside each tile reverse too. The four part offsets stay the same. The visor should lead and the pack should trail in both directions. If only half the helmet turns, check the whole 16 × 16 drawing in Crew.

## Make Walk

A **tick** is one display refresh, about 1/60 of a second for this game. A frame’s **duration** is the number of ticks it stays visible. **Loop** returns to the first frame when the last hold ends.

1. Choose **Animations** on the left. Scroll the bottom browser to the first two poses. Click **Stride A**, hold **Shift**, click **Stride B**, then release Shift. Look for **1** on A and **2** on B. A plain click starts a fresh selection. For nonadjacent poses, Ctrl-click the second card.
2. Click **+** (**Create animation**) beside the bottom list. Use the plus itself. The small arrow next to it opens the generator. Check for **New animation**, two blocks of **8 t** and **16 ticks** in total.
3. Hover over the pencil in the **top** toolbar. Click **Rename**, type `Walk` and press **Enter**. The pencil beside the sprite cards in Sprites edits a pose name.
4. Check the highlighted **Loop** arrow beside the playback buttons. Under **Animation**, keep **Origin**. Under **Frame**, leave **Offset** at **0,0**. The part offsets already position the boots. Save.

![Click Stride A and Shift-click Stride B. The plus creates two ordered frames. Rename in the top bar accepts Walk with Enter.](images/04-sprites-and-animations/walk.gif)

*The numbered cards below supply the poses. The two wider blocks above them control the timing.*

## Play, pause and scrub

1. Collapse the **Animations** heading on the right to make room for the frame settings. Hold **Ctrl** and roll the wheel up over the preview to enlarge the astronaut. Release Ctrl.
2. With no text field active, press **Space** to play. Watch the boots separate and come together. Press **Space** again to pause.
3. On the numbered ruler just above the blocks, hold the left mouse button and drag from tick **7** to **8**. Release. Tick 7 shows Stride A. Tick 8 is the first tick of Stride B. **Home** returns to frame one. **Right** advances one frame.

![Ctrl and Wheel up enlarge the astronaut. Space plays and pauses Walk. A left drag on the ruler crosses from tick 7 to tick 8.](images/04-sprites-and-animations/preview.gif)

*The playhead crosses the seam between the two frames. The visor stays level while the feet move.*

### Fix a drifting frame

1. Pause on **Stride B**. Click the overlapping circles in the top toolbar until **Onion** shows the previous frame. The faint suit is Stride A.
2. Press **Shift+Right** once. The selected frame moves right one pixel. **Frame → Offset** reads **1,0**. Compare the two helmet edges.
3. Click **Reset** beside Offset. The edges line up again at **0,0**. Save, then cycle Onion back to off.

![Onion shows Stride A behind B. Shift+Right moves the second frame one pixel. Reset aligns the helmets again and Ctrl+S saves.](images/04-sprites-and-animations/drift.gif)

*Reset changes this frame only. If both frames sit too far to one side, check the part offsets in Sprites.*

## Time the alien and give the astronaut a left turn

Make **Patrol** and **Walk left** with the same selection, plus and rename steps. Use the names below, including the space in **Walk left**. Every loop uses **Origin**, zero frame offsets and **Loop** on.

| Animation | Frame 1 and duration | Frame 2 and duration | First tick of frame 2 | Loop length |
|---|---|---|---|---|
| Walk | Stride A · 8 | Stride B · 8 | 8 | 16 ticks |
| Patrol | Alien A · 16 | Alien B · 16 | 16 | 32 ticks |
| Walk left | Stride left A · 8 | Stride left B · 8 | 8 | 16 ticks |

**Patrol needs longer holds.** The plus creates two eight-tick frames. Change the two existing blocks together.

1. With **Patrol** open, collapse the **Animations** list if necessary. Click the **Alien A** block on the timeline. Shift-click the **Alien B** block. Release Shift. Look for **Duration · 2 selected** under **Frame**.
2. Click **Duration**. The field above the preview contains `8`. Press **Backspace** to clear it. Type `16` and press **Enter**. If you see `816`, press Esc and start the edit again.
3. Verify **16 t** on each block and **32 ticks** above the preview. Save. Changing **Animation → Default** affects future frames. **Frame → Duration** changes the selected ones.
4. Press **Space** to watch the antennae, then pause. Scrub to ticks **15** and **16**. Alien A changes to Alien B on 16.

![The two timeline blocks are selected with Shift. Backspace clears 8. Typing 1 and 6 and pressing Enter changes both durations to 16 before Ctrl+S.](images/04-sprites-and-animations/hold.gif)

*Patrol now takes twice as long as Walk. A pending number stays in the field until you press Enter.*

For **Walk left**, scroll the bottom list to the last two cards. Click **Stride left A**, Shift-click **Stride left B**, click **+** and rename the new animation. Leave both durations at 8. Press **Space** and check that the cyan visor stays on the left through both poses. Pause and save the whole project.

## Reopen and inspect the loops

Close the editor, reopen the same folder and choose **Sprites → Animations**.

```sh
"$course/smsengine" project open --library-dir "$course/library" "$poses"
```

1. In the right-hand **Animations** list, open **Walk**, **Patrol** and **Walk left** in turn. Expand **Ungrouped** if necessary. For each one, press **Home**, then **Right**. Check the names and holds against the table. Pressing Right here advances the timeline even if the astronaut faces left.
2. In the bottom browser, find **Ration** and **Cylinder**. They should still be separate one-part sprites. Neither belongs in a walking loop.

![The reopened list shows all three sequences. Ctrl and Wheel up enlarge the preview. Right advances Walk, Patrol and Walk left to their second frames.](images/04-sprites-and-animations/reopen.gif)

*The saved project remembers the timings. Preview zoom can be set again after reopening.*

### Check the sprite budget

1. With **Walk left** open, roll the wheel down over the right panel margin until you can see **SMS inspector**. Click **Parts** in the top toolbar to outline the four tiles. Compare both frames with Home and Right.
2. Check the dimensions, part count and **peak** number of parts crossing a single horizontal line. The palette strip below the numbers should match Suit. Look for **0 flagged**.

![Wheel down reveals SMS inspector. Parts outlines the helmet and suit. Home and Right compare the two left-facing poses.](images/04-sprites-and-animations/inspect.gif)

*Four parts form one astronaut. Only two of them cross any one horizontal line.*

| Loop | Frame size | Parts per frame | Peak per line | Distinct pattern slots across the loop |
|---|---|---|---|---|
| Walk or Walk left | 16 × 16 | 4 | 2 | 8 |
| Patrol | 8 × 8 | 1 | 1 | 2 |

The Master System allows **64 sprite parts in the scene** and **8 on one scanline** in this mode. The inspector checks one sequence. Count the other actors too. On Cinder, the astronaut, one alien and two supplies need **4 + 1 + 1 + 1 = 7** parts. Even if they all line up, the busiest row needs **2 + 1 + 1 + 1 = 5**. The parked rocket uses map tiles. At liftoff the game hides those actors before showing the flying rocket.

## Try the controls on Cinder

Your **poses** project still runs the starter’s color strips in **Build & Play**. Use the animation preview to check your edits. To see how the game chooses between these poses, close the editor and open your [full game copy](README.md#escape-from-cinder) from setup.

```sh
"$course/smsengine" project open --library-dir "$course/library" "$course/cinder"
```

1. Choose **Emulator → Build & Play**. Press and release **Z** (Button 1) at Earth. Wait until you land on Cinder and see **GET BOTH**. Walk two cells left from the hatch, then release the arrow. The astronaut rests on **Stride left A**.
2. Walk down one cell. His visor still points left. Walk right two cells. The pack switches sides and he returns to **Walk**.

![The D-pad and arrow-key labels follow the astronaut as he turns left, stops, moves down and turns right on Cinder.](images/04-sprites-and-animations/turn.gif)

*Watch the orange pack during the downward step. It stays on the right until the astronaut turns right. The replay is slowed so you can follow the turn.*

In [the movement code](../../../romkit/examples/redsuns/cinder/cmd/game.go), `walk` changes `facingLeft` only when a horizontal step succeeds. Each eight-pixel step switches the stride. Stopping selects pose A again. In [the drawing code](../../../romkit/examples/redsuns/cinder/cmd/crew.go), `drawActors` chooses the pair for that facing and draws the four parts around the boots. The full game reads its own pose references and changes them with distance traveled. A longer editor hold in your project won’t slow that separate game.

## Share a copy and try a change

Poses share tile art, and animation frames share poses. Editing a source tile can change every pose that uses it. To adjust just one appearance, edit the frame’s duration or offset. The [shared library](../use-asset-library.md) publishes palettes, Tile Sets and sounds. Sprites and animations travel with the project.

1. Close the editor. Copy the saved project and its **cmd** folder together. This copy has the palettes, tile pixels, groups, maps, poses and timelines. The generated **build** folder can be left behind.

   ```sh
   share=$(mktemp -d "$course/poses-share.XXXXXX")
   cp -R "$poses/cmd" "$poses/smsengine.json" "$share/"
   "$course/smsengine" project open --library-dir "$course/library" "$share"
   ```

2. In the copy, open **Walk left**. Select only its second block. Change **Frame → Duration** from 8 to **12**. Confirm with Enter and save. Can you predict the length before looking at the header?
3. Check for **20 ticks**. **Walk** should still take 16. Press **Ctrl+Z** once and save again to restore the eight-tick hold. Keep the original **poses** folder for the next lesson.

## Recover the finished poses

After [setup](README.md#set-up-your-own-copies), use this checkpoint to [inspect all three loops](#reopen-and-inspect-the-loops) or start the next lesson.

```sh
poses=$(mktemp -d "$course/poses.XXXXXX")
cp -R romkit/examples/redsuns/starter/cmd "$poses/"
cp romkit/examples/redsuns/checkpoints/04-sprites-and-animations.json "$poses/smsengine.json"
echo "$poses"
"$course/smsengine" project open --library-dir "$course/library" "$poses"
```

In [Lesson 5](05-entities.md) you’ll use **Walk** for the astronaut, **Ration** for food and **Cylinder** for oxygen. Keep all three maps free of placements until then.

[Course](README.md) · [3. Maps](03-maps.md) · [Composing animations](../animation-workspace.md) · [5. Entities](05-entities.md)
