---
name: convert-tile-set
description: Use SMS Engine to preview, optimize or import PNG or WebP artwork as an editable Tile Set. Refine a conversion recipe and report pattern savings. Use place-tile-set for a saved sheet or map placement.
---

## Choose the inputs

For Grimoires, follow [drawing approval](../draw-grimoires-art/SKILL.md) before implementing a drawing or revision. Confirm the exact approved source, dimensions and palette. Preserve existing work and close the workspace before applying changes. Use a disposable project for experiments. Keep image processing, optimization and project writes in SMS Engine.

Run the following blocks from the repository root in one POSIX shell. Use Go and Python 3. Stop if a command fails unexpectedly. Keep generated ROMs out of Git and follow [ROM provenance](../../../testdata/roms/README.md). Keep the review directory until the next step has verified the saved sheet. Copy the approved source, recipe, layout, preview and report to the agreed project location if a durable handoff is needed.

```sh
work=$(mktemp -d)
cli="$work/smsengine-cli"
go build -o "$cli" ./cmd/smsengine-cli
```

For real artwork, set `project` to the version 3 manifest, `art` to the source path and `name` to a new Tile Set name. Choose the target columns and rows in 8 × 8 tiles and palette slot 0 or 1. Check the project's named palettes. Use `--exact` for whole pixel blocks, omit it for painted artwork. Repeat any `--mask` on replay. Use `--background` for the palette index under uncovered pixels. See [import options](../../../docs/guides/import-tile-sets.md).

### Optional orientation exercise

For the [reference grid](../../../docs/milestones/99-pillar-fragment.md#independent-reference-sheet), run this setup instead of supplying your own files. The test exports its original PNG and an empty project with 444 reserved slots. The imported set and map are created entirely by the CLI.

```sh
SMS_TILESET_FIXTURE="$work/scene" go test -count=1 -v ./internal/romkit/rombuild -run '^TestOrientationROM$'
project="$work/scene/smsengine.json"
art="$work/scene/orientations.png"
name=Orientations
cp "$project" "$work/original.json"
if "$cli" tilesets convert "$project" --source "$art" --name "$name" \
  --columns 4 --rows 3 --exact --optimize=false --layer base --x 14 --y 10 --out "$work/over" 2>"$work/error"; then
  echo "Unexpected success above capacity" >&2
  exit 1
fi
grep -F '454 editable patterns exceed the 448 background slots' "$work/error"
cmp "$project" "$work/original.json"
```

Exact matching needs ten patterns here. A set-only import stores them outside the slot budget. The placement above requires all ten. Retry with the default flip and rotation matching. For other overflows, check the whole project budget, reduce the requested area or revise the sheet with the artist. Never delete unrelated tiles to make space.

## Preview and refine

Adapt the dimensions and sampling for real art. Leave placement out to create only the set. Each preview needs a new directory.

```sh
review="$work/review"
"$cli" tilesets convert "$project" --source "$art" --name "$name" \
  --columns 4 --rows 3 --slot 0 --exact --out "$review"
cat "$review/report.json"
```

Inspect `preview.png` at native size. Check color error, palette ties, seams, orientation and the ordered cells in `layout.json`. Report `sheetUsage` against exact matching and `budget` for the actual project. Check `changes` is empty. In the exercise expect 12 cells, 10 exact patterns, three editable and one generated when placed. That saves 192 of 320 bytes (60%). The set alone uses 447 total slots. The 19 ties come from duplicate blue entries at indices 3 and 4. Color error is zero.

For refinements, copy `recipe.json` and edit the copy only. For example, set `crop` to `{"Min":{"X":0,"Y":0},"Max":{"X":32,"Y":24}}` for the first 32 × 24 source pixels. Bounds exclude the maximum. To correct one displayed pixel set `corrections` to `[{"x":0,"y":0,"index":2,"scope":"local"}]`. Use `shared` only when every transformed occurrence should change. Keep the approved source and palette. Skip changes for the reference result.

Replay with the selected recipe. For a refinement, point `recipe` at the edited copy and review the new result afresh. For an unchanged replay, compare preview and layout byte for byte.

```sh
recipe="$review/recipe.json"
"$cli" tilesets convert "$project" --source "$art" --recipe "$recipe" --out "$work/replay"
cmp "$review/preview.png" "$work/replay/preview.png"
cmp "$review/layout.json" "$work/replay/layout.json"
```

### Check capacity for a planned placement

If the destination is known, also preview the combined operation before saving the set. Adapt the layer and coordinates and add `--room ID` for a named room. Omit this block for a set-only request. Keep the separate set-only token for the next step.

```sh
"$cli" tilesets convert "$project" --source "$art" --recipe "$recipe" \
  --layer base --x 14 --y 10 --out "$work/combined"
```

In the exercise the rotation brings usage to 448 of 448 slots. The optional local correction above would fill all slots with editable tiles alone. Placement then fails because a rotation still needs space. Keep the original exercise recipe. For real artwork resolve the overflow before applying, preserve approved details and repeat both previews in fresh directories.

## Apply the reviewed set

For preview-only requests stop before applying. Otherwise verify the requested import is authorized and the replay matches the intended result. Read the token from that exact review. On mismatch regenerate and inspect the new report. Never transplant a token between projects.

```sh
token=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["token"])' "$work/replay/report.json")
"$cli" tilesets convert "$project" --source "$art" --recipe "$recipe" --apply "$token"
```

Check `applied`, the set ID, added and reused counts and absence of map changes. Expect three added and nine reused in the exercise. Hand the manifest, set name, review files and remaining budget to [place-tile-set](../place-tile-set/SKILL.md). For the exercise continue in this shell.
