# 5 · Pack for a siege

[Tidewatch](README.md) · [Specialize a tower](04-upgrades.md) · [Recover the pack](#recover-the-pack)

![Four Barnacles caught under blue nets. The Bolt can keep firing while they stand still.](images/05-items/net.png)

Five Barnacles are heading for the light. A Bolt on the bend stops four. Would you spend two coins to fire sooner, freeze the line or let one through? Make a Net, give it a splash and try all three plans.

Open **Practice** after [Lesson 4](04-upgrades.md). Look for **Market** under **Tiles → Editor** and **Net cast** in **Sound**. If either is missing, [recover the badges](04-upgrades.md#recover-the-badges) in the current development build. This gives you a separate copy with the shop and an empty Net frame.

## Weave the Net

1. In **Tiles → Editor**, scroll down one page over **Project tile sets** and select **Market**. Each row holds six items. The blue rim at the top left is the Net.
2. Press **F** to fit the sheet. Point just above the first tile and press **=** until the zoom reads **8×**.

![Find Market below the other sheets, fit it and zoom in on the empty blue square.](images/05-items/market.gif)

*Keep the top and left edges in view. The first pixel inside the sheet is (0,0).*

3. Choose **Background**, **0 · Coast**, **Pencil** and **1 px**. With white ink **6**, drag from **(2,1)** to **(2,6)**. Release and draw a second cord from **(5,1)** to **(5,6)**.
4. Select gold **7**. Drag from **(1,2)** to **(6,2)**, then from **(1,5)** to **(6,5)**. Click **Save**.

![Draw two white cords, cross them with two gold threads and save the sheet.](images/05-items/weave.gif)

*The gold threads should cover all four crossings. If you cut the blue rim, undo the stroke and start one pixel farther in.*

## Give the cast a splash

Open **Sound** and select **Net cast**. The game already plays this effect when you throw the Net. Keep the three tone channels silent. You only need **Noise**. To edit a number, click the field, select its contents with **Ctrl+A**, type the new value and press **Enter**.

1. Select **Step 1**. Keep **White 16**, change **Frames** from 8 to **6** and set **Attenuation** to **8**.

![Set the first white noise step to six frames and attenuation eight.](images/05-items/cast.gif)

*Lower attenuation makes the noise louder. Save the loudest part for the splash.*

2. Click **Duplicate**. On **Step 2** select **64** under **Noise**, keep **White**, enter **9** frames and set attenuation to **6**.

![Duplicate the first step, choose White 64 and make a louder nine-frame splash.](images/05-items/splash.gif)

*Check the timeline for two orange blocks and a total of 15 frames.*

3. Click **Duplicate** again. On **Step 3** keep **White 64**, enter **12** frames and set attenuation to **12**. Press **Space** to listen. Click **Save**.

![Add the quieter twelve-frame tail, play the three steps and save the effect.](images/05-items/fade.gif)

*Look for three steps and 27 frames, about 0.45 seconds. If the tail is louder than the splash, check that the last two attenuation values are 6 and 12 in that order.*

[Listen to the Net cast in the game](audio/05-items/net.wav)

Close and reopen your saved project. Check the four gold crossings and the three noise steps before you play.

## Buy one supply

1. Choose **Emulator → Build & Play**. At the empty left pad, tap **Left** to scout, **Right** once for **5 BARNACLE**, then **Down** for **REFIT**. You have **11** coins.
2. Press **Z** to check the Bolt price, then **Z** to spend six coins at the bend. At **START**, press **Right** once more for **R PACK**. Release each button and wait for the prompt between presses.

![Build the saved project, scout Barnacles, buy a Bolt on the bend and open the pack with Right.](images/05-items/openpack.gif)

*NET is the current offer. OIL on the right is next. The price is two coins for every item.*

3. Tap **Z** for **TAKE** and **Z** again to buy. Look for your woven tile beside **Z** and **03** coins at the top.
4. Try **Down** for **FITTING**. Inspect **Lens** with **Z**. Cancel with **X**. Press **Down** to see **CHARM**, then **Up** twice to return to **SUPPLY**.

![Buy a Net, inspect a Lens without spending and cycle through the three rows.](images/05-items/buynet.gif)

*Left and Right cycle through six offers. Up and Down change rows. X backs out one step. You should still have three coins.*

## Catch the line

1. Press **X** to leave the pack, then **Z** at **START**. Release it. The Net stays beside **Z** until you use it.

![Close the pack and send the wave. The supply stays in the first slot.](images/05-items/sendnet.gif)

*Use Button 1 for Z and Button 2 for X on a controller.*

2. Watch the first Barnacle reach the Bolt. As the **second shot** takes it out, tap **Z** again. Listen for the splash. The Net vanishes from your pack and blue mesh flashes over the survivors. The Bolt keeps firing.
3. Check the beacon. A well-timed throw leaves **eight coins and two hearts**. Press **Z** after the result to retry with eleven coins. This time throw as soon as the wave starts. Where are the walkers when the Net wears off?

## Compare three ways to spend two coins

Retry after each result. Buy the same Bolt with **Z, Z**. Press **Right** at **START** to open the pack. For each experiment buy just one item with **Z, Z**, press **X** to leave and **Z** to start.

| Plan | From the first offer | What to look for | Coins | Hearts |
|---|---|---|---:|---:|
| Bolt alone | Skip the pack and start | The last walker gets through | 9 | 1 |
| Net, early | Stay on Net | The line stops out of range | 7 | 1 |
| Net, at the second shot | Stay on Net | All five fall | 8 | 2 |
| Lens | Down | The first shot lands two tiles earlier | 7 | 1 |
| Anchor | Up, Right | The last walker slips through without hurting the beacon | 7 | 2 |

Each kill pays one coin. The Anchor saves a heart without earning the last coin. The Lens stays on the gun for the next wave. A used Net is gone.

## Fill the other slots

Try these on separate retries. You can buy two of the same supply. Attempt a third and look for **PACK FULL**. Press **X** to dismiss the warning. If you use **Oil** at full health, its icon stays put. Try again after the first leak.

| Supply · Z or X | When to use it |
|---|---|
| Net | Hold the column for 144 ticks while the tower fires. Wait for it to wear off before throwing another. |
| Oil | Restore one heart, up to two. |
| Flare pot | Reveal Inklings for 180 ticks. A flying Ray still needs a Flare tower. |
| Mine | Arm a two-point hit on the first walker at least 100 pixels along the route. |
| Horn | Break the Conductor link or interrupt a Mender for 144 ticks. |
| Spare fuse | Clear an active Jammer blackout for the rest of the wave. |

A fitting needs a tower. At its price prompt use **Left / Right** to choose **G** for gun or **D** for Drum. An empty pad gives **NO TOWER**. The Drum passes its bonus to the gun. **SWAP** moves an existing fitting between towers for free, exchanging fittings if both sockets are full. **REPLACE** costs two coins and discards the old item. Selling a tower also removes its fitting.

| Fitting · one per tower | Effect |
|---|---|
| Lens | Extend the usual firing range by 16 pixels. |
| Spring | Shorten the reload by six ticks. |
| Compass | Aim at the enemy with the most health in range. Break ties by progress. |
| Hook | Pull the first target back one tile once per wave. |
| Copper wire (COPPER) | Hit one more enemy within 24 pixels of the target. Try a tight line of Barnacles. |
| Salt tip | Keep a Mender from healing its partner. |

**C** holds one charm. Buying a different one replaces it. To try the Shell, press **Up** at **START** before your first refit wave to switch to the Harbor Crab and its escorts. Press **Up** again to return to your chosen group.

| Charm | Effect |
|---|---|
| Purse | Start the wave with at least three coins and survive to earn one extra. |
| Anchor | Forgive the first leak of each wave, including a Leech's theft. |
| Shell | Lose one heart instead of two if the Harbor Crab reaches the door. |
| Medal | Recover the extra coin normally lost when selling a tower from an earlier wave. |
| Chart | See the next two groups under **NEXT TWO** while browsing the pack. |
| Lantern | Shorten reload by five ticks for the gun on the bend. |

## Carry a defense forward

Try **Frost** at the bend against Barnacles. It costs four. Buy a **Net**, **Lens** and **Purse**. Check for one coin and icons at **Z**, **G** and **C**. Throw the Net as the group enters range. Can you keep both hearts? To earn interest on a retry, leave out the Lens and start with three coins.

With a heart left, **Right** at **R NEXT** advances to the next scouting encounter. Take your towers, upgrades, remaining hearts, unused supplies, fittings and charm. Add two coins, up to a starting balance of 75. The Harbor Crab follows the Conductor, then the list starts over with Skitters.

A new tower sells for its full price including upgrades. A carried tower normally sells for one coin less. Check the refund before confirming. **Z** at a result retries from the beginning of that wave's planning. **Down** during refit planning leaves the run and returns to scouting.

## Recover the pack

Choose **Open folder → Tidewatch · Tower defense → Recover Tidewatch → 5 · Pack for a siege**. Keep the fresh name and choose **Open as new practice**. Check **Market**, **Net cast** and the Net offer in the game. The project keeps the earlier pier, Mortar, walk and badges. The coins and inventory belong to the current play session.

[Next · Bring the fleet home](06-fleet.md) · [Return to Tidewatch](README.md) · [Review the twelve encounters](03-enemies.md#try-all-twelve-encounters)
