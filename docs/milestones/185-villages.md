# 185 · Medieval village, Viking village and Greek village

[Roadmap](../roadmaps/v1.28.0.md#185-medieval-village-viking-village-and-greek-village) · [Catalog checks](183-contrasting-themes.md) · [Import guide](../tilesets/README.md)

**Complete on the version branch.** The collection has 24 downloads across 12 themes. Each new terrain sheet contains 16 × 12 tiles. Each objects sheet uses 16 × 16 tiles to fit a complete landmark in one rectangular group. Coordinates below count 8 × 8 tiles from the top left, starting at zero.

## Medieval village

![Two striped stalls face timber buildings, with a waterwheel beside the mill and a bridge downstream.](../tilesets/medieval-mill/scene.png)

[Medieval Square](../tilesets/medieval-square/README.md) opens a cobbled lane into a market below the gate. [Medieval Mill](../tilesets/medieval-mill/README.md) adds the houses, stalls and cart. Both sheets use **Village daylight** in slot 0. In the [layout](../tilesets/medieval-square/scene.txt), a six-tile strip carries the water and both banks. The wheel moved two rows upstream and the restored millrace continued to the footbridge.

## Viking village

![A striped sail and a dragon prow beside a timber pier. A path leads uphill to a turf-roofed longhouse.](../tilesets/viking-longship/scene.png)

[Viking Fjord](../tilesets/viking-fjord/README.md) follows the turf path down to a timber landing. [Viking Longship](../tilesets/viking-longship/README.md) includes a hall, net shed and a 14 × 10 ship group. Both sheets use **Design review** in slot 0. The second mooring moves the whole hull, sail and oars toward the mountains. Alternating the two water groups restored the exposed part of the [fjord](../tilesets/viking-fjord/scene.txt).

## Greek village

![Two flights of steps connect a whitewashed hillside to a fountain, olive trees and a blue mosaic.](../tilesets/greek-fountain/scene.png)

[Greek Terraces](../tilesets/greek-terraces/README.md) joins two flights of stairs to a [limestone courtyard](../tilesets/greek-terraces/scene.txt). [Greek Fountain](../tilesets/greek-fountain/README.md) adds a blue dome, a flower-covered house and a two-tier fountain. Both sheets use **Design review** in slot 0. Moving the fountain four columns left opened a route between the stairs. Six paving stamps covered the exposed area.

## Search and downloads

In Chrome at 1160 × 844 and 390 × 844, “village” returned eight cards. Each of Snow village, Medieval village, Viking village and Greek village narrowed the results to its own pair. “Waterwheel”, “longship” and “fountain” each opened one objects page. “Millrace”, “turf path” and “courtyard” reached the matching terrain. Opening results by keyboard and returning preserved both filters. An unrelated theme hid all matches. Clearing restored all 24 cards.

Over HTTP and from disk, all 24 detail pages linked to their companions and the import guide. Group counts, sheet dimensions and PNGs matched the records with JavaScript on and off. The [catalog regression test](../site/test_tilesets.py) checks each village pair and its landmark, including the snowman. The site check verified 47 canonical URLs, both tutorials and both project archives.

## Saved maps and replay

The [headless suite](../tilesets/woodland_test.go) ran on `397a607d` with the new assets and tests. Each sheet imported at original size with no palette ties, color error or map changes. The CLI replayed each recipe, applied it to a disposable project and inspected the saved sheet. The layouts and native previews matched exactly.

| Download | Exact patterns | Editable | Bytes saved | Room slots | Free of 448 |
|---|---:|---:|---:|---:|---:|
| [Medieval Square](../tilesets/medieval-square/medieval-square.png) | 141 | 140 | 32 | 141 | 307 |
| [Medieval Mill](../tilesets/medieval-mill/medieval-mill.png) | 216 | 214 | 64 | 342 | 106 |
| [Viking Fjord](../tilesets/viking-fjord/viking-fjord.png) | 149 | 147 | 64 | 148 | 300 |
| [Viking Longship](../tilesets/viking-longship/viking-longship.png) | 221 | 221 | 0 | 353 | 95 |
| [Greek Terraces](../tilesets/greek-terraces/greek-terraces.png) | 114 | 107 | 224 | 108 | 340 |
| [Greek Fountain](../tilesets/greek-fountain/greek-fountain.png) | 224 | 224 | 0 | 321 | 127 |

The first three counts describe individual sheets. The last two describe the saved terrain and then the combined room. No new patterns were generated on placement. Each variation used the groups saved in the reopened project, with no further import, palette change or increase in pattern use.

| Saved group | Original | Moved | Restore from terrain |
|---|---|---|---|
| Waterwheel | (24, 8) | (24, 6) | Millrace at (24, 12) |
| Longship | (18, 12) | (18, 8) | Fjord water and Ripple on rows 18 and 20 |
| Marble fountain | (14, 14) | (10, 14) | Courtyard paving at columns 16 and 18 on rows 14, 16 and 18 |

Each 32 KiB ROM built twice with identical bytes and matched a separate CLI build. All 22 previous images retained their bytes. SMS Engine and Genesis Plus GX v1.7.4 20221128 reproduced all 49,152 pixels at frame 100 and again 100 frames after reset. The independent replay used Master System II NTSC-U with BIOS and overscan disabled. The check accounted for RGB565 output and compared each moved landmark with its original PNG and the exposed area with the bare terrain. All recordings were silent. These checks cover emulated playback. Physical hardware and independent reader checks remain open.

| ROM | SHA-256 | Kit checksum |
|---|---|---|
| `square.sms` | `b1411befe90f0d2c3357dad6faf59a2d87322548734294815f3b8851e7557a75` | `d5d5` |
| `mill.sms` | `8d254a087f12e1baaec2d173146185fa4b02262378e26e61e0811212123a4a90` | `d3be` |
| `mill-moved.sms` | `d3d7a4d93a487a297c0349ef539fd92f2b0eefd507ed81db2feb439aaa7de80c` | `d3be` |
| `fjord.sms` | `026e4947216dbecb898fd6012c3d990791422b6699ee5b5b5f5af7bd56ecdee3` | `9e87` |
| `longship.sms` | `950e8d476ddb73f6638f6f0432af67322947f7230538ca95fb9508d29d2848dd` | `d8b0` |
| `longship-moved.sms` | `feb328b19caedf19d3f14248dba0b442087e8eaddcfdb55d4497122c3b86a9bf` | `d8b0` |
| `terraces.sms` | `36c5054a9fbfdf8f45209f87a1bccafd4ab4714d832dbf0d262a4e9db0e622c9` | `adb0` |
| `fountain.sms` | `aa3ca609f20b52c293076e906e456892c20bb28457072f511f8f58a7b0233a50` | `5b9e` |
| `fountain-moved.sms` | `88f5b377da489f2cbc9be5b36ea87c808091bb331e616c2b55456555cebcfdad` | `5b9e` |

## Repeat the checks

Run from the repository root. The saved projects are under `square/`, `fjord/` and `terraces/`. For example, open `fjord/viking-longship/smsengine.json` and compare it with `fjord/viking-longship-moved/smsengine.json`. The terrain guides list the stamps to restore the previous location.

```sh
work=$(mktemp -d)
CGO_ENABLED=0 SMS_TILESET_OUTPUT="$work" go test -count=1 -v ./docs/tilesets
for scene in square mill mill-moved fjord longship longship-moved terraces fountain fountain-moved; do
  python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/$scene.sms" --out "$work/$scene-gx"
  cmp "$work/$scene-gx/100.ppm" "$work/$scene-gx/200.ppm"
done
```

Use the [website preview commands](../../CONTRIBUTING.md#preview-the-course-website) and run `romkit/build/site-env/bin/python -m unittest discover -s docs/site` to check the catalog.
