# 136. Burn through the guard

[Roadmap](../roadmaps/v1.21.0.md#136-burn-through-the-guard) · [Play guide](../../romkit/examples/grimoires/README.md#pass-the-bramble-guard) · [Fire page](135-fire.md)

The [bramble guard](../games/grimoires/art/creatures/bramble-guard/README.md) crosses row 6 from columns 17 to 23, one pixel every other update. The fruit sits at (24, 5). The first patrol reached column 24 and caused damage in the full-health fruit audio test. Turning back one tile earlier leaves a straight path. Watch the moth on row 8 from the road before crossing. Light is still needed for the earlier roots, not to pass the guard.

| Approach, fruit 1156 | Fire, clear 7248 | Re-entry, clear 7580 |
|---|---|---|
| ![The guard west of the fruit](../images/grimoires-bramble.png) | ![The shell burns](../images/grimoires-bramble-fire.png) | ![The guard returns at the arch crossing](../images/grimoires-bramble-return.png) |

## Encounter checks

SMS Engine headless and Genesis Plus GX v1.7.4 20221128 (Master System II, NTSC-U, BIOS and overscan disabled) ran six routes including reset. Rounding RGB channels to the nearest 85, 26 of 39 samples matched at the same frame, nine matched one frame earlier in GX and four differed even within two frames (stun 7426; touch 7274, 7298 and 7378). The closest frames agreed on hearts, lives and room but differed in moving sprites or scenery. No claim of cycle equivalence or physical hardware verification.

- **fruit:** Reach the fruit without casting at either patrol. The [banked journey](../../internal/romkit/rombuild/grimoires_test.go) checks the guard pixels, healing, the moth crossing, injury, retry and restart.
- **stun:** Light replaces the shell with a star for a 120-update stop. It flickers during recovery and the guard resumes moving. **wind:** Wind moves it away by two pixels per update for at most 16 updates, bounded by its lane. A pushed guard remains dangerous.
- **touch:** Walking into the guard takes one heart. The traveler blinks during normal protection. Waiting in the lane through recovery cost the last heart and returned the traveler to the western landing with a full bar at 7378. Both enemies feed the same damage check, so they cannot charge two hearts on one update. Their rows are 16 pixels apart; the two seven-pixel contact distances do not overlap. Both can be within spell reach.
- **home** and **clear:** Fire disables contact immediately. A flame lasts 16 updates. Casting twice leaves the lane empty; crossing into the ruins and coming back restores the guard. The [bell journey](../../internal/romkit/rombuild/grimoires_bell_test.go) checks the cleared ground twice before returning to the keeper.
- The forest has no dialogue target. The [game loop](../../romkit/examples/grimoires/cmd/main.go) handles dialogue before patrols and damage. The existing tablet dialogue pauses the ruins patrols. Guard movement is confined to the forest. The traveler and cape keep priority over sprite 4; a cast uses at most slots 0–7.

## Cartridge

Two builds from the edited project matched: 65,536 bytes, checksum `81b0`, SHA-256 `ee0afd6d21bc641458b3aab9b0f05ddf917fe0a6d3627da0553b52bf2799a709`. Code 22,215 B, resident assets 6,885 B, directory 40 B, fixed free 3,612 B. Bank gaps 493 and 3,698 B; static RAM 3,368 B, stack budget 126 B. All 448 patterns are allocated. Slot 155 holds the guard in the forest and the bellringer's head in the city. Both room loads explicitly upload their own pattern.

## Reproduce

Follow the [build and inputs](134-scribe.md#reproduce) through `source "$work/routes"` with the current project. In Bash:

```bash
frames() { echo "$1"|tr ' ' '\n'|awk -F: '{s+=$2} END{print s}'; }
out="$book right:184 wait:6 right:24 wait:28 right:112 wait:6 $cast right:104 wait:6 up:88 wait:6"
returning="$entrance up:64 wait:6 left:88 wait:6 up:8 wait:6 $tap $tap $tap $turn right:88 wait:6 down:64 wait:6 $leaveCity $west $descend down:84 wait:10 left:52 wait:10 left:24 wait:28 down:16 wait:6 left:64 wait:6 up:48 wait:6"
n=$(frames "$out")
replayJourney fruit "$out wait:120" $((n-100)) $((n-36)) "$n" $((n+100))
n=$(frames "$returning")
replayJourney home "$returning up:8 wait:6 2:8 wait:100" "$n" $((n+14)) $((n+24)) $((n+64)) $((n+120))
near="$returning up:8 wait:6"
n=$(frames "$near")
runGuard() {
 name=$1
 path="$near $2"
 shift 2
 marks=()
 for step in "$@"; do marks+=("$((step+n))"); done
 replayJourney "$name" "$path" "$n" "${marks[@]}"
}
runGuard stun "$turn 2:8 wait:156" 30 48 92 158 188
runGuard wind "$turn $turn 2:8 wait:70" 60 68 77 92 134
runGuard clear "$cast $cast down:56 wait:6 right:64 wait:6 up:16 wait:6 up:24 wait:28 left:24 wait:28 wait:32" 10 70 208 292 342
runGuard touch "up:24 wait:120" 22 36 60 104 140
SMS_REPLAY_DIR="$work" go test -count=1 -timeout 12m -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```
