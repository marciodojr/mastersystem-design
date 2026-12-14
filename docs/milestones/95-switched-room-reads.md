# 95. Load rooms across banks

[Roadmap](../roadmaps/v1.16.0.md#95-load-rooms-across-banks) · [Cartridge layout](94-banked-cartridge.md) · [Mapper and boot policy](../hardware-decisions/88-banked-rom.md)

## Runtime

Milestone 94 supplied the directory and whole-record placement. The experimental `sega-64k` target now reads tiles and maps through the existing SMS operations. The checked-in three-room Grimoires project still builds a fixed 32 KiB ROM.

[Startup](../../internal/romkit/rombuild/gocompile/runtime.go) writes 0, 0, 1, 2 to $FFFC–$FFFF from the first KiB, then initializes the slot 2 shadow after clearing RAM. Code, interrupt handlers, collision, audio and the directory remain resident.

[Each reader](../../internal/romkit/rombuild/gocompile/banks.go) saves the old bank on the stack, selects the directory entry's bank and replaces its private argument with $8000 plus the record offset. It restores both mapper and shadow before returning. Tile counts, pattern uploads, staged and immediate map uploads, cell restoration and priority changes all use this path. The caller keeps its original handle.

## Reproduce

From the repository root, use a disposable copy to keep the default project unchanged.

```sh
work=$(mktemp -d)
cp -R romkit/examples/grimoires "$work/game"
python3 - "$work/game/smsengine.json" <<'PY'
import json, pathlib, sys
path = pathlib.Path(sys.argv[1])
project = json.loads(path.read_text())
project["cartridge"] = "sega-64k"
path.write_text(json.dumps(project))
PY
go run ./cmd/smsengine-cli build -o "$work/fixed.sms" romkit/examples/grimoires/smsengine.json
go run ./cmd/smsengine-cli build -o "$work/banked.sms" "$work/game/smsengine.json"
go test -count=1 ./internal/romkit/rombuild/gocompile -run 'SwitchedReaders|NestedSwitch'
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires'
```

Repeat the [milestone 92 detour](92-encounter-playtest.md#repeat-the-checks) with the same route and capture list. Use `--kit "$work/fixed.sms"` and `--banked "$work/banked.sms"` with separate output directories.

| Bytes | Fixed | Banked |
|---|---:|---:|
| Code | 16,474 | 16,643 |
| Resident assets | 15,331 | 3,886 |
| Directory | 0 | 20 |
| Free below header | 947 | 12,203 |
| Static RAM | 815 | 816 |
| Stack budget including NMI | 92 | 92 |

Both builds repeated byte for byte. The [released fixed image](92-encounter-playtest.md#cartridge-and-timing) retained SHA-256 `7cf3020fd5193729b9ed329d2b2a7a3960acbee8f3c0d948c53104e5d9140b4d`. The 65,536-byte image had SHA-256 `f141fcbf1aa02139b008558ab3882a3b8c6baa84c7e5bf37c7ea4aaf14f975b4` and boot checksum $B7EC. The provisional $4C header covers only the fixed region. Workspace Build & Play matched the banked CLI output. Standalone Play showed the village and responded to movement.

## Evidence and limits

- All four game records fit in bank 2 with 4,939 bytes left. Bank 3 had 16,384 bytes free. The [forced switch test](../../internal/romkit/rombuild/gocompile/banks_test.go) fills bank 2 with 511 tiles and places the map in bank 3. Generated instructions ran through the cartridge bus after cold start, scrambled mappings and reset. Tests checked VDP data, SP, early return and nested 2 → 3 → 2 → 3 → 2 reads. Pause entry was simulated by stacking the PC and vectoring to $0066 during a read. The CPU executed the ROM's RETN. This checks the handler only.
- The [game tests](../../internal/romkit/rombuild/grimoires_test.go) exercised collision, damage, progression and repeated crossings on both builds. Each crossing showed the destination by frame four with one blank frame. The [PSG tests](../../internal/romkit/rombuild/tracks_test.go) checked playback through crossings against waiting for the same duration.
- On the ready-VBlank test bus the longest quest update grew from 51,062 to 51,264 of 59,736 NTSC T-states. Excluding full map transfers with display disabled, both builds reached a last VDP data write at 20,381 T-states after a poll. A per-update comparison of 11 traces found the same 38 occurrences past the nominal 15,960-T-state window, counting repeated route segments. Some writes moved 368 T-states later. The regression check caps the worst offset at the fixed baseline. The [earlier timing goal](93-fourth-room-budget.md#replay-baseline-and-timing-targets) of keeping every write within blanking remains unmet in both builds.
- A local SMS Engine replay compared completed frames over the same 3,602 inputs including reset. 19 of 21 captures matched exactly. Frames 100 and 3602 differed by 29 pixels in column 8, rows 11–12. Each build reproduced its own startup image after reset. Both produced 2,650,882 audio samples with nonzero output.
- Genesis Plus GX v1.7.4 20221128 (NTSC-U, BIOS disabled) matched 18 of 21 captures, including reset. Frames 1638, 1942 and 2486 differed by 40, 36 and 84 pixels in animated areas. The latter two matched the preceding fixed frames. Both WAV files contained 2,650,883 stereo frames at 44.1 kHz with different sample data. All four transition sequences matched in each emulator.

Physical hardware, BIOS startup and electrical Pause delivery remain unverified. [Milestone 96](../roadmaps/v1.16.0.md#96-verify-sizes-through-1-mib) covers larger cartridges.
