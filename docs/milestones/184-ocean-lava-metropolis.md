# 184 · Deep ocean, Lava caves and Metropolis

[Roadmap](../roadmaps/v1.28.0.md#184-deep-ocean-lava-caves-and-metropolis) · [Previous milestone](183-contrasting-themes.md) · [Import guide](../tilesets/README.md)

**Complete on the version branch.** The catalog now covers nine themes and 18 downloads. Each new sheet has 16 columns × 12 rows of 8 × 8 tiles. Each pair shares a bundled palette in slot 0. Use the terrain layout first, then the objects guide for the position of each group.

## Deep ocean

![Coral and fish above a sunken ship with a broken mast. Kelp grows on both sides of the trench.](../tilesets/ocean-wreck/scene.png)

[Ocean Reef](../tilesets/ocean-reef/README.md) and [Ocean Wreck](../tilesets/ocean-wreck/README.md) use **Design review**. The [layout](../tilesets/ocean-reef/scene.txt) leaves a gap above the ship. After reopening, seven **Reef shelf** stamps across row 8 replaced both lips and closed the gap. The green edge continues across the trench, clear of the fish and mast.

## Lava caves

![Two chains and bright vents flank a lava fall. A stone crossing spans the river where it turns left.](../tilesets/lava-vents/scene.png)

[Lava Crossing](../tilesets/lava-crossing/README.md) and [Lava Vents](../tilesets/lava-vents/README.md) use **Village daylight**. The [layout](../tilesets/lava-crossing/scene.txt) splits the arch around the fall. Moving the upper bend and left bank two tiles west widened the river. The replacement current meets the corner at row 18 and runs off the bottom of the screen. Both bubbles stayed in the current.

## Metropolis

![A train passes lit towers above a junction with streetlights, striped crossings and two lanes of traffic.](../tilesets/metro-express/scene.png)

[Metro Junction](../tilesets/metro-junction/README.md) and [Metro Express](../tilesets/metro-express/README.md) use **Design review**. The [layout](../tilesets/metro-junction/scene.txt) carries the tracks across the road to a striped platform. Replacing the platform with three **Elevated track** groups continued the truss to the right edge. The wheels remain on the rail and the traffic stays clear of the crossings.

## Search and downloads

Chrome at 1160 × 844 and 390 × 844 found **Ocean Wreck** for “shipwreck”, **Lava Crossing** and **Lava Vents** for “lava”, and **Metro Express** for “train”. “Reef shelf”, “stalactites” and “elevated” also reached the intended sheets. Each result opened by keyboard. Returning restored the query and theme. Choosing Woodland hid all matches and clearing the filters restored 18 cards.

The local preview passed over HTTP and from disk. With JavaScript enabled and disabled, all 18 detail pages linked to their companions and the import guide. The group counts and PNGs matched the records. The site check covered 41 canonical URLs, both tutorials and both project archives.

## Import and replay

The [headless tests](../tilesets/woodland_test.go) ran on `9dcf308f` with the new art and tests. Each PNG imported on its own at original size with zero color error, no ambiguous pixels and no map changes. The CLI repeated each recipe, applied it to a disposable project and reopened the sheet. The saved previews and layouts matched the conversion, including every source pixel.

| Download | Exact patterns | Editable | Generated on full placement | Bytes saved | Room slots | Free of 448 |
|---|---:|---:|---:|---:|---:|---:|
| [Ocean Reef](../tilesets/ocean-reef/ocean-reef.png) | 140 | 118 | 0 | 704 | 119 | 329 |
| [Ocean Wreck](../tilesets/ocean-wreck/ocean-wreck.png) | 164 | 163 | 0 | 32 | 267 | 181 |
| [Lava Crossing](../tilesets/lava-crossing/lava-crossing.png) | 122 | 94 | 1 | 864 | 96 | 352 |
| [Lava Vents](../tilesets/lava-vents/lava-vents.png) | 136 | 134 | 0 | 64 | 155 | 293 |
| [Metro Junction](../tilesets/metro-junction/metro-junction.png) | 135 | 121 | 4 | 320 | 123 | 325 |
| [Metro Express](../tilesets/metro-express/metro-express.png) | 169 | 169 | 0 | 0 | 276 | 172 |

The first four numeric columns describe the individual sheet. The last two describe the saved terrain room and then the room with objects placed. Each extension used the groups in the reopened project and left its pattern count unchanged. The three terrain maps, three combined maps and three variations were inspected at native size.

Each 32 KiB ROM built twice identically and matched a separate CLI build. All 13 earlier images retained their bytes. SMS Engine and Genesis Plus GX v1.7.4 20221128 reproduced all 49,152 pixels after 100 idle frames and again 100 frames after reset. The independent check used Master System II NTSC-U with BIOS and overscan disabled and accounted for RGB565 output. All recordings were silent. These automated checks cover emulated playback. Physical hardware and independent reader checks remain open.

| ROM | SHA-256 | Kit checksum |
|---|---|---|
| `reef.sms` | `787fbabbd062e731334f881eddbcc75de073c58a0ac650343b88f19c54e234ed` | `ef9e` |
| `wreck.sms` | `9e34ed6aa3d221fdd67958cff4748a932c9424f0a15de803a32f709147d88a9f` | `4df7` |
| `wreck-extended.sms` | `6c2eb1723806a1c5c04087344916b288b9702c51dbb7f0ecf446f627b2136258` | `5089` |
| `flow.sms` | `cd0fc538bfcdec64bead914ea0f1aeb6539695e824dc91a58197bb61b760152f` | `1e9e` |
| `vents.sms` | `754be4914041e91612c41827edc4275b266fe96adde7dc26a154eecccaf2b09a` | `d782` |
| `vents-extended.sms` | `c7da0076fd6a1347cf56356fdc24fde092ab42990e7b1148da321452d72d7d8f` | `da54` |
| `junction.sms` | `cafc0a63eede64b49a80df5a34145b4be59d56e0e3d7ac5d773b1a6978f01d78` | `1de4` |
| `express.sms` | `2c90bec1914dd65bdc552cf93b6f53b3ec8d0ea68e740d04f744bd86320cf909` | `2ce5` |
| `express-extended.sms` | `408e337e85af80cdaa6e8f35424f125fdcfa71c01ddb6fa0aa568a7fb57f1a9d` | `2cb5` |

## Repeat the checks

Run from the repository root. The saved projects are under `reef/`, `flow/` and `junction/`. For example, open `reef/ocean-wreck/smsengine.json` and compare it with `reef/ocean-wreck-extended/smsengine.json`. The terrain guides give the coordinates for each edit.

```sh
work=$(mktemp -d)
CGO_ENABLED=0 SMS_TILESET_OUTPUT="$work" go test -count=1 -v ./docs/tilesets
for scene in reef wreck wreck-extended flow vents vents-extended junction express express-extended; do
  python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/$scene.sms" --out "$work/$scene-gx"
  cmp "$work/$scene-gx/100.ppm" "$work/$scene-gx/200.ppm"
done
```

Use the [preview commands](../../CONTRIBUTING.md#preview-the-course-website) to rebuild the catalog. Run `romkit/build/site-env/bin/python -m unittest discover -s docs/site` for the record checks.
