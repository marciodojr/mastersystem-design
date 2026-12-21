# 126. Recover the Wind page

[Roadmap](../roadmaps/v1.20.0.md#126-recover-the-wind-page) · [Try the controls](../../romkit/examples/grimoires/README.md#recover-the-wind-page) · [Prototype](124-two-spells.md) · [Bellringer](125-bellringer.md)

![Two green curls moving away from the traveler after picking up the page](../images/grimoires-wind.png)

Reading the tablet reveals an [existing loose page](../games/grimoires/art/items/page/README.md) at (25, 9). The traveler can come back for it later. The page sits three rows above the patrol. Face north from (25, 10) and press Z. The page explains the signal mentioned by the [bellringer](125-bellringer.md) even if the traveler has never spoken to him.

> ONE ASKS IF THE CHILD CAME
>
> TWO SAY THE CHILD IS SAFE

The pickup plays the page chime once and selects Light. Hold Z for 24 updates with nothing to examine to turn one page. Release before turning again. Press X to cast. The [green Wind drawing](../games/grimoires/art/effects/wind/README.md) sweeps out in two copies for 24 updates. The [sound](../../romkit/library/README.md#go-example-sounds) rises and falls on the noise channel while the three tone channels keep playing. This milestone introduces the cast. [Moth movement](../roadmaps/v1.20.0.md#127-clear-a-path-past-the-moths) comes next.

## What changed

- [Game code](../../romkit/examples/grimoires/cmd/main.go) preserves the page, selected spell, tablet and glowing lintel on a return trip. A button used to read or close a message cannot turn a page. Presses during a walk or cast are consumed. Starting a new game clears both pages.
- [Wind revision 02](../games/grimoires/art/effects/wind/README.md) is one 8 × 8 pattern. To reproduce the import on the project at `44ade7fe`, use [conversion](../../.agents/skills/convert-tile-set/SKILL.md) with the approved WebP and recipe, slot 1, without placement. The saved sheet and replay matched byte for byte. One exact pattern adds 32 bytes with no flip savings. The gust uses the page’s slot in video memory only after both loose pages are gone.
- The [page test](../../internal/romkit/rombuild/grimoires_wind_test.go) checks a return visit, the two lines, 23 and 24 updates, a longer hold, both green curls, the carving, the chamber round trip and reset. The [sound test](../../internal/romkit/rombuild/tracks_test.go) compares a pickup, a second examination and a held cast with standing still at the same spot.

## Cartridge and timing

Two fresh copies of `44ade7fe` with the changes for this milestone produced the same 65,536 bytes. Banked checksum `c858`, SHA-256 `c53ae3dbdd3eb58addcdbe10999da34db390f19dcccc1b4638e5a3c74b898b7c`.

| Measurement | Result |
|---|---|
| Code, resident assets, directory | 19,916 B, 4,752 B, 25 B |
| Fixed space and bank gaps | 8,059 B fixed, 875 B and 14,831 B switched |
| Static RAM, stack bound | 1,072 B, 106 B |
| Background patterns | 322 editable and 17 generated, 109 free |

The first pickup wrote the pattern and name too late in the same update. Splitting those writes over two dialogue frames and postponing ambient refreshes during reveals reduced contention. A separate local trace varied the starting delay by 0–15 updates on the return route and on an attempt to read during a cast. The regular quest traces and these probes stayed within 59,736 T-states per update and the 20,381 non-transfer video write limit. The latest write observed was 20,373, still beyond [nominal VBlank](98-return-journey.md#limits). No physical controller, console or first-time player test was run.

## Replay the page

From the repository root, use the [village build and replay setup](125-bellringer.md#replay-the-village) through the definition of `book`, then run the following in the same shell.

```sh
road="$book right:184 wait:6 right:24 wait:28 right:112 wait:6 2:8 wait:28
right:136 wait:6 up:16 wait:6 up:24 wait:28"
approach='right:104 wait:6 2:8 wait:28 right:88 wait:6 up:56 wait:6'
study='1:8 wait:28 1:8 wait:28'
learn='right:8 wait:6 up:8 wait:6 1:38 wait:6 1:8 wait:28 1:8 wait:28'
turn='1:24 wait:6'
cast='2:8 wait:28'
replayJourney page "$road $approach $study $learn 1:36 wait:6 2:36 wait:6" \
  1506 1536 1578 1634 1676 1722 1742 1764 1769 1776 1785 1804 1906
back='down:48 wait:6 left:192 wait:6 left:24 wait:28 up:24 wait:28'
returnVisit="$road $approach $study $back $approach $learn 1:23 wait:6 1:66 wait:6 $cast"
door="$returnVisit left:8 wait:6 down:48 wait:6 left:136 wait:6 up:88 wait:6"
home="$door $cast up:8 wait:6 $turn $cast $turn up:24 wait:28 down:24 wait:28
down:88 wait:6 left:56 wait:6 left:24 wait:28 down:16 wait:6 left:224 wait:6
left:24 wait:28 left:32 wait:6 up:16 wait:6"
replayJourney revisit "$home $cast $turn $cast 1:8 wait:28" \
  1578 2236 2380 2409 2481 2821 2869 2935 3014 3066 3643 3656 3675 3742 3881
hit='right:48 wait:6 down:16 wait:390'
replayJourney death "$home down:16 wait:6 right:32 wait:6 right:24 wait:28 $hit $hit
right:48 wait:6 down:16 1:390 wait:6 1:8 wait:100" 4109 4569 5129 5249 5349
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```

SMS Engine and Genesis Plus GX v1.7.4 20221128 (Master System II, NTSC-U, BIOS and overscan off) ran these three routes, the [crossing](125-bellringer.md#replay-the-village) and the five [return routes](98-return-journey.md#reproduce-the-captures). Both showed the page after reading, the restored floor after pickup, Light at 1722, Wind at 1764 and the green cast at 1776. On returning, Wind left the passage and gate closed. Light revealed both. The selection survived losing a life. Restart and reset cleared the spell label.

Of 100 matching frame numbers, 73 agreed at SMS color precision. The differences covered moth movement on the two new page routes (18), the restart animation (1) and the [previously observed differences](125-bellringer.md#replay-the-village) in the older routes (8). All nine GX audio captures contained non-silent stereo output.

The traveler normally reveals the roots and stones before learning Wind. A separate disposable build granted the two spells at startup with Wind selected. The roots stayed shut at frame 454 and the stones stayed hidden at 912. Switching back to Light opened the trail at 520 and revealed the bridge at 978. Both emulators matched on all eight samples of that experiment.
