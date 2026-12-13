# Milestone 75 — Second-room feasibility

[Roadmap](../roadmaps/v1.13.0.md) · [Opening quest](73-first-spell.md)

The current 32 KiB format can hold the opening and a second room using the village patterns. The next dependency is authoring distinct room data. This experiment leaves the shipped game unchanged.

## Reproduce the measurement

From the repository root, run the [two-room test](../../internal/romkit/rombuild/room_transition_test.go).

```sh
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoiresRoomTransition$'
```

At [milestone 75](https://github.com/marciodojr/mastersystem-design/commit/1d11d79), the test compiled the [village program](../../romkit/examples/grimoires/cmd/main.go) twice. The second compile added test data directly to the compiler inputs. The [current replay](76-room-exports.md) goes through workspace exports and includes a six-byte spawn table. Measurements use the village assets from [f2897e2](https://github.com/marciodojr/mastersystem-design/commit/f2897e2ad952ce352409fdb7ea1e4d3679fc4b289b9e9aff44d0ca89ba139b89).

| Payload | Opening | Opening plus room data |
|---|---:|---:|
| Program and runtime | 10,847 | 10,847 |
| Assets | 8,660 | 11,733 |
| Reserved header | 16 | 16 |
| Free bytes | 13,245 | 10,172 |

Each grid costs 32 × 24 × 2 = 1,536 bytes. The [linker](../../internal/romkit/rombuild/gocompile/api.go) adds one palette marker to the background. This room needs no extra patterns or alternate palette payload. New actors, scenery patterns, music and transition code will consume more space.

## Verify the crossing

A separate [test program](../../internal/romkit/rombuild/testdata/transition/main.go) uses the same assets and a one-step-per-press controller loop. It starts at the eastern road. After 60 frames, press Right four times, Left three times, then Right once. Each press lasts eight frames followed by four neutral frames.

The first press changes a background cell away from the sprite. The next two traverse the clearing. The fourth stops at a tree in column 3, row 16, which is open in the village. Moving back reproduces the two earlier forest frames and the complete starting village frame byte for byte. The last press reproduces the first forest frame. This proves switching and collision in the emulator. It does not measure transition smoothness, music continuity or quest persistence in the full game.

## Reproduce the exporter limitation

In a disposable copy of [the example](../../romkit/examples/grimoires/README.md#open-the-village), append these two records to the manifest’s `assets` array.

```json
{"name":"Woods","type":"tilemap","path":"build/assets/woods.bin"},
{"name":"Trees","type":"environment","path":"build/assets/trees.bin"}
```

With `village` set to the copy directory, run the following from the repository root.

```sh
go run ./cmd/smsengine-cli build -o "$village/build/game.sms" "$village/smsengine.json"
cmp "$village/build/assets/woods.bin" "$village/build/assets/tilemap.bin"
cmp "$village/build/assets/trees.bin" "$village/build/assets/environment.bin"
```

Both comparisons succeeded. The [workspace exporter](../../internal/romkit/rombuild/workspace.go) uses a single set of layers for unbound map names. [Named rooms](76-room-exports.md) now allow explicit bindings.
