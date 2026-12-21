# 127. Clear a path past the moths

[Roadmap](../roadmaps/v1.20.0.md#127-clear-a-path-past-the-moths) · [Wind page](126-wind-page.md) · [Player guide](../../romkit/examples/grimoires/README.md#pass-the-dungeon-patrols)

![The bridge guard turns north as the traveler starts across the stones](../images/grimoires-wind-bridge.png)

The traveler starts at (20, 16) on the east bank. The bridge guard is flying south toward the stones. At this distance, a fresh cast of Wind pushes it north. The other moth keeps flying toward the traveler.

| Start from the same place and time | Result in SMS Engine and Genesis Plus GX |
|---|---|
| Cast Wind and walk west | Three hearts on the west bank at frame 1944 |
| Walk at the same time without casting | Two hearts at 1944 |
| Cast Light and walk at the same time | Two hearts at 1944 |
| Wait 52 more updates before walking | Three hearts at 1996 |
| Take one step west first, cast Light and walk | Three hearts at 1950. The guard held at y = 123, then resumed by 2018. |

## Patrol rules

[Game code](../../romkit/examples/grimoires/cmd/main.go) checks once on a fresh X press. Light still reaches 24 pixels on each axis and stuns for 120 updates. Wind reaches 48 pixels on each axis. It clears the target’s stun and moves it two pixels per update for up to 16 updates. The moth can still hurt the traveler. Its wings keep moving and it resumes its ordinary pace of one pixel every other update without a pause.

A moth moves away along its patrol. An exact tie sends the bridge guard north or a horizontal guard east. When both are in range, Wind favors the bridge from row 14 southward and the tablet farther north. Both patrols pause during dialogue. A room transfer or lost life cancels any remaining push.

The first trial sampled the D-pad after the extra patrol work. On a second visit in SMS Engine, the traveler overshot the tablet by one cell and missed the page. Reading directions before audio and patrol work fixed that route and the stopping point on the west bank. The game skips those reads during dialogue and defers ambient tile refreshes while it writes text. The [ROM regression](../../internal/romkit/rombuild/grimoires_wind_test.go) checks both visits, both guards before and during Wind, the west bank and the last heart.

## Cartridge and timing

Two fresh project copies built from `15d9eb29` with this milestone’s game code produced identical 65,536-byte cartridges. Banked checksum `5b08`, SHA-256 `6e354db15e575cfbc0fb8e2c8bca9ea66546667c740f34d39a0de27668401a87`.

| Measurement | Result |
|---|---|
| Code, resident assets, directory | 21,091 B, 4,752 B, 25 B |
| Free space | 6,884 B fixed, 875 B and 14,831 B switched |
| Static RAM, stack bound | 1,076 B, 114 B |
| Background usage | 339 of 448 patterns, 109 free |
| Wind on the bridge | Seven visible sprites in eight slots. The head and body occupy different rows, so at most six overlap a scanline. |
| Longest sampled quest update | 56,990 of 59,736 T-states |
| Latest sampled non-transfer video write | 20,373 T-states, within the 20,381 regression limit and beyond [nominal VBlank](98-return-journey.md#limits) |

The [quest tests](../../internal/romkit/rombuild/tracks_test.go) and a local trace with 0–15 extra idle updates covered the return, an early button press during a cast, the Wind crossing and repeated casts near the fruit. A separate host check tried both directions at every pixel of all three patrols, the 48- and 49-pixel boundaries, overlapping targets, a stunned bridge guard and the right edge against column zero. Physical hardware and first-time playtests remain open.

## Replay the crossing

From the repository root, use the [village setup](125-bellringer.md#replay-the-village) through `book` and the [Wind page routes](126-wind-page.md#replay-the-page) through `death`. Keep the same shell and insert these routes before the Go replay.

```sh
pickup="$road $approach $study $learn"
bank='left:8 wait:6 down:48 wait:6 left:32 wait:6 wait:18'
windRow="$pickup $turn $bank"
lampRow="$pickup wait:30 $bank"
across='left:56 wait:6'
crossing() {
  replayJourney "$1" "$2" 1876 1880 1884 1889 1894 1900 1912 1922 1944
}
crossing wind "$windRow 2:4 wait:2 $across"
crossing early "$windRow wait:6 $across"
crossing distant "$lampRow 2:4 wait:2 $across"
replayJourney waiting "$windRow wait:58 $across" 1876 1934 1966 1996
replayJourney stun "$lampRow left:8 wait:6 2:4 wait:2 left:48 wait:6 wait:68" \
  1876 1890 1896 1908 1950 2018
replayJourney recovery "$windRow wait:6 left:32 wait:6 2:4 wait:2 left:24 wait:100" \
  1914 1920 1932 1950 2050
replayJourney wake "$pickup 2:4 wait:26 $turn 2:4 wait:20" \
  1722 1734 1752 1782 1786 1794 1800 1806
fruitBank="$home down:16 wait:6 right:32 wait:6 right:24 wait:28 right:192 wait:6 up:32 wait:6"
replayJourney fruit "$fruitBank 2:4 wait:24 2:4 wait:28" \
  3991 3995 4003 4004 4009 4019 4027 4037 4051 4151
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires'
```

At frame 1889 both curls, both moths, the traveler and the cape were visible at 256 × 192. In `recovery` the traveler took a hit, pushed the bridge guard south and reached the west bank with two hearts. In `wake` the stunned tablet moth at x = 180 flew west to 148 and turned back. In `fruit` two casts pushed the moth toward the right edge. It turned back both times. The two guards held still during the page dialogue at 1634 and 1676.

SMS Engine and Genesis Plus GX v1.7.4 20221128 (Master System II, NTSC-U, BIOS and overscan off) also ran the nine [previous routes](126-wind-page.md#replay-the-page). All 17 GX recordings contained non-silent audio. At SMS color precision, 88 of 168 paired frames matched. The 53 differences on the new routes were in moving sprites. At 1876 the bridge guard was at y = 115 in SMS Engine and 116 in GX. At 1889 it had turned north to 94 and 92 respectively. The other 27 differences covered the same moving patrols, restart and room transfer seen in the previous build.
