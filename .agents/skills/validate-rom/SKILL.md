---
name: validate-rom
description: Check Master System ROMs after game, asset, manifest, cartridge, compiler or playback changes. Compare SMS Engine behavior with a Genesis Plus GX replay.
---

## Check the image

Follow [ROM provenance](../../../testdata/roms/README.md). Keep originals, ROMs and replay artifacts out of Git. Build in a disposable project copy if regenerating exports could overwrite edits.

From the repository root, substitute the affected manifest and test. This example checks reproducibility, the kit header and checksum, and the project emulator.

```sh
work=$(mktemp -d)
check=.agents/skills/validate-rom/scripts/check.py
manifest=romkit/examples/gofill/smsengine.json
go run ./cmd/smsengine-cli rom build -o "$work/first.sms" "$manifest" &&
go run ./cmd/smsengine-cli rom build -o "$work/game.sms" "$manifest" &&
cmp "$work/first.sms" "$work/game.sms" &&
python3 "$check" --kit "$work/game.sms"
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGoFillROM$'
```

- For an existing raw ROM, use `python3 "$check" "$rom"` to check size and SHA-256. Compare against the approved digest. For patches, check the intended byte ranges, mapper and applicable checksum. Use `--kit` only for the fixed 32 KiB kit format. For banked builds use `--banked --expect-kib 1024` with the selected KiB count (64, 128, 256, 512 or 1024). Compare full hashes and [check bank markers](../../../docs/milestones/96-cartridge-sizes.md#reproduce-the-marker-test) for mapper changes.
- Follow the [contributor checks](../../../CONTRIBUTING.md#roms-and-licenses) for compiler and asset changes. Verify generated declarations and library snapshots where relevant. Measure free bytes with the linker.
- Confirm the intended tests ran and compare image hashes. For [desktop checks](../verify-frontend/SKILL.md), run `go run ./cmd/smsengine rom play "$work/game.sms"`. For editor changes, save, reopen and compare Build & Play with the CLI build.

## Independent replay

Add `--out` with a new directory to capture startup and reset. The [helper](scripts/check.py) finds the [Ubuntu package](../../../docs/contributor-setup.md#install-genesis-plus-gx-for-rom-validation) automatically. On other little-endian Linux installations, pass `--core /path/to/genesis_plus_gx_libretro.so` for a trusted local core.

```sh
python3 "$check" --kit "$work/game.sms" --out "$work/gx"
```

Inspect `100.ppm`, `200.ppm`, `audio.wav` and `report.json`. Go Fill should show solid green 256 × 192 frames before and after reset, with silence. Check the reported core options and NTSC region. Capture success alone says nothing about gameplay.

For Grimoires, build its manifest and run `go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires'`. Replay the [forest crossing](../../../docs/milestones/78-forest-crossing.md) with the same ROM.

```sh
python3 "$check" --banked --expect-kib 64 "$work/game.sms" --out "$work/cross" \
  --route 'wait:100 up:32 wait:6 right:128 wait:6 right:24 wait:28 left:24 wait:28 reset:100' \
  --capture 100 272 273 274 275 276 324 376 476
```

Each step holds a direction, `1` (Z) or `2` (X) for the given frames. `wait` releases input. `reset:N` resets once then waits N frames. Captures start at 1 and continue across resets. Check the transfer, held landing, return and reset. Adapt the route to exercise the change and one unaffected behavior.

## Report evidence

Record revision, local edits, image size and hash, commands, settings, inputs, frames and observed results. [Distinguish](../../../docs/concepts/20-independent-rom-validation.md) automated, desktop, independent and physical hardware evidence. If a core or display is unavailable, run the remaining checks and state the gap. For discrepancies, align settings and inputs, compare the first differing frame or sound event against a known baseline and add a focused regression test where appropriate.
