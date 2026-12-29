# 7. Write the route home in Go

[Course](README.md) · [5. Entities](05-entities.md) · [6. Sounds](06-sounds.md) · [Example projects](../../../romkit/examples/redsuns/README.md)

Can the astronaut get home without crossing Shoal’s bridges? The maps describe each planet. A few lines of Go decide which ones you visit. You’ll send the ship home early, then put all three stops back and fly the route from the [opening recording](README.md#play-the-finished-game-first).

After the flight, try two more experiments. [Move a ration](#change-a-position-in-the-editor) without changing any code, then [halve the countdown](#change-a-rule-in-go) without touching a map.

## Open a copy you can experiment with

Use the [course terminal](README.md#set-up-your-own-copies) at the repository root. Close the workspace. If you finished Lesson 6, use your own saved project by replacing the first line with `sourceFile="$sounds/smsengine.json"`.

```sh
sourceFile=romkit/examples/redsuns/checkpoints/06-sounds.json
lab=$(mktemp -d "$course/code.XXXXXX")
mkdir "$lab/library"
go run ./romkit/examples/redsuns/maps -sounds "$sourceFile" "$lab/play"
echo "$lab/play"
"$course/smsengine" project open --library-dir "$lab/library" "$lab/play"
```

Keep the printed path. Use **that same play folder** in SMS Engine and your code editor throughout this experiment.

[The copy command](../../../romkit/examples/redsuns/maps/main.go) reads the lesson project, prepares the rocket for flight and connects your assets to the game’s Go files. Run it once. The resulting project has its own copy of everything it needs. Editing the original lesson or a library publication later leaves this copy unchanged.

| In your play folder | What to look for |
|---|---|
| `smsengine.json` | **Save** records the editor data here. Search for `"sources"` to see the Go files the build compiles and `"assets"` to see the names it gives their data. |
| `cmd/manifest_assets.go` | [Generated names](../../../romkit/examples/redsuns/maps/cmd/manifest_assets.go) such as `Room1Entities`, `Crew` and `Ration` let Go refer to the exported data. Leave this file alone. |
| `cmd/game.go` | The rules for walking, collecting supplies, counting down and escaping. This is the file you’ll edit. |
| `build/assets/` | **Build & Play** exports the project data to compact files here and builds the ROM. The game reads those bytes from the cartridge. A rebuild can replace these files. |

## Take a shortcut to Earth

1. In the play folder you just made, open **cmd/game.go** in a text editor. Find `func main()` near the bottom. The first loop loads the tiles. The **last** loop runs a whole trip every time it repeats.
2. Remove just the lines `visit(shoal)` and `visit(shard)`. Leave `departure()`, `visit(cinder)` and `returnHome()` in that order inside the loop. Save the file.
3. In SMS Engine choose **Emulator → Build & Play**. Tap **Z** at Earth. [Escape from Cinder](README.md#escape-from-cinder) with both supplies. This time you arrive **HOME** after one planet. Pause the emulator.

Look just above `main` for `visit`. It sets the planet and calls `land` to load the map, colors and crew. A failed attempt takes you back to the same landing. Only a successful escape returns control to the next line of the flight plan. Both missing maps are still in your project.

## Fly all three planets

Add the two visits back between Cinder and the trip home. Check the spelling against this loop.

```go
for {
    departure()
    visit(cinder)
    visit(shoal)
    visit(shard)
    returnHome()
}
```

Save and choose **Build & Play** again. Launch from Cinder and look for Shoal’s bridges. [Cross Shoal and Shard](05-entities.md#cross-the-other-two-planets), check for **HOME** and press **Z** to start again. Watch for a detail you made, such as the astronaut looking left on the way to the hatch.

**Still skipping a planet?** Check that you saved the same copy you opened in SMS Engine. If the build reports an unknown name such as `shoall`, correct it to `shoal`, save and build again. You can always [start with a fresh copy](#open-a-copy-you-can-experiment-with) without losing your first one.

## Change a position in the editor

Move the red pack two cells to the right on Cinder. The astronaut now has to walk two cells farther to collect it. Yet you won’t find its new coordinates anywhere in the Go source. Where did they go?

In this experiment you’ll follow one pickup from the editor into the cartridge. Then you’ll change one line of Go to halve the time on every planet.

![The same Button 1 and arrow inputs run both games. In the edited copy the ration is two cells farther right and the clock runs out sooner.](images/from-editor-to-go/ration-and-clock.gif)

*Watch the cargo display at the first stop. Only the game on the left says GET AIR. Both games receive the same inputs. The recording skips the flight and shortens the waits. Listen for the later crunch and earlier warning when you try it.*

1. Choose **Emulator → Build & Play**, press **Z** at Earth and release it. On Cinder go **right 4** cells, then **up 5**. At (8, 9) you hear a crunch, the ration moves into the cargo display and **GET BOTH** changes to **GET AIR**.
2. Choose **Pause** in the emulator toolbar. This also makes **Build & Play** available for the next run. In **Map → Cinder → Entities**, right-click **Food** at (8, 9). Press **M**, left-click (10, 9) and press **Ctrl+S** (**Command+S** on macOS).

![Right-click Food at column 8, press M, click column 10 in the same row and save with Ctrl+S.](images/05-entities/move.gif)

*This is the move from Lesson 5. Only the Cinder instance moves. The other planets still use the same Food definition.*

3. Open `smsengine.json` in your code editor and search for `pickup-9-8`. The ID stays the same. The current position is in `"column": 10` and `"row": 9`. If you made your own placements, search for the ID shown under **Selected instance**.
4. Choose **Build & Play** again and repeat the walk. Stop at the old cell. **GET BOTH** should still be visible. Go **right 2**. Now you get the crunch and **GET AIR**.

### Follow the bytes into the game

Cinder is 32 cells wide. Number its cells from zero, one row at a time. The old cell was `9 × 32 + 8 = 296`. The new cell is **298**. On the reference project, the move changes just one byte in `build/assets/room1entities.bin`. The other two planets’ placement files stay identical.

1. In [crew.go](../../../romkit/examples/redsuns/maps/cmd/crew.go), find `loadCrew`. For each Cinder placement, `sms.EntityPosition(Room1Entities, entry)` reads the cell and `sms.EntityDefinition(Room1Entities, entry)` tells the game which actor belongs there.
2. Follow those two values into `place`. It reads the definition from `Crew`. This game interprets **Score** as food. It stores the cell in `foodCell` and the drawing in `foodTile`.
3. In [game.go](../../../romkit/examples/redsuns/maps/cmd/game.go), `land` draws the pack at that cell. Find this part of `collect` to see what happens when the boots arrive.

```go
if playerCell == foodCell && !food {
    food = true
    rationSound()
    sms.SetSprite(foodSlot, 17*tileSize, 16, foodTile)
}
```

The first line asks two questions. Are the boots on the pack? Is the hold still missing food? Setting `food` to true prevents another crunch while you stand there. The last line moves the **same sprite** to the cargo display. With food aboard and oxygen still missing, `objective` picks **GET AIR**.

The crunch comes from [sound.go](../../../romkit/examples/redsuns/maps/cmd/sound.go). Look for `sms.StartEffect(Ration)`. **Ration** here means the sound card. The picture came from the sprite picked in **Entities**. You can redraw the pack without changing the crunch.

## Change a rule in Go

Leave the ration at (10, 9). Close the workspace. Open **your copy** of `cmd/game.go` and find `interval = 300` near the top. Change **300** to **150**, save the file and reopen the same project.

```sh
"$course/smsengine" project open --library-dir "$lab/library" "$lab/play"
```

1. Choose **Emulator → Build & Play** and press **Z**. Stay at the hatch on Cinder. Count the six lights.
2. At roughly 60 emulated frames per second, one light now lasts **2½ seconds**. The two warning pulses start about **12½ seconds** after landing. **TOO LATE** appears at about **15 seconds**. The ration is still two cells farther right. If playback runs slowly, use the lights to compare the two versions.
3. Find `attempt` in `game.go`. Each time `elapsed` reaches `interval`, the game removes one light. It calls `lightSound` with the remaining count. The last light can blink many times, but the count drops to one only once.
4. Pause the emulator. Restore **300** in the Go file, save and rebuild. You have about **30 seconds** again. Pause again, then move Food back to (8, 9) in Map, save and rebuild to restore the original route.

## Find the code for each lesson

| What you made | Where the game uses it |
|---|---|
| [Palettes](01-palettes.md) | In [game.go](../../../romkit/examples/redsuns/maps/cmd/game.go), `land` loads **Dusk** through `Sky` and **Suit** through `Gear`. These names refer to the two game slots. |
| [Tiles](02-tiles.md) | `main` uploads `Patterns`. The [copy command](../../../romkit/examples/redsuns/maps/main.go) makes **Flight** from Rocket and Exhaust. [flight.go](../../../romkit/examples/redsuns/maps/cmd/flight.go) moves the hull and flame together. If you redraw the parked rocket in the lesson, generate a fresh play folder to update Flight too. |
| [Maps](03-maps.md) | `land` draws Base and Scenery together through `Room1Tilemap`. `blocked` in [flight.go](../../../romkit/examples/redsuns/maps/cmd/flight.go) reads `Room1Environment`. A painted bridge still needs an open crossing in **Env.** |
| [Sprites and animations](04-sprites-and-animations.md) | In [crew.go](../../../romkit/examples/redsuns/maps/cmd/crew.go), `loadWalk` reads the two poses in each walk. `drawActors` picks the left-facing pair when `facingLeft` is true. The game changes stride with distance walked. |
| [Entities](05-entities.md) | `Room1Entities` places the three actors. `Crew` supplies their definitions and graphics. [game.go](../../../romkit/examples/redsuns/maps/cmd/game.go) supplies the alien patrol paths. |
| [Sounds](06-sounds.md) | [The sound bindings](../../../romkit/examples/redsuns/maps/sound.go) match the five saved names. In [sound.go](../../../romkit/examples/redsuns/maps/cmd/sound.go), an event starts an effect and `nextFrame` advances it once per frame. |

**If you still see color strips**, you opened the practice project. It has the same artwork but runs the starter program. Reopen `"$lab/play"`. To share both your artwork and your new rules, send its **smsengine.json** and **cmd/** together.

[Return to the course](README.md) · [Build another game in Go](../first-go-rom.md)
