# Escape the Red Suns

[Play first and learn how it works](../../../docs/guides/red-suns/README.md) · [Game design](../../../docs/games/red-suns/game-design.md) · [Replay checks](../../../docs/milestones/161-course-replay.md)

## Escape all three planets

**Open [cinder](cinder/smsengine.json) for the complete game.** The folder is named after the first planet. Your journey starts on Earth, takes you through the wormhole to Cinder, Shoal and Shard, and ends back home. All the artwork, nine actor placements, [five sound effects](../../../docs/guides/red-suns/audio/06-sounds/effects.wav) and Go files are included.

Run this command from the repository root. You can also open the folder in SMS Engine.

```sh
go run ./cmd/smsengine project open romkit/examples/redsuns/cinder
```

Choose **Emulator → Build & Play**. Press **Z** to leave Earth. Use the arrow keys to collect the ration and cylinder in either order. Watch the patrols. Get back to the hatch and tap **Z** before the last light goes out. After **CAUGHT** or **TOO LATE**, tap **Z** to retry that planet. Listen for two beeps when the countdown reaches its last light. Launch from Shard to return home.

Want to change the game? [Set up working copies](../../../docs/guides/red-suns/README.md#set-up-your-own-copies) first. Start with [one ink on both suns](../../../docs/guides/red-suns/README.md#change-the-color-of-both-suns) or [trace a pickup into Go](../../../docs/guides/red-suns/from-editor-to-go.md).

| Folder | What to open |
|---|---|
| [cinder](cinder/) | The finished SMS Engine project. See [game rules](cinder/cmd/game.go), [actors](cinder/cmd/crew.go), [spaceflight](cinder/cmd/flight.go) and [sound events](cinder/cmd/sound.go). |
| [starter](starter/) | The practice project for Lesson 1. Its [program](starter/cmd/main.go) draws a background strip and two rows of sprites. |
| [checkpoints](checkpoints/) | Saved work at the end of each lesson. See the recovery steps below. |
| [maps](maps/) | The Go command that makes playable copies from your own lesson projects. |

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

## Play your own lesson project

To use your own maps, poses, placements and sounds, follow [Lesson 6](../../../docs/guides/red-suns/06-sounds.md#connect-the-sounds-to-the-game). To reproduce the bundled game in a fresh directory, use the final checkpoint as input.

```sh
mkdir -p romkit/build
journey=$(mktemp -d romkit/build/escape.XXXXXX)
mkdir "$journey/library"
go run ./romkit/examples/redsuns/maps -sounds romkit/examples/redsuns/checkpoints/06-sounds.json "$journey/play"
go run ./cmd/smsengine project open --library-dir "$journey/library" "$journey/play"
```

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

The [course comparison test](maps/sound_test.go) checks the packaged game against the final checkpoint and the sources in `maps/cmd/`. After changing the reference game, generate a [fresh Lesson 6 copy](#play-your-own-lesson-project) and review its manifest and source files against `cinder/`. Keep the two projects in sync. If asset bindings changed, refresh the declarations in `maps/cmd/` too. Then run this command from the repository root in the same terminal.

```sh
go run ./cmd/smsengine-cli project declarations "$journey/play/smsengine.json" > romkit/examples/redsuns/maps/cmd/manifest_assets.go
```

## Watch the astronaut turn

In the [Lesson 4 checkpoint](checkpoints/04-sprites-and-animations.json), open **Sprites → Animations** to play the three loops with Space. The starter’s **Build & Play** still shows the color strips. Open **cinder** to test the same poses with the controller.

Press **Z** to leave Earth. After landing on Cinder, walk right, then left across the hatch. Release the arrow key or walk up or down to keep the last facing. Each new landing starts facing right.

![Close-up of the astronaut walking both ways with the active D-pad direction and arrow key shown below.](../../../docs/guides/red-suns/images/00-getting-started/walk.gif)

*The cyan visor leads each stride. The orange pack switches sides when the astronaut turns.*

## What you can edit

**Save** writes the selected project's `smsengine.json`. **Build & Play** combines those assets with the Go files under `cmd/`. In the starter, the blank tile occupies slot 0 and the sixteen samples occupy slots 1–16. You can change the sample pixels and both game palettes immediately. The starter has no game rooms, character art or sound effects.

In a working copy of the complete game, open **Map → Cinder → Entities** and move **Oxygen** to column 4, row 15. Save and rebuild. Press **Z** to leave Earth. After landing, walk down one cell. The cylinder moves into the hold and the message changes to **GET FOOD**. Put it back at (25,9) for the original route. The other two planets keep their own placements.

- **World** holds the sky, instruments, prompts and parked rocket. Keep its 8 × 34 sheet in order. The flight code looks up Earth, the wormhole and the explosions by their positions.
- **Flight** holds the moving rocket. Use **Suit** ink 0 around the fins and flame to reveal the stars and ink 1 for solid black. The copy command builds Flight from the lesson’s Rocket and Exhaust. In the finished project you can edit Flight directly.
- **Terrain** supplies the three landscapes. **Map → Env.** controls where the astronaut can walk. Check the ridge gap at (15,9) on Cinder and the plank at (24,13) on Shoal.
- **Crew** uses pattern slots 17–36. Keep the animation order **Walk**, **Patrol**, **Walk left**. **Ration** and **Cylinder** are still sprites. Each new landing resets the astronaut to face right.
- **Sound** supplies the five effects. Try a longer fourth step on **Launch**. Keep their [saved names](../../../docs/guides/red-suns/06-sounds.md#from-a-card-to-a-game-event) so the bindings continue to work.

## Build without a display

Run from the repository root. Replace `cinder` with `starter` to build the practice project. Generated assets and the ROM stay under each project's ignored `build/` folder.

```sh
go run ./cmd/smsengine-cli rom build -o romkit/examples/redsuns/cinder/build/game.sms romkit/examples/redsuns/cinder/smsengine.json
go test -count=1 -v ./internal/romkit/rombuild -run '^TestRedSuns'
```
