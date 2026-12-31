# Milestone 88 — Make room on the cartridge

[Roadmap](../roadmaps/v1.15.0.md#88-make-room-on-the-cartridge) · [Implementation plan](../implementation-plans/88-cartridge-layout.md) · [Hardware decision](../hardware-decisions/88-banked-rom.md)

Grimoires still builds a fixed 32 KiB cartridge. The three environment grids now occupy 2,304 bytes together. The [compiler](../../internal/romkit/rombuild/gocompile/api.go) stores the low byte of each cell when every high byte is zero. A wide flag anywhere selects words for the whole image. The [asset loader](../../internal/romkit/rombuild/assets.go) allows for compact storage while bounding input reads. Saved maps and binary exports retain 16-bit cells.

| Build | Code | Assets | Free before header | Static RAM | Stack bound |
|---|---:|---:|---:|---:|---:|
| v1.14.0 | 15,055 | 16,569 | 1,128 | 735 | 92 |
| Milestone 88 | 15,057 | 14,265 | 3,430 | 735 | 92 |

All values are bytes. The net gain is **2,302 bytes**. The [milestone 87 probe](87-encounter-budget.md) used four fewer bytes of code but changed audio timing. A byte read saved 21 T-states by skipping the index doubling and simplifying the load. The [generated reader](../../internal/romkit/rombuild/gocompile/peripherals.go) now adds zero to the result with `LD DE,0` and `ADD HL,DE` to spend exactly those 21 T-states. The blank tile allowance and encounter code from the probe are excluded from this build.

## Verification

From the repository root run

```sh
go test -count=1 -v ./internal/romkit/rombuild ./romkit/examples/grimoires -run '^(TestEnvironment|TestRoomExports|TestGrimoires)'
```

- The [reader and capacity tests](../../internal/romkit/rombuild/environment_test.go) exercise both layouts on the Z80, including flag values 0, 1, 255 and 256, first and last cells, a trap at cell 768 and equal instruction timing. An exact fit succeeds even when raw inputs exceed 32 KiB. A one-byte overflow, a late wide flag that forces word storage and a truncated grid all fail without replacing the previous ROM.
- The [room export tests](../../internal/romkit/rombuild/rooms_test.go) check word exports and reproducibility. The [SMS Engine replay](../../romkit/examples/grimoires/game_test.go) passed both discovery orders, collision edits, crossings, Light and dialogue.
- Two clean CLI builds from `356b0da` with the milestone 88 changes produced identical exports and ROMs. The image has SHA-256 `141df8b8dce253ed9a3265a2eb84375345e3fdacb9f835ed3eba5c1e3a1b1441` and kit checksum `c8f3`.
- Genesis Plus GX v1.7.4 20221128 ran the [milestone 86 route](86-three-room-journey.md#scripted-replay) in NTSC mode with BIOS disabled. Compared with the same run on v1.14.0, all 22 captured frames and the complete 3,100-frame audio recording matched byte for byte, including reset. Both WAV files had SHA-256 `5fb307463768622d37413886c23d0370439a0b5eb6ac18b7b4c1f6ebabd952e5`.
- A disposable comparison using the [ready-VBlank test bus](../../romkit/examples/grimoires/audio_test.go) and the 3,000 pre-reset inputs matched all 29,981 PSG writes and their instruction completion times against v1.14.0.

The full suite (`go test -count=1 ./...`), `go vet ./...` and builds of both commands passed. No console was tested. The [banked target](../concepts/21-rom-banking.md) remains a design for future work.
