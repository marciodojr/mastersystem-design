# 183 · Snow village, Underground and Space station

[Roadmap](../roadmaps/v1.28.0.md#183-add-three-contrasting-themes) · [Catalog](180-tile-set-catalog.md) · [Outdoor themes](182-outdoor-themes.md) · [Import tutorial](../tilesets/README.md)

**Complete on the version branch.** This builds on milestones 180 and 182. The catalog has twelve downloads and six paired rooms. Each new sheet has 16 columns × 12 rows of 8 × 8 tiles. Each pair uses one bundled palette in slot 0.

## Snow village

![Two log cabins and lanterns beside a crooked lane, with a snowman near a frozen pond.](../tilesets/snow-cabins/scene.png)

[Snow Lane](../tilesets/snow-lane/README.md) connects two doorsteps with a paved path. [Snow Cabins](../tilesets/snow-cabins/README.md) places 11 groups in 19 positions on the [layout](../tilesets/snow-lane/scene.txt). The map uses **Design review**. Two sizes of fir frame the entrance, with the lanterns on the snow beside the path.

## Underground

![An ore cart beneath a timber arch on a narrow railway over water. Lamps hang between bats and crystal clusters.](../tilesets/mine-carts/scene.png)

[Mine Rails](../tilesets/mine-rails/README.md) spans an underground pool with a timber trestle. [Mine Carts](../tilesets/mine-carts/README.md) uses **Village daylight** and has 14 groups. The [layout](../tilesets/mine-rails/scene.txt) takes 12 stamps from nine groups. The lintel and two props leave room for either cart. The chain, tools, crate, nuggets and barrel are spare groups.

## Space station

![A shuttle and ringed planet over bay 07, with a radar console, pipes, cargo and service robot.](../tilesets/station-cargo/scene.png)

[Station Airlock](../tilesets/station-airlock/README.md) joins an 8 × 8 door to repeating panels. [Station Cargo](../tilesets/station-cargo/README.md) adds nine groups in 11 placements on the [layout](../tilesets/station-airlock/scene.txt). Both use **Classic**. Keep the wall fixtures above the deck stripe and place the freight on the gray floor.

## Catalog checks

- A [test](../site/test_tilesets.py) adds the Station Airlock record, its native PNG and the sample map to a temporary catalog. The builder creates the detail page, search terms, theme filter, card and sitemap entry. The [contributor guide](../../CONTRIBUTING.md#check-the-tile-set-catalog) lists the required files.
- The builder rejects duplicate IDs, missing downloads or credits, wrong dimensions and out-of-palette pixels in sheets or scenes. The preview check compared all twelve downloads and verified 35 canonical URLs.
- Chrome at 1180 × 900 in the local preview and 390 × 844 over HTTP found Snow Lane and Woodland Crossing for “path”. Filtering by Snow village, opening Snow Lane and returning preserved both filters. Woodland then returned only Woodland Crossing. “Airlock”, “robot”, “minecart”, “trestle” and “snowman” each found one expected sheet. Switching to an unrelated theme gave no results. Clearing restored twelve. All twelve detail pages and native PNGs were checked with scripts on and off.

## Import and replay checks

The [headless tests](../tilesets/woodland_test.go) ran on `e3112d57` with the new art and tests. The tests checked the ink grids, native PNGs, enlarged previews, named groups, map stamps and saved projects. Each new sheet imported alone with no color error, palette ties or map changes. The CLI repeated the conversions and compared the saved previews with the original files. The paired project starts from a copy of the saved terrain. The original seven outdoor ROMs kept their earlier digests.

| Sheet | Exact patterns | Editable | Generated when placed | Bytes saved | Room slots | Free of 448 |
|---|---:|---:|---:|---:|---:|---:|
| [Snow Lane](../tilesets/snow-lane/snow-lane.png) | 158 | 156 | 1 | 32 | 158 | 290 |
| [Snow Cabins](../tilesets/snow-cabins/snow-cabins.png) | 163 | 161 | 0 | 64 | 318 | 130 |
| [Mine Rails](../tilesets/mine-rails/mine-rails.png) | 128 | 117 | 0 | 352 | 118 | 330 |
| [Mine Carts](../tilesets/mine-carts/mine-carts.png) | 159 | 147 | 0 | 384 | 220 | 228 |
| [Station Airlock](../tilesets/station-airlock/station-airlock.png) | 147 | 121 | 2 | 768 | 124 | 324 |
| [Station Cargo](../tilesets/station-cargo/station-cargo.png) | 167 | 164 | 0 | 96 | 284 | 164 |

The first four numeric columns describe one sheet. The last two report the saved room, first with terrain and then with the objects placed. Unused object patterns can stay outside the room budget.

Each 32 KiB ROM built twice with identical bytes. SMS Engine and Genesis Plus GX v1.7.4 20221128 matched all 49,152 expected pixels after 100 idle frames and another 100 after reset. The independent replay used Master System II NTSC-U with BIOS and overscan disabled. The comparison accounted for RGB565 output. All recordings were silent. These checks cover emulated playback. Physical hardware and independent reader checks remain open.

| ROM | SHA-256 | Kit checksum |
|---|---|---|
| `lane.sms` | `b43f7f74101158c9a80e95a531e4d3a5c3427682f9c124c4326d1c3770bb1afd` | `ee32` |
| `cabins.sms` | `0b91e90a1d8b00310502a17fdbf3effd261b938c035ba80150e1217c06e67cfc` | `b9e7` |
| `rails.sms` | `5b833c854297df7a4e251df85da86466eed28d4d9b08661415683093e0604988` | `4398` |
| `carts.sms` | `053e657518eff831447b33492ce77aa7ea09dd5bae5827534542cd75204ef8a2` | `d2c6` |
| `airlock.sms` | `687f0ff759d3066ba53113da7781af487d55718b751227da0e0395b0ad712760` | `da07` |
| `cargo.sms` | `b6e5a81daf2a6dc7de743462944263cb51ccc4f02f3eb686dd0cf888f7174a0f` | `dde0` |

## Repeat the checks

From the repository root, use a fresh temporary directory. The three pairs of saved projects are under `lane/`, `rails/` and `airlock/`. For example, open `lane/snow-cabins/smsengine.json` to inspect the combined village.

```sh
work=$(mktemp -d)
CGO_ENABLED=0 SMS_TILESET_OUTPUT="$work" go test -count=1 -v ./docs/tilesets
for scene in lane cabins rails carts airlock cargo; do
  python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/$scene.sms" --out "$work/$scene-gx"
  cmp "$work/$scene-gx/100.ppm" "$work/$scene-gx/200.ppm"
done
```

Use the [website preview commands](../../CONTRIBUTING.md#preview-the-course-website) to rebuild the catalog and run `romkit/build/site-env/bin/python -m unittest discover -s docs/site` for the record checks.
