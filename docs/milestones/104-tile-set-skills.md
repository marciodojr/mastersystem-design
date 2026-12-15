# 104. Create Tile Set skills

[Roadmap](../roadmaps/v1.17.0.md#104-create-tile-set-skills) · [Scoped commands](103-cobra.md) · [Reference sheet](99-pillar-fragment.md#independent-reference-sheet)

Start with [convert-tile-set](../../.agents/skills/convert-tile-set/SKILL.md) and follow its optional orientation exercise. Continue with [place-tile-set](../../.agents/skills/place-tile-set/SKILL.md) in the same shell. Both workflows use SMS Engine for conversion, validation and project changes. [Grimoires approval](../../.agents/skills/draw-grimoires-art/SKILL.md) still applies to artwork revisions.

## Clean checkout

Ran the shell blocks in a clean detached checkout on base `ef40551` with the M104 changes, with both display variables unset. The [orientation test](../../internal/romkit/rombuild/orientation_integration_test.go) exported its 32 × 24 PNG and a [disposable project](../../internal/romkit/rombuild/tileset_scene_test.go) with 444 blank patterns. It left the sheet and map changes to the CLI. The checkout stayed clean.

| Review | Observed result |
|---|---|
| Exact matches only | The CLI rejected 454 editable patterns against the 448-slot limit. The manifest matched its original bytes. |
| Optimized set | Three added patterns and nine reused cells. The 12-cell sheet costs 128 bytes when placed, down from 320 bytes for ten exact patterns. The isolated set left one slot free. |
| Recipe replay and inspection | Preview and layout matched byte for byte. The preview matched the input PNG. Color error was zero with 19 ties between two blue entries. |
| Placement | The combined preview and final plan fit exactly. One rotation filled the remaining slot. Twelve base cells changed in columns 14–17 and rows 10–12. |

A separate preview with the example local correction at (0, 0) added a fourth editable pattern. The set alone fit, but the combined preview failed because all 448 slots were occupied when the map needed a generated pattern. The exercise retained the original grid. This is why the conversion skill checks the planned destination before saving a set.

## Playable scene

Two CLI builds of the [interactive test scene](../../internal/romkit/rombuild/testdata/tilesets/main.go) matched. The fixed 32 KiB ROM had checksum `f45f` and SHA-256 `961a185f4097840c99cd343a46054c45e35251ac962c5070cf69ae07a6a12414`.

- SMS Engine checked all 49,152 pixels at frames 6, 10 and 14 against the indexed grid. The sheet began at pixel (112, 80). Button 1 turned red pixels white. Releasing it restored red.
- Genesis Plus GX v1.7.4 20221128 matched all pixels at frames 100, 110, 120 and 220 across input, release and reset. All 161,908 stereo frames were silent. The core used Master System II, NTSC-U, BIOS off and overscan off.

Both skill definitions passed validation. The results cover the synthetic scene in software. No cartridge binaries or gameplay changes were added to Grimoires.
