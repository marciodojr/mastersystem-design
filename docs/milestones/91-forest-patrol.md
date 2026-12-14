# Milestone 91 — Evade or stun a patrol

[Roadmap](../roadmaps/v1.15.0.md#91-evade-or-stun-a-patrol) · [Healing fruit](90-healing-fruit.md) · [Player route](../../romkit/examples/grimoires/README.md#pass-the-moth)

## Forest and dungeon routes

The [game](../../romkit/examples/grimoires/cmd/main.go) starts each patrol at its western turn on room entry. The moths fly one pixel every two updates. The [controller test](../../internal/romkit/rombuild/grimoires_test.go) checks each span against the editable map's solid cells and the screen edge. If a map edit changes a lane, update the bounds in the game too.

| Room | Row | Walkable columns | One way |
|---|---|---|---|
| Forest | 8 | 16–31 | 240 updates |
| Ruins | 12 and 14 | 18–29 | 176 updates |

The [dungeon pair](../../romkit/examples/grimoires/README.md#pass-the-dungeon-patrols) shares a horizontal position and stun timer. Light within three cells of either moth stops both for 120 updates. The warning lasts the final 32 updates. The patrols pause during tablet dialogue. A defeat returns the traveler to (0, 16) in the current room with full health and the bridge intact.

Run `go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires'` to check both turns, contact, room changes, timed crossings, Light, dialogue and respawn. The longest measured quest update used 51,961 of 59,736 NTSC T-states. The second moth uses sprite slot 4 and Light uses slots 5–7. The two lanes are 16 pixels apart, so the moths never share a scanline.

### Independent replay of the expanded patrols

With [Genesis Plus GX installed](../contributor-setup.md#install-genesis-plus-gx-for-rom-validation), run from the repository root

```sh
work=$(mktemp -d)
go run ./cmd/smsengine-cli build -o "$work/game.sms" romkit/examples/grimoires/smsengine.json
check=.agents/skills/validate-rom/scripts/check.py
start='wait:100 up:32 wait:6 left:8 wait:6 up:40 wait:6 right:16 wait:6 up:8 wait:6 1:8 wait:28 1:8
wait:28 1:8 wait:28 left:16 wait:6 down:24 wait:6 left:48 wait:6 up:8 wait:6 1:8 wait:28 1:8
wait:28 1:8 wait:28 down:16 wait:6 right:184 wait:6 right:24 wait:28 right:112 wait:6 2:8
wait:28 right:136 wait:6 up:16 wait:6 up:24 wait:28 right:104 wait:6 2:8 wait:28 right:88'
python3 "$check" --kit "$work/game.sms" --out "$work/contact" \
  --route "$start wait:6 up:16 wait:740" \
  --capture 785 1025 1155 1331 1462 1600 1790 2050 2200
python3 "$check" --kit "$work/game.sms" --out "$work/stun" \
  --route "$start wait:165 2:8 wait:24 up:48 wait:6 1:8 wait:28 1:8 wait:28" \
  --capture 1603 1635 1689 1725 1761
```

Genesis Plus GX v1.7.4 20221128 ran in NTSC mode with BIOS disabled. Frames 785 and 1025 showed the forest endpoints. Frames 1155 and 1331 showed the dungeon endpoints. Standing in the lower lane left two hearts at 1600 and one at 1790. Frame 2050 showed three hearts at the west entrance with the bridge open. On the second route both moths showed stars at 1635 and the traveler read the tablet with full health at 1725.

Two clean builds from `2faf1b9` with the expanded patrols produced identical exports and 32 KiB images. SHA-256 was `9eb4803220b8099763af33b1309fcbc3861c3c61f230698f41f284a52a80eee1` and the kit checksum was `e600`. Code uses 17,391 bytes and assets use 15,267 bytes, leaving **94 bytes** before the header. Static RAM uses 759 bytes and the stack bound is 94 bytes. Physical hardware and first-time player reactions remain untested.

## Original patrol at `2faf1b9`

The following measurements and inputs apply to the original short patrol.

The [forest moth](../../romkit/examples/grimoires/cmd/main.go) flies along row 8 between columns 18 and 22. It takes 64 updates to cross the clearing and 64 to return. The road, roots, exits and column 24 approach to the fruit stay clear. Each forest entry starts a new pass from the west. The moth uses the village page's sprite slot while the page is offscreen.

Contact within six pixels of the traveler's feet on both axes uses the same damage, protection and respawn as thorns. A single damage check combines both hazards. Terrain is sampled at the end of a step, while moth contact is checked even during movement. Room transfers and dialogue skip combat updates.

A fresh Light cast within 24 pixels on both axes stops the moth for 120 updates. A star marks the stun. The flying and stunned poses alternate every four updates during the final 32. A held button or a press during the 24-update spell animation cannot renew the stun.

### Automated checks

Run `go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires'`. The [controller replay](../../internal/romkit/rombuild/grimoires_test.go) checks the moth's position and wings from the first visible forest frame, visits the fruit via column 24, and tests Light at four and three rows away. The traveler crosses the stunned moth, returns during the warning and takes a hit on recovery. The route continues through defeat and the tablet quest.

The [audio and timing replay](../../internal/romkit/rombuild/tracks_test.go) checks that thorn damage interrupts Light and compares the remaining sound writes with a run without the spell. A cast on the patrol row peaked at 47,413 T-states across that route. The longest quest trace update took 51,286 of 59,736 NTSC T-states.

### Independent replay

Use [Genesis Plus GX](../contributor-setup.md#install-genesis-plus-gx-for-rom-validation) from the repository root. The shared opening obtains the book and page, then uses Light to clear the roots.

```sh
work=$(mktemp -d)
go run ./cmd/smsengine-cli build -o "$work/game.sms" romkit/examples/grimoires/smsengine.json
check=.agents/skills/validate-rom/scripts/check.py
start='wait:100 up:32 wait:6 left:8 wait:6 up:40 wait:6 right:16 wait:6 up:8 wait:6 1:8 wait:28 1:8
wait:28 1:8 wait:28 left:16 wait:6 down:24 wait:6 left:48 wait:6 up:8 wait:6 1:8 wait:28 1:8
wait:28 1:8 wait:28 down:16 wait:6 right:184 wait:6 right:24 wait:28 right:112 wait:6 2:8'
python3 "$check" --kit "$work/game.sms" --out "$work/safe" \
  --route "$start wait:28 right:104 wait:6 up:88 wait:6 down:88 wait:6" --capture 1192 1286
python3 "$check" --kit "$work/game.sms" --out "$work/stun" \
  --route "$start wait:28 right:72 wait:6 up:40 wait:6 2:36 up:48 wait:6 right:32 wait:6 left:32 wait:6 down:24 wait:220" \
  --capture 1112 1148 1196 1240 1302 1522
python3 "$check" --kit "$work/game.sms" --out "$work/line" \
  --route "$start wait:28 right:72 wait:38 up:64 wait:6 2:40 wait:110" \
  --capture 1168 1172 1176 1180 1184 1272 1276 1280 1284 1288 1292 1312
```

Genesis Plus GX v1.7.4 20221128 ran in NTSC mode with BIOS disabled. The east approach reached the fruit at full health and left it available. The middle approach showed the star at frame 1148 and reached the fruit with three hearts at 1240. Waiting on the flight path cost hearts by frame 1522.

On the third route the traveler, cape, moth and side sparks shared scanlines during the cast. At most five sprites cover one line there, below the eight-sprite limit. The head and body occupy adjacent rows and the central star sits above them. Frames 1272–1288 showed the alternating warning. The moth moved again by 1312.

### Cartridge

Two clean builds of `6663399` with the patrol changes produced identical exports and 32 KiB images. SHA-256 was `2a17ea016b382345db43c7f15508b3267079f67f191e168d3d65f9350e78b3c3` and the kit checksum was `f634`. Code uses 17,299 bytes and assets use 15,267 bytes, leaving **186 bytes** before the header. Static RAM uses 749 bytes, the stack bound is 94 bytes and 210 of 448 background patterns are in use. Physical hardware and first-time player reactions remain untested.
