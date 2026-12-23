# 135. Bring Fire back to Velis

[Roadmap](../roadmaps/v1.21.0.md#135-bring-fire-back-to-velis) · [Play guide](../../romkit/examples/grimoires/README.md#recover-the-fire-page) · [Scribe and startup layout](134-scribe.md)

The note in the bowl reads “We left names at the gate.” The page is collected once, without changing the selected spell. The first unused hold of Button 1 turns a page after 24 updates. Keep holding through pickup and the spell stays put. Release between turns. Wind scatters ash, Light inspects the bowl and a fresh Fire cast lights it. The message identifies the gate mark; no new emblem tile is needed.

![The flame and the gate clue in the winter city](../images/grimoires-fire.png)

The [approved bowl](../games/grimoires/art/objects/brazier/README.md) uses the last free background pattern. Conversion and saved-sheet inspection agreed on preview and layout. Placement changed one base cell at (4, 14), made solid in the project. One exact pattern, no flip savings. The page at (4, 13) uses a copy of the original page in slot 176 because Wind already occupies slot 82. The torch animation reads its frames from ROM, not this video slot. The lit bowl and Fire cast reuse fixed flame 178. The first replay used live torch slot 163, which left the flame dependent on the last ruins animation frame. The fixed frame avoids that dependency. The [sheet test](../../internal/romkit/artwork/convert_test.go) checks the reduction and budget.

## Capacity

64 KiB, checksum `ec0c`, SHA-256 `1a9ef3b58f33de24bfd61c2d771d8a5da3aab2cc1e5c89e97bedb2eed99b8038`. Code 21,483 B, resident assets 6,879 B, directory 40 B, fixed free 4,350 B. Banks 2 and 3 have 493 and 3,712 B free. Static RAM 3,354 B, stack budget 126 B. The 431 editable and 17 generated patterns use 14,336 B. The next encounter needs to reuse patterns or recover slots before adding graphics.

## Controller checks

SMS Engine headless and Genesis Plus GX v1.7.4 20221128 (Master System II, NTSC-U, BIOS and overscan disabled) replayed the same ROM, including resets. After rounding RGB channels to the nearest multiple of 85, 24 of 34 captures matched at the same frame and six matched an adjacent frame. The remaining four (between 7010 and 7155, late 6778, return 6858) differed only within the traveler’s lower sprite at the closest sample within two frames. The stationary return at 7008 matched exactly. These are gameplay checks, not evidence of identical frame timing.

- **fire:** Walk west from the gate, hold through pickup, read the note at 6362, turn Wind to Fire and cast. The capture above is SMS Engine frame 6474.
- **return:** Without ringing, leave by the south gate and come back. The flame remains at 7008 with neither reply star.
- **between:** Leave the bell with one star. Collect Fire, heat the bowl, turn through Light to Wind and finish the reply. At 7230 the bellringer has stepped south and both stars remain.
- **late:** Both stars and the bellringer's new position survive lighting the bowl after the second toll.
- **cold:** Cast Wind, collect the page, cycle through Fire to Light and inspect the still-cold bowl.
- **direct:** Return with the tablet without visiting the city.

The [bell regression](../../internal/romkit/rombuild/grimoires_bell_test.go) also takes the page after the confession and returns to the keeper. No physical hardware or first-time player observations.

## Reproduce

Use the [previous build and route setup](134-scribe.md#reproduce) through `source "$work/routes"` with the current example. Run in Bash:

```bash
visit="up:64 wait:6 left:88 wait:6 up:8 wait:6"
take="1:40 wait:6 $tap $tap"
heat="$turn $cast $tap"
start="$entrance $visit"
runFire() {
  name=$1
  route=$2
  n=$(echo "$route"|tr ' ' '\n'|awk -F: '{s+=$2} END{print s}')
  echo "$name $n"
  replayJourney "$name" "$route" $((n-220)) $((n-150)) $((n-75)) $((n-38)) "$n"
}
runFire fire "$start $take $heat"
fromBell="down:16 wait:6 left:144 wait:6 up:8 wait:6"
toBell="right:144 wait:6 up:16 wait:6"
back="right:88 wait:6 down:64 wait:6 down:24 wait:28 up:24 wait:56"
runFire return "$start $take $heat $back $visit left:16 wait:6"
runFire between "$one $fromBell $take $heat $turn $turn $toBell 2:8 wait:88"
runFire late "$two $fromBell $take $heat"
runFire cold "$start $cast $tap $take $turn $turn $cast $tap"
replayJourney direct "$directTablet" 1542 3000 3100
SMS_REPLAY_DIR="$work" go test -count=1 -timeout 12m -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```
