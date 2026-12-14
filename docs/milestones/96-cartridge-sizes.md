# 96. Verify sizes through 1 MiB

[Roadmap](../roadmaps/v1.16.0.md#96-verify-sizes-through-1-mib) · [Switched readers](95-switched-room-reads.md) · [Project settings](../rom-development/20-go-rom-contract.md#cartridge-selection)

The CLI and workspace now build all five Sega mapper sizes. The default remains a fixed 32 KiB image. The [boot header](../hardware-decisions/88-banked-rom.md#boot-header-and-integrity) declares 32 KiB in every image. Loaders that trust it may truncate a banked ROM. Check the actual file length and whole-file hash.

## Reproduce the marker test

Use the milestone 96 revision on the v1.16.0 branch (parent `a84bef3`). From the repository root, export the original test images into a fresh temporary directory.

```sh
work=$(mktemp -d)
SMS_BANK_PROBES="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestBankMarkers$'
for kib in 64 128 256 512 1024
do
  python3 .agents/skills/validate-rom/scripts/check.py --banked --expect-kib "$kib" \
    "$work/banks-$kib.sms" --out "$work/gx-$kib" || exit 1
  cmp "$work/gx-$kib/100.ppm" "$work/gx-$kib/200.ppm" || exit 1
done
```

The [test](../../internal/romkit/rombuild/bank_probe_test.go) creates a Go project with 511 patterns and 16 count prefixes per switched bank, filling exactly 16,384 bytes. Generated `TileCount` calls check the directory and first record of every bank in SMS Engine. Adding another record fails without replacing the previous image.

For the exported diagnostic, a separate test-only Z80 program uses the same linked banks. It selects each bank through $FFFF, compares $8000 with the bank number and $BFFF with its bitwise complement, then selects and checks bank 2 again. Green shows the number of switched banks checked. Red shows the first failing bank. The count excludes the two fixed banks and the repeat read.

| KiB | Bytes | Green | Boot sum | Diagnostic SHA-256 |
|---:|---:|---:|---|---|
| 64 | 65,536 | 02 | `80b4` | `b48a775323fc4b10f004997fa8af2b976f98efe0b0f1dbaa5ed7012302353690` |
| 128 | 131,072 | 06 | `a8d2` | `09512818920f211a01b9d7723cffecb7957ff3a03caad6de665728176a769f96` |
| 256 | 262,144 | 14 | `f93e` | `58927f5b6a6cbe42040c5d132de5480fdffc7ef4d93e40a077371a2783ccc48c` |
| 512 | 524,288 | 30 | `9ad6` | `04ba5183901f9eed22747db7ac7622240ce59e7c194ef5d91d21e8480bfeae5d` |
| 1,024 | 1,048,576 | 62 | `e106` | `b546e1eb6752690b3a46d3844afd321150df4b498d76900902a92e17def54ee9` |

Two clean builds per size matched byte for byte. SMS Engine checked every pixel at frame 6 after boot and reset. Genesis Plus GX v1.7.4 20221128 (SMS II, NTSC-U, BIOS disabled) showed the same counts at frames 100 and 200 with `wait:100 reset:100`. Each pair of captures matched exactly. At 1 MiB, separate copies with bit 0 flipped at offsets $7C000, $80000 and $FFFFF showed red 31, 32 and 63 respectively in both emulators. These changes leave the boot sum untouched.

The checker rejected a damaged fixed checksum, a 32 KiB image under `--banked`, a banked image under `--kit` and a 1 MiB file truncated to 64 KiB under `--expect-kib 1024`. Without the expected size, a truncated image can still have a supported length.

## Game and workspace

In disposable copies of the three-room Grimoires project, set each [cartridge value](../rom-development/20-go-rom-contract.md#cartridge-selection) in turn and repeat the [milestone 95 builds](95-switched-room-reads.md#reproduce). Each size built identically twice and passed the independent header and length check. Genesis Plus GX matched the same village image across all sizes before and after reset. The 1 MiB replay of the [3,602-frame detour](92-encounter-playtest.md#repeat-the-checks) matched all 21 captures and the WAV file from the 64 KiB build. The game itself still uses only bank 2 for switched data.

The [workspace test](../../internal/smsengine/gui/editor/workspace_test.go) saved and loaded each target through Build & Play. On Linux under Xvfb with `EGL_PLATFORM=x11`, Build & Play displayed the village and produced the same 1 MiB Grimoires file as the CLI, SHA-256 `83f86e63a78af2bc803435be65e04082e384624269cba98321e88c4a8c27bf59`.

No physical console, BIOS or flash cartridge was tested. A 1 MiB board needs six effective bank-selection bits. Repeat the diagnostic on the intended media before claiming compatibility.
