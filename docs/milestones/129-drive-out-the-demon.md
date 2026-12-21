# 129. Drive out the demon

[Roadmap](../roadmaps/v1.20.0.md#129-drive-out-the-demon) · [How to play](../../romkit/examples/grimoires/README.md#drive-out-the-demon) · [Opening conversation](128-lady-at-curtain.md#chamber-dialogue)

![The traveler dodges the falling orbs and hair whips, then rescues the lady with three casts of Light](../images/grimoires-demon-battle.gif)

The lady’s last warning is the cue. Dismiss it with **Z** and the ruins score gives way to the battle theme. The stair locks on entry. The traveler regains control after the transformation. The first volley follows about a second later.

## Reading the attacks

| What the player sees | When to move |
|---|---|
| The lady disappears. Three [black orbs](../games/grimoires/art/effects/shadow-orb/README.md) fall for 80 updates. | One picks the traveler’s column as the volley begins. The others fall four columns to either side, wrapping at the edges. Sidestep after they choose their lanes. |
| She returns at one of 16 open floor positions. | The dress appears 32 updates before her hair starts to unroll. The two [locks](../games/grimoires/art/characters/lady/README.md#hair-whips) extend together over 12 more updates. |
| The tips reach the floor. | For 12 updates the three tiles under her dress and the surrounding ring are dangerous. Back off two rows or three columns. The locks retract and she disappears. |
| After three volleys and three strikes she shrinks. A star pulses over her head. | For 120 updates, about two seconds, a fresh **X** press with Light selected can hit within three tiles on both axes. One hit ends the opening. Wind, a held button and early casts do no damage. |

The [game](../../romkit/examples/grimoires/cmd/main.go) seeds its position sequence from the time spent reading the demon’s threat and the lady’s warning. The same inputs repeat across machines. A miss leaves previous hits intact. Each attack can take one heart, followed by 120 updates of protection. Losing a life resets the fight on the stair with three hearts and keeps discoveries and spells. Losing the last life returns to the existing restart prompt.

The third hit brings the lady back to the center. The [lesser shadow](../games/grimoires/art/creatures/lesser-shadow/README.md) flees to the upper right. The ruins score returns. The lady steps aside and says `I RANG THE BELL THAT NIGHT`. Close her message and walk down the stairs. She stays free on return visits. The curtain still covers the entire mural. [Milestone 130](../roadmaps/v1.20.0.md#130-reveal-the-mural-with-wind) adds the Wind reveal.

## Cartridge and timing

Two clean builds from `0f8d8a7a` plus the M129 changes produced identical 65,536-byte images. The banked checksum was `3c03` and SHA-256 was `f29996334f3eb7161940c2f327dd6c44da10704b2f677a3ed558c8f32015947f`.

| Resource | Measurement |
|---|---|
| Fixed payload | 26,342 B code, 5,585 B resident assets and 25 B directory. 800 B free. |
| Switched banks | 92 B and 13,278 B free |
| Static RAM and stack bound | 2,614 B and 126 B |
| Patterns | 395 editable and 17 generated. 13,184 B and 36 slots free. |
| Sprites | 40 slots of 64 at full reach. Five columns of hair and dress leave three sprites per scanline for the traveler and spells. The cape is hidden while the whips are out. |

The [compiler](../../internal/romkit/rombuild/gocompile/expressions.go) loads constant right operands into DE. Simple arguments go directly onto the stack. Calls with several arguments keep left-to-right evaluation when a nested call can change state or an index can trap. These changes leave the calling convention and cartridge layout intact.

The two approved revision 01 studies use Slate roofs. The [conversion checks](../../internal/romkit/artwork/convert_test.go) reproduce nine distinct sprite patterns, with no flip savings. The [library check](../../internal/romkit/rombuild/example_tile_sets_test.go) compares the published groups with the project. Slots 386–394 load into video slots 236–244 over the covered wall. The reveal will need to restore those patterns along with slots 213–235.

The Sound editor’s `Possession` loop uses 64 six-update steps. Two leading voices, a lower harmony and noise percussion share the four PSG channels with spell and damage cues. The [audio test](../../internal/romkit/rombuild/tracks_test.go) compares the score with the ruins until the last press, then checks the 384-update loop.

A damaging volley could coincide with the pose upload, heart bar and moving hem. The game now prepares the pose early in the fall, refreshes only the lost heart during play and schedules chamber spell changes for the next video update. Local traces varied the start by 0–15 updates across seven input sequences, including repeated casts and spell changes. The longest of the 112 runs reached 54,113 of 59,736 T-states per update. The latest sampled video write outside transfers was at 18,983 T-states, inside the 20,381 regression bound and beyond [nominal VBlank](98-return-journey.md#limits).

## Replay the battle

Use the [build and replay setup](125-bellringer.md#replay-the-village) through `book`, the [return route definitions](98-return-journey.md#reproduce-the-captures) from `road=` through `finish=` and the [page route](126-wind-page.md#replay-the-page) through `door=` in the same shell. Keep the pauses between pages. These routes use Genesis Plus GX v1.7.4 20221128, Master System II, NTSC-U, with BIOS and overscan off.

```sh
openDoor='right:56 wait:6 up:96 wait:6 2:8 wait:28 up:24 wait:28'
talk='1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:92'
start="$road $tablet $openDoor $talk"
dodge='wait:10 up:24 wait:16 left:72 wait:112 right:8 wait:152 left:8 wait:132'
first="$start $dodge right:96 wait:4"
next='2:6 left:96 wait:74 right:8 wait:152 left:8 wait:146'
second="$first $next right:72 wait:4"
last='2:6 left:72 wait:98 right:8 wait:152 left:8 wait:146'
third="$second $last right:48 wait:4"
win="$third 2:8 wait:110 1:8 wait:40 right:24 wait:6 down:24 wait:6 down:24 wait:28 up:24 wait:28"
replayJourney battle "$win" 2105 2106 2154 $(seq 2280 3 4401) 4450 4480 4530 4620

stay="$start down:36 wait:408"
retryStart="$stay up:24 left:72 wait:62 right:8 wait:152 left:8 wait:152 right:72 wait:6"
retry="$retryStart $last right:72 wait:6 $last right:72 wait:6 2:8 wait:110 1:8 wait:40 down:24 wait:6 down:24 wait:28"
replayJourney retry "$retry" 2515 2591 2750 2892 2910 2920 2960 3010 3190 3340 3395 3470 3500 3570 3930 4010 4120 4480 4540 4580 4620 4650 4700 4770 4820 4940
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
| `battle` | No damage. Full reach at 2643, exhaustion at 3000, 3600 and 4191. The demon fled at 4242. Her message appeared at 4305. The traveler returned to the ruins at 4450 and found her safe at 4530. |
| `retry` | Down could not leave. Three hits cost one life. At 2910 there were three hearts and two lives. The retry ended in rescue by 4700 and departure by 4820. |
| `hair` | The traveler dodged the orbs, stood beside the lady during the strike and lost one heart by 2638. |
| `wind` | The curls at 3956 left the shorter pose and curtain intact. Switching back to Light worked. |
| `close` | At 3966 and 3972 the traveler cast Wind just two columns away. Both screens matched. The star stayed visible until the opening expired. |
| `cross` | The forest landing, return to the village and reset still worked. |

All six GX recordings contained audio. At SMS color precision 206 of 785 paired captures matched across the entire screen. Differences included the transfer blank, moving sprites, torch and hem timing and pose changes. The [screen test](../../internal/romkit/rombuild/grimoires_test.go) also misses a full opening before winning. The [Wind test](../../internal/romkit/rombuild/grimoires_wind_test.go) checks the locked stair and retained spell after defeat. Hardware and first-time player checks remain open.
