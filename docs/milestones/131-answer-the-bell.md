# 131. Answer the bell

[Roadmap](../roadmaps/v1.20.0.md#131-answer-the-bell) · [How to play](../../romkit/examples/grimoires/README.md#answer-the-bell) · [Meet the bellringer](125-bellringer.md) · [Recover Wind](126-wind-page.md) · [Rescue the lady](129-drive-out-the-demon.md)

![Two white stars appear above the bell. The bellringer moves down to the east road and admits cutting the rope.](../images/grimoires-bell-reply.gif)

One toll asked if the child arrived. Two tell Velis that the child is safe. The traveler can answer as soon as they learn Wind, even without meeting the bellringer or entering the hidden chamber.

## Sending the reply

Stand on either tile directly below the bell, (21, 13) or (22, 13). Facing does not matter. Each fresh cast of Wind adds one white star over the roof and plays one toll. Release **X** between casts. The first star lasts until the second toll or a new game. Further casts produce an ordinary gust.

| Stars | Where to find the bellringer | What he says |
|---|---|---|
| None or one | Face north at (24, 13) by the cottage. | “One ring came from the ruins.” Then “Our rope was already cut.” |
| Two | Face north at (24, 16) by the road. | “I cut the rope.” Then “The keeper asked me to.” |
| Two, after his confession | Return to the same spot by the road. | “Now they know you are safe.” |

After an early reply the lady adds “I heard your two rings” to her rescue message. If she is already safe, speak to her from (18, 15) or (19, 15) facing north. The keeper still gives both answers about Velis. The bell is optional.

## Sound and movement

The [game](../../romkit/examples/grimoires/cmd/main.go) reuses a spell spark for each star. The [signal bell](../games/grimoires/art/objects/signal-bell/README.md) stays in place. When the second star appears, the [bellringer](../games/grimoires/art/characters/bellringer/README.md) moves south one pixel per update over 24 updates. His old spot becomes walkable and his new spot blocks movement. His original front view uses four colors shared by the two palettes. Video slots 155 and 156 hold copies of the two patterns. The stars reuse sprite slots 2 and 4. The bellringer uses 8 and 9, leaving space for a cast.

Choose **Sound → Bell** in Grimoires or **Sound → Library → Browse → Grimoires Bell** for the [bundled cue](../../romkit/library/README.md#go-example-sounds). The 68-update toll starts with a short gust and a 1,257 Hz overtone over a 523 Hz tone. The overtone drops to the octave as the bell fades. The village melody continues on tone 0. The [controller and sound test](../../romkit/examples/grimoires/bell_test.go) compares both strikes against the same journey with the casts released. It checks the melody throughout, the return of the accompaniment, the two stars, the bellringer’s colors, the keeper’s lines and reset.

## Replay the reply

Use the [mural replay](130-wind-mural.md#replay-the-reveal) setup and its route variables through `visit=`, including the earlier battle variables. Skip the replay calls. Run the following in the same shell from the repository root. The helper appends a reset and 100 frames to each route.

```sh
tap='1:8 wait:28'
village='left:24 wait:28 down:16 wait:6 left:224 wait:6 left:24 wait:28'
east='left:72 wait:6 up:24 wait:6'
page="$road $approach $study $learn"
west='left:8 wait:6 down:48 wait:6 left:192 wait:6'
silent="$page $west $village $east"
zero="$silent $cast $turn"
one="$zero 2:112 wait:20"
two="$one 2:8 wait:88"
repeatBell="$two $cast"
watch='down:24 wait:6 right:16 wait:6 up:8 wait:6'
confession="$repeatBell $watch $tap $tap $tap $tap $tap"
lightGate="right:24 wait:6 $turn $cast $tap"
keeper="left:32 wait:6 up:40 wait:6 left:56 wait:6 up:8 wait:6 $tap $tap $tap"
march='right:56 wait:6 right:24 wait:28 right:224 wait:6 up:16 wait:6 up:24 wait:28'
before="$confession right:8 wait:6 $turn right:48 wait:6 right:24 wait:28 right:224 wait:6 up:16 wait:6 up:24 wait:28 $openDoor $talk"
later="$visit down:24 wait:28 down:88 wait:6 left:56 wait:6 $village $east $cast wait:48 $cast $watch $tap $tap $tap $march right:56 wait:6 up:84 wait:10 up:24 wait:28"
out='down:24 wait:6 right:72 wait:6 right:24 wait:28'
dead='right:48 wait:6 down:16 wait:310'
backBell="left:24 wait:28 $east"
retryBell="$one $out $dead $backBell wait:64 $cast wait:66 $watch $tap $tap $tap"
restart="$retryBell right:56 wait:6 right:24 wait:28 $dead $dead wait:28 $tap wait:100"
dawn="$before $dodge right:96 wait:4 $next right:72 wait:4 $last right:48 wait:4 2:8 wait:134"
late="$later up:20 wait:12 right:20 wait:12 up:26 wait:12 $tap wait:30"
readLine='1:8 wait:124'
reply="$repeatBell $watch $readLine $readLine $tap $readLine $tap $lightGate $keeper"
skipBell="$road $tablet $returnTrip $finish"
returnRoad="$confession right:56 wait:6 right:24 wait:28 $dead $backBell $cast wait:48 $watch $tap $tap"
cross='wait:100 up:32 wait:6 right:128 wait:6 right:24 wait:28 left:24 wait:28'
replayJourney reply "$reply" $(seq 2340 3330) 3404 3440 3628 3666 3716 3816
replayJourney retry "$restart" 2630 2960 3234 3340 3416 3480 3580 3610 3680 3960 4288 4494 4578 4728 4828
replayJourney early "$dawn" 2633 2733 3410 3760 4050 4730 5200 5810 5966 6082
replayJourney late "$late" 4380 5898 6144 6850 6960 7040 7078 7710 7770 7820 7898 8006
replayJourney silent "$skipBell" 2436 2598 2760 2920 2958 3000 3100
replayJourney cross "$cross" 272 273 274 275 276 324 376 476
replayJourney returnRoad "$returnRoad" 3028 3450 3590 3672 3710 3830 3862 3904 4004
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
go test -count=1 -v ./romkit/examples/grimoires ./romkit/examples -run '^TestGrimoires|^TestExampleSoundsMatchBundledLibrary$'
```

SMS Engine and Genesis Plus GX v1.7.4 20221128 ran the same cartridge at 256 × 192. GX used Master System II, NTSC-U, BIOS off and overscan off.

| Route | Observations in both emulators |
|---|---|
| `reply` | Light left the roof clear. Holding X for 112 frames gave one star. A fresh Wind cast added the second. A third cast kept both stars. The confession appeared at 2950 and 3090, the follow-up at 3270 and the gate inscription at 3404. Both keeper lines appeared at 3628 and 3666. |
| `retry` | After a lost life the traveler returned with one star and Wind selected at 3340. A second gust completed the reply. Game over appeared at 4578. Z restored the original village by 4728. |
| `returnRoad` | Both stars and the new position survived a lost life. Another Wind cast left the follow-up intact at 3862. |
| `early` and `late` | At 5966 the lady acknowledged an early reply in front of the closed curtain. At 7898 she acknowledged a later reply in front of the uncovered mural. |
| `silent` | The keeper gave the same two answers at 2920 and 2958 with no stars and no Wind page. |
| `cross` | The forest crossing, return and reset still worked. |

GX recorded both strikes at frames 2520 and 2652. The 1,257 Hz attack was present on both, absent on the third gust. The first two stars appeared at 2521 and 2653 in SMS Engine, one frame later than in GX. At equal frame numbers 773 of 1,065 full screens matched after conversion to Master System colors. Differences included moving sprites, room changes and ambient animation. The GIF samples every sixth frame of SMS Engine from 2400 through 3276 and pauses on the final line.

## Cartridge and timing

Two clean CLI builds from `0a835d5d` plus the milestone 131 changes produced byte-identical exports and 65,536-byte cartridges. The kit checksum was `27dc`. SHA-256 was `f072179e50d37fd3fb5a1696d00ff50fc3e0beecaee41493ac87d8e98ad593c1`.

| Resource | Measurement |
|---|---|
| Fixed area | 25,905 B code, 5,808 B resident assets, 30 B directory, 1,009 B free |
| Switched banks | 1,517 B and 10,172 B free |
| Static RAM and stack bound | 2,900 B and 136 B |
| Patterns | 399 editable and 17 generated, 32 slots free |

Across eight gameplay traces and 16 starting offsets, the longest sampled update took 53,163 of 59,736 T-states. The latest sampled video write outside transfers was at 17,997 T-states, within the 20,381 regression bound and beyond [nominal VBlank](98-return-journey.md#limits). These measurements exclude startup and cartridge restart. Physical hardware and first-time player testing remain open.
