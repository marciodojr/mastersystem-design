# 97. Discover the hidden chamber

[Roadmap](../roadmaps/v1.16.0.md#97-discover-the-hidden-chamber) · [Cartridge sizes](96-cartridge-sizes.md) · [Play the detour](../../romkit/examples/grimoires/README.md#find-the-hidden-chamber)

> [Milestone 98](98-return-journey.md) added a tablet prerequisite. The route below describes the original build.

## A fourth room

[Grimoires](../../romkit/examples/grimoires/smsengine.json) now uses `sega-64k`, the smallest verified banked target. In the western ruins, the carved star between the torches responds to Light at (7, 5), one cell either side or one cell south. The wall changes as the star blooms. Press Up at (7, 5) to enter the chamber. Release Up at the foot of the aisle. Down at (15, 20) returns to the same carving.

The mural shows the keeper leading a child away from Velis. The chamber has no patrols or dialogue. The [game](../../romkit/examples/grimoires/cmd/main.go) keeps the ruins ambience playing. Each cast can reveal one landmark. Opening this passage leaves both distant moths moving. The doorway stays open after a lost life. Restart seals it again.

## Replay the detour

Use the milestone 97 revision on v1.16.0 (parent `afb5085`). From the repository root, build in a disposable copy.

```sh
work=$(mktemp -d)
cp -R romkit/examples/grimoires/cmd romkit/examples/grimoires/smsengine.json "$work/"
go run ./cmd/smsengine-cli build -o "$work/game.sms" "$work/smsengine.json"
route='wait:100 up:32 wait:6 left:8 wait:6 up:40 wait:6 right:16 wait:6 up:8 wait:6 1:8
wait:28 1:8 wait:28 1:8 wait:28 left:16 wait:6 down:24 wait:6 left:48 wait:6 up:8
wait:6 1:8 wait:28 1:8 wait:28 1:8 wait:28 down:16 wait:6 right:152 wait:6 up:16
wait:6 2:8 wait:28 1:8 wait:28 down:16 wait:6 right:32 wait:6 right:24 wait:28
right:112 wait:6 2:8 wait:28 right:136 wait:6 up:16 wait:6 up:24 wait:28 right:56
wait:6 up:96 wait:6 2:8 wait:28 up:24 wait:28 up:32 wait:8 down:32 wait:8 down:24
wait:28 up:24 wait:28 up:32 wait:8 reset:100'
python3 .agents/skills/validate-rom/scripts/check.py --banked --expect-kib 64 "$work/game.sms" \
  --out "$work/chamber" --route "$route" \
  --capture 1326 1490 1526 1578 1618 1658 1710 1762 1802 1902
```

Genesis Plus GX v1.7.4 20221128 (SMS II, NTSC-U, BIOS disabled) reached the closed carving at 1490 and the glowing entrance at 1526. The mural appeared at 1578. The traveler reached row 16 at 1618, returned to the lit doorway at 1710 and entered again at 1762. Reset returned to the village at 1902.

Run `go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires'`. The [controller replay](../../internal/romkit/rombuild/grimoires_test.go) compared full frames with the editable maps, including HUD, animated patrols and revealed cells. The first detour carried two hearts, two lives and a collected fruit. The second followed another lost life and reading the tablet. Both passages took one blank frame and showed the destination by frame four. After defeat and Z restart, the tablet-first journey skipped the chamber and saw the sealed wall. Both clue orders reached the expected keeper dialogue.

### Map edit check

Run `go test -count=1 ./internal/smsengine/gui/editor -run '^TestChamberObstacleBuildAndPlay$'` in a graphical session. The [workspace test](../../internal/smsengine/gui/editor/map_rooms_test.go) copied the pillar cap at (8, 14) to (15, 18) in **Map → Room → chamber**, marked the cell solid, saved, reopened and launched Build & Play.

For the movement check, a disposable Go test overlay retained the machine passed to playback and drove it with the inputs above under Xvfb on Linux with `EGL_PLATFORM=x11`. The pillar appeared at 1578 and 1762. Moving north stopped at row 19 on both visits (1618 and 1802). The edited ROM had SHA-256 `0b0c9b94787afb7e16bf25e8d1e871736de7bac6e5432c0bf31b8a2a5aeba9ca`. Genesis Plus GX matched all four chamber frames after reducing each RGB channel to its two SMS color bits. The checked-in aisle remains open.

## Build evidence

Two builds matched at 65,536 bytes with boot checksum $BB22 and SHA-256 `810e0a73b3bd91237435082b2d2f20f921955ffb4fd3f0784bafc589818add89`. Code uses 17,566 bytes, resident assets 4,660 and the directory 25, leaving 10,501 bytes below the header. Bank 2 has 58 bytes free and bank 3 has 16,384. Static RAM uses 816 bytes and the stack bound is 94. The 307 editable patterns and nine composites leave 132 of 448 background slots free.

The existing quest timing trace peaked at 51,581 of 59,736 NTSC T-states. Its latest non-transfer VDP data write was at 20,339 T-states, still beyond nominal blanking as in [milestone 95](95-switched-room-reads.md). The [return playtest](../roadmaps/v1.16.0.md#98-playtest-the-return-journey) covers the full route matrix, timing and first-time player observations. BIOS and physical console behavior remain unverified.
