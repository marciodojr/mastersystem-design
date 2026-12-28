# Escape the Red Suns

[Set up the course and play Cinder](../../../docs/guides/red-suns/README.md) · [Game design](../../../docs/games/red-suns/game-design.md) · [Prototype checks](../../../docs/milestones/154-cinder.md)

Open **starter** or **cinder** in SMS Engine. Each is a version 3 project with its own `smsengine.json`.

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

The [copy command](maps/main.go) accepts a Lesson 3 manifest and a new destination. It preserves the first 37 patterns for Ink samples and Crew, then makes a transparent **Flight** pose at 37–48 from your Rocket and Exhaust. World occupies 49–320 in sheet order, followed by Terrain. Keeping the World slots fixed lets [the Go program](maps/cmd/main.go) draw Earth, the wormhole and the blasts even though they never appear on the editable maps. The output folder contains the project and its Go source. Keep the original project for Lesson 4.

To verify the flight without a display, run `go test -count=1 -v ./romkit/examples/redsuns/maps`. To refresh the example’s asset declarations after changing bindings, run `go run ./cmd/smsengine-cli project declarations romkit/examples/redsuns/checkpoints/03-maps.json > romkit/examples/redsuns/maps/cmd/manifest_assets.go` from the repository root.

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
- In **Crew**, keep the animation order **Walk**, **Patrol**, **Walk left**. Each loop uses two poses. **Ration** and **Cylinder** are still sprites. The prototype changes poses with distance traveled. The timeline hold values and hitbox edits are reserved for later lessons.
- Lay out each walking pose in reading order, with two helmet tiles above two suit tiles. The left column starts four pixels to the left of the boot cell. When editing a stride, mirror the whole 16 × 16 drawing for its partner in the lower half of **Crew**.
- The single room has one **Astronaut** spawn and two pickups. Score represents food, Coin represents oxygen. The two pickup positions and the spawn come from the saved placements. The patrol follows column 18 between rows 6 and 15 in game code. Collision uses the eight pixels around the boots on each axis.
- The prototype ends after the Cinder launch. The [map flight](#fly-the-three-maps) visits the other planets. The [release roadmap](../../../docs/roadmaps/v1.24.0.md) covers the remaining gameplay and sound lessons.

## Build without a display

Run from the repository root. Replace `cinder` with `starter` to build the practice project. Generated assets and the ROM stay under each project's ignored `build/` folder.

```sh
go run ./cmd/smsengine-cli rom build -o romkit/examples/redsuns/cinder/build/game.sms romkit/examples/redsuns/cinder/smsengine.json
go test -count=1 -v ./internal/romkit/rombuild -run '^TestRedSuns'
```
