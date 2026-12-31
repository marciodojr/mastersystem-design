# Teach the Grimoires opening

Each lesson takes one change or player action from the editor to the cartridge. If you are observing a first-time player, use the [playtest card](../milestones/74-opening-playtest.md#first-run) before showing this walkthrough.

## Start each lesson from a fresh copy

All six lessons start from [revision 0dfab67](https://github.com/marciodojr/mastersystem-design/tree/0dfab677c17f51271dc4c328aa50c98e630d6f3a4614f46471b6ce1e91660682/romkit/examples/grimoires). From the repository root, run the block again for each lesson. It extracts the original example into a new directory and uses the current checkout’s editor. For an exact replay, use that revision of the editor too.

```sh
mkdir -p romkit/build
lesson=$(mktemp -d romkit/build/lesson.XXXXXX)
git archive 0dfab677c17f51271dc4c328aa50c98e630d6f3a4614f46471b6ce1e91660682:romkit/examples/grimoires | tar -x -C "$lesson"
go run ./cmd/smsengine project open "$lesson"
```

The editor saves graphics, map layers and Sound data in [smsengine.json](../../romkit/examples/grimoires/smsengine.json). The [Go program](../../romkit/examples/grimoires/cmd/main.go) owns the quest rules. For lessons 69–71, **Save**, reopen the same folder and choose **Emulator → Build & Play**. For 72–74, build immediately. If playback is running, pause it before building and playing again.

## 69 · Change the hall roof

In **Palettes → Editor**, select **Village daylight** and color index 10, counting from zero. Change its master color from SMS `$07` to blue `$30`. Save and rebuild. Look for blue bands across the red hall roof. The cottage roofs keep their original blue because their cells use **Slate roofs**. Compare [the saved edit](../images/grimoires-roof-edit.png) with [the original](../images/forgotten-village.png).

## 70 · Redirect the traveler

Leave the spawn at column 15, row 20. In **Map → Env.**, paint one **Solid** cell directly above it at column 15, row 19. Save and rebuild. Tap Up. The traveler turns north but stays in place. Move left one cell and tap Up again to pass the obstacle. The path artwork stays unchanged. In the [movement code](../../romkit/examples/grimoires/cmd/main.go), find the check on `sms.EnvironmentFlags` before the eight-pixel step begins.

## 71 · Change the opening note

In **Sound → Editor**, select **Village**, then the first step. On Tone 1, click the **Period** value, replace 214 with 300 and press Enter. Preview with Space. Save and rebuild. The first note is lower. From spawn, walk north four cells to the basin, wait, then walk south four cells. The water fades in and out while the melody continues. Compare [Sound controls](smssound.md) with `villageAudio` in the [cartridge](../../romkit/examples/grimoires/cmd/main.go). The editor stores notes and volume. The game chooses when the water plays.

## 72 · Stage the ceremony

Take the left side of the fountain to the red-roofed hall. Stand at column 16, row 11 below the keeper and tap Up. Hold Z (Button 1). The offer stays on screen. Release and press again to receive the blank book. Press once more to close the panel. Talk again for a hint about the western page. In the [dialogue code](../../romkit/examples/grimoires/cmd/main.go), compare `held`, which tracks the button, with `hasBook`, which tracks the reward. Restart clears the reward.

## 73 · Give Light a purpose

From spawn walk up four cells, then right twelve to column 27, row 16. Press X (Button 2). The arch stays unchanged. Walk left thirteen cells, up six and right two. Face the keeper and complete lesson 72. Follow the [page and gate route](../../romkit/examples/grimoires/README.md#learn-light). Cast again under the arch. Five letters appear and remain after you leave. Return to the keeper for a different answer. The [spell logic](../../romkit/examples/grimoires/cmd/main.go) checks `hasLight`, `nearGate` and `revealed`. Editing the spark tiles alone cannot change those conditions.

## 74 · Diagnose a missed interaction

Reproduce a silent keeper with this route. Numbers count cells. Stop between directions. Release Z after each press and wait for each line to finish drawing.

| From | Input | Expected result |
|---|---|---|
| Spawn | Up 4, Left 1, Up 6, Right 2, Z | The traveler faces east below the keeper. No panel opens. |
| Same cell | Tap Up, then Z three times | The offer appears, the book is granted and the map returns. |
| Hall | Left 2, Down 4, Left 6, tap Up, Z three times | The page vanishes with a chime. The player learns Light and sees the gate clue. |
| Pedestal | Down 2, Right 19, Up 2, X, then Z | The arch names the fourth kingdom. Z closes the message. |
| Gate | Up 3, Left 11, Up 2, Z | The keeper explains why the name was erased. The second Up step only turns the traveler. |

To isolate the first missed cue, follow Z through [keyboard input](../../internal/frontend/ebiten/controller.go), then `sms.Button1Pressed`, `dialogue` and `interact` in [main.go](../../romkit/examples/grimoires/cmd/main.go). The coordinates already match. The missing condition is `facing == north`. The [controller test](../../romkit/examples/grimoires/game_test.go) checks both directions, including the unchanged frame after the rejected press.

## Repeat the checks

```sh
go test -count=1 -v ./romkit/examples/grimoires ./romkit/examples/gopickuproom -run '^Test(GrimoiresBanked|VillageAudioLoop|PickupRoomUsesAuthoredGameplay)$'
```

Compare [recorded results and limitations](../milestones/74-opening-playtest.md#replay-evidence) if a checkpoint differs. To test an edited copy, use its own Build & Play session. The automated tests build the checked-in examples.
