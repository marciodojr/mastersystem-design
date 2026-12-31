# 168 · Defend Lantern Pier

[Roadmap](../roadmaps/v1.27.0.md#168-prove-one-wave-on-the-master-system) · [Dependency 167](167-red-suns-visuals.md) · [Play the prototype](../../romkit/examples/tidewatch/README.md)

**Complete on the development branch.** The [project](../../romkit/examples/tidewatch/starter) contains original indexed artwork, an editable pier and a Go cartridge. The game owns walking, targeting, damage and retries. The machine clocks the cartridge. The vertical leg extends the bend tower's time in range. The straight pad gives seven shots against eight hit points.

## Replays

Built twice in separate temporary copies on Linux from 3ef96fdf with the local Tidewatch changes. Both 32,768-byte cartridges and the desktop **Build & Play** output matched. SHA-256 was `9f9f56c668e4536946a888eab8cf47045435a76048b07326cb923307a3080bfd`, kit checksum `e746`. The Linux desktop used Xvfb with EGL on X11. Right and three Z presses built at the bend and started combat.

Run the [checkout commands](../../romkit/examples/tidewatch/README.md#check-from-a-checkout) first. The [ROM test](../../internal/romkit/rombuild/tidewatch_test.go) verifies the balance, result lettering, cancellation, held confirm, refund, clean retry and a win after losing. The workspace copy, declaration and ROMKit dependency tests passed.

| Independent route before the final press | Result in both emulators | Coins | Health |
|---|---|---:|---:|
| Right, Right | Light out | 6 | 0 |
| 1, 1 | One leak | 3 | 1 |
| Right, 1, 1 | Win | 4 | 2 |
| Up, Right, 1, 1 | Storm win | 5 | 2 |
| Down, Up, Right, 1, 1 | Storm win without effects | 5 | 2 |

The [validation helper](../../.agents/skills/validate-rom/SKILL.md) used Genesis Plus GX v1.7.4 20221128, core SHA-256 `40791618c03ea3f1fa04d925835b10671c8429c5ff9919ef58401303c57df920`, Master System II, NTSC-U, BIOS and overscan off. Each route starts with 100 idle frames. Hold each listed button for eight frames and release for 12. Finish with `1:8 wait:800 1:8 wait:20 reset:100`. The second press retries.

```sh
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/game.sms" --out "$work/storm" \
  --route 'wait:100 up:8 wait:12 right:8 wait:12 1:8 wait:12 1:8 wait:12 1:8 wait:800 1:8 wait:20 reset:100' \
  --capture 100 400 401 510 511 970 971 1010 1011 1070
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```

After rounding RGB565 output to the four SMS levels per channel, GX frames 140, 180, 400, 510, 520, 540, 580, 620, 900, 930, 970, 990 and 1010 matched SMS Engine one frame later on all five routes. Moving frames can differ at equal numbers, as in [Red Suns](161-course-replay.md). The settled initial screens matched at 100. No physical console test or frame-perfect synchronization claim.

## Peak storm load

| Resource | Used | Remaining |
|---|---:|---:|
| Fixed payload before the 16-byte header | 6,013 bytes code and 11,397 assets | 15,342 bytes |
| Static RAM | 408 bytes | 3,688 bytes |
| Checked stack including NMI reserve | 46 bytes | 4,034 bytes below the initial stack pointer |
| Uploaded patterns | 283 | 165 of 448 |
| Visible sprite parts | 8 in slots 0–7, patterns 40–48 | 56 slots |
| Parts on lines 112–119 at the peak | 8 | 0 on those lines |
| Longest measured update | 30,295 T-states | 29,441 of 59,736 |
| Last video data write | 10,986 T-states | 4,974 of the nominal 15,960 blanking interval |

The timing probe supplies one ready vertical blank per update and excludes startup and idle polling. Peak video traffic was 24 data-port bytes per update. Full-screen loading runs with the display blank. In the [crowded frame](../guides/tidewatch/images/storm.png), the test checks every opaque pixel of the four escorts, both halves of the crab, the cursor and the shot. Keep five moving enemies at most, 20 pixels apart, and one moving effect. Reserve a slot before adding a split or defer the spawn. The chilled state reuses each walker's slot. Towers, pads and counters stay in the background.

Frame-by-frame comparisons of all five health counters, coins and beacon health produced the same 11 hits and rewards with and without effects. These bounds apply to the fixed route and prototype art. Remeasure after adding routes, larger sprites, audio or simultaneous tower fire.
