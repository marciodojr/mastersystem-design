# Bernadete's Adventures

Grandpa hears a dog barking in a locked yard. Bernadete sets out for bandages and a key. By the time she comes home, she has helped her uncle bring down a hungry chicken and found two abandoned cats in the warehouse.

This is a short side-scroller for one player. The editable project includes three maps, nine phases, original pixel art, five music loops and a pickup sound. [Game design](../../../docs/games/bernadete/game-design.md) · [Roadmap](../../../docs/roadmaps/v1.23.0.md) · [Replay results](../../../docs/milestones/147-153-bernadete.md)

## Play a copy

From the repository root, use a graphical session and the [development checkout](../../../docs/user-manual.md#build-and-test).

```sh
mkdir -p romkit/build
game=$(mktemp -d romkit/build/bernadete.XXXXXX)
cp -R romkit/examples/bernadete/cmd romkit/examples/bernadete/smsengine.json "$game/"
go run ./cmd/smsengine project open "$game"
```

Open **Emulator**, choose **Build** (the hammer) and then **Play**. Rebuild after editing. Starting an existing image with Play alone can show the previous build.

| Controller | Keyboard | Action |
|---|---|---|
| Left or Right | ← or → | Walk. Keep moving during a jump to clear an obstacle. |
| Button 1 | Z | Jump. Release before jumping again. |
| Button 2 | X | Advance one panel, take an item, use equipment or help an animal. |

Press **X** three times, pausing for each story panel, to start in the garden. Jump straight up under a strawberry. Run and jump a little before the yellow spike. At the far end, stand beside the bandages and press **X**.

Start with three lives. Strawberries give **100 points** each. Each phase goal gives **500 points**. A heart beside the counter means an extra-life item has already been applied for crossing 1,000 points. Extra points carry forward. A hit costs a life and restarts the phase with the same score, powers and collected berries. Game Over and the reunion both wait for **X** before starting a fresh game.

## Rescue guide

| Part | First two phases | Third phase and boss |
|---|---|---|
| Grandpa's dog | Take the bandages and recover the key. | Wait until the keeper is close, then jump over him. Your spring boots now jump higher automatically. Land beside the cage and press **X** to free and treat the dog with Grandpa. |
| Uncle's chicken | Jump for grain. In the orchard, land on the low branch, then jump right to the high one. | When the north wind appears, run left to the leaves and stay there until it passes. Climb to the chicken. Press **X** to feed her, advance the message, then press **X** again to lower the basket on the new rope. |
| Warehouse cats | Stand under the yellow hook and press **X** to climb. Rescue the first cat, then follow the second meow to the rafters. | Jump over two crates. Stand by the sorter and press **X** to stop it. After the reward panel, press **X** to turn invisible before walking through the beam. Press **X** by the second cat. |

The nine goals alone earn 4,500 points. Collect all 27 strawberries to finish with 7,200. Progress lasts for the current run.

## Listen to the soundtrack

Open **Sound → Editor** and select a card at the bottom. Press **Space** to hear the loop. The [Sound editor guide](../../../docs/guides/smssound.md) explains how to solo a channel or change a note. To use a theme in another project, search for `Bernadete` in **Sound → Library → Browse**.

| Theme | Where it plays | Frames per loop |
|---|---|---:|
| Berry Lane | The opening and Grandpa's garden | 1,440 |
| Branch Hop | The farm and the climb to the chicken | 864 |
| Soft Paws | The search for the cats in the warehouse | 1,440 |
| Stand Fast | All three bosses, including the wait for the sorter switch | 320 |
| Home Again | The second cat's rescue and the family reunion | 864 |

Try **Berry Lane** with **Tone 2** soloed to hear the melody. Turn solo off to hear the bass on Tone 3, harmony on Tone 1 and short percussion hits on Noise. In the game, jump under a strawberry. **Berry pop** borrows Tone 1 for five frames. The music keeps time underneath and the harmony returns on the current beat.

In [cmd/main.go](cmd/main.go), `playArea` starts a theme on entry to a part and brings it back after a boss. `award` plays the same cue for berries and goals. [cmd/video.go](cmd/video.go) advances the mixer during scrolling, dialogue and rescue animations. Game Over falls silent until you press **X**.

## Edit the example

1. In **Tiles**, open **Strawberry Lane**. Zoom in on the plain blue sky tile, pattern 150, in the fifth column of the 26th row of the sheet. Use the pencil and white in the **Little town** palette to add one dot.
2. Save the copy, reopen it, build and play. The dot repeats across the sky because the garden reuses that tile. The original example stays unchanged.
3. In [cmd/main.go](cmd/main.go), change the first `thornA` position from 176 to 192. Rebuild. The first spike moves 16 pixels to the right. Its picture and collision both use this world coordinate.

The scrolling backgrounds are ordinary 32 × 24 maps. Each part reuses one map with different obstacles, heights, targets and encounters. [cmd/video.go](cmd/video.go) offsets the background, fixes the top two rows and replaces cells at the hidden left edge as ledges enter. It uses the original pattern order to draw the poses, so keep those slots stable when editing art. [cmd/story.go](cmd/story.go) holds 28-character captions for the Go ROM subset.

Follow the middle strawberry through the code. Its world X is 272. The renderer subtracts the camera position. The collision check uses the original X and the phase's `middleBerry` height. On contact, `step` marks the berry gone and calls `award(1)` for one hundred points. That flag survives `startPhase` on a retry. Finishing a phase clears it for the next set of berries.

## Build without a display

```sh
mkdir -p romkit/build
go run ./cmd/smsengine-cli rom build -o romkit/build/bernadete.sms romkit/examples/bernadete/smsengine.json
python3 .agents/skills/validate-rom/scripts/check.py --banked --expect-kib 64 romkit/build/bernadete.sms
go test -count=1 -v ./internal/romkit/rombuild -run '^TestBernadete$'
```

The game uses a banked 64 KiB cartridge. Use the full file, including both switched banks. The project sources, graphics, PSG music and pickup sound are original to this example and covered by the [repository license](../../../LICENSE). Keep generated assets and ROMs out of Git.
