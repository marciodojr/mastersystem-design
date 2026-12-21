# 128. Meet the lady at the curtain

[Roadmap](../roadmaps/v1.20.0.md#128-meet-the-lady-at-the-curtain) · [Wind page](126-wind-page.md) · [How to reach the chamber](../../romkit/examples/grimoires/README.md#find-the-hidden-chamber)

![A shadow flies into the lady as she warns the traveler to turn back](../images/grimoires-curtain-scene.gif)

Read the tablet and use Light between the two torches. A lady stands at the end of the aisle. A draft lifts the gold hem behind her. Walk three steps north from the stair and she calls out `GO BACK`. The little demon crosses the room, darkens her face and grows with her until she towers over the traveler.

| On entry | The warning |
|---|---|
| ![A woman in blue in front of the closed curtain](../images/grimoires-curtain.png) | ![A small shadow approaches from her right](../images/grimoires-shadow.png) |
| **The shadow takes hold** | **The possessed lady** |
| ![Her hair lifts and the shadow covers half her face](../images/grimoires-possession.png) | ![The larger figure with raised fists and glowing eyes](../images/grimoires-possessed.png) |

The scene works with or without the [second page](126-wind-page.md). The traveler can retreat at any time. Re-entering restores the lady and restarts the encounter. She holds her final pose until departure. [Combat and rescue](../roadmaps/v1.20.0.md#129-drive-out-the-demon) come next. The [Wind reveal](../roadmaps/v1.20.0.md#130-reveal-the-mural-with-wind) will require a new cast after the rescue.

## Artwork and placement

All five revision 01 drawings were approved before implementation. Their records link the lossless studies, source hashes and conversion recipes. Each uses Slate roofs, palette 1.

| Drawing | Pixels | Project slots | Use |
|---|---|---|---|
| [Closed curtain](../games/grimoires/art/environments/curtain/README.md) | 128 × 64 | 345–385 | Scenery from (8, 3) to (23, 10) inclusive |
| [Lady](../games/grimoires/art/characters/lady/README.md) | 16 × 16 | 322–325 | On entry and through the warning |
| [Lesser shadow](../games/grimoires/art/creatures/lesser-shadow/README.md) | 8 × 8 | 326 | Updates 8–32 |
| [Possession](../games/grimoires/art/characters/lady/README.md#in-the-game) | 16 × 24 | 327–332 | Updates 33–48 |
| [Possessed lady](../games/grimoires/art/characters/lady/README.md#in-the-game) | 24 × 32 | 333–344 | From update 49 |

The [project](../../romkit/examples/grimoires/smsengine.json) keeps the original [mural](../games/grimoires/art/environments/velis-mural/README.md) on the base layer. All 128 scenery cells over it are opaque. The hem rises for 12 of 64 updates. Only 38 pixels change in the two central cells. Even the name of Velis stays hidden.

The initial reduction needed 117 patterns with 109 available. After local pixel corrections the folds use 81 distinct tiles, or 41 with horizontal flips. This saves 1,280 bytes. The [bundled sheet](../../romkit/library/README.md#go-example-tile-sets) preserves the five groups and their transforms. The [recipe tests](../../internal/romkit/artwork/convert_test.go) regenerate the patterns. The [library test](../../internal/romkit/rombuild/example_tile_sets_test.go) checks the groups and round trip.

## Cartridge and timing

Two clean builds of `00be3223` with this milestone’s changes produced identical 65,536-byte cartridges. The banked checksum is `7616` and SHA-256 is `6b89e6f834b000a35395208a0ed3224d5721dd9a584d66d474dea4e2c881d567`.

| Measurement | Result |
|---|---|
| Code, resident assets, directory | 23,333 B, 4,752 B, 25 B |
| Free space | 4,642 B fixed, 380 B and 13,278 B switched |
| Static RAM, stack bound | 1,164 B, 116 B |
| Background usage | 386 editable + 17 generated = 403 of 448 patterns, 12,896 B, 45 slots free |
| Largest pose | 12 sprites, three per row. With the traveler, cape and a cast, at most 18 visible sprites in 32 of 64 slots and at most seven on any scanline. |
| Longest sampled update | 56,866 of 59,736 T-states |
| Latest sampled video write outside transfers | 20,272 T-states, below the 20,381 regression limit and beyond [nominal VBlank](98-return-journey.md#limits) |

The [game](../../romkit/examples/grimoires/cmd/main.go) borrows video slots 213–235 from the covered wall for the sprites. The reveal will need to restore the wall patterns. The first implementation wrote all twelve sprite entries at once and reached 24,353 T-states for a video write. The game now prepares one hidden part per update, then shows the complete pose. Her feet stay at (124, 120). The gold clasp and braid stay visible as the shadow spreads.

The [quest timing checks](../../internal/romkit/rombuild/tracks_test.go) reached 56,736 and 20,095 T-states respectively. The table includes a separate local trace of seven routes with 0–15 extra idle updates each. These covered approach, retreat, casting during the transformation, returning home, an early button press, the bridge and the fruit. The [screen checks](../../internal/romkit/rombuild/grimoires_test.go) compare the full landing and final pose, time the draft and check the warning, moving shadow and changing face. Staging the room and lifting the hem can defer a torch refresh.

## Replay the chamber

From the repository root, use the [village setup](125-bellringer.md#replay-the-village) through `book`, then the [return route definitions](98-return-journey.md#reproduce-the-captures) from `road=` through `finish=`. For the Wind run, use the [page route](126-wind-page.md#replay-the-page) through `door=` in the same shell.

```sh
openDoor='right:56 wait:6 up:96 wait:6 2:8 wait:28 up:24 wait:28'
aisle="$road $tablet $openDoor"
replayJourney tablet-entry "$road $tablet $chamber $returnTrip $finish" \
  2102 2103 2104 2105 2106 2107 2108 2154 2194 2234 2235 2236 2237 2238 \
  2286 2287 2288 2289 2290 2291 2292 2338 2390
replayJourney gate-entry "$gate $tablet $chamber $returnTrip" \
  3046 3047 3048 3049 3050 3051 3052 3098 3138 3178 3179 3180 3181 3182 \
  3230 3231 3232 3233 3234 3235 3236 3282 3334
replayJourney haunt "$aisle up:24 wait:96 down:24 wait:6 down:24 wait:28 up:24 wait:28" \
  2104 2105 2106 2115 2120 2130 2145 2154 2178 2185 2189 2191 2198 2207 2210 \
  2213 2218 2226 2227 2230 2238 2244 2264 2274 2304 2356 2408
replayJourney retreat "$aisle up:24 wait:6 down:24 wait:6 down:24 wait:28 up:24 wait:28" \
  2188 2208 2216 2218 2246 2270 2318 2418
windDoor="$door $cast up:8 wait:6 $turn $cast $turn up:24 wait:28"
replayJourney overlap "$windDoor up:24 wait:6 2:8 wait:24 2:8 wait:70 down:24 wait:6 down:24 wait:28" \
  2971 3019 3059 3071 3087 3099 3123 3159 3241 3341
replayJourney scene "$aisle up:24 wait:164" $(seq 2104 2342)
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```

SMS Engine and Genesis Plus GX v1.7.4 20221128 (Master System II, NTSC-U, BIOS and overscan off) showed the curtain on the same first visible chamber frames that previously showed the mural.

| Clue order | First entry, GX / SMS Engine | Second entry, GX / SMS Engine |
|---|---|---|
| Tablet first | 2105 / 2106 | 2289 / 2290 |
| Gate first | 3049 / 3050 | 3233 / 3234 |

In `scene`, the full 128 × 64 region matched one of the two opaque curtain states on every visible chamber frame through 2342. The draft lifted the hem at frames 2152, 2216 and 2280 in both emulators. In `retreat` the traveler left during the transformation and saw the original lady on returning. In `overlap` both Wind casts left the wall covered. At 3241 the traveler was back in the ruins with Wind selected.

Across the [17 earlier routes](127-wind-moths.md#replay-the-crossing) and the five new spot checks, 144 of 264 pairs matched at SMS color precision. In the continuous recording 174 of 240 matched. Differences included movement, lettering, pose changes, the hem and room transitions. For example, the largest pose appeared at 2227 in GX and one frame later in SMS Engine. All 23 GX audio captures contained non-silent output. Physical hardware and first-time playtests remain open.
