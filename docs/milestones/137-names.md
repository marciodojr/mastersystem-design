# 137. Choose who hears the names

[Roadmap](../roadmaps/v1.21.0.md#137-choose-who-hears-the-names) · [Controls](../../romkit/examples/grimoires/README.md#choose-who-hears-the-names) · [The scribe](134-scribe.md) · [Fire](135-fire.md)

The list and the keeper's explanation can come in either order. Fire clears the stone from (24, 13) facing north. It does not reveal the arch or open the forest trail. If the arch is dark, the list points to Light. If the traveler has read the inscription but not heard the explanation, it points to the keeper. Finishing his account and reading the uncovered list unlock the decision.

| Read aloud · public 7898 | Keep private · secret 8012 |
|---|---|
| ![The old scribe stands beside the keeper](../images/grimoires-names-public.png) | ![The keeper thanks the traveler while the scribe stays by the gate](../images/grimoires-names-private.png) |

**Z** changes the answer, **Down** leaves it open, and only a fresh **X** after the line finishes can commit. Neither answer changes the inscription, the keeper's original lines or the bell count. The [game](../../romkit/examples/grimoires/cmd/main.go) reuses the tablet pattern for the stone. A public reading moves the scribe and his collision from (22, 12) to (14, 11); the stone remains readable. A private reading leaves him at the gate to help individual families.

## Checks

- **public / privateFirst:** hear the keeper first, then uncover the list. **secret / publicLast:** uncover the list first, then visit the keeper. Both answers work in both orders. The scribe repeats the result rather than asking again.
- **decline:** leave with Down and return to the unanswered question. **blank:** uncover the list before reading the arch; the inscription stays dark. The [bell regression](../../internal/romkit/rombuild/grimoires_bell_test.go) also holds X through a partially drawn option, cancels, switches twice, confirms and checks the hall and keeper after both optional quests.
- **public / secret:** lose a life in the forest and return. The decision and new positions persist. **restart:** lose the remaining lives and restart with Z. The old scribe is back beside the ivy and the arch is dark.
- **direct / ending:** skip both quests. The tablet and the two original keeper lines are still available. The second pass samples the lines at 2928 and 2964.

SMS Engine headless and Genesis Plus GX v1.7.4 20221128 (NTSC-U, Master System II, BIOS and overscan disabled) replayed the same ROM. Across nine runs, 42 of 49 samples matched at the same frame after rounding channels to the nearest 85. Differences were confined to the fountain and traveler animation cells (blank 7546, decline 7626, public 7898, publicLast 7242, secret 7242/7706/7778). Dialogue, scribe position and the stone matched throughout. No physical hardware or unaided player test.

## Cartridge

Two 64 KiB builds from the edited project were identical. Checksum `cd54`, SHA-256 `47a946f1f3f8e5ecbdababf45503608552b3bcda025d1f0176d9fbbc546c2dee`. Code 23,060 B, resident assets 6,885 B, directory 40 B, fixed free 2,767 B, bank gaps 493 / 3,132 B, static RAM 3,934 B and stack budget 126 B. All 448 background patterns remain allocated. Only 162 B of static RAM remain.

## Reproduce

Follow the [scribe setup](134-scribe.md#reproduce) through `source "$work/routes"` using the current game. In Bash:

```bash
frames() { echo "$1"|tr ' ' '\n'|awk -F: '{s+=$2} END{print s}'; }
home="$gateOpen $east up:64 wait:6 left:88 wait:6 up:8 wait:6 $tap $tap $tap $turn right:88 wait:6 down:64 wait:6 $leaveCity $west $descend down:84 wait:10 left:52 wait:10 $village"
stone="left:56 wait:6 up:24 wait:6"
keeperFromStone="left:64 wait:6 up:16 wait:6 up:8 wait:6"
stoneFromKeeper="down:16 wait:6 right:64 wait:6 up:8 wait:6"
past="$home $keepEnd $stoneFromKeeper"
choice="$past $cast $tap $tap $tap"
list="$home $stone $cast $tap $tap $tap"
visit="$list $keeperFromStone $tap $tap $tap $stoneFromKeeper"
other="$visit $tap $tap $tap"
hall="$keeperFromStone $tap $tap $tap $tap"
loss="right:32 wait:6 down:40 wait:6 right:88 wait:6 right:24 wait:28 right:48 wait:6 down:16 wait:400 left:24 wait:28"
public="$choice $cast $tap $tap $hall $loss"
secret="$other $tap $cast $tap $hall $loss"
probeRoute() {
 name=$1
 path=$2
 shift 2
 count=$(frames "$path")
 echo "$name $count" >&2
 replayJourney "$name" "$path" "$@" "$count" "$((count+100))"
}
n=$(frames "$choice")
m=$(frames "$other")
a=$(frames "$list")
probeRoute public "$public" $((n-108)) $((n-72)) $((n-36)) "$n" $((n+36)) $((n+72)) $((n+306))
probeRoute secret "$secret" $((a-36)) "$m" $((m+36)) $((m+72)) $((m+306))
probeRoute privateFirst "$choice $tap $cast $tap left:16 wait:6 up:8 wait:6 $tap" $((n+36)) $((n+72))
probeRoute publicLast "$other $cast $tap $tap left:80 wait:6 up:16 wait:6 $tap" $((a-36)) $((m+36))
probeRoute decline "$choice down:2 wait:32 $tap $tap $tap" "$n" $((n+34))
blank="${home/"$gateOpen"/"$open"} $stone $cast $tap $tap"
probeRoute blank "$blank" $(( $(frames "$blank") - 36 ))
retry="right:48 wait:6 down:16 wait:400"
resetTrip="$public right:24 wait:28 $retry $retry"
r=$(frames "$resetTrip")
probeRoute restart "$resetTrip $tap wait:100" "$r"
probeRoute direct "$directTablet" 1542 3000
replayJourney ending "$directTablet" 2928 2964 3000
SMS_REPLAY_DIR="$work" go test -count=1 -timeout 12m -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```
