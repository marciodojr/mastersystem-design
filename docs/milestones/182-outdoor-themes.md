# 182 · Outdoor themes

[Roadmap](../roadmaps/v1.28.0.md#182-build-three-outdoor-themes) · [179 · Woodland Crossing](179-woodland-crossing.md) · [Woodland Pines download and placement guide](../tilesets/woodland-pines/README.md)

**Complete on the version branch.** Building on [Woodland Crossing](179-woodland-crossing.md), each outdoor theme has a terrain sheet, an objects sheet and a map built from just those two downloads. Each pair shares 16 colors in game slot 0. Use the [import tutorial](../tilesets/README.md) for the first import and the guides below for the group positions.

## Woodland

![A red fox sits under two pines next to a timber bridge across a lily-covered stream.](../tilesets/woodland-pines/scene.png)

[Woodland Pines](../tilesets/woodland-pines/woodland-pines.png) adds eight groups to the [crossing layout](../tilesets/woodland-crossing/scene.txt). The [record](../tilesets/woodland-pines/tileset.json) lists their source rectangles and nine placements. The sample uses the sitting fox. The walking fox fits the same 4 × 4 area. Both are static background art.

- The two sheets use the same 16 swatches from **Village daylight** in slot 0. All 8,192 pixels of the new sheet matched after import and reopening, with zero color error and no palette ties. The terrain PNG and both original bridge ROM digests stayed unchanged.
- Imported alone, the 128 cells need 118 editable patterns instead of 121 exact matches, saving 96 bytes. The initial blank pattern brings usage to 119 of 448 slots. An independent CLI conversion, replay and saved inspection matched. Placing the entire sheet at (8, 8) on a blank Base changed the 128 reviewed cells.
- Imported into the saved crossing, the editor first stored the 118 patterns until placement. The nine stamps used 104 of them. The saved scene used 323 editable and three generated patterns, leaving **122 slots free**. The automated test reopened the scene and checked the group names and bounds, including the original bridge.
- A separate Linux Xvfb workspace check at 1160 × 820 and 848 × 620 opened a copy of the crossing, imported the PNG at original size, stamped **Walking fox** at (4, 6) and reopened it. All 16 cells and the group name persisted. The check supplied the file path and group definition directly. It skipped the native file chooser and naming dialog.

## Seaside

![Stone steps lead down to the beach and a fishing pier. A striped sailboat and a rowboat float on opposite sides of the landing.](../tilesets/seaside-pier/scene.png)

[Seaside Shore](../tilesets/seaside-shore/README.md) uses **Design review**. The [layout](../tilesets/seaside-shore/scene.txt) joins straight surf to inside and outside bends. Two stair sections connect the grass to the sand. [Seaside Pier](../tilesets/seaside-pier/README.md) adds 12 groups in 16 placements. The entrance crosses the surf. Three repeats of the span connect it to the landing. The combined room used **293 of 448 slots**, leaving **155 free**.

## Desert

![A striped tent overlooks an oasis between sandstone cliffs. Date palms flank the water and a pack camel stands on the right.](../tilesets/desert-oasis/scene.png)

[Desert Canyon](../tilesets/desert-canyon/README.md) uses **Village daylight**. Its [layout](../tilesets/desert-canyon/scene.txt) closes a pool with curved banks, repeats the sandstone ledges around three sides and joins two blocks to form a dune. [Desert Oasis](../tilesets/desert-oasis/README.md) adds 10 groups in 12 placements. Both sizes of palm, the tent, well, pots and camel sit on dry sand. The combined room used **274 of 448 slots**, leaving **174 free**.

## Import and catalog checks

SMS Engine at `51506d64` with the new assets and tests imported each sheet at original size. The editor project tests saved and reopened the sheets and maps. The CLI independently converted each new PNG, replayed the recipe and inspected the saved sheet. The previews matched the native PNGs byte for byte. There were no color errors, palette ties or map changes on import.

| Native sheet | Tiles | Exact patterns | Optimized patterns | Bytes saved | Slots used alone, including blank |
|---|---|---|---|---|---|
| [Seaside Shore](../tilesets/seaside-shore/seaside-shore.png) | 16 × 12 | 173 | 173 | 0 | 174 |
| [Seaside Pier](../tilesets/seaside-pier/seaside-pier.png) | 16 × 8 | 123 | 121 | 64 | 122 |
| [Desert Canyon](../tilesets/desert-canyon/desert-canyon.png) | 16 × 12 | 166 | 164 | 64 | 165 |
| [Desert Oasis](../tilesets/desert-oasis/desert-oasis.png) | 16 × 8 | 115 | 110 | 160 | 111 |

Reviewed the joins at native size and enlarged. The tests stamp the named terrain features as units and compare the result against the block layout. They then import the objects into a copy of the saved terrain, stamp the listed groups and check the result against direct copies from the two PNGs. The three Woodland builds retained their recorded digests.

In Chrome, “boat”, “palm” and “fox” each returned the correct objects sheet with all themes selected and with its own theme selected. Switching to an unrelated theme gave zero results. **Clear filters** restored all six. Checked the local file preview at 1180 × 900 and HTTP at 390 × 844, including all six detail pages and PNGs with JavaScript enabled and disabled. The [website checks](../../CONTRIBUTING.md#preview-the-course-website) verified six downloads and 29 canonical pages in the sitemap.

## Repeat the checks

Run from the repository root. The [test](../tilesets/woodland_test.go) builds each scene twice. The output directory holds the Woodland projects at the top level and the Seaside and Desert projects under `shore/` and `canyon/`. Each has a blank project, a terrain project, an independent import in `objects/` and the combined map under the companion ID.

```sh
work=$(mktemp -d)
CGO_ENABLED=0 SMS_TILESET_OUTPUT="$work" go test -count=1 -v ./docs/tilesets
for scene in pines shore pier canyon oasis; do
  python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/$scene.sms" --out "$work/$scene-gx"
  cmp "$work/$scene-gx/100.ppm" "$work/$scene-gx/200.ppm"
done
```

### Seaside and Desert replay

| 32 KiB ROM | SHA-256 of both builds | Kit checksum |
|---|---|---|
| Shore | `0d93f30a2e897c5c2cc6139a37ec4794a32e5ab1d194d9ab155d263d299323ce` | `4a04` |
| Pier | `04b767c2e957dd50bc9782fb3daa51cbf250214b695a14ceb9662446d7a0be52` | `4991` |
| Canyon | `1945ffe335be30889b232236158f49b043a6a4df34b045fd4d01bc57dc371745` | `0fdd` |
| Oasis | `8073bae4b95d2e80a882b6422c4bd15fc171393a63310d6043b913258a770a2f` | `e67a` |

SMS Engine matched the terrain and paired maps after 100 frames and after a reset and another 100 frames. Genesis Plus GX v1.7.4 20221128 used Master System II, NTSC-U, BIOS off and overscan off. Each capture matched all 49,152 pixels of the corresponding `scene.png` after RGB565 conversion. All four recordings were silent. These were automated checks. The new scenes have not been tested on physical hardware or by an independent reader.

### Woodland replay

The original Woodland Pines checks used SMS Engine at `ebc21642` with the new artwork and tests. The paired 32 KiB build had SHA-256 `0d6bae02c60809da41e2f25be2867a6b5cfb392e2aae9f63a38c2516d37e5e48` and kit checksum `48fb`. The standalone CLI build had SHA-256 `3566bba0e58d6228eade1e894fe12c087fb936a53b50ea912df8af589f9afa80` and checksum `420b`.

SMS Engine matched every paired scene pixel at frame 100 and again 100 frames after reset. Genesis Plus GX v1.7.4 20221128 ran both builds in Master System II NTSC-U mode with BIOS and overscan disabled. Each capture matched all 49,152 expected pixels after RGB565 conversion. Playback was silent. Physical hardware and independent reader testing remain open.
