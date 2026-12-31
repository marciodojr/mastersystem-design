# Tidewatch · Lantern Pier

![A Bolt facing the Harbor Crab and four chilled Skitters on the pier](../../../docs/guides/tidewatch/images/storm.png)

Open a copy of [starter](starter) with SMS Engine and choose **Emulator → Build & Play**. The [first wave](../../../docs/milestones/168-lantern-pier.md) is a silent prototype. Its [route reader](starter/cmd/route.go) follows Solid planks. The two pad ranges live in [game.go](starter/cmd/game.go). [The shop](starter/cmd/towers.go) sets the price and cooldown for each tower. The editor holds the tiles, two palettes and map. Work on a copy so you can replay the original.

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

## Check from a checkout

```sh
work=$(mktemp -d)
cp -R romkit/examples/tidewatch/starter "$work/Practice"
go run ./cmd/smsengine-cli rom build -o "$work/game.sms" "$work/Practice/smsengine.json"
go test -count=1 -v ./romkit/examples/tidewatch ./internal/romkit/rombuild -run '^Test(PierCheckpoint|Tidewatch)'
```

See the [replays and hardware budget](../../../docs/milestones/168-lantern-pier.md) and [campaign design](../../../docs/games/tidewatch/game-design.md).
