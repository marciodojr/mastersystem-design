# Milestone 88 — Make room on the cartridge

[Roadmap](../roadmaps/v1.15.0.md#88-make-room-on-the-cartridge) · [Hardware decision](../hardware-decisions/88-banked-rom.md) · [Worked example](../concepts/21-rom-banking.md)

## Scope and starting evidence

Milestone 87 measured a 679-byte overflow with eight reserved patterns. The [packed probe](../milestones/87-encounter-budget.md) recovered 2,306 bytes. Deliver the fixed-image work below for v1.15.0. The second section plans a separately enabled banked target for games that outgrow that layout.

At `356b0da`, `go test -count=1 -v ./internal/cartridge ./internal/bus` passed. A disposable test used the existing [bank pattern helper](../../internal/cartridge/cartridge_test.go) for 4, 8, 16, 32 and 64 banks. It marked each bank's last byte with the complement of its number, wrote every bank number to `$FFFF`, checked both ends of slot 2 and the starts of slots 0 and 1, then checked that reset restored bank 2. All sizes passed. This exercises the mapper directly. No banked game was built or run on a console.

## Milestone 88 delivery

1. **Choose the encoding after validation.** Keep manifests, saved maps and exported 16-bit cells intact. Inspect all linked environments together. Use the compact layout only when every high byte is zero. Keep the word reader for any wide value and leave unrelated images unchanged. Preserve the public 16-bit result.
2. **Account for the actual linked size.** Separate bounded input reads in [assets.go](../../internal/romkit/rombuild/assets.go) from final payload accounting. Avoid rejecting a valid packed image based on raw word sizes. Share the encoding choice between [asset emission](../../internal/romkit/rombuild/gocompile/api.go) and [EnvironmentFlags](../../internal/romkit/rombuild/gocompile/peripherals.go). Retain the cell bounds check. Zero-extend compact loads and preserve the original word path.
3. **Test the edges.** Cover first and last cells, out-of-range access, flags 0, 1, 255 and 256, mixed rooms, malformed exports, exact fit and one byte over. Check the header, diagnostics, existing output preservation on failure and the [Grimoires budget test](../../internal/romkit/rombuild/room_transition_test.go). Measure the actual savings against the probe.
4. **Verify play before adding danger.** Run `go test -count=1 ./internal/romkit/rombuild/...` and the [ROM checks](../../.agents/skills/validate-rom/SKILL.md). Compare two clean builds, record hashes and replay the [whole quest](../milestones/86-three-room-journey.md#scripted-replay) in SMS Engine and Genesis Plus GX. Compare transitions, collisions, dialogue, reset, sound commands and write timing. Investigate the probe's differing audio samples with aligned captures. Record results and any remaining differences in the roadmap.

## Future banked target through 1 MiB

Start with a synthetic 64 KiB project. Demonstrate switching with real Z80 instructions before scaling the same path to 1 MiB. Keep the fixed target available throughout.

### 1. Project and linker

- Add explicit target selection shared by the CLI and workspace. Existing manifests retain fixed output. Reject unsupported sizes and incompatible options early. Bound raw reads independently of final placement.
- Replace the single flat address model in the [compiler](../../internal/romkit/rombuild/gocompile/compiler.go) and [emitter](../../internal/romkit/rombuild/gocompile/emitter.go) for the new target. Use host integers for file offsets and checked 16-bit CPU addresses for relocations. Keep vectors, code, directory and long-lived assets resident. Fail fixed-region overflow even if switched space remains.
- Place eligible immutable records in manifest order in the first bank with sufficient room, including record prefixes. Encode bank, offset and length in the resident directory. Reject records over 16 KiB, invalid handles, cross-bank references and exhausted capacity with the asset name and required bytes. Report fixed usage, directory cost, per-bank gaps and RAM/stack costs separately.
- Extend the [image writer](../../internal/romkit/rombuild/cartridge.go) using the [proposed boot policy](../hardware-decisions/88-banked-rom.md#boot-header-and-integrity). Limit header writes to exactly 16 bytes. Test sentinels at `$8000` and the final file byte. Extend the [independent checker](../../.agents/skills/validate-rom/scripts/check.py) with an explicit banked profile. Its current `--kit` check accepts only 32 KiB.

### 2. Runtime and asset access

- Initialize mapping in the fixed prefix in [startup](../../internal/romkit/rombuild/gocompile/runtime.go). Inspect emitted instructions and verify initialization precedes any jump outside the prefix. Test entry with scrambled slot selections, cold boot, reset and pause NMI.
- Start with tile uploads and room maps. Resolve each asset ID, select slot 2, transfer and restore as specified in the [runtime contract](../hardware-decisions/88-banked-rom.md#proposed-runtime-contract). Audit every other reader before moving its data. Keep PSG streams resident while the audio driver retains pointers. Charge switching and copying to emulated time and measure video writes, frame duration and music continuity during room changes.
- Exercise nested access, early returns and repeated switches. Check that selecting art cannot redirect execution, corrupt the stack or change a collision lookup. Keep all mapper operations in generated code through the normal machine bus.

### 3. Acceptance evidence

| Test | Required observation |
|---|---|
| Build 64, 128, 256, 512 and 1,024 KiB twice each | Exact sizes, identical hashes, deterministic directory and padding, independently verified header and checksum. Reject excess data without overwriting the previous build. |
| Read every bank in a generated test game | Check distinct first and last bytes, fixed vectors and return to bank 2. Display a pass count and failing bank. At 1 MiB distinguish banks 31, 32 and 63 and read offset `$FFFFF`. |
| Replay the same images in SMS Engine and Genesis Plus GX | Match bank markers, playable input, room changes, audio and reset. Record hashes, emulator versions, region, BIOS settings and frames. Repeat the fixed-image suite. |
| Boot on an export NTSC SMS II | Record console, BIOS, cartridge or flash firmware and mapper capability. Cold boot through the BIOS, reach the last bank, return, reset and repeat. Document any BIOS bypass or truncation. Limit claims to tested configurations. |

Before exposing the target to users, update the [Go ROM contract](../rom-development/20-go-rom-contract.md), contributor checks and user manual with verified options and limits. Keep binaries and captures outside Git.
