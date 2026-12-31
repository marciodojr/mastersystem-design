# 186 · Three gates

[Roadmap](../roadmaps/v1.28.0.md#186-oriental-village-heaven-and-hell) · [Catalog checks](183-contrasting-themes.md) · [Import guide](../tilesets/README.md)

**Complete on the version branch.** The catalog has 30 downloads across 15 themes. Each new pair uses a 16 × 12 terrain sheet and a 16 × 16 objects sheet. The entrance is a single group on the objects sheet. All coordinates count 8 × 8 tiles from zero at the top left.

## Oriental village

![Lanterns hang beside a round opening in a garden wall above a red bridge, flowering plum and koi.](../tilesets/lantern-garden/scene.png)

[Lantern Canal](../tilesets/lantern-canal/README.md) and [Lantern Garden](../tilesets/lantern-garden/README.md) share **Design review** in slot 0. The [original path](../tilesets/lantern-canal/scene.txt) runs straight from the bridge to a circular opening. The [second path](../tilesets/lantern-canal/README.md#turn-the-path-toward-the-left-pavilion) turns left beside the lanterns. Two wall strips fill the old opening. The ring, lanterns and view through the gate move together.

## Heaven

![Feathered wings surround golden gates above a stairway and two harps among the clouds.](../tilesets/heaven-gates/scene.png)

[Heaven Ascent](../tilesets/heaven-ascent/README.md) and [Heaven Gates](../tilesets/heaven-gates/README.md) use **Design review** in slot 0. The [original stairway](../tilesets/heaven-ascent/scene.txt) aligns the gold diamonds on both landings. In the [second approach](../tilesets/heaven-ascent/README.md#turn-right-at-the-sky-bridge), the upper flight, landing and wings move right. The two wing tips remain clear of the pillars.

## Hell

![Two channels of molten rock flank a descending stairway. A horned skull and lock mark the iron gates below.](../tilesets/furnace-gates/scene.png)

[Furnace Descent](../tilesets/furnace-descent/README.md) and [Furnace Gates](../tilesets/furnace-gates/README.md) use **Village daylight** in slot 0. The [stairway](../tilesets/furnace-descent/scene.txt) descends toward the skull and padlock. Moving the [threshold markers](../tilesets/furnace-descent/README.md#move-the-markers-and-the-gates) shifts the turn at the foot of the stairs. The wall, embers and cracked stone replace the exposed part of the old entrance.

## Search and downloads

In Chrome at 1160 × 844 and 390 × 844, “gate” returned four cards. Each filter narrowed the results to one sheet. Opening it by keyboard, following the companion link both ways and returning to the catalog preserved the query and theme.

| Theme | Search result | Group | Original | Moved |
|---|---|---|---|---|
| Medieval village | [Medieval Square](../tilesets/medieval-square/README.md) | Town gate | (12, 0) | Existing terrain |
| Oriental village | Lantern Garden | Moon gate | (12, 0) | (8, 0) |
| Heaven | Heaven Gates | Winged gates | (10, 0) | (12, 0) |
| Hell | Furnace Gates | Iron gates | (10, 14) | (12, 14) |

“Village” now returns ten cards across five themes. The [catalog tests](../site/test_tilesets.py) cover each pair, the gate results and reciprocal links. All 30 detail pages and native downloads matched their records over HTTP with JavaScript enabled and disabled. The site check verified 53 canonical URLs, both courses and their project archives.

## Import and replay

The [headless suite](../tilesets/woodland_test.go) ran on `f1eacc56` with the new artwork and tests. Each PNG imported alone at original size with zero color error, no palette ties and no map changes. The CLI repeated each recipe on a disposable copy, applied the reviewed result and inspected the saved sheet. Layouts and native previews matched the sources. Each combined room reopened with both sets of named groups. The edits used those groups without another import.

| Download | Exact patterns | Editable | Generated on full placement | Bytes saved | Room slots | Free of 448 |
|---|---:|---:|---:|---:|---:|---:|
| [Lantern Canal](../tilesets/lantern-canal/lantern-canal.png) | 140 | 116 | 1 | 736 | 118 | 330 |
| [Lantern Garden](../tilesets/lantern-garden/lantern-garden.png) | 238 | 238 | 0 | 0 | 324 | 124 |
| [Heaven Ascent](../tilesets/heaven-ascent/heaven-ascent.png) | 132 | 90 | 0 | 1344 | 91 | 357 |
| [Heaven Gates](../tilesets/heaven-gates/heaven-gates.png) | 196 | 170 | 5 | 672 | 198 | 250 |
| [Furnace Descent](../tilesets/furnace-descent/furnace-descent.png) | 143 | 131 | 0 | 384 | 132 | 316 |
| [Furnace Gates](../tilesets/furnace-gates/furnace-gates.png) | 211 | 196 | 0 | 480 | 280 | 168 |

The first four counts describe each sheet. The final two describe the saved terrain and then the combined scene. Moving the gate and rebuilding its approach left each room’s pattern count unchanged. All three layouts per theme were inspected at native size.

Each 32 KiB ROM built twice identically and matched a separate CLI build. The previous 31 images kept their original bytes. SMS Engine and Genesis Plus GX v1.7.4 20221128 matched all 49,152 expected pixels after 100 idle frames and again 100 frames after reset. The independent check used Master System II NTSC-U with BIOS and overscan disabled. It accounted for RGB565 output and compared the restored terrain, new route and moved gate with the source artwork. All recordings were silent. Physical hardware and independent reader checks remain open.

| ROM | SHA-256 | Kit checksum |
|---|---|---|
| `canal.sms` | `5bd410bbea2837ca684f661ebaf5c3cce9624625605d9ad7601c9692afc92336` | `05be` |
| `garden.sms` | `850f8ee4a1ebfff78d72418bea0cb37b776558c19cf814161fa369a492299c68` | `f102` |
| `garden-moved.sms` | `03ac72079fae54b9452122d6ac1801c0ad819ce5872fdd0b8f6c52aba9d8250b` | `f1a3` |
| `ascent.sms` | `a80cc4959333bd8b60dc39e8fa821ff1872284147552603b3219213262072442` | `ef12` |
| `wings.sms` | `9eab72b9890468a01dc46ad474433563ad0479f8684ea7cca63fcc6cb5097d85` | `0448` |
| `wings-moved.sms` | `45200ee2ef43bed8fa78138432984649a1ec8a4145b3221ee504e4857beebd0b` | `0448` |
| `descent.sms` | `378f8e00daedbe81254fe1e96d6e2c7cfbd21d9741d8b98f25b4ce49fbc56056` | `58b1` |
| `iron.sms` | `1d4907dc9d9ced78a06489b0063b41b02e3ee0dbbcc3d4b69ae2473bcafa5c76` | `5be3` |
| `iron-moved.sms` | `1ad1204f6d932a24afd42c658ce6adbb46b71d7c85f22a1f1d5f29fbbb3d951a` | `5bdb` |

## Repeat the checks

Run from the repository root. The saved projects are under `canal/`, `ascent/` and `descent/`. For example, compare `canal/lantern-garden/smsengine.json` with `canal/lantern-garden-moved/smsengine.json`.

```sh
work=$(mktemp -d)
CGO_ENABLED=0 SMS_TILESET_OUTPUT="$work" go test -count=1 -v ./docs/tilesets
for scene in canal garden garden-moved ascent wings wings-moved descent iron iron-moved; do
  python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/$scene.sms" --out "$work/$scene-gx"
  cmp "$work/$scene-gx/100.ppm" "$work/$scene-gx/200.ppm"
done
```

Use the [preview commands](../../CONTRIBUTING.md#preview-the-course-website) to rebuild the website. Run `romkit/build/site-env/bin/python -m unittest discover -s docs/site` for the catalog tests.
