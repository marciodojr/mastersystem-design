# Milestone 90 — Collect a healing fruit

[Roadmap](../roadmaps/v1.15.0.md#90-collect-a-healing-fruit) · [Health and thorns](89-forest-health.md) · [Player route](../../romkit/examples/grimoires/README.md#collect-the-healing-fruit)

The [forest map](../../romkit/examples/grimoires/smsengine.json) places a red fruit at (11, 5) in the northwest clearing. From (9, 16) on the road, walk eleven steps north through the trees and two east. This path is open before the traveler learns Light. The [game](../../romkit/examples/grimoires/cmd/main.go) checks health when the traveler finishes a step onto the fruit. At full health the fruit stays available. Otherwise the traveler gains one heart. The next health redraw replaces the fruit with grass. The same redraw runs when the forest loads again.

A separate flag remembers collection until restart. Respawn refills the hearts and leaves the flag alone. The village page, book and Light use their existing quest state.

## Controller and sound

Run `go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires'`. The [controller test](../../internal/romkit/rombuild/grimoires_test.go) walks over the fruit at full health, takes two hits, follows the path north to collect it and revisits with one heart still empty. It checks the map and hearts after crossing to the village and back, losing the last heart and restarting. The traveler can still obtain the book, collect the page and learn Light after taking the fruit.

The [PSG trace](../../internal/romkit/rombuild/tracks_test.go) compares the score against a route with no pickups. One 15-update rising cue replaces the harmony at the end of the pickup step. Full health and repeat visits leave the score unchanged. The longest measured update across the crossing and detour traces took 48,128 of 59,736 NTSC T-states.

## Independent replay

With [Genesis Plus GX installed](../contributor-setup.md#install-genesis-plus-gx-for-rom-validation), run from the repository root

```sh
work=$(mktemp -d)
go run ./cmd/smsengine-cli build -o "$work/game.sms" romkit/examples/grimoires/smsengine.json
start='up:32 wait:6 right:128 wait:6 right:24 wait:28'
route="wait:100 $start right:72 wait:6 up:88 wait:6 right:16 wait:6 left:16 wait:6 down:88 wait:6
left:24 wait:6 down:16 wait:130 right:24 wait:6 up:104 wait:6 right:16 wait:6 left:16 wait:6
right:16 wait:6 left:16 wait:6 down:88 wait:6 left:72 wait:6 left:24 wait:28
right:24 wait:28 right:48 wait:6 down:16 wait:270 reset:100 $start"
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/game.sms" \
  --out "$work/fruit" --route "$route" \
  --capture 324 540 810 950 972 1038 1262 1314 1654 1978
```

Genesis Plus GX v1.7.4 20221128 ran in NTSC mode with BIOS disabled.

| Frames | Observation |
|---|---|
| 324, 540 | Three full hearts and a visible fruit before and after the safe approach. |
| 810, 950 | One heart on the spikes and still one after reaching the clearing. |
| 972, 1038 | Two hearts on pickup. Bare grass and two hearts after a second visit. |
| 1262, 1314 | Two hearts in the village and back in the forest. The fruit stayed gone. |
| 1654 | Three hearts at the western landing after defeat. The fruit stayed gone. |
| 1978 | The fruit returned on the first forest visit after reset. |

Across the 22 captures of the [three-room quest](86-three-room-journey.md), only tile (11, 5) differed from the milestone 89 replay, at frames 785, 1153, 1905 and 2207. Physical hardware and first-time player reactions remain untested.

## Cartridge

Two clean builds from `4d1a575` with the fruit moved north produced identical exports and 32 KiB images. SHA-256 was `1e17d19b95d511f776e7dac705627f48b9e01a4c1d2191e594a2299285628e35` and the kit checksum was `6182`. Code uses 16,264 bytes and assets use 15,171 bytes, leaving **1,317 bytes** before the header. Static RAM uses 743 bytes, the stack bound is 92 bytes and 207 of 448 background patterns are in use.
