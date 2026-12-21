# 129. Drive out the demon

[Roadmap](../roadmaps/v1.20.0.md#129-drive-out-the-demon) · [How to play](../../romkit/examples/grimoires/README.md#drive-out-the-demon) · [Opening conversation](128-lady-at-curtain.md#chamber-dialogue)

![The traveler dodges the falling orbs and hair whips, then rescues the lady with three casts of Light](../images/grimoires-demon-battle.gif)

The lady’s last warning is the cue. Dismiss it with **Z** and the ruins score gives way to the battle theme. The stair locks on entry. The traveler regains control after the transformation. The first volley follows about a second later.

## Reading the attacks

| What the player sees | When to move |
|---|---|
| The lady disappears. Three [black orbs](../games/grimoires/art/effects/shadow-orb/README.md) fall for 80 updates. | One picks the traveler’s column as the volley begins. The others fall four columns to either side, wrapping at the edges. Sidestep after they choose their lanes. |
| She returns at one of 16 open floor positions. | Move as soon as she appears. After 32 updates of warning, two [spiky locks](../games/grimoires/art/characters/lady/README.md#hair-whips) extend in six steps over 12 updates. |
| The tips snap past her boots. | For 12 updates the strike covers a 7 × 5 rectangle centered on her feet, including the corners. Move at least three rows or four columns away. The locks retract and she disappears. |
| After three volleys and three strikes she shrinks. The demon bobs beside the pulsing star over her head. | For 120 updates, about two seconds, a fresh **X** press with Light selected can hit within three tiles on both axes. One hit ends the opening. Wind, a held button and early casts do no damage. |

The [game](../../romkit/examples/grimoires/cmd/main.go) seeds its position sequence from the time spent reading the demon’s threat and the lady’s warning. The same inputs repeat across machines. A miss leaves previous hits intact. Each attack can take one heart, followed by 120 updates of protection. Losing a life resets the fight on the stair with three hearts and keeps discoveries and spells. Losing the last life returns to the existing restart prompt.

The demon rises four pixels and settles back over 64 updates. A successful hit or a timeout clears both the demon and the star. On a hit, a sharp impact sounds as the lady blinks in place at the same rate as the traveler after damage. She disappears for four updates and reappears for four. This repeats three times over the 24 updates of the Light spell. The traveler can move during the first two reactions. The next volley takes aim when the blinking ends.

After the third hit she finishes blinking and returns to the center. The [lesser shadow](../games/grimoires/art/creatures/lesser-shadow/README.md) flees to the upper right. The ruins score returns. The lady steps aside and says `I RANG THE BELL THAT NIGHT`. Close her message and walk down the stairs. She stays free on return visits. The curtain still covers the entire mural. [Milestone 130](../roadmaps/v1.20.0.md#130-reveal-the-mural-with-wind) adds the Wind reveal.

## Cartridge and timing

Two clean builds from `cb56fdb2` plus hair whip revision 02 produced identical 65,536-byte images. The banked checksum was `ce95` and SHA-256 was `a2a6c64d04ef91d06d63e030549f74520206c3c71752376b18f5f9a44977f122`.

| Resource | Measurement |
|---|---|
| Fixed payload | 26,765 B code, 5,664 B resident assets and 25 B directory. 298 B free. |
| Switched banks | 1,517 B and 11,725 B free |
| Static RAM and stack bound | 2,648 B and 134 B |
| Patterns | 399 editable and 17 generated. 13,312 B and 32 slots free. |
| Sprites | 44 slots of 64 at full reach. Each scanline uses at most two sprites for hair and three for the lady, leaving three for the traveler and spells. The cape is hidden while the whips are out. The hovering demon reuses the first orb’s sprite slot. |

The [compiler](../../internal/romkit/rombuild/gocompile/expressions.go) loads constant right operands into DE. Simple arguments go directly onto the stack. Calls with several arguments keep left-to-right evaluation when a nested call can change state or an index can trap. These changes leave the calling convention and cartridge layout intact.

The orb (revision 01) and hair whips (revision 02) use Slate roofs. The [conversion checks](../../internal/romkit/artwork/convert_test.go) reproduce 13 distinct sprite patterns. The six mirrored pairs need separate patterns because the sprites cannot flip horizontally. The [library check](../../internal/romkit/rombuild/example_tile_sets_test.go) compares the published groups with the project. Slots 386–398 load into video slots 236–248 over the covered wall. The reveal will need to restore those patterns along with slots 213–235.

The Sound editor’s `Possession` loop uses 64 six-update steps. Two leading voices, a lower harmony and noise percussion share the four PSG channels with spell and damage cues. The [audio test](../../internal/romkit/rombuild/tracks_test.go) compares the score with the ruins until the last press, then checks the 384-update loop.

A hit replaces the queued Light cast with **Sound → Light Hit** before the next audio update. A bright octave leap drops to a thud under a short burst of noise. The two leading voices continue throughout. Tone 2 and the noise channel return to the score after 16 updates, about 0.27 seconds. The audio test casts out of range and then lands a hit. It checks both cues and compares the music with the previous loop.

A damaging volley could coincide with the pose upload, heart bar and moving hem. The game now prepares the pose early in the fall, refreshes only the lost heart during play and schedules chamber spell changes for the next video update. Local traces varied the start by 0–15 updates across seven input sequences, including repeated casts and spell changes. The longest of the 112 runs reached 54,113 of 59,736 T-states per update. The latest sampled video write outside transfers was at 19,072 T-states, inside the 20,381 regression bound and beyond [nominal VBlank](98-return-journey.md#limits).

## Replay the battle

Use the [build and replay setup](125-bellringer.md#replay-the-village) through `book`, the [return route definitions](98-return-journey.md#reproduce-the-captures) from `road=` through `finish=` and the [page route](126-wind-page.md#replay-the-page) through `door=` in the same shell. Keep the pauses between pages. These routes use Genesis Plus GX v1.7.4 20221128, Master System II, NTSC-U, with BIOS and overscan off.

```sh
openDoor='right:56 wait:6 up:96 wait:6 2:8 wait:28 up:24 wait:28'
talk='1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:92'
start="$road $tablet $openDoor $talk"
dodge='wait:10 up:24 wait:16 left:72 wait:112 right:8 wait:152 left:8 wait:132'
first="$start $dodge right:96 wait:4"
next='2:6 wait:24 left:96 wait:74 right:8 wait:152 left:8 wait:146'
second="$first $next right:72 wait:4"
last='2:6 wait:24 left:72 wait:98 right:8 wait:152 left:8 wait:146'
third="$second $last right:48 wait:4"
win="$third 2:8 wait:134 1:8 wait:40 right:24 wait:6 down:24 wait:6 down:24 wait:28 up:24 wait:28"
replayJourney battle "$win" 2105 2106 2154 $(seq 2280 3 4473) 4522 4552 4602 4692

stay="$start down:36 wait:408"
retryStart="$stay up:20 wait:4 left:68 wait:66 right:4 wait:156 left:4 wait:156 right:68 wait:10"
retryNext='2:6 wait:24 left:68 wait:102 right:4 wait:156 left:4 wait:150 right:68 wait:10'
retry="$retryStart $retryNext $retryNext 2:8 wait:134 1:8 wait:40 down:20 wait:10 down:24 wait:28"
replayJourney retry "$retry" 2515 2591 2750 2892 2910 2920 2960 3010 3190 3340 3395 3470 3500 3570 3954 4034 4168 4528 4588 4628 4668 4722 4772 4842 4892 5012
replayJourney hair "$start wait:10 up:24 wait:16 left:16 wait:144" 2574 2598 2632 2638 2648 2660 2760

windDoor="$door $cast up:8 wait:6 $turn $cast $turn up:24 wait:28"
windFight="$windDoor $talk $dodge right:72 wait:4 2:8 wait:32 1:24 wait:6 2:8 wait:50"
replayJourney wind "$windFight" 3300 3370 3510 3650 3790 3855 3910 3946 3956 3972 4016 4055 4150
closeWind="$windDoor $talk $dodge right:88 wait:4 2:8 wait:32 1:24 wait:6 2:8 wait:50"
replayJourney close "$closeWind" 3900 3954 3960 3966 3972 3975 3982 4024 4064 4170
replayJourney cross 'wait:100 up:32 wait:6 right:128 wait:6 right:24 wait:28 left:24 wait:28' 272 273 274 275 276 324 376 476
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```

| Route | Observations in SMS Engine and GX |
|---|---|
| `battle` | No damage. Full reach at 2643, exhaustion at 3000, 3624 and 4239. The demon was fleeing at 4314. Her message appeared at 4377. The traveler returned to the ruins at 4522 and found her safe at 4602. |
| `retry` | Down could not leave. Three hits cost one life. At 2910 there were three hearts and two lives. Releasing the direction halfway through the final tile of each walk kept the retry in step on both emulators. The lady was free by 4772 and the traveler left by 4892. |
| `hair` | The traveler dodged the orbs, stood beside the lady during the strike and lost one heart by 2638. |
| `wind` | The curls at 3956 left the shorter pose and curtain intact. Switching back to Light worked. |
| `close` | At 3966 and 3972 the traveler cast Wind just two columns away. Both screens matched. The star and demon stayed visible until the opening expired. |
| `cross` | The forest landing, return to the village and reset still worked. |

On the same `battle` route, GX showed the demon starting to hover at 2992, 3610 and 4200. The hits ended the hover at 3106, 3696 and 4262. SMS Engine showed the same openings at 2993, 3610 and 4201, ending at 3106, 3697 and 4263. Both emulators showed four frames hidden and four visible, repeated three times per hit.

The impact sounded on all three hits in the GX battle recording. All six GX recordings contained audio. At SMS color precision 378 of 809 paired captures matched across the entire screen. Differences included the transfer blank, moving sprites, torch and hem timing and pose changes. The [screen test](../../internal/romkit/rombuild/grimoires_test.go) checks the rise and fall during a missed opening, the disappearance of the demon and all three blinks on each hit. The [Wind test](../../internal/romkit/rombuild/grimoires_wind_test.go) checks the locked stair, retained spell after defeat and a step into the lower-left corner of the next strike. Hardware and first-time player checks remain open.

## Check the strike boundary

On the first attack, both locks extended from the temples one pair at a time. GX showed the tips at frames 2636–2647 and SMS Engine at 2637–2648. Both showed the full 56 × 48 pose for 12 frames. Damage stopped as the bottom pair retracted.

For the edges, replay `$start wait:10 up:24 wait:16` followed by the moves below and `wait:168`. The lady lands at (11, 16). Compare the third heart at frames 2622, 2632, 2643 and 2660. Both emulators showed one heart lost by 2643 in the middle column and full health throughout in the last column.

| Edge | Hit | Safe one tile farther |
|---|---|---|
| Left | `left:56` | `left:64` |
| Right | `left:8` | `left:8 wait:62 right:8` |
| Above | `left:16 wait:42 left:16 wait:4 up:24` | `left:16 wait:42 left:16 wait:4 up:32` |
| Below | `left:16 wait:42 left:16 wait:4 down:8` | `left:16 wait:42 left:16 wait:4 down:16` |

For the corners, change the last `wait:28` in `talk` to `wait:31` before setting `start`. This puts the lady in the aisle at (15, 16), clear of the pillars. Use the same approach, then either `left:24` or `right:24`, followed by `wait:38`, either `up:24` or `down:8`, and `wait:168`. All four combinations kept three hearts at 2635 and left two at 2646 in both emulators.
