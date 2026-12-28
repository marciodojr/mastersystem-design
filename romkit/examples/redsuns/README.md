# Escape the Red Suns

[Set up the course and play Cinder](../../../docs/guides/red-suns/README.md) · [Game design](../../../docs/games/red-suns/game-design.md) · [Prototype checks](../../../docs/milestones/154-cinder.md)

Open **starter** or **cinder** in SMS Engine. Each is a version 3 project with its own `smsengine.json`.

| Project | What it builds | Source |
|---|---|---|
| [starter](starter/smsengine.json) | A color test with one row of background tiles and two rows of sprites. | [Draw the swatches](starter/cmd/main.go) |
| [cinder](cinder/smsengine.json) | A single playable landing. Find both supplies, avoid the alien and return to the hatch. | [Movement and launch](cinder/cmd/main.go) · [Read actor graphics](cinder/cmd/crew.go) |

## Lesson checkpoints

To resume after a lesson, copy [starter/cmd](starter/cmd/) into a fresh project folder and save the matching JSON file beside `cmd/` as `smsengine.json`. Open that folder in SMS Engine. The recovery steps below include the copy commands.

| Checkpoint | What you can use | Recovery steps |
|---|---|---|
| [01-palettes.json](checkpoints/01-palettes.json) | Dusk and Suit assigned to the two game slots | [Resume after Palettes](../../../docs/guides/red-suns/01-palettes.md#recover-the-finished-project) |
| [02-tiles.json](checkpoints/02-tiles.json) | Both palettes, the World and Crew sheets and all 61 groups | [Resume after Tiles](../../../docs/guides/red-suns/02-tiles.md#recover-the-finished-sheets) |

## Watch the astronaut turn

Press **Z** to start. Walk right, then left across the hatch. Release the arrow key or walk up or down to keep the last facing. Each new landing starts facing right.

![Close-up of the astronaut walking both ways with the active D-pad direction and arrow key shown below.](../../../docs/guides/red-suns/images/00-getting-started/walk.gif)

*The cyan visor leads each stride. The orange pack switches sides when the astronaut turns.*

## What you can edit

**Save** writes the selected project's `smsengine.json`. **Build & Play** combines those assets with the Go files under `cmd/`. In the starter, the blank tile occupies slot 0 and the sixteen samples occupy slots 1–16. You can change the sample pixels and both game palettes immediately. The starter has no game rooms, character art or sound effects.

On Cinder, open **Map → Entities** and move **Oxygen** to column 4, row 15. Save and rebuild. Start with **Z**, then walk down one cell. The cylinder moves into the hold and the message changes to **GET FOOD**. Put it back at (25,9) for the original route. The rocket is solid above the hatch. Use **Map → Env.** to inspect the ridge and the gap at (15,9).

Preserve these conventions when editing the Cinder prototype.

- **World** contains the terrain, rocket and status text. The game draws the rocket from sheet rows 6–8 and the prompts from rows 10–21, counting from zero. Keep the pattern order when changing pixels. The liftoff starts at the original rocket location.
- In **Crew**, keep the animation order **Walk**, **Patrol**, **Walk left**. Each loop uses two poses. **Ration** and **Cylinder** are still sprites. The prototype changes poses with distance traveled. The timeline hold values and hitbox edits are reserved for later lessons.
- Lay out each walking pose in reading order, with two helmet tiles above two suit tiles. The left column starts four pixels to the left of the boot cell. When editing a stride, mirror the whole 16 × 16 drawing for its partner in the lower half of **Crew**.
- The single room has one **Astronaut** spawn and two pickups. Score represents food, Coin represents oxygen. The two pickup positions and the spawn come from the saved placements. The patrol follows column 18 between rows 6 and 15 in game code. Collision uses the eight pixels around the boots on each axis.
- The prototype ends after the Cinder launch. Other planets, travel scenes and audio are planned in the [release roadmap](../../../docs/roadmaps/v1.24.0.md).

## Build without a display

Run from the repository root. Replace `cinder` with `starter` to build the practice project. Generated assets and the ROM stay under each project's ignored `build/` folder.

```sh
go run ./cmd/smsengine-cli rom build -o romkit/examples/redsuns/cinder/build/game.sms romkit/examples/redsuns/cinder/smsengine.json
go test -count=1 -v ./internal/romkit/rombuild -run '^TestRedSuns'
```
