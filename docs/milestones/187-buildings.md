# 187 · Mansion, Asylum and Skyscraper

[Roadmap](../roadmaps/v1.28.0.md#187-mansion-asylum-and-skyscraper) · [Catalog checks](183-contrasting-themes.md) · [Import guide](../tilesets/README.md)

**Complete on the version branch.** Each building has two original 128 × 128 sheets. Both contain outdoor and indoor artwork. The terrain sheet supplies the same 8 × 8 tile **Doorway** group for both maps. Its top left stays at column 12, row 4, counting from zero. The objects sheet adds fixtures on both sides. Both maps use slot 0.

| Sheets | Exterior | Interior |
|---|---|---|
| [Mansion Drive](../tilesets/mansion-drive/README.md) and [Mansion Hall](../tilesets/mansion-hall/README.md) | ![Gateposts and topiary along the gravel drive.](../tilesets/mansion-hall/scene.png) | ![Two portraits flank the fanlight door.](../tilesets/mansion-hall/interior.png) |
| [Asylum Courtyard](../tilesets/asylum-courtyard/README.md) and [Asylum Reception](../tilesets/asylum-reception/README.md) | ![Benches behind the iron fence.](../tilesets/asylum-reception/scene.png) | ![Ward signs above the desk and waiting chairs.](../tilesets/asylum-reception/interior.png) |
| [Skyscraper Plaza](../tilesets/tower-plaza/README.md) and [Skyscraper Lobby](../tilesets/tower-lobby/README.md) | ![Globe lamps by the steps under the canopy.](../tilesets/tower-lobby/scene.png) | ![A pair of turnstiles facing the elevators.](../tilesets/tower-lobby/interior.png) |

## Reopen and edit both rooms

The [building tests](../tilesets/buildings_test.go) use the [shared import checks](../tilesets/woodland_test.go). Each sheet imported alone at original size with zero color error, no ambiguous pixels and no changes to existing maps. The CLI repeated all six conversions from saved recipes before applying them to disposable projects. Reopened previews and layouts matched the reviewed files. In each combined project the second room uses the same saved sheets and palette. The two-room example program switches maps with **Up** and **Down**. Importing the PNGs into a new project gives you artwork. Your game code controls room changes.

| Theme and palette | Changes after reopening | Both rooms | After edits | Free of 448 |
|---|---|---:|---:|---:|
| Mansion · Design review | [Extend the stone wall](../tilesets/mansion-drive/README.md#try-a-variation), swap a gatepost with a shrub and move the Count’s portrait over walnut panels. | 226 | 226 | 222 |
| Asylum · Village daylight | [Fill a window with brick](../tilesets/asylum-courtyard/README.md#try-a-variation), move a bench and shift the Ward A sign left. | 214 | 214 | 234 |
| Skyscraper · Design review | [Continue the glass panes](../tilesets/tower-plaza/README.md#try-a-variation), move a lamp and realign the left turnstile with its elevator. | 215 | 215 | 233 |

The original and edited rooms matched the expected artwork at native size, including the joins at the old and new positions. No palette changes or additional imports were needed.

| Native PNG | Exact patterns | Editable | Generated on full placement | Bytes saved |
|---|---:|---:|---:|---:|
| [Mansion Drive](../tilesets/mansion-drive/mansion-drive.png) | 145 | 134 | 1 | 320 |
| [Mansion Hall](../tilesets/mansion-hall/mansion-hall.png) | 113 | 107 | 0 | 192 |
| [Asylum Courtyard](../tilesets/asylum-courtyard/asylum-courtyard.png) | 108 | 105 | 0 | 96 |
| [Asylum Reception](../tilesets/asylum-reception/asylum-reception.png) | 115 | 111 | 0 | 128 |
| [Skyscraper Plaza](../tilesets/tower-plaza/tower-plaza.png) | 100 | 95 | 1 | 128 |
| [Skyscraper Lobby](../tilesets/tower-lobby/tower-lobby.png) | 129 | 128 | 0 | 32 |

## Find either side

In Chrome at 1160 × 844 and 390 × 844, both “interior” and “exterior” returned six cards. Each building filter left two results. **Enter** opened each detail page, **Pair with** opened the companion, and **All Tile Sets** kept the search and filter. The two views appeared side by side on desktop and one above the other on a phone. Searching for “gate” now also finds Mansion Hall through its gatepost.

The [website checks](../site/test_tilesets.py) cover the optional interior PNG and description, companion links and search terms. Over local HTTP all 36 detail pages and original PNGs matched their records with scripting enabled and disabled. The [sitemap](178-website-sitemap.md) matched all 59 canonical pages. Both course checks and archives passed. The Install page opened the two project downloads and linked to setup without the lesson text.

## Replay evidence

The local run used `0a4ee50c` with this milestone’s artwork and tests. All twelve 32 KiB images built twice identically and matched separate CLI builds. The 40 earlier test ROMs were byte-identical to their milestone 186 builds. All ROMs stayed in ignored scratch directories.

The single-room checks cover terrain alone and the furnished exterior at frames 100 and 200 with a reset between them. For each two-room project and its edited copy, SMS Engine and Genesis Plus GX v1.7.4 20221128 showed the exterior at frame 100, interior at 140, exterior at 180 and exterior again after reset at 280. The independent run used Master System II, NTSC-U, BIOS and overscan disabled. All 36 captures matched the expected 256 × 192 artwork after RGB565 conversion. Audio remained silent. These are automated checks. Desktop editor use, physical hardware, an independent reader and the published site were outside this run.

| ROM | SHA-256 | Kit checksum |
|---|---|---|
| `drive.sms` | `830b96455d2dbf2abc218db69266e260cb3c46b56ba322b77406a80ae70b3b36` | `03a0` |
| `hall.sms` | `18ef99c48f87d107866689ceebdc877dcf875d3a8eaaf048c1fc480183821a3d` | `6e2d` |
| `hall-both.sms` | `c62976fb3b3fa9e1ef9187d6bc0b12a17801a932d6a97414903d3c4de6043248` | `acd0` |
| `hall-moved.sms` | `2b36a2a7f4aaaf58f4c53cea4fc968d3bdc90555d6a3da5e0bb7dda1a588064e` | `a714` |
| `courtyard.sms` | `ce114c08ab758ab17277261a3dba4e8f11c90027b73dac9ece9929175ece03f3` | `13ce` |
| `reception.sms` | `f5ccddf8d6698d0dd4b405b2ce5f55176acdb28750806814626e9c1ec9e7f5cd` | `1df2` |
| `reception-both.sms` | `9c121eb5e0c208b87ce5525c9f3b47c10eef9b1832c09e4b39c761a8a4c16229` | `35f4` |
| `reception-moved.sms` | `6056d4e90d7887b2cf5cd3547e3224a50c7cec87657651dde4faa7a5a29c030f` | `2f66` |
| `plaza.sms` | `2607ace87b7985ef80b82a57b2e1933c90113a5cf5b047f16fb3969367b2e8bb` | `2ddf` |
| `lobby.sms` | `5013db8b046be3b7503c111fdd124efd312d315072ff4a0998467a9418c77bbf` | `e6ef` |
| `lobby-both.sms` | `eba06fd458a448beb7024be02a4c3510ba1ec2d43d51f0dc3fe88b26ed97eb37` | `52d0` |
| `lobby-moved.sms` | `95d7f4f224b9186e11fcd586804d080b079201f4aed1d9c8f30b6c0d1df0f776` | `53c4` |

## Repeat the checks

From the repository root, generate the projects and replay the two-room routes. Open `drive/mansion-hall-both`, `courtyard/asylum-reception-both` or `plaza/tower-lobby-both` under the output directory in SMS Engine. Choose either card under **Map → Project maps**. Compare with the sibling folder ending in `-moved`.

```sh
work=$(mktemp -d)
CGO_ENABLED=0 SMS_TILESET_OUTPUT="$work" go test -count=1 -v ./docs/tilesets
for scene in drive hall courtyard reception plaza lobby; do
  python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/$scene.sms" --out "$work/$scene-gx"
  cmp "$work/$scene-gx/100.ppm" "$work/$scene-gx/200.ppm"
done
for scene in hall-both hall-moved reception-both reception-moved lobby-both lobby-moved; do
  python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/$scene.sms" --out "$work/$scene-gx" \
    --route 'wait:100 up:20 wait:20 down:20 wait:20 reset:100' --capture 100 140 180 280
  cmp "$work/$scene-gx/100.ppm" "$work/$scene-gx/180.ppm"
  cmp "$work/$scene-gx/100.ppm" "$work/$scene-gx/280.ppm"
done
```

Follow the [preview commands](../../CONTRIBUTING.md#preview-the-course-website) and [catalog checks](../../CONTRIBUTING.md#check-the-tile-set-catalog) for the search, downloads and sitemap.
