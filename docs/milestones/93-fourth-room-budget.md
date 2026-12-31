# 93. Measure the fourth room

[Roadmap](../roadmaps/v1.16.0.md#93-measure-the-fourth-room) · [Released encounter](92-encounter-playtest.md) · [Mapper contract](../hardware-decisions/88-banked-rom.md#proposed-runtime-contract)

Use a 64 KiB test cartridge for milestone 94. Move the four room maps and shared patterns into switched storage. Leave collision and audio in fixed ROM. The fourth room exceeds the fixed payload by **1,979 bytes** even before adding the Light puzzle or final artwork.

## Fixed build measurements

At `cf75dfa`, the game and compiler matched tag `v1.15.0`. Two clean CLI builds of separate copies of `cmd` and `smsengine.json` produced identical 32,768-byte images. The independent kit check returned checksum `a4a2` and SHA-256 `7cf3020fd5193729b9ed329d2b2a7a3960acbee8f3c0d948c53104e5d9140b4d`, matching milestone 92.

| Resource | Released game | Four-room probe |
|---|---:|---:|
| Code | 16,474 | 16,833 |
| Linked assets | 15,331 | 17,898 |
| Payload limit before header | 32,752 | 32,752 |
| Free bytes | 947 | −1,979 |
| Static RAM | 815 | 815 |
| Stack bound | 92 | 92 |
| Background patterns out of 448 | 212 | 220 |

### Repeat the sizing experiment

1. Copy [Grimoires](../../romkit/examples/grimoires) into a disposable directory. Build with `go run ./cmd/smsengine-cli build -o "$work/game.sms" "$work/smsengine.json"` from the repository root, using the copy as `$work`. Keep the original project unchanged.
2. Append room `chamber` with 32 × 24 cells of tile 160, empty environment cells and the dungeon spawn at (0, 16). Copy the dungeon's three asset declarations, replacing Dungeon with Chamber and dungeon with chamber. Use the default palette. Append eight distinct 8 × 8 patterns, indices 203–210, and arrange them in two solid rows at columns 14–17 and rows 6–7. This placeholder mural adds 256 bytes. The map, compact flags and spawn add 1,537 + 768 + 6 bytes.
3. In the copied game assign room ID 3. In `passable` read `ChamberTerrain` and in the transfer branch stage `ChamberMap`. On Up at dungeon cell (4, 16), set the room, position and x coordinate for (0, 16) in the chamber, set transfer and continue. On Left at the chamber landing do the reverse. Reuse y and the existing transfer loop. These branches added 359 code bytes. They only measure the crossing.
4. Build again. The [compiler](../../internal/romkit/rombuild/gocompile/compiler.go) rejected the payload and emitted no cartridge. For the table, a temporary Go build overlay logged the byte delta around each `emitAsset` and ran the existing static allocation and stack checks before returning the capacity error. The normal CLI reported the same overflow.

## Placement and reader lifetimes

Sizes include the [record prefixes](../../internal/romkit/rombuild/gocompile/api.go). The three original maps each include an alternate palette.

| Records | Bytes | Access and lifetime |
|---|---:|---|
| Shared tiles | 7,042 | Switch for TileCount and UploadTile at startup and later flame and gate updates. Restore after each call. |
| Four maps | 6,196 | Switch for StageTilemap and RestoreMapTile. Finish palette and map reads before restoring. Dialogue restoration can happen many frames after entry. |
| Four environments | 3,072 | Keep fixed for frequent EnvironmentFlags collision, hazard and landing checks. |
| Two palettes | 32 | Keep fixed for startup uploads. |
| Actor library and four spawn lists | 145 | Keep fixed. ActorByte copies pattern indices at startup. EntityCount, EntityType and EntityPosition read the village spawn. Other spawn records are linked but unused. |
| Seven PSG streams | 1,411 | Keep fixed. Music, ambience and cues retain playback positions across StepAudio calls and room changes. |

The switched records total 13,238 bytes and fit in one 16 KiB bank. Use a separate fixture to force access to bank 3. A deterministic first-fit linker could otherwise pass a whole quest without changing banks.

Allow 25 bytes for five directory entries (one byte for bank, two each for offset and length) and provisionally reserve 1,024 bytes for startup and access routines. That leaves **10,210 bytes** in fixed ROM (32,752 − 16,833 − 4,660 − 25 − 1,024). Recalculate from actual linked output in milestones 94–95. Budget at least one additional RAM byte for the slot shadow and recheck nested calls against the stack bound.

## Replay baseline and timing targets

Run `go test -count=1 -v ./romkit/examples/grimoires -run '^TestGrimoires'` and the [independent crossing check](../../.agents/skills/validate-rom/SKILL.md#independent-replay). The released game reached the forest at capture 324, returned to the village at 376 and reset to the village at 476 in Genesis Plus GX v1.7.4 20221128 (NTSC-U, BIOS disabled). The capture contained audio. This check did not compare sound quality.

SMS Engine recorded a longest quest update of 51,062 out of 59,736 T-states, leaving 8,674 for additional work on that frame. Existing crossings showed the destination by frame four of the press. For milestone 95 preserve that timing and check for at most [one blank frame](83-forest-ruins.md) per crossing, uninterrupted audio and no late video writes. No banked image or physical hardware was tested in this milestone.
