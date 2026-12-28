# Escape the Red Suns

[Set up the course and play Cinder](../../../docs/guides/red-suns/README.md) · [Game design](../../../docs/games/red-suns/game-design.md) · [Prototype checks](../../../docs/milestones/154-cinder.md)

**[Play all three planets with sound](#escape-all-three-planets)** to fly from Earth through the wormhole to Cinder, Shoal and Shard. The [final checkpoint](checkpoints/06-sounds.json) stores all three maps together. The [maps command](maps/main.go) combines them with the game code in a new **play** project.

The **cinder** folder is the original, silent one-planet prototype. Use it for the first controller exercise. It ends when you leave Cinder. Both projects below open directly in SMS Engine.

| Project | What it builds | Source |
|---|---|---|
| [starter](starter/smsengine.json) | A color test with one row of background tiles and two rows of sprites. | [Draw the swatches](starter/cmd/main.go) |
| [cinder](cinder/smsengine.json) | Play the volcanic island from Lesson 3. Find both supplies, avoid the alien and return to the hatch. | [Movement and launch](cinder/cmd/main.go) · [Read actor graphics](cinder/cmd/crew.go) |

## Lesson checkpoints

To resume after a lesson, copy [starter/cmd](starter/cmd/) into a fresh project folder and save the matching JSON file beside `cmd/` as `smsengine.json`. Open that folder in SMS Engine. The recovery steps below include the copy commands.

| Checkpoint | What you can use | Recovery steps |
|---|---|---|
| [01-palettes.json](checkpoints/01-palettes.json) | Dusk and Suit assigned to the two game slots | [Resume after Palettes](../../../docs/guides/red-suns/01-palettes.md#recover-the-finished-project) |
| [02-tiles.json](checkpoints/02-tiles.json) | Both palettes, World, Crew and [Terrain](../../../docs/guides/red-suns/02-tile-grids.md#terrain) with 420 tiles and 122 groups | [Resume after Tiles](../../../docs/guides/red-suns/02-tiles.md#recover-the-finished-sheets) |
| [03-maps.json](checkpoints/03-maps.json) | [Three planet layouts](../../../docs/guides/red-suns/03-terrain.md), solid barriers and open crossings | [Resume after Maps](../../../docs/guides/red-suns/03-maps.md#recover-the-finished-maps) |
| [04-sprites-and-animations.json](checkpoints/04-sprites-and-animations.json) | Eight Crew poses, Walk, Patrol and Walk left in the three-room project | [Resume after Sprites and animations](../../../docs/guides/red-suns/04-sprites-and-animations.md#recover-the-finished-poses) |
| [05-entities.json](checkpoints/05-entities.json) | Astronaut, Food and Oxygen at three locations each, ready for the playable copy | [Resume after Entities](../../../docs/guides/red-suns/05-entities.md#recover-the-finished-entities) |
| [06-sounds.json](checkpoints/06-sounds.json) | Five one-shot effects with the complete crew and maps | [Resume after Sounds](../../../docs/guides/red-suns/06-sounds.md#recover-the-finished-sounds) |

## Escape all three planets

Run from the repository root to play [Lesson 6](../../../docs/guides/red-suns/06-sounds.md) with all nine placements and [five sound effects](../../../docs/guides/red-suns/audio/06-sounds/effects.wav). To use your own saved work, replace the checkpoint path with the path to your Lesson 6 `smsengine.json`.

```sh
mkdir -p romkit/build
journey=$(mktemp -d romkit/build/escape.XXXXXX)
mkdir "$journey/library"
go run ./romkit/examples/redsuns/maps -sounds romkit/examples/redsuns/checkpoints/06-sounds.json "$journey/play"
go run ./cmd/smsengine project open --library-dir "$journey/library" "$journey/play"
```

Choose **Emulator → Build & Play**. Press **Z** to leave Earth. Use the arrow keys to collect the ration and cylinder in either order. Watch the patrols. Get back to the hatch and tap **Z** before the last light goes out. After **CAUGHT** or **TOO LATE**, tap **Z** to retry that planet. Listen for two beeps when the countdown reaches its last light. Launch from Shard to return home.

For the silent [Lesson 5 game](../../../docs/guides/red-suns/05-entities.md#make-a-playable-copy), use `-entities` with `05-entities.json` in a fresh folder. The `-sounds` option includes the crew and [binds each saved effect](maps/sound.go) to the corresponding [game event](maps/cmd/sound.go).

The [copy command](maps/main.go) [checks the poses, hitboxes and placements](maps/crew.go) before creating **play**. In that copy, [crew.go](maps/cmd/crew.go) reads the saved definitions and instances. [game.go](maps/cmd/game.go) handles movement, patrols, cargo, retries and launch. To share the game, send **play/smsengine.json** and **play/cmd/** together.

[Follow a pickup from the editor into Go](../../../docs/guides/red-suns/from-editor-to-go.md) to see which files change when you move a ration or shorten the clock.

## Fly the three maps

Run from the repository root to try the [map flight](../../../docs/guides/red-suns/03-maps.md#fly-your-maps) immediately.

```sh
mkdir -p romkit/build
flight=$(mktemp -d romkit/build/flight.XXXXXX)
mkdir "$flight/library"
go run ./romkit/examples/redsuns/maps romkit/examples/redsuns/checkpoints/03-maps.json "$flight/play"
go run ./cmd/smsengine project open --library-dir "$flight/library" "$flight/play"
```

Choose **Emulator → Build & Play**. Press **Z** to leave Earth. Use the arrow keys to steer a white square through each crossing. Press and release **Z** for each launch and again at **HOME**. There are no pickups, patrols or timers in this terrain test.

The [copy command](maps/main.go) accepts a Lesson 3 manifest and a new destination. It preserves the first 37 patterns for Ink samples and Crew, then makes a transparent **Flight** pose at 37–48 from your Rocket and Exhaust. World occupies 49–320 in sheet order, followed by Terrain. Keeping the World slots fixed lets [the shared flight code](maps/cmd/flight.go) draw Earth, the wormhole and the blasts even though they never appear on the editable maps. The output folder contains the project and its Go source. Keep the original project for Lesson 4.

### Check the three builds

Run `go test -count=1 -v ./romkit/examples/redsuns/maps` without a display. In the repository, the `smsrom` build tag selects the full game. Add the `probe` tag for the [terrain test](maps/cmd/main.go) or `quiet` for the [silent crew](maps/cmd/quiet.go). Each generated project contains just its own entry point and declarations and uses `smsrom` alone.

To refresh the repository’s declarations after changing the asset bindings, generate a new [Lesson 6 copy](#escape-all-three-planets) first. Then run this command from the repository root in the same terminal.

```sh
go run ./cmd/smsengine-cli project declarations "$journey/play/smsengine.json" > romkit/examples/redsuns/maps/cmd/manifest_assets.go
```

## Watch the astronaut turn

In the [Lesson 4 checkpoint](checkpoints/04-sprites-and-animations.json), open **Sprites → Animations** to play the three loops with Space. The starter’s **Build & Play** still shows the color strips. Open **cinder** to test the same poses with the controller.

Press **Z** to start. Walk right, then left across the hatch. Release the arrow key or walk up or down to keep the last facing. Each new landing starts facing right.

![Close-up of the astronaut walking both ways with the active D-pad direction and arrow key shown below.](../../../docs/guides/red-suns/images/00-getting-started/walk.gif)

*The cyan visor leads each stride. The orange pack switches sides when the astronaut turns.*

## What you can edit

**Save** writes the selected project's `smsengine.json`. **Build & Play** combines those assets with the Go files under `cmd/`. In the starter, the blank tile occupies slot 0 and the sixteen samples occupy slots 1–16. You can change the sample pixels and both game palettes immediately. The starter has no game rooms, character art or sound effects.

On Cinder, open **Map → Entities** and move **Oxygen** to column 4, row 15. Save and rebuild. Start with **Z**, then walk down one cell. The cylinder moves into the hold and the message changes to **GET FOOD**. Put it back at (25,9) for the original route. The rocket is solid above the hatch. Use **Map → Env.** to inspect the ridge and the gap at (15,9).

Preserve these conventions when editing the Cinder prototype.

- **World** contains the ridge, parked rocket, hatch and status text. The rocket occupies sheet rows 6–8 and the prompts use rows 10–21, counting from zero. Keep the pattern order when changing pixels.
- **Flight** holds Cinder’s moving rocket and flame. Draw the hull in the first three rows and the flame in the center tile of the last row. Use **Suit** ink **0** around the fins and flame so the terrain shows through. Ink **1** draws solid black.
- **Terrain** supplies the lava, calderas and landing pad. The parked rocket sits on Scenery above the pad on Base. Keep **Pad top** at (15,6) on the sheet. At liftoff the game uncovers the pad and moves the Flight sprites over the island.
- In **Crew**, keep the animation order **Walk**, **Patrol**, **Walk left**. Each loop uses two poses. **Ration** and **Cylinder** are still sprites. The prototype changes poses with distance traveled. The [three-planet game](#escape-all-three-planets) checks the frame holds and hitboxes before building the game.
- Lay out each walking pose in reading order, with two helmet tiles above two suit tiles. The left column starts four pixels to the left of the boot cell. When editing a stride, mirror the whole 16 × 16 drawing for its partner in the lower half of **Crew**.
- The single room has one **Astronaut** spawn and two pickups. Score represents food, Coin represents oxygen. The two pickup positions and the spawn come from the saved placements. The patrol follows column 18 between rows 6 and 15 in game code. Collision uses the eight pixels around the boots on each axis.
- The prototype ends after the Cinder launch. [Play all three planets](#escape-all-three-planets) with the same controls. This prototype stays silent. The [Sounds lesson](../../../docs/guides/red-suns/06-sounds.md) uses the three-planet game.

## Build without a display

Run from the repository root. Replace `cinder` with `starter` to build the practice project. Generated assets and the ROM stay under each project's ignored `build/` folder.

```sh
go run ./cmd/smsengine-cli rom build -o romkit/examples/redsuns/cinder/build/game.sms romkit/examples/redsuns/cinder/smsengine.json
go test -count=1 -v ./internal/romkit/rombuild -run '^TestRedSuns'
```
