# 179 · Woodland Crossing

[Roadmap](../roadmaps/v1.28.0.md#179-make-the-first-downloadable-sheet) · [Workspace import](105-workspace-import.md) · [Sheet editing](106-sheet-editing.md) · [Download and placement instructions](../tilesets/woodland-crossing/README.md)

**Complete on the version branch.** The [128 × 128 PNG](../tilesets/woodland-crossing/woodland-crossing.png) contains 256 tiles. The [source grid](../tilesets/woodland-crossing/sheet.txt), [sample layout](../tilesets/woodland-crossing/scene.txt) and [catalog record](../tilesets/woodland-crossing/tileset.json) accompany the download. The searchable website follows in milestone 180.

![A winding stream crossed by a timber bridge with two bends in the path.](../tilesets/woodland-crossing/scene.png)

## Import and placement

The source PNG has SHA-256 `1eb26b4700f5e5acfb4d064adc1cfd18899bdec0a4218c22a147682932970704`. A new project starts with Primary in both game slots. The test copies **Village daylight** from the bundled library and assigns it to slot 0. Slot 1 keeps Primary.

- At original size the indexed sheet matched all 16,384 pixels. Color error and palette ties were both zero. The CLI replay and saved inspection produced identical previews and layouts. The set-only operation changed no map cells.
- The 256 cells need 230 exact patterns. SMS Engine added 218 editable patterns and reused 38 cells. Three generated patterns bring the isolated sheet to 221 slots, saving 288 bytes over exact matching. With the existing blank pattern, both sample maps used 222 of 448 slots and left 226 free.
- A disposable Linux Xvfb editor test opened an empty project at 1160 × 820 and 848 × 620, supplied the palette assignment, selected the PNG, clicked **Original size** and **Apply**, then saved and reopened. The test supplied a named 12 × 6 group through the sheet API. A fresh project needed **Create map** before the brush was available. The Map brush changed exactly columns 10–21 and rows 10–15. All 72 cells and the group survived another save and reopen. The test bypassed the system file chooser and group naming dialog.
- The [headless test](../tilesets/woodland_test.go) also stamps the two ends together to make an 8 × 6 bridge. It moves both banks inward, keeps the paths connected and builds both saved projects twice. The test projects contain a small display program so the ROM shows the map. Importing an image alone does not change a game's code.

## Repeat the checks

Run from the repository root. The test normally uses a temporary directory. Setting the variable below keeps the two bridge projects, a blank destination for the [CLI walkthrough](../guides/import-tile-sets.md) and two fixed 32 KiB bridge cartridges. It also writes the [Woodland Pines examples](182-outdoor-themes.md) in the same directory.

```sh
work=$(mktemp -d)
CGO_ENABLED=0 SMS_WOODLAND_OUTPUT="$work" go test -count=1 -v ./docs/tilesets
for scene in crossing short; do
  python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/$scene.sms" --out "$work/$scene-gx"
  cmp "$work/$scene-gx/100.ppm" "$work/$scene-gx/200.ppm"
done
```

| Scene | SHA-256 of both builds | Kit checksum |
|---|---|---|
| Full bridge | `26b3b8edc2da1dbfe5896249002a7147bf006db4b425fe1cd195203800d2f243` | `229d` |
| Short bridge | `a9ec46100c996e657cbad12b5e96c31aeb40a8e45825439db26c0ca15901fc12` | `1aea` |

The checks used SMS Engine from `7775831b` with the new art and tests. SMS Engine matched every expected pixel at frame 100 and again 100 frames after reset. Genesis Plus GX v1.7.4 20221128 ran the same files in Master System II NTSC-U mode with BIOS and overscan disabled. Both captures matched the expected 49,152 pixels per scene after RGB565 conversion. For example, the capture represents red level 85 as 82. Both emulators produced silence.

A separate CLI check used `tilesets convert` with 16 columns, 16 rows, slot 0 and `--exact`, then placed the entire saved sheet on Base at (8, 4). All 256 changes matched the preview. The two builds matched at `b740f71d0415d8e6cc6c92876eb85fccb01ef6fe10ddcd8fa83bb05ce49dd331`. Genesis Plus GX reproduced the sheet against the blank background before and after reset.

These checks cover static artwork and project persistence. Physical hardware, independent reader testing and website publication remain untested.
