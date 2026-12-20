# Convert artwork and place a Tile Set

Use `smsengine-cli tilesets convert` for a display-free workflow. The same command works with `smsengine` in a graphical session. Start from a version 3 project with editable graphics and named palettes. Save and close the workspace before applying command-line changes, then reopen it to see the result.

For a visual review inside the desktop workspace, use [Tiles → Import](smstile.md#import-artwork).

New conversions use recipe version 2. Before sampling, the converter rounds each red, green and blue channel to the nearest of 0, 85, 170 and 255. This preserves all 64 SMS colors. Alpha and mask values retain their original coverage. The sampled pixels are then matched to the selected 16-color palette. Replaying a version 1 recipe keeps the original direct RGB sampling so existing artwork remains reproducible.

## Preview a drawing

Run from the repository root. This example uses the [approved pillar study](../games/grimoires/art/objects/pillar-fragment/README.md) and a temporary copy of Grimoires. It needs Go and a POSIX shell. The examples use Python 3 only to read a JSON field.

```sh
work=$(mktemp -d)
cp -R romkit/examples/grimoires/cmd romkit/examples/grimoires/smsengine.json "$work/"
project="$work/smsengine.json"
art=docs/games/grimoires/art/objects/pillar-fragment
go build -o "$work/smsengine-cli" ./cmd/smsengine-cli
cli="$work/smsengine-cli"
"$cli" tilesets convert --source "$art/concept.webp" --name "Broken pillar" \
  --columns 2 --rows 2 --slot 1 --out "$work/review" "$project"
```

Open `preview.png` in the review directory at 1×. This shows the sheet using the selected palette, before compositing with a room. The JSON printed to stdout also appears in `report.json`. Expect four added patterns, 322 occupied slots and 126 free. No project files have changed. To cancel, stop here.

- `addedPatterns` counts new editable patterns. `reusedPatterns` counts sheet cells that need no new pattern. `sheetUsage` compares storage with exact matching in isolation. `budget` includes all rooms, generated rotations and scenery.
- `colorRMSE` measures the root mean square difference per RGB channel between sampled colors and final pixels on a 0–255 scale. Lower is closer. `ambiguousPixels` counts palette ties before corrections.
- `recipe.json` records conversion inputs and file digests. `layout.json` stores the arrangement, named groups, transforms, palette and a digest of the ordered patterns.
- Omit `--out` for a new temporary directory printed in `output`. An explicit directory must be new and its parent must exist.

## Apply only the reviewed changes

The following command replays the recipe against the same image and creates a set without placing it. Use the token from the review you inspected. A changed project, image, mask, effective recipe or destination requires a new preview.

```sh
review_token() {
  python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["token"])' "$1/report.json"
}
"$cli" tilesets convert --source "$art/concept.webp" --recipe "$work/review/recipe.json" \
  --apply "$(review_token "$work/review")" "$project"
"$cli" tilesets inspect --set "Broken pillar" --out "$work/inspect" "$project"
cmp "$work/review/preview.png" "$work/inspect/preview.png"
```

An identical set can be reused after another dry run. A changed drawing with an existing name is rejected. Pick a new name to preserve the old patterns. Inspecting a saved sheet with `--set` needs no source image. Older sets without a sheet have no saved arrangement to inspect.

## Place a block

Use `--layer base` or `--layer scenery` with a zero-based top-left column and row. Supply `--room` for named rooms. The same flags work during initial conversion. Review the before and after cells in `changes`. Existing priority flags are kept. Scenery index zero reveals the base layer.

```sh
"$cli" tilesets place --set "Broken pillar" --room dungeon --layer base \
  --x 5 --y 10 --out "$work/place" "$project"
```

If the four cells and remaining capacity look right, apply and build the copy.

```sh
"$cli" tilesets place --set "Broken pillar" --room dungeon --layer base \
  --x 5 --y 10 --apply "$(review_token "$work/place")" "$project"
"$cli" rom build -o "$work/game.sms" "$project"
```

For an unscaled conversion, set `"native": true` in the recipe. Use the cropped width and height divided by eight, each rounded up, for columns and rows. Partial edge tiles use the backdrop index or zero if omitted.

When a set exceeds the remaining slots, convert without placement. The report gives the number of unallocated patterns in `storedPatterns`. Use [Sheet in Tiles](smstile.md#edit-a-saved-sheet) to place a subset. The CLI places the whole sheet. Publishing requires all patterns in slots.

The command rejects placements that extend outside the room, palette conflicts and exports exceeding 448 background slots. For a library sheet that uses both palettes, match both map slots in the destination. The [layout format](../rom-development/14-kit-tooling-and-asset-contracts.md#tile-set-sheets) records the two sets of colors separately. Inspect the diagnostic, adjust the recipe or location and preview again. The budget measures patterns. Use a ROM build to check cartridge capacity.

## Export sheet corrections

After editing a saved sheet in Tiles, run `tilesets inspect --set "Broken pillar"` with the project path to reconstruct the saved preview without the source. If you kept the original conversion recipe, include it and the matching source to export your changes as local pixel corrections. Repeat the original `--mask` if applicable.

```sh
"$cli" tilesets inspect --set "Broken pillar" --source "$art/concept.webp" \
  --recipe "$work/review/recipe.json" --out "$work/edited" "$project"
```

Use `$work/edited/recipe.json` with `tilesets convert` on a clean copy of the original project. Compare the previews. The recipe reproduces displayed indices, including corrections to mirrored cells. Pattern numbers can differ because the editor keeps earlier patterns for existing references. Keep the saved project and inspected layout for the current arrangement. An existing set with different artwork blocks replacement.

## Refine a recipe

Use `--exact` for an enlarged pixel grid. The default averages covered areas in a painting. Supply a source-sized grayscale `--mask` and `--background 0` through `--background 15` for uncovered pixels. Repeat the mask flag when replaying. Use `--optimize=false` for exact matches only. When using `--recipe`, edit the conversion settings in the file instead of passing them as flags.

The crop uses source pixels with exclusive upper bounds. Corrections use pixels in the assembled target sheet. For example, the following array shows two independent edits for a hypothetical sheet. Add the array as the `corrections` field of a recipe, then run a new preview.

```json
[
  {"x": 14, "y": 0, "index": 2, "scope": "shared"},
  {"x": 2, "y": 0, "index": 3, "scope": "local"}
]
```

Shared corrections update every occurrence of the same imported pattern in its displayed orientation. Conflicting assignments to the same stored pixel fail. Local edits then affect only the specified occurrence. The converter recalculates reuse after both steps. The separate `overrides` array sets indices before matching. Neither operation rewrites unrelated project patterns.

## Share through a local library

Use a fresh directory for this example. Publication stores `layout.json` beside the [Tile Set snapshot](use-asset-library.md#import-and-publish-tile-sets). Import reads this file automatically, including group IDs, names and bounds. Without a layout, import uses slot order with up to eight columns. To restore the original arrangement and groups, supply the matching file with `--layout path/to/layout.json` during both preview and apply.

```sh
"$cli" library tilesets publish --set "Broken pillar" --library "$work/library" \
  --out "$work/share" "$project"
```

After reviewing, publish the local snapshot and preview it in a second copy with matching palette colors.

```sh
"$cli" library tilesets publish --set "Broken pillar" --library "$work/library" \
  --apply "$(review_token "$work/share")" "$project"
mkdir "$work/second"
cp -R romkit/examples/grimoires/cmd romkit/examples/grimoires/smsengine.json "$work/second/"
second="$work/second/smsengine.json"
"$cli" library tilesets import --set "Broken pillar" --library "$work/library" \
  --out "$work/reuse" "$second"
cmp "$work/review/preview.png" "$work/reuse/preview.png"
```

Apply the reviewed import to allocate IDs in the second project.

```sh
"$cli" library tilesets import --set "Broken pillar" --library "$work/library" \
  --apply "$(review_token "$work/reuse")" "$second"
```
