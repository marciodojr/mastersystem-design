# Milestone 90 — Collect a healing fruit

[Roadmap](../roadmaps/v1.15.0.md#90-collect-a-healing-fruit) · [Health and thorns](89-forest-health.md) · [Player route](../../romkit/examples/grimoires/README.md#collect-the-healing-fruit)

The [forest map](../../romkit/examples/grimoires/smsengine.json) places a red fruit at (24, 5) in the northeast clearing. Learn Light and clear the roots, then follow the road to (24, 16) and walk eleven steps north. The [game](../../romkit/examples/grimoires/cmd/main.go) checks health when the traveler finishes a step onto the fruit. At full health the fruit stays available. Otherwise the traveler gains one heart. The next health redraw replaces the fruit with grass. The same redraw runs when the forest loads again.

A separate flag remembers collection until restart. Respawn refills the hearts and leaves the flag alone. The village page, book and Light use their existing quest state.

## Controller and sound

Run `go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires'`. The [controller test](../../internal/romkit/rombuild/grimoires_test.go) walks over the fruit at full health, takes two hits, follows the path north to collect it and revisits with one heart still empty. It checks the map and hearts after crossing to the village and back, losing the last heart and restarting. After pickup and respawn, the roots stay open and the traveler can still cast Light in the ruins and finish the quest.

The [PSG trace](../../internal/romkit/rombuild/tracks_test.go) compares the score against a route with no pickups. One 15-update rising cue replaces the harmony at the end of the pickup step. Full health and repeat visits leave the score unchanged. The longest measured update on the crossing and thorn traces took 48,128 of 59,736 NTSC T-states.

## Independent replay

With [Genesis Plus GX installed](../contributor-setup.md#install-genesis-plus-gx-for-rom-validation), run from the repository root

```sh
work=$(mktemp -d)
go run ./cmd/smsengine-cli build -o "$work/game.sms" romkit/examples/grimoires/smsengine.json
start='wait:100 up:32 wait:6 left:8 wait:6 up:40 wait:6 right:16 wait:6 up:8 wait:6 1:8 wait:28 1:8
wait:28 1:8 wait:28 left:16 wait:6 down:24 wait:6 left:48 wait:6 up:8 wait:6 1:8 wait:28 1:8
wait:28 1:8 wait:28 down:16 wait:6 right:184 wait:6 right:24 wait:28 right:112 wait:6 2:8'
route="$start wait:28 right:104 wait:6 up:88 wait:6 down:88 wait:6 left:144 wait:6 down:16 wait:130
up:16 wait:6 right:144 wait:6 up:80 wait:6 up:8 wait:6 down:8 wait:6 up:8 wait:6 down:88 wait:6
left:192 wait:6 left:24 wait:28 right:24 wait:28 right:48 wait:6 down:16 wait:270
reset:100 up:32 wait:6 right:128 wait:6 right:24 wait:28"
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/game.sms" \
  --out "$work/fruit" --route "$route" \
  --capture 988 1286 1582 1840 1854 1976 2226 2278 2618 2942
```

Genesis Plus GX v1.7.4 20221128 ran in NTSC mode with BIOS disabled.

| Frames | Observation |
|---|---|
| 988, 1286 | Three full hearts and a visible fruit before and after the safe approach. |
| 1582, 1840 | One heart on the spikes and still one after reaching the clearing. |
| 1854, 1976 | Two hearts on pickup. Bare grass and two hearts after a second visit. |
| 2226, 2278 | Two hearts in the village and back in the forest. The fruit stayed gone. |
| 2618 | Three hearts at the western landing after defeat. The fruit stayed gone. |
| 2942 | The fruit returned on the first forest visit after reset. |

Across the 22 captures of the [three-room quest](86-three-room-journey.md), only tile (24, 5) differed from the milestone 89 replay, at frames 785, 1153, 1905 and 2207. Physical hardware and first-time player reactions remain untested.

## Cartridge

Two clean builds from `744acdb` with the fruit moved to (24, 5) produced identical exports and 32 KiB images. SHA-256 was `47a8b9c50c25c0c485112a0d0b6f1b492bed6776c6d397632d757ebbb93d1877` and the kit checksum was `619c`. Code uses 16,264 bytes and assets use 15,171 bytes, leaving **1,317 bytes** before the header. Static RAM uses 743 bytes, the stack bound is 92 bytes and 207 of 448 background patterns are in use.
