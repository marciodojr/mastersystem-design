# 3 · Read the next wave

[Tidewatch](README.md) · [Choose a tower](02-towers.md) · [Recover the walk](#recover-the-walk)

![Four pink Skitters walk toward the Bolt at the bend, wearing the two new Dart poses.](images/03-enemies/patter.png)

The orange Skitters have a new walk. You'll build it from two poses, give it to the whole group and try twelve short fights. Watch for a pod that splits in two. Which tower can hit both hatchlings before they reach the light?

Open **Practice** after [Lesson 2](02-towers.md). Look for **Skitter A** and **Skitter B** in **Sprites**. If you have an older preview without those cards, [recover the towers](02-towers.md#recover-the-towers) in the current development build. Your older project stays in its folder.

## Make two poses

A **pose** is one still picture. Each Dart pose fits on one 8 × 8 tile. The first has its feet apart and the second tucks them in.

1. Open **Sprites** at the top, then **Sprites** on the left. Under **Sprite source**, choose **Groups**. Leave **All tile sets** selected and type **Dart** in **Find group**.
2. Select **Dart A**. Click the **+** in **Project sprites** at the bottom. Look for the new card beside Skitter B. Leave the part at **(0,0)**.
3. Choose **Dart B** in the group picker. Click the bottom **+** again. Check for four cards. Save with **Ctrl+S** or **Command+S** on Mac.

![Filter the groups to Dart and create two single-part sprites with the plus above the cards.](images/03-enemies/poses.gif)

*If both pictures end up in one pose, undo the stamp. Click the plus above the cards after each selection. A click on the canvas adds to the active pose.*

## Make the feet move

1. Choose **Animations** on the left. Click **Dart A** in the bottom row. Hold **Shift**, click **Dart B** and release Shift. Check the order numbers on the two cards.
2. Click the **+** beside the sprite browser. Find **New animation** with two blocks of **8 t** each. The **Loop** arrow should be on.
3. Click the pencil in the **top** toolbar. Type **Patter** and press **Enter**. Move the pointer over the preview. Press **Space** to play and again to pause. Save.

![Select both Dart cards with Shift, create the animation, rename it Patter, play, pause and save.](images/03-enemies/anim.gif)

*One tick is one refresh of the game. The feet change every eight ticks. Keep both frame offsets at (0,0) so the body stays level.*

## Give Skitter the new walk

1. Open **Entities** and select **Skitter**. Under **Definition**, open **Graphic**, type **Patter** and choose **Animation · Patter** with **Enter**.
2. Click **Next frame** above the preview. Check that the feet change inside the same yellow square. Keep the hitbox at **(0,0)** and **8 × 8**.
3. Expand **Used in maps** if necessary. Look for one placement at **Lantern Pier (1,14)**. Save, close, then reopen **Practice** and check **Patter** again.

![Assign Animation Patter, step to the second frame, check the entrance and save.](images/03-enemies/actor.gif)

*Leave Kind on Player. Tidewatch uses that spawn to select a walk. The supplied rules send a whole column from the same entrance. The first Solid plank is one cell to the right at (2,14).*

## Catch a still picture

1. In **Entities**, change **Graphic** to **Sprite · Dart A**. Save. Choose **Emulator → Build & Play**. The pier appears with **CHECK WALK**. The game needs two frames before it can release a Skitter.

![After reopening, select just Dart A. Build and see CHECK WALK in the game.](images/03-enemies/mistake.gif)

*Dart A looks right in the square. The missing second frame is easiest to spot in the Graphic field.*

2. Click **Pause** in Emulator. Go back to **Entities → Graphic**. Select **Animation · Patter**. Save, return to **Emulator** and choose **Build & Play** again. Check for **BUILD BOLT** and six coins.

![Pause playback, restore the animation and rebuild to return to the ordinary shop.](images/03-enemies/repair.gif)

*Still seeing CHECK WALK? Check the single placement, two looping frames and one part per pose. Each hold can be 1–255 ticks. Keep part and frame offsets at zero.*

## Scout before buying

Scouting lends you towers for one fight. The practice purse starts at **three coins**. You can switch defenses and repeat the wave without spending anything. Use the arrow keys, **Z** and **X**, or the D-pad and controller buttons **1** and **2**. Release each button between taps.

1. With both pads empty and the arrow over the left pad, press **Left**. Find the enemy name at the top, its picture on the first plank and the stars along its route. The bottom right names the loan. A Bolt is already standing at the bend.
2. Tap **Right** three times. Stop on **POD 3 FRY**. The yellow pod leads three small fry. The loan changes to **COIL**.
3. Tap **X** for **BEND BOLT**. Compare the tower on the pad. Tap **X** again for **COIL** and press **Z** to send the group.

![Enter scouting from the empty left pad, find the pod and switch between a Bolt and a Coil before sending the wave.](images/03-enemies/scout.gif)

*Left and Right wrap around the list. During a fight the towers fire automatically. Wait for the result before pressing Z to return to the same preview.*

![The pod has opened. Two hatchlings travel side by side just ahead of the three fry.](images/03-enemies/split.png)

4. Watch the coin total jump from three to four when the pod opens. The two hatchlings are level with each other. The Coil can strike both. Stop the five remaining enemies and you'll reach **nine coins and two hearts**.
5. Press **Z** to retry, **X** for the plain Bolt and **Z** to play. One hatchling slips through. Look for **eight coins and one heart**.
6. Press **Z** to return to the preview. Press **Up** to exit to the shop. Your six coins and two empty pads return.

## Try all twelve encounters

Enter scouting again with **Left**. Each **Right** moves down one row. The suggested defense is on when you enter. **X** switches between it and a plain Bolt. That choice carries over when you change rows. The last column gives the result with the plain Bolt. With the suggested defense you can keep **both hearts** every time.

![The twelve preview sprites in scouting order. The first row shows Skitter, Barnacle, Shellback and Broodpod. The second shows Ray, Inkling, Mender and Courier. The third shows Jammer, Burrower, Leech and Conductor.](images/03-enemies/visitors.svg)

| Enemy | What to watch | Suggested defense | Plain Bolt |
|---|---|---|---|
| Skitter | The last walker runs out of range on the straight. | Bolt at the bend covers the climb. | 1 heart |
| Barnacle | Five crowd together, only 12 pixels apart. | Mortar hits the next one in the same blast. | 1 heart |
| Shellback | The shell turns away light shots. | Chisel breaks the shell. Two more hits finish the walker. | Light out |
| Broodpod | The pair splits off at the same point on the road. | Coil hits both hatchlings. | 1 heart |
| Ray | The last stars cut across the water toward the door. | Flare can hit a flier on the shortcut. | Light out |
| Inkling | A ripple hides the body. | Flare reveals the target inside its range. | Light out |
| Mender | A white cross flashes behind the wounded leader. | A Bolt with Salt Tip prevents healing. | Light out |
| Courier | A lone courier doubles its speed on an empty lane. | Frost slows it. Drum shortens the wait between shots. | 1 heart |
| Jammer | A yellow flash warns that the gun will fall silent. | A Drum with Ward protects the Bolt. | 1 heart |
| Burrower | A down arrow marks where the ripple surfaces. | Put the Bolt at the bend, beyond the exit. | Light out |
| Leech | A leak steals a coin as well as a heart. | A Net catches the pair while Frost keeps firing. | 1 heart |
| Conductor | A pair of blue shields flashes over the walkers. | Frost breaks the link on its first hit. | Light out |

**Chisel**, **Ward**, **Salt Tip** and **Net** come fitted or ready to use in these trials. The Net opens automatically when the leader reaches the bend approach. The regular six-coin shop still sells base towers.

## Try your own rhythm

The [poses](../smsengine-workspace.md#create-sprites-and-entities) share their source tiles. Every Skitter uses the same [entity definition](../smsengine-workspace.md#edit-entity-definitions). To share the tiles, poses and walk together, save **Practice** and choose **Open folder → Save a project copy**. Name it **Patter timing**, choose **Save a copy** and open it from **Recent projects**. Practice stays available with the original timing.

In the copy, open **Sprites → Animations** and select **Patter**. Select just the first block and set **Frame → Duration** to **3** ticks. Select just the second and set it to **11**. Keep Loop on. Save and rebuild. Watch which pose lasts longer. Compare the Skitter fight again. The walk still takes 16 ticks, and the enemies travel at the same speed. Reopen **Practice** to return to the two eight-tick poses.

## Recover the walk

Choose **Open folder → Tidewatch · Tower defense → Recover Tidewatch → 3 · Read the next wave**. Keep the fresh name and choose **Open as new practice**. Check **Skitter · Patter** in Entities and the moved bend in Map. Build and press **Left** on the first pad. Your earlier folder remains available through **Open project**.

[Next · Specialize a tower](04-upgrades.md) · [Return to Tidewatch](README.md) · [Compare tower prices and cooldowns](02-towers.md#test-the-six-roles)
