# 128. Meet the lady at the curtain

[Roadmap](../roadmaps/v1.20.0.md#128-meet-the-lady-at-the-curtain) · [Wind page](126-wind-page.md) · [How to reach the chamber](../../romkit/examples/grimoires/README.md#find-the-hidden-chamber)

![The lady greets the traveler, the demon speaks and the possession begins](../images/grimoires-curtain-scene.gif)

Read the tablet and use Light between the two torches. The lady greets the traveler the moment he enters the chamber. The conversation starts on the stair, with or without the [second page](126-wind-page.md). Press **Z** (Button 1) once per page. Holding it advances only once.

This recording and the routes below describe milestone 128. In the [current encounter](129-drive-out-the-demon.md), the fight locks the stair until the rescue.

## Chamber dialogue

**Lady**

> At last, Velis’s son has returned after so many years!

**Traveler**

> I've just received my grimoire, and I am in search of my past!

A small demon appears to the lady’s right.

**Demon**

> You foolish traveler ha! ha! ha!. It seems you have come seeking your own end. No one who has entered this room has ever left alive.

**Lady**

> GO BACK! I don't wanna hurt you!

![The lady warns the traveler while the demon waits beside her](../images/grimoires-warning.png)

The [game alphabet](../games/grimoires/art/interface/README.md#text) has capitals and spaces. On screen, “Velis’s son” becomes `THE SON OF VELIS`, “I've” becomes `I HAVE` and spaces separate the three laughs. The speaker’s name appears above two lines of text. The lady opens and closes the exchange. The traveler has two pages and the demon has three. The last page reads `GO BACK` above `I DONT WANNA HURT YOU`.

| The lady’s greeting | The demon’s threat |
|---|---|
| ![The lady recognizes the son of Velis](../images/grimoires-curtain.png) | ![The shadow says no one has ever left alive](../images/grimoires-shadow.png) |
| **The shadow takes hold** | **The possessed lady** |
| ![Her hair lifts and the shadow covers half her face](../images/grimoires-possession.png) | ![The larger figure with raised fists and glowing eyes](../images/grimoires-possessed.png) |

The demon stays beside the lady until the traveler dismisses her warning with a fresh press of **Z**. The text clears, the shadow flies into her face and she doubles in height. Movement and spells resume on the stair. Press **Down** to leave. Re-entering starts the conversation again. The curtain stays closed through the scene. [Combat and rescue](../roadmaps/v1.20.0.md#129-drive-out-the-demon) and [drawing the curtain with Wind](../roadmaps/v1.20.0.md#130-reveal-the-mural-with-wind) follow in later milestones.

## Artwork and placement

All five revision 01 drawings were approved before implementation. Their records link the lossless studies, source hashes and conversion recipes. Each uses Slate roofs, palette 1. The timing below counts updates from the moment the last page clears.

| Drawing | Pixels | Project slots | Use |
|---|---|---|---|
| [Closed curtain](../games/grimoires/art/environments/curtain/README.md) | 128 × 64 | 345–385 | Scenery from (8, 3) to (23, 10) inclusive |
| [Lady](../games/grimoires/art/characters/lady/README.md) | 16 × 16 | 322–325 | On entry, throughout the conversation and through update 32 |
| [Lesser shadow](../games/grimoires/art/creatures/lesser-shadow/README.md) | 8 × 8 | 326 | Waits through the warning, then flies on updates 8–32 |
| [Possession](../games/grimoires/art/characters/lady/README.md#in-the-game) | 16 × 24 | 327–332 | Updates 33–48 |
| [Possessed lady](../games/grimoires/art/characters/lady/README.md#in-the-game) | 24 × 32 | 333–344 | From update 49 |

The [project](../../romkit/examples/grimoires/smsengine.json) keeps the original [mural](../games/grimoires/art/environments/velis-mural/README.md) on the base layer. All 128 scenery cells over it are opaque. The hem rises for 12 of 64 updates. Only 38 pixels change in the two central cells. Even the name of Velis stays hidden.

The initial reduction needed 117 patterns with 109 available. After local pixel corrections the folds use 81 distinct tiles, or 41 with horizontal flips. This saves 1,280 bytes. The [bundled sheet](../../romkit/library/README.md#go-example-tile-sets) preserves the five groups and their transforms. The [recipe tests](../../internal/romkit/artwork/convert_test.go) regenerate the patterns. The [library test](../../internal/romkit/rombuild/example_tile_sets_test.go) checks the groups and round trip.

## Cartridge and timing

Two clean builds of `3cf7b683` with the lady’s final warning produced identical 65,536-byte cartridges. The banked checksum is `4e56` and SHA-256 is `5ca490557bf7df43746c63ba34c86e307dc3c99e76670e6dff5e2c5274133812`.

| Measurement | Result |
|---|---|
| Code, resident assets, directory | 25,777 B, 4,752 B, 25 B |
| Free space | 2,198 B fixed, 380 B and 13,278 B switched |
| Static RAM, stack bound | 2,328 B, 118 B |
| Background usage | 386 editable + 17 generated = 403 of 448 patterns, 12,896 B, 45 slots free |
| Largest pose | 12 sprites, three per row. With the traveler, cape and a cast, at most 18 visible sprites in 32 of 64 slots and at most seven on any scanline. |
| Longest sampled update | 56,866 of 59,736 T-states |
| Latest sampled video write outside transfers | 20,095 T-states, below the 20,381 regression limit and beyond [nominal VBlank](98-return-journey.md#limits) |

The [game](../../romkit/examples/grimoires/cmd/main.go) borrows video slots 213–235 from the covered wall for the sprites. The reveal will need to restore the wall patterns. The first implementation wrote all twelve sprite entries at once and reached 24,353 T-states for a video write. The game now prepares one hidden part per update, then shows the complete pose. Her feet stay at (124, 120). The gold clasp and braid stay visible as the shadow spreads.

The [quest timing checks](../../internal/romkit/rombuild/tracks_test.go) reached 56,620 and 20,095 T-states respectively. A local trace of eight routes with 0–15 extra idle updates each reached 56,866 and 19,847. The [screen checks](../../internal/romkit/rombuild/grimoires_test.go) cover all seven pages, the demon’s entrance, the moving hem, the flight, both transformation poses and the restored stair. The [Wind test](../../internal/romkit/rombuild/grimoires_wind_test.go) also tries early and held presses. The ruins soundtrack continues through the exchange.

On a page change the game clears two columns per update, then writes two at a time. Restoring the three rows of floor and stair takes 28 updates. During the village inscription the game now checks the panel once for each pair of letters to keep video writes within the regression limit.

## Replay the chamber

From the repository root, use the [village setup](125-bellringer.md#replay-the-village) through `book`, then the [return route definitions](98-return-journey.md#reproduce-the-captures) from `road=` through `finish=`. For the Wind run, use the [page route](126-wind-page.md#replay-the-page) through `door=` in the same shell.

```sh
openDoor='right:56 wait:6 up:96 wait:6 2:8 wait:28 up:24 wait:28'
aisle="$road $tablet $openDoor"
slowTalk='wait:144 1:8 wait:160 1:8 wait:160 1:8 wait:160 1:8 wait:160 1:8 wait:196 1:8 wait:160 1:8 wait:174'
replayJourney speech "$aisle $slowTalk" 2104 2105 2106 $(seq 2107 3 3523)

talk='1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:92'
again='down:24 wait:28 up:24 wait:28'
unwind='down:24 wait:28 down:88 wait:6 left:56 wait:6'
roundtrip="$talk $again $talk $unwind"
replayJourney tablet-chamber "$aisle $roundtrip $returnTrip $finish" \
  1542 2066 2102 2104 2105 2106 2154 2190 2226 2262 2298 2334 2370 2400 2416 2436 \
  2452 2470 2522 2526 2527 2528 2574 2754 2890 2942 3682 3718 3914 4160 4296
replayJourney gate-chamber "$gate $tablet $openDoor $roundtrip $returnTrip" \
  808 1562 1638 1888 1942 2486 3010 3046 3048 3049 3050 3098 3134 3170 3206 3242 \
  3278 3314 3360 3380 3414 3466 3470 3471 3472 3518 3834 3886 4626 4662 4798

windDoor="$door $cast up:8 wait:6 $turn $cast $turn up:24 wait:28"
holdStory='down:24 wait:8 2:36 wait:6 1:60 wait:6 1:8 wait:28 1:8 wait:28 1:8 wait:28
1:8 wait:28 1:8 wait:28 1:8 2:98 wait:16'
replayJourney visit "$windDoor $holdStory 2:8 wait:28 down:24 wait:28" \
  2971 3019 3051 3087 3159 3195 3231 3267 3303 3339 3377 3394 3409 3437 3461 3473 3497 3549 3649
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```

SMS Engine and Genesis Plus GX v1.7.4 20221128 (Master System II, NTSC-U, BIOS and overscan off) agreed on the full screen for every settled page below at SMS color precision.

| `speech` frame | Speaker and action |
|---|---|
| 2155 | The lady recognizes the traveler on the stair. |
| 2380 and 2521 | The traveler describes his grimoire and his search. No shadow is visible. |
| 2692, 2860 and 3028 | The demon appears, laughs and threatens the traveler. The lady stays at her normal size. |
| 3235 and 3340 | The lady tells the traveler to go back. The demon waits beside her. |
| 3430 | The text has cleared. The possessed lady stands above the restored stair. |

All 473 sampled frames from 2107 through 3523 in each emulator matched one of the two opaque curtain states over the entire mural. In both clue orders the traveler returned to the village and heard the keeper’s answer after visiting the chamber twice. In `visit`, Down and X left the greeting in place. Holding Z advanced one page. Holding X through the transformation did not queue a cast. A fresh X press produced Wind at 3473 and the traveler returned to the ruins at 3549 with Wind selected.

The two emulators matched on 402 of 570 frame pairs across five routes, including 341 of the 477 samples in `speech`. Differences included moving sprites, page transitions, torch and hem timing and room transfers. As in the earlier build, the first visible tablet-route chamber frame was 2105 in GX and 2106 in SMS Engine. All five GX recordings contained non-silent audio. Physical hardware and first-time playtests remain open.
