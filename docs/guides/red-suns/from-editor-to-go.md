# 7. Write the route home in Go

[Course](README.md) · [5. Entities](05-entities.md) · [6. Sounds](06-sounds.md) · [Where the game uses each asset](#find-the-code-for-each-lesson)

Can the astronaut get home without crossing Shoal’s bridges? The maps describe each planet. A few lines of Go decide which ones you visit. You’ll start with a short trip, then put all three stops back and fly the route from the [opening recording](README.md#play-the-finished-game-first).

After the flight, try two more experiments. [Move a ration](#change-a-position-in-the-editor) without changing any code, then [halve the countdown](#change-a-rule-in-go) without touching a map.

**For this lesson** you’ll edit one file in [Visual Studio Code](https://code.visualstudio.com/download) and run the game in SMS Engine. VS Code is a separate desktop app. If you already have a plain-text editor, you can use it instead. SMS Engine includes the compiler, so you can skip the Go extension, tool downloads and terminal.

## Open a copy you can experiment with

1. Choose **Open folder → Open Practice** and save. Look for all three planets and the five sound cards. Starting here? [Recover Lesson 6](06-sounds.md#recover-the-finished-sounds).
2. Choose **Emulator → Red Suns → Create game copy**. Confirm **Practice** as the source and **My game** as the new project. Choose **Create and open**. If the name is taken, pick a new one. Keep that copy open throughout this lesson.
3. Check the project name at the bottom left. This copy contains your artwork, sound effects and the game code supplied with SMS Engine. It has a shortcut back to Earth. A second copy would start with that shortcut again, so keep working in the first one.

![Inspect the saved maps, actors and sound bindings, then create My game from Practice.](images/from-editor-to-go/create-game.gif)

| When you… | What happens in My game |
|---|---|
| Save a change in the editor | The project remembers the artwork, placements, animations and effects. |
| Choose **Open in VS Code** | A separate window opens the current project with **cmd/game.go** selected. Save your code in that window. |
| Choose **Build & Play** | SMS Engine exports the saved assets, compiles the Go files and runs the result. It leaves your edits in place. |

## Take a shortcut to Earth

1. Choose **Emulator → Build & Play**. Tap **Z** at Earth. [Escape from Cinder](README.md#escape-from-cinder) with both supplies. You reach **HOME** after one planet. Pause.
2. Choose **Emulator → Red Suns → Open in VS Code**. Check that the folder is **My game** and the active file is **cmd/game.go**. If VS Code asks about workspace trust, you can stay in Restricted Mode for this exercise.
3. In VS Code, press **Ctrl+F** (**Command+F** on macOS). Type `func main()` and press **Esc** to return to the code. Look near the bottom of the file. The first loop loads your tiles. The last loop runs the trip. It calls `departure()`, `visit(cinder)` and `returnHome()`. That explains the early return.

**VS Code didn’t open?** The Red Suns menu shows the project folder above the list of actions. In any plain-text editor choose **File → Open**, browse to that folder and open **cmd → game.go**. Save the same file with its **.go** extension. You can keep both windows open while you work.

Look just above `main` for `visit`. It sets the planet and calls `land` to load the map, colors and crew. A failed attempt takes you back to the same landing. Only a successful escape returns control to the next line of the flight plan. Both missing maps are still in your project.

![The first build skips Shoal and Shard. Escape from Cinder and the game goes directly home.](images/from-editor-to-go/short-flight.gif)

## Fly all three planets

Search for `visit(cinder)` with **Ctrl+F**. In VS Code press **Esc** to close Find, then **End** or click immediately after the closing parenthesis. The highlight should disappear. Press **Enter** and type `visit(shoal)`. Press **Enter** again and type `visit(shard)`. Leave `returnHome()` after both lines. Compare your loop with this one.

```go
for {
    departure()
    visit(cinder)
    visit(shoal)
    visit(shard)
    returnHome()
}
```

In VS Code press **Ctrl+S** (**Command+S** on macOS). Switch back to **My game** in SMS Engine and choose **Emulator → Build & Play** again. Launch from Cinder and look for Shoal’s bridges. [Cross Shoal and Shard](05-entities.md#cross-the-other-two-planets), check for **HOME** and press **Z** to start again. Watch for a detail you made, such as the astronaut looking left on the way to the hatch.

![Open My game in VS Code, find visit(cinder), close Find with Esc, add the two visits and save. Return to SMS Engine to rebuild.](images/from-editor-to-go/write-route.gif)

**Which file should I edit?** Keep your changes in **game.go**. SMS Engine generates **manifest_assets.go** from the artwork and effects. It supplies names such as `Room1Entities` and `Ration`. Changes you make to this generated file can disappear on the next build.

[Compare all three landings and the return home](README.md#play-the-finished-game-first) with your new build.

**Still skipping a planet?** Check that you saved the same copy you opened in SMS Engine. Open **Log** to find the line if the build fails. If you see `undefined: shoall`, switch to VS Code, correct it to `shoal` in **game.go** and save. Switch back to SMS Engine and build again. You can always [start with a fresh copy](#open-a-copy-you-can-experiment-with) without losing your first one.

![An extra L breaks the build. Log identifies line 313 in game.go. Replace shoall with shoal, save and build again.](images/from-editor-to-go/repair-route.gif)

## Change a position in the editor

Move the red pack two cells to the right on Cinder. The astronaut now has to walk two cells farther to collect it. Yet you won’t find its new coordinates anywhere in the Go source. Where did they go?

In this experiment you’ll follow one pickup from the editor into the cartridge. Then you’ll change one line of Go to halve the time on every planet.

![The same Button 1 and arrow inputs run both games. In the edited copy the ration is two cells farther right and the clock runs out sooner.](images/from-editor-to-go/ration-and-clock.gif)

*Watch the cargo display at the first stop. Only the game on the left says GET AIR. Both games receive the same inputs. The recording skips the flight and shortens the waits. Listen for the later crunch and earlier warning when you try it.*

1. Choose **Emulator → Build & Play**, press **Z** at Earth and release it. On Cinder go **right 4** cells, then **up 5**. At (8, 9) you hear a crunch, the ration moves into the cargo display and **GET BOTH** changes to **GET AIR**.
2. Choose **Pause** in the emulator toolbar. This also makes **Build & Play** available for the next run. In **Map → Cinder → Entities**, right-click **Food** at (8, 9). Press **M**, left-click (10, 9) and press **Ctrl+S** (**Command+S** on macOS).

![Right-click Food at column 8, press M, click column 10 in the same row and save with Ctrl+S.](images/05-entities/move.gif)

*This is the move from Lesson 5. Only the Cinder instance moves. The other planets still use the same Food definition.*

3. Look at **Selected instance**. The ID can still be `pickup-9-8`. The current position is **X 10, Y 9**. If you placed the ration yourself, its ID may differ.
4. Choose **Build & Play** again and repeat the walk. Stop at the old cell. **GET BOTH** should still be visible. Go **right 2**. Now you get the crunch and **GET AIR**.

### Follow the bytes into the game

Cinder is 32 cells wide. Number its cells from zero, one row at a time. The old cell was `9 × 32 + 8 = 296`. The new cell is **298**. On the reference project, the move changes just one byte in `build/assets/room1entities.bin`. The other two planets’ placement files stay identical.

1. Pause in SMS Engine. In the VS Code Explorer, expand **cmd** and open **crew.go**. Find `loadCrew`. For each Cinder placement, `sms.EntityPosition(Room1Entities, entry)` reads the cell and `sms.EntityDefinition(Room1Entities, entry)` tells the game which actor belongs there.
2. Follow those two values into `place`. It reads the definition from `Crew`. This game interprets **Score** as food. It stores the cell in `foodCell` and the drawing in `foodTile`.
3. In `game.go`, `land` draws the pack at that cell. Find this part of `collect` to see what happens when the boots arrive.

```go
if playerCell == foodCell && !food {
    food = true
    rationSound()
    sms.SetSprite(foodSlot, 17*tileSize, 16, foodTile)
}
```

The first line asks two questions. Are the boots on the pack? Is the hold still missing food? Setting `food` to true prevents another crunch while you stand there. The last line moves the **same sprite** to the cargo display. With food aboard and oxygen still missing, `objective` picks **GET AIR**.

The crunch comes from `sound.go`. Look for `sms.StartEffect(Ration)`. **Ration** here means the sound card. The picture came from the sprite picked in **Entities**. You can redraw the pack without changing the crunch.

## Change a rule in Go

Leave the ration at (10, 9). Pause and return to **cmd → game.go** in VS Code. Find `interval = 300` near the top. Change **300** to **150**, save and return to **My game**.

1. Choose **Emulator → Build & Play** and press **Z**. Stay at the hatch on Cinder. Count the six lights.
2. At roughly 60 emulated frames per second, one light now lasts **2½ seconds**. The two warning pulses start about **12½ seconds** after landing. **TOO LATE** appears at about **15 seconds**. The ration is still two cells farther right. If playback runs slowly, use the lights to compare the two versions.
3. Find `attempt` in `game.go`. Each time `elapsed` reaches `interval`, the game removes one light. It calls `lightSound` with the remaining count. The last light can blink many times, but the count drops to one only once.
4. Pause the emulator. Restore **300** in the Go file, save and rebuild. You have about **30 seconds** again. Pause again, then move Food back to (8, 9) in Map, save and rebuild to restore the original route.

## Find the code for each lesson

| What you made | Where the game uses it |
|---|---|
| [Palettes](01-palettes.md) | In `game.go`, `land` loads **Dusk** through `Sky` and **Suit** through `Gear`. These names refer to the two game slots. |
| [Tiles](02-tiles.md) | `main` uploads `Patterns`. **Create game copy** makes **Flight** from Rocket and Exhaust. In `flight.go`, the hull and flame move together. If you redraw the parked ship in Practice, make a new copy to update Flight. Keep your edited game too. |
| [Maps](03-maps.md) | `land` draws Base and Scenery together through `Room1Tilemap`. `blocked` in `flight.go` reads `Room1Environment`. A painted bridge still needs an open crossing in **Env.** |
| [Sprites and animations](04-sprites-and-animations.md) | In `crew.go`, `loadWalk` reads the two poses in each walk. `drawActors` picks the left-facing pair when `facingLeft` is true. The game changes stride with distance walked. |
| [Entities](05-entities.md) | `Room1Entities` places the three actors. `Crew` supplies their definitions and graphics. `game.go` supplies the alien patrol paths. |
| [Sounds](06-sounds.md) | In `sound.go`, each event starts a named effect and `nextFrame` advances it once per frame. |

**Still seeing color strips?** Use **Open folder → Recent projects → My game** to get back to your saved code. If you see Earth but fly home early, check the last loop again.

**Finish the flight.** Choose **Open folder → Save a project copy**, give your game a name and open the saved copy. Build and play from Earth to **HOME**. Look for one detail you drew, listen for the last light and press **Z** at HOME to start again. Your copy includes the rules and all the assets it needs.

[Return to the course](README.md) · [Replay the three routes](05-entities.md#cross-the-other-two-planets)
