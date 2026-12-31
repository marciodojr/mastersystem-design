# 188 · Verify the Tile Set collection

[Roadmap](../roadmaps/v1.28.0.md#188-verify-the-collection) · [Import tutorial](../tilesets/README.md) · [All 18 pairs](../user-manual.md#import-artwork-into-tiles) · [Release notes](../releases/v1.28.0.md)

**Complete.** Milestones [181](181-import-tile-sets.md), [184](184-ocean-lava-metropolis.md), [185](185-villages.md), [186](186-three-gates.md) and [187](187-buildings.md) supplied the guide and final themes. The run used `255b9c86` with the additional website checks in this milestone. The checks did not change the rendered pages.

## Reader report

The maintainer reported that a new reader tried the exercise and everything worked as planned. The exercise covered finding a sheet by subject, importing it, fixing a mistake and placing a variation. The report gave no specific search term, mistake or variation, and no separate observation of the reopened project. The reopen results below come from automation.

## Browser and downloads

Built into an empty output directory. In Chrome at 1160 × 844 and 390 × 844, the catalog showed all 36 cards before filtering. With scripts enabled, “BRidGe” found Woodland Crossing. Each of the 18 themes returned its pair. An unmatched query showed the empty state. Keyboard navigation reached the theme selector and **Clear filters** returned focus to search.

With scripts enabled and disabled, **Enter** opened the detail pages, companion links, import sections and illustrated guide. Each catalog and detail download matched the original PNG over local HTTP. With scripting off, the filters stayed hidden and the cards remained usable. The [website checks](../site/check.py) now catch a hidden or mislabeled card, a wrong cover, mismatched companion links and misdirected tutorial links. [Regression tests](../site/test_tilesets.py) include a link to the wrong existing sheet.

Install kept the two editable games together and the final Go lesson in its course. Both archive links worked from Install and their course pages. All 14 lessons opened at both widths. The build compared lesson text, tables, media, archive entries and source bytes against the guides and projects. Two independent extractions of each ZIP produced identical CLI builds and matched the [previously tested Red Suns and updated Tidewatch builds](177-verify-both-tutorials.md). The two game test suites passed.

| Download | Extracted project | ROM size | Kit checksum | ROM SHA-256 |
|---|---|---:|---|---|
| `red-suns-complete-game.zip` | `complete-game` | 32 KiB | `71c2` | `e8ae8806efbcf44b1d1dd73584c253d2ba69061e5f91969303f2d36f2b6f8285` |
| `tidewatch-complete-game.zip` | `Tidewatch-complete` | 64 KiB | `036e` | `e675986e22cac106189952fcd229a599d84dfff35784add580fbd1c9ff490f73` |

## Imports and saved maps

Each of the 36 downloaded PNGs went into a separate disposable project with its advertised palette in slot 0. In the [CLI conversion](../guides/import-tile-sets.md), the original review and recipe replay left the manifest unchanged and produced identical previews and layouts. Every result had zero color error, no ambiguous pixels and no map changes. After applying each reviewed conversion, **Inspect** reproduced both files.

The [map tests](../tilesets/woodland_test.go) reopened the 18 paired projects, checked the saved groups, built each ROM twice and compared the SMS Engine frames with the artwork. Another two CLI builds per saved project matched the test ROMs. The [building projects](../tilesets/buildings_test.go) supply three extra interiors, giving 21 different scenes. Every project fit within 448 background slots.

| Theme | Saved project under the test output | ROM | Slots used | Free | Kit checksum | SHA-256 of 32 KiB ROM |
|---|---|---|---:|---:|---|---|
| Woodland | `woodland-pines` | `pines.sms` | 326 | 122 | `48fb` | `0d6bae02c60809da41e2f25be2867a6b5cfb392e2aae9f63a38c2516d37e5e48` |
| Seaside | `shore/seaside-pier` | `pier.sms` | 351 | 97 | `b8a0` | `6e360cd8f3c89470b4bcf186dcf2db3e6750046a168dad19f180a743001d52bd` |
| Desert | `canyon/desert-oasis` | `oasis.sms` | 321 | 127 | `7ff9` | `dac6becdcc528e4a328789ce35c259411d3b4c4f67aed5d90ec129c4e2dfd344` |
| Snow village | `lane/snow-cabins` | `cabins.sms` | 318 | 130 | `b9e7` | `0b91e90a1d8b00310502a17fdbf3effd261b938c035ba80150e1217c06e67cfc` |
| Underground | `rails/mine-carts` | `carts.sms` | 220 | 228 | `d2c6` | `053e657518eff831447b33492ce77aa7ea09dd5bae5827534542cd75204ef8a2` |
| Space station | `airlock/station-cargo` | `cargo.sms` | 284 | 164 | `dde0` | `b6e5a81daf2a6dc7de743462944263cb51ccc4f02f3eb686dd0cf888f7174a0f` |
| Deep ocean | `reef/ocean-wreck` | `wreck.sms` | 267 | 181 | `4df7` | `9e34ed6aa3d221fdd67958cff4748a932c9424f0a15de803a32f709147d88a9f` |
| Lava caves | `flow/lava-vents` | `vents.sms` | 155 | 293 | `d782` | `754be4914041e91612c41827edc4275b266fe96adde7dc26a154eecccaf2b09a` |
| Metropolis | `junction/metro-express` | `express.sms` | 276 | 172 | `2ce5` | `2c90bec1914dd65bdc552cf93b6f53b3ec8d0ea68e740d04f744bd86320cf909` |
| Medieval village | `square/medieval-mill` | `mill.sms` | 342 | 106 | `d3be` | `8d254a087f12e1baaec2d173146185fa4b02262378e26e61e0811212123a4a90` |
| Viking village | `fjord/viking-longship` | `longship.sms` | 353 | 95 | `d8b0` | `950e8d476ddb73f6638f6f0432af67322947f7230538ca95fb9508d29d2848dd` |
| Greek village | `terraces/greek-fountain` | `fountain.sms` | 321 | 127 | `5b9e` | `aa3ca609f20b52c293076e906e456892c20bb28457072f511f8f58a7b0233a50` |
| Oriental village | `canal/lantern-garden` | `garden.sms` | 324 | 124 | `f102` | `850f8ee4a1ebfff78d72418bea0cb37b776558c19cf814161fa369a492299c68` |
| Heaven | `ascent/heaven-gates` | `wings.sms` | 198 | 250 | `0448` | `9eab72b9890468a01dc46ad474433563ad0479f8684ea7cca63fcc6cb5097d85` |
| Hell | `descent/furnace-gates` | `iron.sms` | 280 | 168 | `5be3` | `1d4907dc9d9ced78a06489b0063b41b02e3ee0dbbcc3d4b69ae2473bcafa5c76` |
| Mansion | `drive/mansion-hall-both` | `hall-both.sms` | 226 | 222 | `acd0` | `c62976fb3b3fa9e1ef9187d6bc0b12a17801a932d6a97414903d3c4de6043248` |
| Asylum | `courtyard/asylum-reception-both` | `reception-both.sms` | 214 | 234 | `35f4` | `9c121eb5e0c208b87ce5525c9f3b47c10eef9b1832c09e4b39c761a8a4c16229` |
| Skyscraper | `plaza/tower-lobby-both` | `lobby-both.sms` | 215 | 233 | `52d0` | `eba06fd458a448beb7024be02a4c3510ba1ec2d43d51f0dc3fe88b26ed97eb37` |

Genesis Plus GX v1.7.4 20221128 ran each paired ROM as an NTSC-U Master System II with BIOS and overscan disabled. The 15 single-room projects matched at frame 100 and again at 200 after reset. Each building matched the exterior at 100, interior at 140 after **Up**, exterior at 180 after **Down** and exterior at 280 after reset. All 42 captures matched every pixel of the corresponding 256 × 192 objects-page scene after RGB565 conversion. All recordings were silent. These checks used emulators and disposable workspaces. They do not cover physical hardware or interactive installation on each platform.

## Sitemap, publication and indexing

The 59 canonical URLs in the preview matched the sitemap exactly. They comprise the 21 existing pages, the catalog, the illustrated guide and 36 detail pages. The root appears once. No search filters, fragments, media or ZIPs appear. The [publication helper](../../internal/release/website.py) assembled 308 entries locally. The domain stayed `omg.xyz.br`, all 243 referenced media and other file blobs were tracked, the generated sitemap and crawler instructions were unchanged and the two project ZIPs stayed outside the Pages tree.

On 2026-12-31 the [v1.28.0 release](https://github.com/marciodojr/mastersystem-design/releases/tag/v1.28.0) shipped from [the merge of PR #30](https://github.com/marciodojr/mastersystem-design/pull/30) at `d5a74d8a`. The [four desktop builds](https://github.com/marciodojr/mastersystem-design/actions/runs/53047465355) and the [signed Linux build](https://github.com/marciodojr/mastersystem-design/actions/runs/53048184344) had identical inventories of 215 library files. All 11 downloaded release files matched the staged bytes. Both Linux signatures and all six download checksums verified. The signed Linux app opened under Xvfb. Windows remains unsigned and both Mac apps use ad hoc signatures without notarization.

GitHub Pages deployed [`a41c2cc7`](https://github.com/marciodojr/mastersystem-design/commit/a41c2cc71444f1f4ea858f7e1b4b4dbcb0af7f372158fcb39e18d7cd1af5ffcf) over the 21-page v1.27.0 site at `602da828`. The branch matched all 308 expected files, including the custom domain and two site markers. HTTPS requests to [omg.xyz.br](https://omg.xyz.br/) returned all 305 public files byte for byte as reviewed, without query parameters.

- [robots.txt](https://omg.xyz.br/robots.txt) points to the [sitemap](https://omg.xyz.br/sitemap.xml). Its 59 URLs matched the canonical pages exactly once.
- All 14 lessons, the [catalog](https://omg.xyz.br/tilesets.html), [PNG and library guide](https://omg.xyz.br/import-tilesets.html), 36 detail pages and 36 PNG downloads matched. Internal links and section targets resolved.
- [Install](https://omg.xyz.br/install.html) linked to the four desktop packages, signature bundle, checksums and two editable games. Both game ZIPs passed integrity checks and matched the rebuilt projects.

**Search Console.** No sitemap processing or URL inspection results were available. These HTTP checks establish public availability. Google indexing remains unverified.

## Repeat the local checks

Use the [website environment](../../CONTRIBUTING.md#preview-the-course-website) in a clean checkout. The run passed 27 website tests and 11 release tests. The Tile Set tests save editable workspaces and cartridges only when given an output directory.

```sh
work=$(mktemp -d)
py=romkit/build/site-env/bin/python
SITE_REVISION=$(git rev-parse HEAD) "$py" docs/site/build.py
"$py" docs/site/check.py
"$py" -m unittest discover -s docs/site
python3 -m unittest discover -s internal/release
CGO_ENABLED=0 SMS_TILESET_OUTPUT="$work" go test -count=1 -v ./docs/tilesets
CGO_ENABLED=0 go vet ./docs/tilesets
CGO_ENABLED=0 go test -count=1 ./internal/romkit/artwork ./internal/smsengine/cli ./internal/romkit
CGO_ENABLED=0 go test -count=1 ./romkit/examples/redsuns ./romkit/examples/tidewatch
for scene in pines pier oasis cabins carts cargo wreck vents express mill longship fountain garden wings iron; do
  python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/$scene.sms" --out "$work/$scene-gx"
  cmp "$work/$scene-gx/100.ppm" "$work/$scene-gx/200.ppm"
done
for scene in hall-both reception-both lobby-both; do
  python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/$scene.sms" --out "$work/$scene-gx" \
    --route 'wait:100 up:20 wait:20 down:20 wait:20 reset:100' --capture 100 140 180 280
  cmp "$work/$scene-gx/100.ppm" "$work/$scene-gx/180.ppm"
  cmp "$work/$scene-gx/100.ppm" "$work/$scene-gx/280.ppm"
done
```

For independent pixel checks, use the object sheet’s `scene.png` and, at frame 140, `interior.png`. Compare the captured red and blue channels with the original values shifted right three bits and scaled back by integer multiplication by 255 and division by 31. The four SMS green levels survive RGB565 unchanged.
