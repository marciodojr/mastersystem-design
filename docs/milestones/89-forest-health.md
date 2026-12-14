# Milestone 89 — Show health and recover from danger

[Roadmap](../roadmaps/v1.15.0.md#89-show-health-and-recover-from-danger) · [Try the detour](../../romkit/examples/grimoires/README.md#avoid-the-thorns) · [Cartridge baseline](88-cartridge-layout.md)

The [game](../../romkit/examples/grimoires/cmd/main.go) shows three hearts inside a 40 × 16 pixel panel at the top left of the village, forest and ruins. The base tiles extend the dark navy fill under both ends of the frame and retain the original trees or stonework at the corners. Color index zero in the gold scenery layer lets those pixels show through. The game updates the two halves of each heart in columns 1–3 of rows 0–1. The panel covers solid trees or wall tiles, clear of the road, torches and dialogue. Drawing them while the room is staged avoids delaying the first visible scanline. A hit redraws the hearts on the next VBlank.

The [editable map](../../romkit/examples/grimoires/smsengine.json) marks (6, 18) and (7, 18) with Hazard and leaves both walkable. The game checks the flag after a step finishes and while the traveler stands still. Entering costs one heart, plays a 14-update falling cue and starts 48 updates of blinking and protection. Moving between spikes or returning during protection does not restart the timer. If the traveler is still on thorns when it expires, the next hit starts a fresh interval. The last hit restores all three hearts at (0, 16) and waits for release of the movement key.

## Controller and audio checks

Run `go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires'`. The [controller replay](../../internal/romkit/rombuild/grimoires_test.go) checks the whole screen after crossings and movement, the blink, early re-entry, adjacent thorns, held Down through defeat and health across room changes and reset. One defeat comes between receiving the book and learning Light. Another follows the gate inscription and tablet. The route then checks the keeper's answer and passes through the cleared roots again.

The [PSG trace](../../internal/romkit/rombuild/tracks_test.go) holds Down for 16 updates and then releases it on the thorns. Three damage cues replace the harmony channel exactly 48 updates apart. The other channels continue unchanged. The longest measured update on the crossing and detour traces was 47,978 of 59,736 NTSC T-states.

## Independent replay

From the repository root with [Genesis Plus GX installed](../contributor-setup.md#install-genesis-plus-gx-for-rom-validation), run

```sh
work=$(mktemp -d)
go run ./cmd/smsengine-cli build -o "$work/game.sms" romkit/examples/grimoires/smsengine.json
route='wait:100 up:32 wait:6 right:128 wait:6 right:24 wait:28 right:48 wait:6 down:16 wait:270
left:24 wait:28 reset:100'
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/game.sms" \
  --out "$work/thorns" --route "$route" \
  --capture 100 324 378 394 395 396 397 410 442 443 444 445 458 490 491 492 493 510 658 716 816
```

Genesis Plus GX v1.7.4 20221128 ran 816 frames in NTSC mode with BIOS disabled. With the D-pad released, the display went from three hearts to two at frame 395 and to one at 443. At frame 491 the traveler returned to the western landing with three hearts and stayed safe through frame 658. Frame 716 showed the village. Reset frame 816 matched frame 100.

On the [3,100-frame quest](86-three-room-journey.md#scripted-replay), all 22 captures matched the previous build at `d7d7437`.

To check health across rooms, replace the first forest `right:112` on that route with `right:48 down:16 up:16 wait:66 right:64`. The 3,198-frame replay showed two hearts in the forest at frame 918, during the tablet dialogue at 1638 and during the keeper’s answer at 2582. Reset restored three hearts at 3193.

For a defeat after reading the tablet, insert `right:48 wait:6 down:16 wait:270` between `left:224 wait:6` and `left:24` on the return trip. In this 3,440-frame replay, frame 2547 showed the traveler back at the forest entrance with full hearts and the roots open. The keeper remembered the tablet at frame 2824, Light revealed the inscription at 3056 and the keeper explained the erased name at 3302. Physical hardware and first-time player reactions remain untested.

## Cartridge

Two clean builds from `d7d7437` with repeat thorn damage produced identical exports and 32 KiB ROMs. SHA-256 was `c50d47a7eb49bba17f8810824a1d39c6f1b7cca2d42c75c1788ea383fd7665e4` and the kit checksum was `494f`. Code uses 15,976 bytes and assets use 15,086 bytes, leaving **1,690 bytes** before the header. Static RAM uses 741 bytes, the stack bound is 92 bytes and 206 of 448 background patterns are in use.
