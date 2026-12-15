# 99. Define the pillar fragment and test sheet

[Roadmap](../roadmaps/v1.17.0.md#99-define-the-pillar-fragment-and-test-sheet) · [Previous baseline](98-return-journey.md)

## Dungeon survey

[Revision 01](../games/grimoires/art/objects/pillar-fragment/README.md) is approved for the proposed location and size. In the [project](../../romkit/examples/grimoires/smsengine.json), the upper-left pillar ends at (4, 9), tile ID 153. The proposed 2 × 2 footprint starts one cell southeast.

| Row | Column 5 tile ID | Column 6 tile ID |
|---|---|---|
| 10 | 143 | 161 |
| 11 | 161 | 145 |

All four cells use palette slot 1, have empty scenery and no environment flags or placements. Preserve the base artwork elsewhere. Tile ID 143 alone appears in 72 dungeon and 22 chamber cells. Keep the path from the west entrance on row 16 to the crossing open, the carving at (7, 5) accessible and the tablet across the gap readable. Check the [game logic](../../romkit/examples/grimoires/cmd/main.go) and the [return routes](98-return-journey.md#reproduce-the-captures) again when placing the prop.

## Independent reference sheet

The original [32 × 24 indexed grid](../../internal/romkit/tilemap/testdata/orientations.txt) gives one decimal index per pixel. Use slot 0 with SMS colors 0, 3, 12 and 48 at indices 0–3 respectively. Use an opaque background and no scaling. Read each 8 × 8 cell left to right, then top to bottom. Rotations are clockwise.

| Row | 0 | 1 | 2 | 3 |
|---|---|---|---|---|
| 0 | A | A 90° | A 180° | A 270° |
| 1 | A horizontal flip | A vertical flip | A main diagonal | A opposite diagonal |
| 2 | A | B | B | C |

B is symmetric in all eight orientations. C changes only A's bottom-right index from 0 to 3. The [fixture test](../../internal/romkit/tilemap/orientations_test.go) passed against the existing transforms. Run `go test -count=1 ./internal/romkit/tilemap ./internal/romkit`.

For milestone 101, expect 12 cells, 10 distinct indexed patterns and three editable representatives. In isolation with the first occurrence as representative, A needs a second stored pattern for quarter-turns. The target is four stored patterns (128 bytes) against 10 exact matches (320 bytes). These are acceptance targets pending implementation.

## Clean builds

At `666e04fe3e1ccb88ff4754f37f71332ebb046543f6c0fd425d0c4754216dd328`, two disposable copies of each example produced identical ROMs and asset directories. Both header checks passed. The banked hash matches milestone 98. No game changes, new emulator replay or hardware test were involved.

| Example | ROM bytes | Boot checksum | tiles.bin bytes | ROM SHA-256 |
|---|---:|---|---:|---|
| gotiles | 32,768 | 6f7f | 32 | `a8191ca2e965a96cf6e526c4c57193bb52cf34658a1597da7ebea642e06f72f4` |
| grimoires | 65,536 | 6907 | 10,176 | `346485e9635e7013388419766c148a5e7413436acb4142c4641487b9892ddbd5` |

Reproduce from the repository root.

```sh
work=$(mktemp -d)
for name in gotiles grimoires; do
  for pass in 1 2; do
    dir="$work/$name$pass"
    mkdir "$dir"
    cp -R "romkit/examples/$name/cmd" "romkit/examples/$name/smsengine.json" "$dir/"
    go run ./cmd/smsengine-cli rom build -o "$dir/game.sms" "$dir/smsengine.json"
  done
  cmp "$work/${name}1/game.sms" "$dir/game.sms"
  diff -qr "$work/${name}1/build/assets" "$dir/build/assets"
  wc -c "$dir/build/assets/tiles.bin"
done
check=.agents/skills/validate-rom/scripts/check.py
python3 "$check" --kit "$work/gotiles2/game.sms"
python3 "$check" --banked --expect-kib 64 "$work/grimoires2/game.sms"
```
