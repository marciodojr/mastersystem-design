# Bernadete's Adventures

![Bernadete runs down the lane with a German Shepherd puppy, a brown hen and two mostly white calico kittens.](../../../docs/games/bernadete/art/cover.png)

Grandpa hears a dog barking in a locked yard. Bernadete sets out for bandages and a key. By the time she comes home, she has helped Uncle bring down a hungry chicken and answered Gramma’s call to rescue two abandoned cats in the warehouse. Then Aunt asks her to collect pills for Dot, a black stray with white markings, and take her to the vet.

This is a short side-scroller for one player. The editable project includes eight maps, twelve phases, original pixel art, five music loops, two jingles and three sound effects. [Game design](../../../docs/games/bernadete/game-design.md) · [Roadmap](../../../docs/roadmaps/v1.23.0.md) · [Replay results](../../../docs/milestones/147-153-bernadete.md)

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
| Button 1 | Z | Press to jump. With spring boots, press again in midair to double jump. |
| Button 2 | X | Press in midair for a seated drop. On the ground, take an item, use equipment or help an animal. Press once to advance dialogue. |

Press and release **X** once for each of the two opening panels. Grandpa waits on the first hill in the garden. Read his request for bandages, then press **X** again. You can move once he walks off to the left. A retry skips this conversation.

Watch for floating strawberries, bandages, the cage key and the sack of grain. In the garden, jump straight up under a strawberry. At the far end, stand beside the bandages and press **X**.

**Watch the two red beetles in each phase.** Jump over one or press **X** above it during a jump. The seated drop goes through the platform, knocks out the beetle in one hit and bounces Bernadete up. Other contact costs a heart. The beetles return when you retry the phase.

Spikes, brambles and gears come in rows of three. Take off before the first tip and keep moving until you clear the last one.

The bandages, cage key and grain each rise above Bernadete with sparkles. A fanfare plays as you earn 500 points. Five seconds after the pickup, the next phase starts automatically. Strawberries still score immediately and let you keep moving.

Tap or hold **Z** for the same jump. Bernadete slows at the top, giving you three frames at full height. The view stays level on normal jumps, low double jumps and knockback. Only a high double jump lifts the view, by up to six pixels. The hearts, score and hint stay fixed at the top.

Walk up the hills and ramps. Jump over boulders or land on top of them. Jump up through the low platform, then leap to the high one. The garden, orchard and warehouse interior each have two water crossings per phase. Take off near the bank and keep moving until you reach the far side.

Start with **three lives and three hearts**. A hit takes one heart and knocks Bernadete back in a small hop. She blinks while she recovers. Losing the last heart costs one life. **Landing in water or falling through a roof gap costs a whole life**, even with full hearts or while blinking. When you lose a life, the camera and action freeze where it happened for two seconds. A short tune plays at the start of the pause. When **PRESS 1 OR 2 TO RESTART** appears, press **Z** or **X** to restart the current phase with three hearts. If you held a button during the pause, release it and press again. You keep your score, powers and collected berries.

Strawberries give **100 points** each. Each phase goal gives **500 points**. Every 1,000 points earns an extra life. A **+** beside the life count confirms the award. Extra points carry forward. At Game Over, **Z** or **X** starts a fresh game. At the reunion, press **X**.

## Rescue guide

At the end of each third phase, cross the last stretch of water. A bridge covers the gap behind you. Bernadete takes a few slow steps as the keeper walks forward, the wind drifts closer, the sorter rolls forward or the giant tick crawls toward her. Their conversation appears above them. Release **X** and press it again when you’re ready to fight.

**Land three seated drops on each boss.** Use the full width of the room to dodge the attack, then watch for a white puff of breath and blue droplets above the boss. Line up with the target, jump with **Z** and tap **X** near the top of the jump. Bernadete kicks her boots forward and drops. You can still steer left and right. Aim to land on top of the target. A bounce, sparks and the **HIT** counter confirm the hit.

Each opening lasts about 2½ seconds and accepts one hit. If you press **X** too early, Bernadete starts falling before she can clear the target. Release **X** and try again while the puff is still visible. Losing a life resets that fight.

| Part | First two phases | Third phase and boss |
|---|---|---|
| Grandpa's dog | Take the bandages and recover the key. | Use the platforms in the trees to dodge the keeper. He jumps too, so watch for his return over the branches. Drop onto his head when he rests on the right. He blinks each time you hit him. On the third hit he leaps and falls out of sight. Walk into the spring boots in the middle of the yard. The jump instructions appear over the trees during the fanfare. Double jump onto the cage ledge. Press **X** to free and treat the dog. He wags his tail beside Grandpa while the conversation appears above the yard. Release **X** and press it again to go to the farm. |
| Uncle's chicken | Talk to Uncle on the first hill. Release **X** and press it again. When he walks off to the left, double jump to reach the grain. In the orchard, double jump onto the low branch. Double jump again and steer right to the marker on the upper branch. Reaching it takes you straight to the North Wind map. | Stay near the middle and jump each pair of leaves. Land before the cloud catches up. After three round trips, look for the puff on the right and drop onto the cloud. After the third hit, walk into the glowing rope on the hill. When the fanfare ends, look for the flapping brown hen on the upper branch. Double jump up the branches. Press **X** to feed her. Dismiss the message below the branch, then press **X** again to lower the basket. Uncle thanks Bernadete in the orchard. Advance his message to reach the loading dock. |
| Warehouse cats | Meet Gramma on the loading dock ramp. Release **X** and press it again to finish the conversation. Once she walks off to the left, stand under the yellow hook and press **X** to climb. Press **X** again on the landing to take the stairs to the roof. Climb the chimney and press **X** beside the first cat. | The second cat is behind the sorter. Jump over both crates in each pair. Drop onto the exposed switch on the right. After the third hit, the sorter falls through the floor. Walk into the floating cloak on the hill. When the fanfare ends, press **X** to turn invisible and walk past the beam. Press **X** beside the second cat to rescue it. The thank-you stays in the warehouse until you press **X** again to meet Aunt. |
| Aunt’s stray dog | Aunt introduces Dot, a mostly black dog with white markings and a red bow. At the pharmacy, run into the three pills beyond the second crossing. Jump from the last hill to reach the middle one. Dot follows you on the road. Jump over the boulders, beetles and water together. Press **X** at the clinic sign. | The tick fires five blood balls at once, to both sides, straight up and along both diagonals. Stay just left of the hill. Jump over the low shot and double jump over the tick as it walks past. It fires from the right, the left and the right again. When the tick shrinks and the puff appears, jump above it and press **X** to drop. After three hits, pick up the heart collar and press **X** beside Dot. Press **X** again for the family reunion. |

The **North Wind** throws leaves from both edges. The leaves fly twice as fast as the cloud. A short jump from the flat ground just left of the hill clears them. Touching either the leaves or the moving cloud costs one heart.

### Across the roof in 3–2

Jump onto or over each short brick chimney. Run toward the first opening and take off near the edge. One jump is enough. At the wider opening, keep moving right and tap **Z** a second time near the top of the jump. Jump over the beetle on the far side.

At the tall chimney, start on the right. The counter shows which of the ten platforms you’ve reached. Use a single jump for the short rises and a double jump for the taller ones. Steer back toward the brickwork after each side platform. If you miss a landing, try to catch a lower platform. Press **X** on the top ledge to rescue the waving cat.

The twelve goals alone earn 6,000 points. Collect all 36 strawberries to finish with 9,600. Progress lasts for the current run.

## Listen to the soundtrack

Open **Sound → Editor** and select a card at the bottom. Press **Space** to hear the loop. The [Sound editor guide](../../../docs/guides/smssound.md) explains how to solo a channel or change a note. To use a theme in another project, search for `Bernadete` in **Sound → Library → Browse**.

| Theme | Where it plays | Frames per loop |
|---|---|---:|
| Berry Lane | The opening, Grandpa's garden and Dot's rescue | 1,440 |
| Branch Hop | The farm and the climb to the chicken | 864 |
| Soft Paws | The search for the cats in the warehouse | 1,440 |
| Stand Fast | All four boss fights | 320 |
| Home Again | Dot's recovery and the family reunion | 864 |

Try **Berry Lane** with **Tone 2** soloed to hear the melody. Turn solo off to hear the bass on Tone 3, harmony on Tone 1 and short percussion hits on Noise. In the game, jump under a strawberry. **Berry pop** borrows Tone 1 for five frames. The music keeps time underneath and the harmony returns on the current beat.

Listen for **Player hit** when Bernadete takes damage or falls in water. Its pitch drops quickly. **Boss hit** starts with a low thump and rises as Bernadete bounces off a beetle or a vulnerable boss. Both effects briefly use Tone 1 and Noise while the melody and bass play on. You can edit all three effects in **Sound → Editor**.

Select **Found it** for the five-second fanfare that plays when you collect the bandages, cage key, boots, grain, rope, cloak, last pill or collar. Select **Life lost** for the tune that plays during the first second of the two-second pause. Both use all four channels. The second half of the pause is silent.

In [cmd/main.go](cmd/main.go), `playArea` starts a theme on entry to a part and brings it back after a boss. `chime` plays **Berry pop** for strawberries, the first two pills and eight phase goals, including taking the roof stairs. [cmd/video.go](cmd/video.go) advances the mixer during scrolling, dialogue and rescue animations. The music stays silent at the restart prompt and at Game Over until you press **Z** or **X**.

## Edit the example

![The puppy wags, the hen flaps and the kittens wave and stretch beside Bernadete.](../../../docs/games/bernadete/art/friends.gif)

In **Sprites → Animations**, preview **Puppy wag**, **Wing flap**, **Dock paw**, **Loft stretch** or **Caged puppy**. Each uses two poses held for 16 ticks each. The ROM reads the same artwork from **Strawberry Lane**. Choose **Beetle patrol** to see the wings change every eight ticks. The ROM sets these timings in `animal` and `draw` in [cmd/video.go](cmd/video.go). [Artwork and pattern guide](../../../docs/games/bernadete/art/README.md)

1. In **Tiles**, open **Strawberry Lane**. Zoom in on the plain blue sky tile, pattern 150, in the fifth column of the 26th row of the sheet. Use the pencil and white in the **Little town** palette to add one dot.
2. Save the copy, reopen it, build and play. The dot repeats across the sky because the garden reuses that tile. The original example stays unchanged.
3. In [cmd/main.go](cmd/main.go), change the first `thornA` position from 176 to 192. Rebuild. The first row of three spikes moves 16 pixels to the right. The renderer and collision check share the center coordinate.

[cmd/camera.go](cmd/camera.go) measures the second ascent from the original takeoff point. The view rises two pixels at each of 56, 64 and 72 pixels above takeoff. On descent, the camera retraces those steps four pixels below each threshold, or earlier when landing on a high ledge. `sms.PanHeader` keeps the two status rows in place. The renderer adds the same offset to every sprite, including the [chimney planks](cmd/roof.go). Collisions use world coordinates.

The scrolling backgrounds are ordinary 32 × 24 maps. The garden, orchard and warehouse each reuse a map with different obstacles, heights and targets. The roof, chimney, pharmacy, vet road and clinic have their own maps. The `terrain` function draws the slopes, boulders, platforms and water. It shares positions with `landHeight` and `floorHeight` in the movement code. The keeper’s yard uses the orchard trees from the start of the phase. Its three platforms scroll into view as you approach. The `meet` function moves both sprites on this map. The story panels, conversations and equipment messages all use tile 183 for the beige lines above and below the text. On the map, `fillRows` draws both borders seven columns at a time. After the exchange, `clearDialogue` restores the scenery behind the text and borders. [cmd/video.go](cmd/video.go) offsets the background, fixes the top two rows and replaces cells at the hidden left edge as ledges enter. It uses the original pattern order to draw the poses, so keep those slots stable when editing art. [cmd/story.go](cmd/story.go) stores each caption with a leading length. The renderer centers it within 28 tiles.

In [cmd/roof.go](cmd/roof.go), `plankLeft` gives each ledge’s left edge in pixels and `plankWidth` gives its width in tiles. Entry zero is the starting deck. Keep each ledge between three and six tiles wide. Change a left edge by eight pixels to shift a landing one tile. Replay the climb after changing the spacing.

Follow the middle strawberry through the code. Its world X is 272. The renderer subtracts the horizontal camera position from X and adds the current camera lift to screen Y. The renderer and collision check both use `berryHeight`. This adds `pickupLift` to the phase’s `middleBerry` height. Each pickup floats two tiles above its original position and moves up and down three pixels either side of that height. On contact, `step` marks the berry gone and calls `addPoints(1)` for one hundred points. That flag survives `startPhase` on a retry. Finishing a phase clears it for the next set of berries.

[cmd/clinic.go](cmd/clinic.go) places the three pills at world X 528, 592 and 672. Change the middle entry of `pillHeight` to move the high pill. The [tile guide](../../../docs/games/bernadete/art/README.md#dots-rescue) lists the chapter’s sprite groups and camera slots.

## Build without a display

```sh
mkdir -p romkit/build
go run ./cmd/smsengine-cli rom build -o romkit/build/bernadete.sms romkit/examples/bernadete/smsengine.json
python3 .agents/skills/validate-rom/scripts/check.py --banked --expect-kib 256 romkit/build/bernadete.sms
go test -count=1 -v ./romkit/examples/bernadete -run '^TestBernadete$'
```

The game uses a banked 256 KiB cartridge. Use the full 262,144-byte file. The first two banks hold code and resident assets. The other 14 banks provide 224 KiB for graphics, the initial RAM image and the [soundtrack](../../../docs/rom-development/20-go-rom-contract.md#concurrent-psg-tracks).

The project sources, graphics, PSG music and sound effects are original to this example and covered by the [repository license](../../../LICENSE). Keep generated assets and ROMs out of Git.
