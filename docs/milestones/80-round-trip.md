# Milestone 80 — Playtest the round trip

[Roadmap](../roadmaps/v1.13.0.md#80-playtest-the-round-trip) · [Game design](../games/grimoires/game-design.md) · [Forest puzzle](79-forest-trail.md)

**Awaiting confirmation of the return trip.** The only reported issue was that just one tile of the road led into the forest. The player expected to cross anywhere on the path. The report did not describe the return.

## First-time playtest

Only row 16 triggered a transfer, and a tree covered the upper edge of the village exit. Both roads now connect across rows 15–17. The traveler arrives on the same row and must release the direction to resume walking.

### Repeat the observation

Use a fresh session with someone who has not seen the walkthrough. Keep the editor and solution out of view. From the repository root, build and launch the original cartridge.

```sh
mkdir -p romkit/build
go run ./cmd/smsengine-cli build -o romkit/build/grimoires.sms romkit/examples/grimoires/smsengine.json
go run ./cmd/smsengine play romkit/build/grimoires.sms
```

Explain the D-pad, Z and X controls. Ask the player to explore beyond the village, find a way through the forest and return. Let them choose the order. Record the first attempt before offering help. If they also try the opening unaided, record those observations in [milestone 74](74-opening-playtest.md).

For each observed problem, record the location, action and expected result. After a revision, replay the same route and record whether the cue worked. Keep scripted verification separate from player observations.

## Saved trail edit

On a disposable [working copy](../../romkit/examples/grimoires/README.md#open-the-village), open **Map → Room → forest**. Coordinates start at zero.

1. In **Visual**, right-click the left root at (12, 16) to pick its tile. Paint it at (14, 16), immediately east of the passage.
2. In **Env.**, paint **Solid** on (14, 16). Save, reopen the copy and verify the tile and collision overlay.
3. Choose **Emulator → Build & Play**. Recover Light, walk into the forest, cast next to the roots and walk right. The two enchanted cells clear. The extra root remains solid and stops the traveler at column 13. Walk left to return.

A scripted workspace check on MARCIO-DIAS under Xvfb with `EGL_PLATFORM=x11` applied the edit to the forest layers, saved, reopened and ran Build & Play. The traveler stopped before the added root and returned west. In Genesis Plus GX the same input reached column 15 on the original ROM and column 13 on the edited copy at frame 2273 of the [forest replay](79-forest-trail.md#workspace-and-independent-replay).

## Replay and timing

The [controller test](../../internal/romkit/rombuild/grimoires_test.go) checks complete destination frames, held input, spell range, cooldown, passage, quest state and reset. The first complete destination appeared on the fourth sampled frame of the crossing press. The transfer itself occupied one blank frame, about 16.7 ms at 60 Hz. Genesis Plus GX showed a single solid-color frame at each of 13 crossings on the widened road. These observations do not measure physical console latency.

To repeat the independent check, replace the opening `U4 R16 >` of the [forest replay](79-forest-trail.md#workspace-and-independent-replay) with `U4 R16 U1 > < D2 > < U1 >`. The upper and lower crossings returned to the same village rows before the center crossing. The controller test also checked that rows 14 and 18 do not trigger a return.

The widened-road ROM has SHA-256 `f1828073cb0c0e44737a5ff6228f3995370966edd77cb7475da5b9edcfed5314`. The earlier saved-edit comparison used the original route. The original ROM built from the redesigned barrier at `07fc700` has SHA-256 `ef562bb0716b0fa8cdc45be531efcf72f8eb815c7ebae60b8d08acdbb1ab43fa`. The compiler accounting change produced identical bytes.

## Cartridge and dungeon budget

Run these checks from the repository root.

```sh
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires(Village|DungeonBudget)$'
go test -count=1 ./internal/romkit/rombuild/gocompile -run '^TestUsageReportsRAMSeparately$'
```

| Bytes | Playable round trip | With one additional room |
|---|---:|---:|
| Code, vectors and runtime | 12,760 | 12,760 |
| Assets | 11,995 | 15,074 |
| Header | 16 | 16 |
| Free in 32 KiB | 7,997 | 4,918 |
| Static RAM | 609 | 609 |
| Compiler stack budget | 90 | 90 |

The [RAM layout](../hardware-decisions/20-go-rom-target.md#cartridge-and-startup) reserves separate regions. Globals use 590 bytes and the three PSG tracks use 19 bytes of the 4,096-byte static region. The compiler estimates 90 bytes in the 4,080-byte stack region, including two bytes of NMI headroom. This is a compiler bound. Runtime stack depth was not sampled.

The [third-room test](../../internal/romkit/rombuild/room_transition_test.go) links a separate copy of the forest with a new ID and bindings. Two 1,536-byte grids, a palette marker and a six-byte spawn table add 3,079 bytes. It measures storage for one more screen with shared patterns. The probe adds no enemies, dungeon logic or music.

**Recommendation.** Prototype one dungeon screen with shared art on the current cartridge. For example, 32 new patterns at 32 bytes each would leave 3,894 bytes for code and other assets. Measure the playable prototype before committing to more rooms. If repeated grids dominate the cost, compare compression savings against decoder code, RAM and transfer time. Revisit banking if the complete playable content still exceeds 32 KiB.
