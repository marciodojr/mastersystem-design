# 67. Align previews and ROM export

[Roadmap and exit criteria](../roadmaps/v1.11.0.md#67-align-previews-and-rom-export) · [Prerequisite 66](66-map-palette-imports.md) · [Asset contract](../rom-development/14-kit-tooling-and-asset-contracts.md#mode-4-export)

[Map](../../internal/smsengine/gui/editor/maps/room.go), [layer composition](../../internal/romkit/tilemap/layers.go) and the [builder](../../internal/romkit/rombuild/workspace.go) use the same resolved bank order. Map rasterizes the background and sprite layers before uploading them to the desktop surfaces. The frame test compares those software buffers with the emulated output.

Scenery composition prefers a bank preserving every visible source index, including repeated colors. When necessary, only the generated composite can use an equivalent nonzero index. Unrepresentable combinations report the cell. A failed allocation returns no partial pattern list.

The [Sprites preview selector](../../internal/smsengine/gui/editor/sprite_palette.go) follows Map slot 1 by default. A session can preview a named project palette while composing a sprite. [TestSpritePalettePreviewIsIsolated](../../internal/smsengine/gui/editor/palettes_test.go) checks the saved bank assignments, cached pattern colors across tab changes, and fallback after removing the selected palette.

## Checks

Run `go test -count=1 -v ./internal/smsengine/gui/editor -run TestIndexedMapMatchesROM` in a [graphical session](../../CONTRIBUTING.md). The [test](../../internal/smsengine/gui/editor/indexed_frame_test.go) builds two original ROMs in temporary directories from a version 3 manifest and Go source. The results below use working tree base `1a5cc31`.

| Case | Frame 6 | ROM SHA-256 |
|---|---|---|
| Summer and Autumn | 49,152 matching RGB pixels | `df9ec8b04adb2cce2af667e347cc1a2445641d067b0864cff015541520b1ae04` |
| Only slot 0 backgrounds | 49,152 matching RGB pixels | `ed6ae4273717fefb35e73720727f69795745195061ecc45dfa9e58d3f053cc37` |

- Tree ID 91 resolves to pattern 2. Adjacent words are `0x0002` and `0x0802` in the two-bank case. A priority tree with both flips produces `0x1602`. The test decodes all four bitplanes for each pattern and compares the two exported banks with all 32 expected bytes.
- The player uses the explicit slot 1 upload in both cases. Nonzero priority artwork masks the player, background zero admits it and sprite zero stays transparent.
- [Layer tests](../../internal/romkit/tilemap/layers_test.go) exercise repeated indices, incompatible colors, a composite at 446 and a rotation at 447. One additional source pattern makes the rotation fail at cell (0, 1). [Existing integration coverage](../../internal/romkit/rombuild/tilemap_integration_test.go) exercises the ninth pattern bit and native flips.
- On MARCIO-DIAS under Xvfb with `EGL_PLATFORM=x11`, a disposable Pickup Room opened in Map. Editing pattern 3 in Tiles changed the Player marker in the isolated Sprite preview. Primary and Alternate were selectable. Mesa reported unavailable DRI3 acceleration. The frame comparison covers emulation only.
- Pickup Room built before and after the change with identical ROM and eight identical generated assets. ROM SHA-256 was `4db02cd2181550a59e48ae5a8f84d38d85ab408d0c26049d19c903247e4b1845`.
- Both executables built. All 31 tested packages passed uncached, as did vet, UI generation check mode, CLI dependency checks and display-free tile, tilemap, projectassets and rombuild tests.
