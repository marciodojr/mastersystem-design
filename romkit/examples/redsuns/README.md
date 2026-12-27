# Escape the Red Suns

[Set up the course and play Cinder](../../../docs/guides/red-suns/README.md) · [Game design](../../../docs/games/red-suns/game-design.md) · [Prototype checks](../../../docs/milestones/154-cinder.md)

Each subfolder is a separate version 3 SMS Engine project. Open **starter** or **cinder**. The parent folder has no project manifest.

| Project | What it builds | Source |
|---|---|---|
| [starter](starter/smsengine.json) | A color test with one row of background tiles and two rows of sprites. | [Draw the swatches](starter/cmd/main.go) |
| [cinder](cinder/smsengine.json) | A single playable landing. Find both supplies, avoid the alien and return to the hatch. | [Movement and launch](cinder/cmd/main.go) · [Read actor graphics](cinder/cmd/crew.go) |

## What you can edit

**Save** writes the selected project's `smsengine.json`. **Build & Play** combines those assets with the Go files under `cmd/`. In the starter, the blank tile occupies slot 0 and the sixteen samples occupy slots 1–16. You can change the sample pixels and both game palettes immediately. The starter has no game rooms, character art or sound effects.

On Cinder, open **Map → Entities** and move **Oxygen** to column 4, row 15. Save and rebuild. Start with **Z**, then walk down one cell. The cylinder moves into the hold and the message changes to **GET FOOD**. Put it back at (25,9) for the original route. The rocket is solid above the hatch. Use **Map → Env.** to inspect the ridge and the gap at (15,9).

The prototype uses the following conventions. Preserve them while experimenting with the first checkpoint.

- **World** contains the terrain, rocket and status text. The game draws the rocket from sheet rows 6–8 and the prompts from rows 10–21, counting from zero. Keep the pattern order when changing pixels. The liftoff starts at the original rocket location.
- **Crew** supplies two poses for **Walk**, two for **Patrol**, and one each for **Ration** and **Cylinder**. Keep the helmet first and boots second in each walking pose. The prototype changes poses with distance traveled. The timeline hold values and hitbox edits are reserved for later lessons.
- The single room has one **Astronaut** spawn and two pickups. Score represents food, Coin represents oxygen. The two pickup positions and the spawn come from the saved placements. The patrol follows column 18 between rows 6 and 15 in game code. Collision uses the eight pixels around the boots on each axis.
- The prototype ends after the Cinder launch. Other planets, travel scenes and audio are planned in the [release roadmap](../../../docs/roadmaps/v1.24.0.md).

## Build without a display

Run from the repository root. Replace `cinder` with `starter` to build the practice project. Generated assets and the ROM stay under each project's ignored `build/` folder.

```sh
go run ./cmd/smsengine-cli rom build -o romkit/examples/redsuns/cinder/build/game.sms romkit/examples/redsuns/cinder/smsengine.json
go test -count=1 -v ./internal/romkit/rombuild -run '^TestRedSuns'
```
