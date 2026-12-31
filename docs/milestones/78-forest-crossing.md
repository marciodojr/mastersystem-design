# Milestone 78 — Walk into the forest and back

[Roadmap](../roadmaps/v1.13.0.md#78-walk-into-the-forest-and-back) · [Design](../games/grimoires/game-design.md#the-forest) · [Player route](../../romkit/examples/grimoires/README.md#walk-to-the-forest)

The [game](../../romkit/examples/grimoires/cmd/main.go) joins the east village road at (31, 16) to the forest at (0, 16). Each crossing checks the destination’s Solid flag before leaving. The traveler waits at the landing until the player releases the crossing direction. Quest flags and the gate’s changed patterns stay in memory. The forest uses its own collision grid and disables village interactions, page, fountain animation and water sound.

## Transfer and score

An initial replay in Genesis Plus GX showed the forest appearing partway down a frame. The [staged map transfer](../rom-development/20-go-rom-contract.md#sms-operations-and-assets) starts at vertical blank and keeps the display disabled for one frame. During the following vertical blank the game updates the sprites, restores the current fountain frame if returning, and enables the display. Existing callers of `UploadTilemap` retain their original transfer behavior.

The [PSG test](../../romkit/examples/grimoires/audio_test.go) compared the writes at each update with a control run that stopped at the village exit. The traveler crossed, walked over the forest coordinates corresponding to the fountain and returned. All writes matched. The longest measured update on this route took 38,938 T-states against the 59,736 T-state NTSC frame budget. This measurement covers the scripted route.

## Reproduce the checks

From the repository root, run the two tests and build a local cartridge.

```sh
go test -count=1 -v ./internal/romkit/rombuild ./romkit/examples/grimoires -run '^Test(GrimoiresBanked|TwoRoomTransition)$'
mkdir -p romkit/build
go run ./cmd/smsengine-cli build -o romkit/build/grimoires.sms romkit/examples/grimoires/smsengine.json
```

- The [playable replay](../../romkit/examples/grimoires/game_test.go) compares the complete first destination frame and the frame after holding the direction for 24 more frames. It checks both directions before the ceremony, with the book, with Light and after the reveal. It checks forest collision, the empty pedestal coordinates, casting away from the gate, the changed keeper dialogue and reset from the forest. The first complete destination appeared on the fourth sampled frame of the press in SMS Engine.
- The [separate test cartridge](../../internal/romkit/rombuild/room_transition_test.go) still checks its synthetic wall. The asset cost comparison uses the same small fill program for both links because the playable game now requires both rooms. The extra grids, palette marker and spawn record cost 3,079 bytes.
- Two clean builds matched. The 32 KiB cartridge uses 11,953 bytes of code, 11,739 bytes of assets and a 16-byte header, leaving **9,060 bytes**. The CLI and workspace produced SHA-256 `07d8bba019b5758b579baa310e6e2bf85298d9a70edf94f223f026c7f3a80c0b` with game source blob `63aad5b61e13209abe93ec1ee02904e1cea75b3934de6a9bd4f80105a77ac06e`.

## Desktop and independent replay

On MARCIO-DIAS, a temporary controller replay in the workspace ran Build & Play on a disposable copy under Xvfb with `EGL_PLATFORM=x11`. Genesis Plus GX ran the same ROM through libretro. Both visited the forest before the ceremony, with the book and after revealing Velis. Captures showed the page before collection, its absence afterwards, the surviving inscription and the keeper’s admission. Restarting from the forest restored the village spawn, page and original arch.

For the independent replay, wait 100 frames. Each direction lasts eight frames per cell followed by six neutral frames. A crossing holds the indicated direction for 24 frames and releases for 28. Each Z or X lasts eight frames followed by 28 neutral frames.

| Stage | Inputs |
|---|---|
| First visit | Up 4, Right 16, cross right, Up 4, Down 2, Right 8, Up 2, Z, Down 2, Left 8, cross left |
| Ceremony | Left 17, Up 6, Right 2, Up 1, Z three times, Left 2, Down 6, Right 17, cross right, cross left |
| Page and gate | Left 17, Up 2, Left 6, Up 1, Z three times, Down 2, Right 19, Up 2, X, Z |
| Return to the keeper | Down 2, Right 4, cross right, Right 15, Left 15, cross left, Left 4, Up 5, Left 11, Up 2, Z twice |
| Reset | Down 1, Right 11, Down 5, Right 4, cross right, reset |

Genesis Plus GX showed one solid-color frame at each of seven transfers. Captured audio remained active across the cuts. The workspace replay used scripted input. Listening tests, a first-time player and a physical cartridge remain unverified.
