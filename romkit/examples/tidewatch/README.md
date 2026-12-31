# Tidewatch · Lantern Pier

![A Bolt facing the Harbor Crab and four chilled Skitters on the pier](../../../docs/guides/tidewatch/images/storm.png)

Open a copy of [starter](starter) with SMS Engine and choose **Emulator → Build & Play**. The beacon bell sounds when the pier appears. Play the [first wave](../../../docs/guides/tidewatch/first-wave.md) to hear the shop, wave horn, tower shots and result. Edit these effects in **Sound**. **Down** on the pier toggles visual effects only.

The [route reader](starter/cmd/route.go) follows Solid planks. The two pad ranges live in [game.go](starter/cmd/game.go). [The shop](starter/cmd/towers.go) sets the price and cooldown for each tower. The editor holds the tiles, two palettes and map. Work on a copy so you can replay the original.

| While planning | Keyboard | Controller |
|---|---|---|
| Select a pad or Send wave. In the shop, cycle through towers | Left / Right | D-pad left / right |
| Open the shop, confirm a purchase or sale, or start the selected wave | Z | Button 1 |
| Cancel the purchase or undo a placed tower for a full refund | X | Button 2 |
| Cycle through four Skitters, the Harbor Crab with four escorts, and a Ray with an Inkling | Up | D-pad up |
| Toggle the spark and chilled colors | Down | D-pad down |
| After a result, return to planning with six coins and two hearts | Z | Button 1 |

Release each button between presses. Building selects **Send wave** automatically. Once the wave starts, watch the Bolt pick the leader and collect a coin per kill. Try three plans from the initial screen, pressing **Z** once to retry between experiments.

- **Right, Right, Z** sends the wave unopposed. The second leak puts the light out.
- **Z, Z, Z** guards the straight. One Skitter gets through.
- **Right, Z, Z, Z** guards the bend. All four fall before reaching the light.

Press **Up** before the last sequence to try the storm. The slowed column turns blue and the crab takes three hits. Retry keeps your wave and effects choices.

## Move the bend

[Lesson 1](../../../docs/guides/tidewatch/01-pier.md) edits the coast and moves the bend through the Map workspace. To check the finished lesson from a checkout, copy [the checkpoint](checkpoints/01-pier.json) over the manifest in a **copy** of starter. The [lesson replay](../../../docs/milestones/170-draw-the-pier.md) includes the new image hashes and repair cases.

## Choose a tower

[Lesson 2](../../../docs/guides/tidewatch/02-towers.md) draws the Mortar and its range marker. Try **Z, Left, Z** to buy a Drum. Press **Left, Z** to open the bend shop. Four coins remain, so the six-coin Bolt is too expensive. Tap **Right, Right, Z** for Frost and **Z** to begin. Find the saved art in [the second checkpoint](checkpoints/02-towers.json).

## Scout twelve enemies

[Lesson 3](../../../docs/guides/tidewatch/03-enemies.md) changes Skitter’s graphic to Patter in [the third checkpoint](checkpoints/03-enemies.json). The [walk reader](starter/cmd/walk.go) takes two looping, single-part poses and their durations from the entity just before the first plank. Keep the spawn at (1,14). The game displays **CHECK WALK** if the graphic is a still pose or the walk does not fit the lesson.

On an empty pier tap **Left** from the first pad. Use **Left** and **Right** to scout each group. Press **X** to compare the loan with a plain Bolt, **Z** to play and **Z** after the result to retry. Tap **Up** in the preview to leave. Each trial has three starting coins. Every kill earns one. The [encounter table](starter/cmd/scout.go) selects the defense and the [enemy rules](starter/cmd/enemies.go) handle movement, armor, healing and splitting. The [replays](../../../docs/milestones/172-read-the-wave.md) compare all 24 plans.

## Specialize a tower

In a scouting preview, **Down** opens a separate eleven-coin budget. Buy a tower, return to its pad and press **Up** for the [upgrade menu](starter/cmd/refit.go). Compare both branches with **Left / Right**. **Z** buys the first rank for one coin or the second for two. **X** cancels. While planning, **Z** on an occupied pad previews the full refund. **Down** returns to scouting. Retry restores the eleven coins and the selected group.

[Lesson 4](../../../docs/guides/tidewatch/04-upgrades.md) paints the Bolt badges in [the fourth checkpoint](checkpoints/04-upgrades.json). [The combat rules](starter/cmd/upgrades.go) implement the 24 upgrades. The starter and checkpoints now use the 64 KiB Sega cartridge layout. Keep the entire image when loading the game. [Compare the replays and budget](../../../docs/milestones/173-specialize-a-tower.md).

## Pack for a siege

At **START** in refit, press **Right** for the [pack](starter/cmd/pack.go). **Up / Down** changes rows, **Left / Right** changes offers, **Z** inspects and confirms, and **X** cancels or leaves. Buy a Net, leave and start. Release **Z** and press it again when the walkers reach your gun. **X** uses the second supply. Fittings and charms work automatically. [Lesson 5](../../../docs/guides/tidewatch/05-items.md) covers all 18 [item effects](starter/cmd/items.go). [Practice 05](checkpoints/05-items.json) has the finished icon and three-step cast sound.

With a heart left at the result, **Right** carries the defense to the next scouting group with two extra coins, capped at 75. A carried tower sells for one coin less unless you have the Medal. Selling discards its fitting. **Z** retries from the start of that wave's planning. [Compare the item trials](../../../docs/milestones/174-pack-for-a-siege.md).

## Bring the fleet home

On the empty left pad press **X** for the [campaign](starter/cmd/voyage.go). Spend eleven coins at each new shore. The first four waves introduce its enemies. **THEN** names a second group in the same wave. Tap **Right** at **R NEXT** to continue or **Z** to retry from the planning budget. **Down** in planning leaves the run. At **FLEET HOME**, **Z** starts again and **X** returns to practice.

[Lesson 6](../../../docs/guides/tidewatch/06-fleet.md) paints the pennant in [the sixth checkpoint](checkpoints/06-fleet.json). **Map** contains Lantern Pier, Twin Locks, Storm Steps and a separate Homecoming scene. The pier follows the Solid path you edited in Lesson 1. The other two maps draw the routes defined in `waterways` and `laneY`. To move a junction there, change both the bridge art and the route in Go. See [the two winning strategies, sound cues and timings](../../../docs/milestones/175-bring-the-fleet-home.md).

## Design a wave in Go

[Lesson 7](../../../docs/guides/tidewatch/07-opening.md) uses a copy of Lesson 6. The [opening rules](starter/cmd/opening.go) select the first campaign group, its entry gap in pixels and the price of Pierce. In a disposable starter copy, use [06-fleet.json](checkpoints/06-fleet.json) as `smsengine.json` and replace only `cmd/opening.go` with [the worked template](checkpoints/07-opening.go.txt) to reproduce the edited game. The course recovery action does both for you.

Press **X** on the empty pier, then **Z, Z, Left, Up, Z, Right, Z**. A Bolt with Pierce should leave eight coins in the original and seven in the edited game. Both keep two hearts. See the [isolated edits and replays](../../../docs/milestones/176-design-a-wave.md).

## Check from a checkout

```sh
work=$(mktemp -d)
cp -R romkit/examples/tidewatch/starter "$work/Practice"
go run ./cmd/smsengine-cli rom build -o "$work/game.sms" "$work/Practice/smsengine.json"
go test -count=1 -v ./romkit/examples/tidewatch -run '^Test(PierCheckpoint|Tidewatch)'
```

See the [replays and hardware budget](../../../docs/milestones/168-lantern-pier.md) and [campaign design](../../../docs/games/tidewatch/game-design.md).
