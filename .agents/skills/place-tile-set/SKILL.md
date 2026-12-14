---
name: place-tile-set
description: Inspect a saved SMS Engine Tile Set, preview map placement, apply a reviewed block and verify the built ROM. Use convert-tile-set first for unimported images.
---

## Inspect the saved sheet

Confirm the project, set, room, layer and zero-based top-left cell. Preserve user edits and close the workspace before applying. For Grimoires check the [drawing record and shared uses](../draw-grimoires-art/SKILL.md). Stay within the approved placement and return any revised drawing for approval. Use the CLI for all project edits.

Run from the repository root with Go and Python 3. For an existing project start with a fresh `work=$(mktemp -d)` and set `project` to the manifest and `name` to the saved set. For the disposable exercise, first run [convert-tile-set](../convert-tile-set/SKILL.md) and retain its shell variables.

```sh
cli="$work/smsengine-cli"
go build -o "$cli" ./cmd/smsengine-cli
"$cli" tilesets inspect "$project" --set "$name" --out "$work/inspect"
```

View `preview.png` at 1×. Compare `layout.json` with the accepted arrangement, transforms, palette and pattern digest. Stop if the sheet is missing or differs. For the exercise or an unchanged conversion in this shell, check both files.

```sh
cmp "$work/replay/preview.png" "$work/inspect/preview.png"
cmp "$work/replay/layout.json" "$work/inspect/layout.json"
```

## Review the destination

Use the exercise destination below only for the test scene. For a real map replace the coordinates and layer. Include `--room ID` for named rooms. Scenery index zero reveals the base layer. Keep the same arguments for preview and apply.

```sh
place_sheet() {
  "$cli" tilesets place "$project" --set "$name" --layer base --x 14 --y 10 "$@"
}
place_sheet --out "$work/place"
cat "$work/place/report.json"
```

If you ran the combined preview, compare its destination, displayed artwork and final budget with this report. Inspect every before and after cell in `changes`. Check the target bounds, transforms, palette, priority, underlying art, collision and entity locations. The PNG shows the isolated sheet. Verify the composite in the game. For the exercise expect columns 14–17 and rows 10–12, 12 changed cells, zero new editable patterns, 12 reused and one generated rotation. The project reaches 448 of 448 slots. On overflow return to [conversion](../convert-tile-set/SKILL.md#optional-orientation-exercise) and revise the plan before applying.

Stop for inspection or preview requests. Apply only an authorized placement matching the review. A stale token requires a fresh preview. Confirm `applied` and compare the project diff against the reviewed changes. Preserve unrelated artwork and gameplay.

```sh
token=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["token"])' "$work/place/report.json")
place_sheet --apply "$token"
"$cli" rom build "$project" --output "$work/game.sms"
"$cli" rom build "$project" --output "$work/repeat.sms"
cmp "$work/game.sms" "$work/repeat.sms"
```

## Verify in play

Follow [ROM provenance](../../../testdata/roms/README.md) and [ROM validation](../validate-rom/SKILL.md). Keep binaries and captures outside Git. Check the image format and whole hash, inspect the scene and exercise affected and unaffected routes. For banked games select the correct size. Report the revision, placement, budget, build digest, observed behavior and remaining gaps separately for each emulator.

For the **orientation exercise only**, verify the actual CLI-built 32 KiB image. Expect the full grid on black, red pixels changing to white while Button 1 is held and red returning on release. Check the named test ran and passed.

```sh
check=.agents/skills/validate-rom/scripts/check.py
python3 "$check" --kit "$work/game.sms"
SMS_TILESET_ROM="$work/game.sms" go test -count=1 -v ./internal/romkit/rombuild -run '^TestTileSetSkillScene$'
```

With [Genesis Plus GX installed](../../../docs/contributor-setup.md#install-genesis-plus-gx-for-rom-validation), replay that same exercise. Inspect frame 110 for the white pixels. Frames 100, 120 and 220 should match before input, after release and after reset. Expect silence.

```sh
python3 "$check" --kit "$work/game.sms" --out "$work/gx" \
  --route 'wait:100 1:10 wait:10 reset:100' --capture 100 110 120 220
cmp "$work/gx/100.ppm" "$work/gx/120.ppm"
cmp "$work/gx/100.ppm" "$work/gx/220.ppm"
```
