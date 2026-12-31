# 182 · Outdoor themes

[Roadmap](../roadmaps/v1.28.0.md#182-build-three-outdoor-themes) · [179 · Woodland Crossing](179-woodland-crossing.md) · [Woodland Pines download and placement guide](../tilesets/woodland-pines/README.md)

**In progress.** Woodland has two working sheets. Seaside, Desert and catalog searches remain open.

## Woodland

![A red fox sits under two pines next to a timber bridge across a lily-covered stream.](../tilesets/woodland-pines/scene.png)

[Woodland Pines](../tilesets/woodland-pines/woodland-pines.png) adds eight groups to the [crossing layout](../tilesets/woodland-crossing/scene.txt). The [record](../tilesets/woodland-pines/tileset.json) lists their source rectangles and nine placements. The sample uses the sitting fox. The walking fox fits the same 4 × 4 area. Both are static background art.

- The two sheets use the same 16 swatches from **Village daylight** in slot 0. All 8,192 pixels of the new sheet matched after import and reopening, with zero color error and no palette ties. The terrain PNG and both original bridge ROM digests stayed unchanged.
- Imported alone, the 128 cells need 118 editable patterns instead of 121 exact matches, saving 96 bytes. The initial blank pattern brings usage to 119 of 448 slots. An independent CLI conversion, replay and saved inspection matched. Placing the entire sheet at (8, 8) on a blank Base changed the 128 reviewed cells.
- Imported into the saved crossing, the editor first stored the 118 patterns until placement. The nine stamps used 104 of them. The saved scene used 323 editable and three generated patterns, leaving **122 slots free**. The automated test reopened the scene and checked the group names and bounds, including the original bridge.
- A separate Linux Xvfb workspace check at 1160 × 820 and 848 × 620 opened a copy of the crossing, imported the PNG at original size, stamped **Walking fox** at (4, 6) and reopened it. All 16 cells and the group name persisted. The check supplied the file path and group definition directly. It skipped the native file chooser and naming dialog.

## Repeat the checks

Run from the repository root. The [test](../tilesets/woodland_test.go) builds each scene twice. The output directory retains the projects, including `objects` for the independent import and `woodland-pines` for the paired map.

```sh
work=$(mktemp -d)
CGO_ENABLED=0 SMS_WOODLAND_OUTPUT="$work" go test -count=1 -v ./docs/tilesets
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/pines.sms" --out "$work/pines-gx"
cmp "$work/pines-gx/100.ppm" "$work/pines-gx/200.ppm"
```

Checks used SMS Engine at `ebc21642` with the new artwork and tests. The paired 32 KiB build had SHA-256 `0d6bae02c60809da41e2f25be2867a6b5cfb392e2aae9f63a38c2516d37e5e48` and kit checksum `48fb`. The standalone CLI build had SHA-256 `3566bba0e58d6228eade1e894fe12c087fb936a53b50ea912df8af589f9afa80` and checksum `420b`.

SMS Engine matched every paired scene pixel at frame 100 and again 100 frames after reset. Genesis Plus GX v1.7.4 20221128 ran both builds in Master System II NTSC-U mode with BIOS and overscan disabled. Each capture matched all 49,152 expected pixels after RGB565 conversion. Playback was silent. Physical hardware and independent reader testing remain open.
