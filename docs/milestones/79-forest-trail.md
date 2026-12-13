# Milestone 79 — Follow a trail with Light

[Roadmap](../roadmaps/v1.13.0.md#79-follow-a-trail-with-light) · [Game design](../games/grimoires/game-design.md#the-forest) · [Player route](../../romkit/examples/grimoires/README.md#open-the-forest-trail)

The [forest map](../../romkit/examples/grimoires/smsengine.json) has a continuous Solid barrier at columns 12 and 13. The western entrance remains accessible. A faded star marks the roots across row 16. An early visitor can walk back to the village for the page.

The [game](../../romkit/examples/grimoires/cmd/main.go) checks the traveler’s feet when a fresh cast begins. The marker responds from columns 10–11, rows 15–17. On the ninth frame of the spell the star lights up and two road tiles replace the roots. The collision check then admits movement through exactly those two cells. The marker and the rest of the tree line remain solid. The state lasts until reset and is independent of the gate inscription.

## Cartridge replay

Run the [controller and pixel checks](../../internal/romkit/rombuild/grimoires_test.go) from the repository root.

```sh
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoiresVillage$'
```

- Before learning Light, hold Right into the barrier and try Button 2. The traveler stops at column 11 and can walk back west.
- After collecting the page, cast at the forest entrance. The route stays closed. Cast at column 9, step into range and press again during the 24-frame cooldown. Holding that press through the end of the animation leaves the barrier intact.
- Cast from column 11, then cast again. The road remains open. Walk east through the gap and back, leave the forest and re-enter. Verify the lit marker and walk through without recasting.
- Reset in the forest and revisit the roots. The traveler stops at column 11 again.

The two clean builds agree. The 32 KiB image contains 12,554 bytes of code, 11,995 bytes of assets and a 16-byte header. The eight new patterns cost 256 bytes. **8,203 bytes remain** before further changes. The [milestone 78](78-forest-crossing.md) audio comparison now turns back at the closed roots.

## Workspace and independent replay

The workspace replay used Build & Play on a disposable project under Xvfb with `EGL_PLATFORM=x11` on MARCIO-DIAS. Captures showed the sealed road before learning Light, the bright star and open trail after casting nearby, passage on a second visit and the final keeper dialogue. The workspace and CLI built the same ROM, SHA-256 `3d955ac61de1dc5bca655abc69605c9964a83d0553eb6b877f18f3300314819b`, from game source blob `2b6b00f2e40561b3d500073eff3ef9fa822f339525a445e0caa54cba6315d340` and manifest blob `e4e5f0259d53120c8da453289b0d1f18117294873656fee54b5635d030f5c208`.

Use the [crossing replay timing](78-forest-crossing.md#desktop-and-independent-replay) with the following inputs. U, D, L and R give directions and a count of eight-frame steps. The angle brackets indicate a held crossing to the west or east.

```text
U4 R16 > R14 X L11 <
L17 U6 R2 U1 Z Z Z L2 D6 R17 > <
L17 U2 L6 U1 Z Z Z D2 R19 U2 X Z D2 R4
> X R14 X X R4 L15 < > R15 L15 <
L4 U5 L11 U2 Z Z D1 R11 D5 R4 >
```

Genesis Plus GX ran the original village route with a stop at the roots before the ceremony. After the gate reveal, a cast at the forest entrance left the marker dark. At frame 2163 the traveler was blocked by roots. The road appeared by 2199, remained open after another cast at 2235 and allowed passage at 2273. A return visit reached the eastern clearing at 2629. The keeper’s answer remained correct at 3043.

A second replay opened the trail **before** reading the gate. Returning to the village still allowed the inscription and the keeper’s final answer. These were scripted checks. First-time player feedback and physical hardware verification remain open.
