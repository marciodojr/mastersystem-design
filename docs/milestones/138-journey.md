# 138. Play the journey both ways

[Roadmap](../roadmaps/v1.21.0.md#138-play-the-journey-both-ways) · [Player card](132-player-card.md) · [Play guide](../../romkit/examples/grimoires/README.md#choose-who-hears-the-names) · [Choice checks](137-names.md)

**Closed by request after the Fire retest.** All four scripted paths reach the keeper. Players now understand Fire’s purpose. The [feedback record](#fire-feedback-and-revision) distinguishes that report from the outcomes verified by replay.

## Scripted journeys

Times start at boot and end when the final keeper dialogue closes. They include scripted waits and movement, but exclude the trailing 100-frame reset check. Divide frames by the GX report rate of 59.922743 Hz. These are rehearsed inputs, not estimates of player reading or exploration time. The direct path visits the tablet first; the three optional paths read the gate first and share the chamber and city approach.

| Completed quests | Frames | Elapsed | What to check |
|---|---:|---:|---|
| Neither | 3,000 | 0:50.06 | Tablet at 1542. The keeper explains the rescue and erasure at 2928 and 2964. |
| Bell only | 7,510 | 2:05.33 | First toll at 6012, two stars at 6108, confession at 6210. Ivy remains when the keeper finishes. |
| Names only | 8,136 | 2:15.77 | No tolls. Read aloud at 7778; the scribe moves to the hall and the keeper responds at 8100. |
| Both | 8,890 | 2:28.36 | Leave the bell after one toll. Light the brazier, return with Wind, finish the reply and hear the confession at 6838. Keep the list private; the keeper thanks the traveler at 8854. |

The combined route takes 754 more frames (12.58 seconds) than names alone because the routes share most of the trip. Adding the two detour times would count the journey to Velis twice. Neither these runs nor the [earlier scripts](132-homeward-journey.md) establish the design target of a 20–30 minute adventure.

| Names only: public | Both: private |
|---|---|
| ![The scribe stands at the hall](../images/grimoires-names-public.png) | ![The scribe remains at the gate](../images/grimoires-names-private.png) |

These [earlier captures](137-names.md) show the same outcomes on the identical cartridge. The separate **retry** run is not part of the timed comparison. Leave with one star, lose a life to the ruins patrol, return with one star at 8156, ring again at 8264 and speak to the bellringer. Losing the remaining lives shows the loss screen at 10156. Button 1 starts a fresh game at the village entrance by 10292, before the external reset.

## Fire feedback and revision

Players did not understand what Fire was for. The report did not identify which clues they saw, whether they tried casting, or whether anyone helped. The original note said where the names were left without saying what to do with Fire.

The revised pickup says **FIRE PAGE  LIGHT THIS BOWL**, then **BURN IVY TO REVEAL THE NAMES**. Wind and Light at the cold bowl now suggest trying Fire. The lit bowl points home. Until the ivy is gone, the scribe and stone repeat the action if the traveler has Fire. Before pickup, the scribe still avoids naming Velis until the arch is read. No extra button presses, new art or mandatory detour.

| Pickup · 6024 | Lit bowl · 6360 | Back home · 7476 |
|---|---|---|
| ![Burn ivy to reveal the names](../images/grimoires-fire-page.png) | ![Gate mark, burn ivy at home](../images/grimoires-fire-gate.png) | ![Face the ivy and cast Fire](../images/grimoires-fire-scribe.png) |

**Retest result.** The project owner confirmed that players tested the revised game and now understand what Fire is for. This resolves the reported confusion. The report did not specify prior familiarity, hints, first casting location, choice predictions or elapsed player time. The replays show both consequences; they cannot establish what a first-time player understood without help.

## First-time session

The original observation protocol is retained for future sessions. It is not a transcript of the retest.

Give a new player only the cartridge and [controls and goal](132-player-card.md). Do not show the route table or mention either optional quest. Start from a fresh boot. If they return directly, record that outcome before asking about anything they skipped.

| Record | What to capture |
|---|---|
| Session | Anonymous ID, ROM hash, device, prior familiarity, start time and time back at the keeper. |
| Unaided actions | In order, note landmarks inspected, pages found, where Fire was tried, what happened at the arch and whether the player returned to the scribe. Record missed clues as well as successes. |
| Decision | Record any spontaneous prediction before confirmation. After play ask, “What did you expect each answer to do?” and “What changed when you came back?” Distinguish predictions from hindsight. |
| Assistance | Log the time, exact prompt and next attempt separately. Do not count a prompted connection as an unaided discovery. |

If the connection or outcome is missed, revise the relevant landmark or feedback and repeat with a fresh player. Keep the [earlier bell observation](132-homeward-journey.md#first-time-session) on its original version: this city already contains the new brazier.

## Cartridge and verification

**Before feedback.** Two builds from the working tree based on `2d2211ae` matched byte for byte. The 65,536-byte ROM has checksum `cd54`, SHA-256 `47a946f1f3f8e5ecbdababf45503608552b3bcda025d1f0176d9fbbc546c2dee`. Code 23,060 B, resident assets 6,885 B, directory 40 B, fixed free 2,767 B. Bank gaps 493 / 3,132 B; static RAM 3,934 B, stack budget 126 B. The 431 editable and 17 generated patterns fill all 448 slots. The local playtest archive contains only the verified ROM and the unchanged player card. Neither the ROM nor the archive belongs in Git.

SMS Engine headless and Genesis Plus GX v1.7.4 20221128 (NTSC-U, Master System II, BIOS and overscan disabled) replayed all five input sequences. Comparing the native frames after rounding each RGB channel to the nearest multiple of 85:

- 38 of 45 captures matched at the same frame. Bell 6210 and retry 7778 matched GX one frame later.
- Bell 7474, both 8818 and 8890, and names 7778 and 7850 differed within the traveler and fountain animation cells even when checking two frames either side. Dialogue, quest outcomes and the life counter agreed. These checks do not establish identical timing or physical hardware compatibility.

**Revised build.** Two identical 64 KiB builds, checksum `01c0`, SHA-256 `0aecc13c7cdf72765e11a7f12e388b322d6b4c20f2aaf40f6f9d225f2bfae691`. Code 23,077 B; fixed free 2,750 B; switched gaps 493 / 3,076 B; static RAM 3,990 B (106 B left). Resident assets, directory, stack and pattern usage are unchanged. All five routes retained their timings and outcomes. All twelve samples of the additional teaching route matched between emulators at the same frames, including both wrong spells, the return hint and the exposed list. The [bell regression](../../internal/romkit/rombuild/grimoires_bell_test.go) checks the new dialogue and unchanged spell selection. The final rebuild matched the revised cartridge byte for byte. Both command builds, Go vet and focused CLI, compiler, artwork and library tests passed.

## Reproduce

From the repository root in Bash with the [independent core](../../.agents/skills/validate-rom/SKILL.md) installed:

```bash
work=$(mktemp -d)
cp -R romkit/examples/grimoires/{cmd,smsengine.json} "$work/"
for name in first game; do
  go run ./cmd/smsengine-cli rom build -o "$work/$name.sms" "$work/smsengine.json"
done
cmp "$work/first.sms" "$work/game.sms"
sha256sum "$work/game.sms"
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoiresDungeonBudget$'
git show 2d2211ae:docs/milestones/132-homeward-journey.md |
  sed -n '/^replayJourney() {/,/^hint=/p' > "$work/routes"
source "$work/routes"
frames() { echo "$1"|tr ' ' '\n'|awk -F: '{s+=$2} END{print s}'; }
city="$gateOpen $east"
bowl="up:64 wait:6 left:88 wait:6 up:8 wait:6"
heat="$tap $tap $tap $turn $cast $tap"
leave="right:88 wait:6 down:64 wait:6 $leaveCity"
firstBell="$city $square $cast wait:48"
detour="down:16 wait:6 left:144 wait:6 up:8 wait:6"
resume="$turn $turn right:144 wait:6 up:16 wait:6"
answer="2:8 wait:88 $watch $tap $tap $tap $toGate $leaveCity"
bellOnly="$firstBell $answer $homeward $village $keepEnd"
namesHome="$city $bowl $heat $leave $homeward $village"
bothHome="$firstBell $detour $heat $resume $answer $homeward $village $turn"
stone="left:56 wait:6 up:24 wait:6"
readList="$stone $cast $tap $tap $tap"
toKeeper="left:64 wait:6 up:16 wait:6 up:8 wait:6"
toStone="down:16 wait:6 right:64 wait:6 up:8 wait:6"
choose="$readList $toKeeper $tap $tap $tap $toStone $tap $tap $tap"
response="$toKeeper $tap $tap $tap $tap"
namesOnly="$namesHome $choose $cast $tap $tap $response"
both="$bothHome $choose $tap $cast $tap $response"
measure() {
  count=$(frames "$2")
  echo "$1 $count" >&2
  replayJourney "$1" "$2" "${@:3}" $((count-72)) $((count-36)) "$count" $((count+100))
}
a=$(frames "$firstBell")
b=$(frames "$firstBell $detour $heat $resume")
c=$(frames "$namesHome $choose")
d=$(frames "$bothHome $choose")
measure both "$both" "$a" $((b-220)) $((b+96)) $((b+198)) "$d" $((d+72))
measure names "$namesOnly" $((c-36)) "$c" $((c+36)) $((c+72))
measure bell "$bellOnly" "$a" $((a+96)) $((a+198))
measure direct "$directTablet" 1542
measure retry "$restart" 6496 7778 8156 8264 8448 10156

take="$city $bowl $tap $tap $tap"
lesson="$take $cast $tap $turn $turn $cast $tap $turn $turn $cast $tap"
hintHome="$lesson $leave $homeward $village $stone $tap"
p=$(frames "$take")
q=$(frames "$lesson")
r=$(frames "$hintHome")
measure teaching "$hintHome $tap $cast $tap $tap $tap" $((p-72)) $((p-36)) "$p" $((p+36)) $((p+168)) $((q-36)) "$r" $((r+108))
SMS_REPLAY_DIR="$work" go test -count=1 -timeout 12m -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```
