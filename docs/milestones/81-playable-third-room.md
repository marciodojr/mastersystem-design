# Milestone 81 — Measure a playable third room

[Roadmap](../roadmaps/v1.14.0.md#81-measure-a-playable-third-room) · [Milestone 80 baseline](80-round-trip.md#cartridge-and-dungeon-budget)

**Decision** — Keep the fixed 32 KiB cartridge for the first chamber. The probe fits alongside the v1.13.0 game with 3,859 bytes free. Recheck the linked size after each milestone.

## Reproduce the measurement

To reproduce this historical measurement, run the controller and budget test from revision `53d76cc`. The [current replay](84-stepping-stones.md) exercises the playable puzzle directly.

```sh
go test -count=1 -v ./romkit/examples/grimoires -run '^TestGrimoiresDungeonBudget$'
```

The test links the original game, then adds two grids, one palette marker and a spawn table. The final build inserts a call to a [test-only controller routine](https://github.com/marciodojr/mastersystem-design/blob/53d76cc6eee3eaddaa6dc5409561fad1eb47f5158de0fa804d8b6ff1d7bfb0c8/internal/romkit/rombuild/testdata/dungeon/main.go) in a temporary copy of the game at traveler startup. The normal game loop stays linked. The example on disk still has two rooms.

| Build | Code and runtime | Assets | Free ROM | Static RAM | Stack bound |
|---|---:|---:|---:|---:|---:|
| v1.13.0 game | 12,760 | 11,995 | 7,997 | 609 | 90 |
| Third room data | 12,760 | 15,074 | 4,918 | 609 | 90 |
| Playable probe | 13,819 | 15,074 | 3,859 | 609 | 90 |

All counts are bytes. Each ROM reserves 16 bytes for the header. The probe adds 1,059 bytes of code. The stack figure is the compiler’s upper bound. The shared tile export uses 142 of 448 [background pattern slots](../rom-development/20-go-rom-contract.md), leaving 306. ROM space limits the art budget first.

### Keeper artwork update

After milestone 81, the village gained two generated patterns for the keeper over the doorway and road. The extra 64 bytes bring the shared export to 144 patterns, leaving 304 background slots. The two-room game now has 7,933 bytes free and the playable probe has 3,795. Allow 211 bytes of margin in the working budget below.

## Controller replay

The probe starts beside the forest roots. Press Right to enter, then Right again to test the blocked floor. Button 2 changes only cell (1, 16). Right now moves onto that cell. Left returns to the landing. Left again restores the original forest frame, and Right restores the opened chamber frame. The test holds each input for 12 frames and releases it for four.

SMS Engine showed one blank frame each on entry, return and reentry. No other tested input produced a blank frame. This isolated routine uses a single step per press and a direct floor change. The final entrance, walking animation, music continuity and Light sequence still need integration and replay. Physical hardware timing remains unverified.

## Working budget

| Allocation after the probe | Bytes |
|---|---:|
| Up to 32 additional patterns, including generated patterns | 1,024 |
| Movement integration, floor puzzle and Light behavior | 1,536 |
| Tablet, keeper response and quest state | 1,024 |
| Unallocated margin | 275 |

Treat these as planning targets. Replace the test routine with integrated game code when measuring the real chamber. If a build exceeds capacity, measure tile reuse and grid compression including decoder size, RAM and transfer time before deciding on banking.
