# Milestone 89 — Show health and recover from danger

[Roadmap](../roadmaps/v1.15.0.md#89-show-health-and-recover-from-danger) · [Try the detour](../../romkit/examples/grimoires/README.md#avoid-the-thorns) · [Cartridge baseline](88-cartridge-layout.md)

The [game](../../romkit/examples/grimoires/cmd/main.go) draws three hearts in the forest at columns 1–3 of row 1. They sit above solid trees, away from the road and dialogue. Drawing them while the room is staged avoids delaying the first visible scanline. A hit redraws the hearts on the next VBlank.

The [editable map](../../romkit/examples/grimoires/smsengine.json) marks (6, 18) and (7, 18) with Hazard and leaves both walkable. Damage checks the flag when a step finishes. Entering costs one heart, plays a 14-update falling cue and starts 48 updates of blinking and protection. Entering during protection counts as contact, so waiting there cannot trigger damage. The last hit restores all three hearts at (0, 16) and waits for release of the movement key.

## Controller and audio checks

Run `go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires'`. The [controller replay](../../internal/romkit/rombuild/grimoires_test.go) checks the whole screen after crossings and movement, the blink, early re-entry, adjacent thorns, held Down through defeat and health across room changes and reset. One defeat comes between receiving the book and learning Light. Another follows the gate inscription and tablet. The route then checks the keeper's answer and passes through the cleared roots again.

The [PSG trace](../../internal/romkit/rombuild/tracks_test.go) holds Down for 96 updates. Only the harmony channel changes for the single damage cue. The longest measured update on the crossing and detour traces was 43,962 of 59,736 NTSC T-states.

## Independent replay

From the repository root with [Genesis Plus GX installed](../contributor-setup.md#install-genesis-plus-gx-for-rom-validation), run

```sh
work=$(mktemp -d)
go run ./cmd/smsengine-cli build -o "$work/game.sms" romkit/examples/grimoires/smsengine.json
route='wait:100 up:32 wait:6 right:128 wait:6 right:24 wait:28 right:48 wait:6 down:16 wait:6
up:8 down:8 wait:60 right:8 wait:6 up:8 wait:6 down:8 wait:60 up:8 wait:6 down:72 wait:6
left:24 wait:28 reset:100'
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/game.sms" \
  --out "$work/thorns" --route "$route" \
  --capture 100 324 378 396 398 400 416 476 490 572 658 716 816
```

Genesis Plus GX v1.7.4 20221128 ran 816 frames in NTSC mode with BIOS disabled. The forest showed three hearts at frame 324, two after the quick return at 476, one at 572 and three at the western landing at 658. Frame 716 showed the village. Reset frame 816 matched frame 100.

On the [3,100-frame quest](86-three-room-journey.md#scripted-replay), 18 of 22 captures matched milestone 88 exactly. Only the three heart cells and two thorn cells changed at frames 785, 1153, 1905 and 2207. For a defeat after reading the tablet, insert the detour above from `right:48` through the `wait:6` following `down:72` between `left:224 wait:6` and `left:24` on the return trip. In this 3,440-frame replay, frame 2547 showed the traveler back at the forest entrance with full hearts and the roots open. The keeper remembered the tablet at frame 2824, Light revealed the inscription at 3056 and the keeper explained the erased name at 3302. Physical hardware and first-time player reactions remain untested.

## Cartridge

Two clean builds from `3755cc3` with the milestone 89 changes produced identical exports and 32 KiB ROMs. SHA-256 was `1dc9c6889dfad9eb01a3cb791dbd5c7182aacd97a1fd1ad17f5f7fcdaa5004b2` and the kit checksum was `1873`. Code uses 16,124 bytes and assets use 14,414 bytes, leaving **2,214 bytes** before the header. Static RAM uses 743 bytes, the stack bound is 92 bytes and 185 of 448 background patterns are in use.
