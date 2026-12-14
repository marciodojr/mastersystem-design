# Milestone 87 — Measure the encounter

[Roadmap](../roadmaps/v1.15.0.md#87-measure-the-encounter) · [Milestone 86 baseline and route](86-three-room-journey.md)

**Keep the fixed 32 KiB cartridge.** In milestone 88, store each environment cell in one byte when all environment flags in the linked project fit. The measured encounter then leaves 1,627 bytes for revisions, including room for new cues. Recheck the budget as each feature lands.

## What fits

Two builds at `356b0da` matched the [v1.14.0 image](86-three-room-journey.md#scripted-replay) from tag `401c68c`. Only documentation changed between those revisions. A disposable Go test overlay compiled successive additions to a temporary copy of the Grimoires walk loop with the actual project assets. All values below are bytes. The 16-byte header leaves 32,752 for code and assets. Negative space comes from the linker's overflow diagnostic.

| Cumulative build | Added code | Total code | Assets | Free | Static RAM | Stack bound |
|---|---:|---:|---:|---:|---:|---:|
| v1.14.0 | — | 15,055 | 16,569 | 1,128 | 735 | 92 |
| Three HUD cells and grace countdown | 292 | 15,347 | 16,569 | 836 | 741 | 96 |
| Thorn contact, damage cue and respawn | 314 | 15,661 | 16,569 | 522 | 741 | 98 |
| One healing pickup and cue | 203 | 15,864 | 16,569 | 319 | 743 | 98 |
| Patrol, contact and Light stun | 742 | 16,606 | 16,569 | −423 | — | — |
| Reserve eight patterns | 0 | 16,606 | 16,825 | −679 | — | — |
| Same probe with byte cells | −2 | 16,604 | 14,521 | 1,627 | 749 | 100 |

The probe reused PageChime and existing tiles. Eight blank patterns added 256 bytes, bringing usage to 190 of 448 background slots. The final art, cue selection, safe detour, recovery warning and dialogue behavior belong to milestones 89–91. The compiler checks RAM and stack after checking ROM capacity.

## Layout decision

All 2,304 little-endian environment words were 0 or 1. The village had 419 solid cells, forest 445 and dungeon 412. Removing each high byte saved 2,304 bytes. The probe kept the bounds check in `EnvironmentFlags`, indexed directly by cell and zero-extended the result. That saved two more code bytes. Packing alone left 3,434 bytes free.

- Keep the 16-bit public API and editor exports. Select one layout per image. If any high byte is nonzero, preserve the existing word layout and reader for every room. Verify mixed rooms, the last cell, 0xFF and 0x100, and overflow diagnostics before shipping.
- Reuse alone misses the budget. A one-bit grid would save another 2,016 data bytes but would require bit extraction and a fallback for flags beyond Solid.
- A 64 KiB [banked cartridge](../hardware-decisions/01-cartridge-memory-system-bus.md) would add 32 KiB of raw storage and require placement across 16 KiB banks, mapping and header changes. No banked build was needed or timed. Byte cells fit the [current target](../hardware-decisions/20-go-rom-target.md#cartridge-and-startup) without decompression buffers or bank switching.

## Update cost

A separate timing build started at forest cell (4, 16) with Light. It used the packed probe with startup shortened by 62 code bytes. The thorn was at column 5, fruit at 7 and patrol at pixels 64–88 on the same row. The test pressed Right and X together for one update, held Right for 55 more and released. It varied the start delay from 0 through 63 updates.

The Z80 test bus returned ready at each VBlank poll and recorded sprite table writes. Across 6,016 sampled updates, the longest interval between polls was **37,278 of 59,736 NTSC T-states**. This peak occurred during both movement and Light. Health decreased on 100 updates, including 64 with visible Light and movement. Both damage groups peaked at 34,237. These are sampled CPU costs, not a guarantee that every video write fits in VBlank.

The patrol used the loose page's sprite slot in the forest. The busiest scanline had five of [eight available sprites](../hardware-decisions/04-vdp-and-video-output.md) with the body, cape, patrol and two side sparks. The head and central spark sit higher. The HUD used background tiles.

## Verification

Run the [milestone 86 commands](86-three-room-journey.md#scripted-replay) for the baseline. All four TestGrimoires tests passed. Two CLI builds compared equal and the kit checker verified the 32,768-byte image and checksum `d618`. Genesis Plus GX v1.7.4 20221128 ran the 3,100-frame NTSC route, including reset. Frames 95 and 3095 matched.

| Disposable build | SHA-256 | Comparison with the baseline |
|---|---|---|
| Byte cells only | `54a14bd0937e1edc70c4947b53542305c13fb3f316e97d118e24236458336030` | All 22 captured frames matched. |
| Byte cells and encounter with eight reserved patterns | `fd3fd333001249436be36d9c80fb8c88de3ab42fec9211dcd55db97260b2fb8f` | The four forest captures at 785, 1153, 1905 and 2207 differed with the HUD and patrol present. The other 18 matched. |

Genesis Plus GX audio samples differed for both probes. A repeat baseline capture matched exactly. For packing alone, a separate ready-VBlank Z80 trace found identical PSG command bytes on each of 3,000 pre-reset updates with the same inputs. Check write timing in milestone 88 before claiming audio equivalence. The temporary overlays were measurement tools. No released game, compiler or asset changed. No physical hardware was tested.
