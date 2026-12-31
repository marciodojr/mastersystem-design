# 171 · Choose a tower

[Roadmap](../roadmaps/v1.27.0.md#171-choose-a-tower) · [Dependency 170](170-draw-the-pier.md) · [Lesson 2](../guides/tidewatch/02-towers.md) · [Finished checkpoint](../../romkit/examples/tidewatch/checkpoints/02-towers.json)

**Complete locally.** The reader draws a Mortar and a range star, compares both pads and plays three short encounters. Six coins allow one gun or a Drum plus Frost or Flare. The [shop and combat rules](../../romkit/examples/tidewatch/starter/cmd/towers.go) use immediate damage and a cosmetic shot. The preview draws the selected tower in the background and uses four sprites for the corners. Drum uses a second pointer to show the supported pad.

## Desktop and course

On Linux Xvfb with X11 EGL, opened a disposable copy of Lesson 1. Drew 16 Mortar pixels across three tiles and four pixels on the last star in Tide pool. Saved, closed, reopened and ran **Build & Play**. The [checkpoint test](../../romkit/examples/tidewatch/course_test.go) checks the exact changed pixels, the palette pair and the retained environment. The same changes appear in the bundled Lesson 2 copy. Six [recordings](../guides/tidewatch/images/02-towers/) cover gallery navigation, both drawings, the shop, selling and a two-tower defense. Updated the first lesson's launch recording for the new price prompt.

Checked the two-item recovery list and the **Practice 02** form at 1160 × 820 and 848 × 620. [Course isolation](../../internal/smsengine/gui/editor/desktop_course_test.go) exercises both recovery entries, builds the copies and checks the selected practice folder after relaunch with a new profile and one with Red Suns already set up. The website rendered and checked 16 pages. All five site tests passed. Both extracted archives built. The Tidewatch ZIP reproduced the starter below. Red Suns retained its prior hash.

## Two-emulator replays

Tested the changes to 7bc21b98. Built each fixed 32 KiB cartridge twice from independent copies and compared bytes. The desktop builds of both recovered lesson manifests matched their CLI images. To reproduce them use the [checkout instructions](../../romkit/examples/tidewatch/README.md#check-from-a-checkout) and substitute the selected checkpoint for the copy's manifest before building.

| Project | Kit checksum | SHA-256 |
|---|---|---|
| Starter | 844b | `d428477b1d8e815f9aebe2449cd7cd35a18d9818c6701f8102be503825deb5fd` |
| Lesson 1 | 824f | `353234c7068f630e3bd7d2c4c03f4a3efdd0bf1cbd2c8a0fa6d91587eb5e6182` |
| Lesson 2 | 84b5 | `475cf496b9895034e7723cc75b3df6e318a46e1d4981ef38b5afb523827d48ae` |

Used the [same Genesis Plus GX core and options as 168](168-lantern-pier.md#replays). The five starter replays, including reset, passed all 65 sampled comparisons. For the lessons, start from reset with 100 idle frames. Each letter means eight held frames and 12 released. U, L and R are directions, Z is Button 1 and X is Button 2. Replace the last release with 800 idle frames. The first two rows were also replayed on Lesson 1.

| Lesson 2 inputs | Plan | Final coins | Hearts |
|---|---|---:|---:|
| ZZZ | Bolt on the straight | 3 | 1 |
| RZZZ | Bolt at the bend | 4 | 2 |
| ZRZZ | Mortar on the straight | 4 | 2 |
| RZRRZZ | Frost at the bend | 5 | 1 |
| RZRRRZZ | Coil at the bend | 5 | 2 |
| ZLZLZRRZZ | Drum on the straight and Frost at the bend | 4 | 2 |
| UURZZZ | Bolt against Ray and Inkling | 0 | 0 |
| UURZLLZZ | Flare reveals Inkling and hits both | 4 | 2 |
| URZLLZZ | Flare alone in the storm | 6 | 1 |
| UZLZLZRRZZ | Drum and Frost in the storm | 5 | 2 |
| ZRXZZLLZXZZ | Cancel Mortar, buy Bolt, cancel sale and sell | 6 | 2 |
| ZLZLZZXL | Drum, rejected Bolt, return to occupied pad | 4 | 2 |

The final two rows stayed in planning. The four corners appeared before purchase. A rejected six-coin purchase left four coins and the shop open. The two storm routes needed more time to settle, so repeated them with 1,100 final idle frames. In the first storm, four kills added four coins to the unspent two and one leak cost a heart.

For each lesson route, compared frames 100 through 320 in steps of 20, then 400, 480, 510, 540, 560, 580, 600, 620, 640, 700 and 900. Added 1000, 1100 and 1200 for the two extended storm runs. All 46 Lesson 1 and 282 Lesson 2 samples matched the following SMS Engine frame after rounding RGB565 to the SMS color levels. The one-frame presentation offset remains. No physical console or native Windows or macOS checks.

## Limits and checks

The fixed build uses 10,046 bytes of code, 12,645 bytes of assets and 10,061 free bytes before the header. Static RAM is 1,666 bytes, checked stack 76 bytes and uploaded patterns 322 of 448. All [16 shop and combat cases](../../internal/romkit/rombuild/tidewatch_towers_test.go) passed. The slowest measured update took 39,744 of 59,736 T-states during the Drum and Frost storm. Peak video data was 29 bytes and the latest data write reached 10,986 of 15,960 blanking T-states. The [eight-sprite row and 11-hit comparison](../../internal/romkit/rombuild/tidewatch_test.go) passed with the new shop. Remeasure before expanding the active roster or adding sound.

```sh
go run ./internal/uigen -all -check
go test -count=1 -v ./internal/romkit/rombuild ./romkit/examples/tidewatch -run '^Test(Tidewatch|PierCheckpoint|MaintainedWorkspacesBuildFromCopy|ExampleAssetDeclarationsAreCurrent)'
go test -count=1 ./internal/romkit
go vet ./internal/romkit/rombuild ./romkit/examples/tidewatch ./internal/smsengine/gui/editor/...
env EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/... ./cmd/smsengine ./cmd/smsengine-cli
romkit/build/site-env/bin/python docs/site/build.py
romkit/build/site-env/bin/python docs/site/check.py
romkit/build/site-env/bin/python -m unittest discover -s docs/site
```
