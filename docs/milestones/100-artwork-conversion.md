# 100. Convert artwork into a Tile Set

[Roadmap](../roadmaps/v1.17.0.md#100-convert-artwork-into-a-tile-set) · [Reference sheet and baseline builds](99-pillar-fragment.md)

## Conversion contract

The [Go converter](../../internal/romkit/artwork/convert.go) takes static PNG or WebP bytes, an optional grayscale mask at the same size, a recipe and optional original pixel indices in display order. It needs no window or project writes. The CLI and workspace commands are scheduled for milestones 102 and 105.

- Start with version zero and empty digests. The returned recipe records version 2 and SHA-256 digests of the supplied files. Version 2 converts source RGB to the nearest of 64 SMS colors before sampling. Version 1 recipes still sample the original RGB values. Replaying it checks the files, including whether a mask was present. A zero crop selects the entire source. Otherwise the upper bounds are exclusive. Columns and rows count 8 × 8 tiles.
- [Exact grid sampling](../../internal/romkit/artwork/sample.go) reads the center of each integral source block. Painted input uses area-weighted averages of the source RGB channels, including fractional edge coverage. Multiply source alpha by mask brightness and opacity. Uncovered areas need an explicit background palette index. Zero is a valid background color.
- Choose the smallest squared RGB distance to one of the 16 expanded SMS colors. Report all tied indices. Prefer a matching original index, then the lowest index. Explicit sheet-coordinate overrides win. Store any preserved non-default choice in the recipe for independent replay.
- Scan cells left to right, top to bottom. Reuse exact indexed matches in first-seen order. The portable cells refer to zero-based pattern numbers. Calling `Result.Project()` gives a named standalone set with a [saved sheet](../rom-development/14-kit-tooling-and-asset-contracts.md#tile-set-sheets) using local IDs. Rotation and flip reuse belongs to milestone 101.
- Bound source images to 16,777,216 pixels and targets to 65,536 cells to limit memory use. The editable project holds at most 512 distinct patterns. A later Map export must still fit 448 background slots including generated patterns.

## Observations

| Input | Replay result |
|---|---|
| [Orientation sheet](../../internal/romkit/tilemap/testdata/orientations.txt) encoded as an enlarged PNG with an offset crop | All 768 indices matched. The 12 cells referenced patterns 0–7, 0, 8, 8 and 9 in that order. |
| [Pillar study](../games/grimoires/art/objects/pillar-fragment/README.md) with the [recorded recipe](../games/grimoires/art/objects/pillar-fragment/import.json) | Four distinct patterns at 16 × 16, 128 planar bytes. SHA-256 `96bc320896860d7b7f7c38acf1062eeec21bbde59a6db22d94d16240725f1dd5`. |
| Coverage and repeated colors | Accepted background index zero. Preserved original index 15 where it matched index 1 and used 1 for a new pixel. Replay worked without the original index array. |

The raw pillar reduction shares much of its outline with floor index A. Check the chipped end and groove at 1× during visual review. The test pins the automatic result before artist corrections. No game assets or room placements changed.

## Verification

Run from the repository root. The pillar test prints the indexed grid in hexadecimal.

```sh
go test -count=1 -v ./internal/romkit/artwork
go test -count=1 ./internal/romkit/...
go vet ./internal/romkit/...
go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor/maps ./internal/smsengine/gui/editor
```

The ROM Kit suite, dependency check, vet and affected editor tests passed. The [conversion tests](../../internal/romkit/artwork/convert_test.go) compare recipe replay, reject malformed inputs and check standalone and workspace saves. A disposable gotiles build with sheet metadata matched the same build without it byte for byte. [Catalog tests](../../internal/romkit/tile/sheet_test.go) cover reordering, duplication, removal and invalid references. Repeating the [M99 builds](99-pillar-fragment.md#clean-builds) from the M100 working tree on base `666e04f` reproduced both recorded hashes. These checks cover data and builds. Playable placement and independent replay are scheduled for milestone 107.
