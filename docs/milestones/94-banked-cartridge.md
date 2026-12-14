# 94. Build a banked cartridge

[Roadmap](../roadmaps/v1.16.0.md#94-build-a-banked-cartridge) · [Fourth-room budget](93-fourth-room-budget.md) · [Hardware decision](../hardware-decisions/88-banked-rom.md#boot-header-and-integrity)

## What works

Both builders read the optional version 3 manifest field `"cartridge": "sega-64k"`. Omitting it preserves the fixed 32 KiB target. Use the experimental target for layout tests. The compiler currently rejects references to switched tiles or maps because the runtime still expects resident pointers. Grimoires stays on its fixed target until the readers and mapper initialization are ready.

The [linker](../../internal/romkit/rombuild/gocompile/banks.go) keeps code and resident assets below the 16-byte header. In manifest order it places each entire tiles or tilemap record, including prefixes, in the first switched bank with sufficient space. The resident directory has one five-byte entry per switched record in that same order. Each entry holds a bank number, a little-endian 16-bit offset within that bank and a little-endian 16-bit length. Z80 relocations point to directory entries. The file location is bank × 16,384 + offset.

## Synthetic cartridge

Use [Go Fill](../../romkit/examples/gofill/cmd/main.go) as the only source in a temporary version 3 manifest without a workspace name. Set the cartridge field above. Declare two tiles assets named First and Second pointing to the same 14,080-byte file filled with `$AB`. Follow them with a tilemap named Room containing 1,536 zero bytes. The [integration test](../../internal/romkit/rombuild/banked_test.go) creates these inputs and checks the directory, deterministic placement, error handling and SMS Engine frame.

| Region | Contents | Free bytes |
|---|---|---:|
| Fixed | 450 bytes of code and 15 bytes of directory before the header | 32,287 |
| Bank 2 | First at offset 0, Room at 14,082 | 765 |
| Bank 3 | Second at offset 0 | 2,302 |

Two CLI builds and the integration test produced the same 65,536-byte image. SHA-256 was `41e88bca00c96f2c7d06cf2ae01fef96b1ccd64a44ecf3c4467a014928394e62`. Independent checks found `$FF` in the unused regions, `$B8` at file offset `$8000`, `$FF` at `$FFFF` and boot checksum `$FDF0`. A separate sentinel test verifies the header writer leaves both endpoints intact.

The provisional export header at `$7FF0` retains `$4C` at `$7FFF`. The checksum covers only the bytes before the header. A loader that relies on the declared size may truncate the image. Use the whole-file digest to check switched data.

## Verification

Run from the repository root with the temporary project in `$work`.

```sh
go test -count=1 ./internal/romkit/rombuild/... ./internal/smsengine/gui/editor -run 'Test(Bank|WorkspaceBanked|WorkspaceBuildFailure)'
go run ./cmd/smsengine-cli build -o "$work/game.sms" "$work/project.json"
python3 .agents/skills/validate-rom/scripts/check.py --banked "$work/game.sms" --out "$work/gx"
```

SMS Engine rendered all 49,152 green pixels. Genesis Plus GX v1.7.4 20221128 (NTSC-U, BIOS disabled) rendered the same solid green at frames 100 and 200 across reset, with silent audio. The workspace test saved the target and loaded a 65,536-byte image through Build & Play. Neither replay exercised mapper writes. Physical console and BIOS compatibility remain unverified.

Exact fits passed for the fixed region including the directory and for both switched banks. Tests rejected one extra byte, a record exceeding a bank with its prefix, exhausted banks, unsupported targets and unsupported switched reads. Failed project builds preserved the previous ROM. The default Grimoires build still matched the [released hash](92-encounter-playtest.md).
