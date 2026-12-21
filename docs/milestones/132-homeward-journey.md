# 132. Playtest the homeward journey

[Roadmap](../roadmaps/v1.20.0.md#132-playtest-the-homeward-journey) · [Player card](132-player-card.md) · [Game guide](../../romkit/examples/grimoires/README.md#meet-the-bellringer) · [Previous bell behavior](131-answer-the-bell.md)

**In progress.** Both emulators completed the journey in either clue order, with and without the optional encounters. We still need to see a first-time player free the lady, uncover the mural and answer the bell without a walkthrough.

## First-time session

Give the player only the [controls and goal](132-player-card.md). Start at the village entrance. Let the player explore even if they head straight home. Use a fresh game for each participant.

1. Record an anonymous session ID, build digest, device, prior familiarity and elapsed time. Write down what the player tries before receiving any help. For every hint, record its wording, time and the next action.
2. Watch for the page by the tablet, the star over the exhausted lady, the moving hem and the bright doorway. Record whether the player switches spells, frees the lady, reveals the mural, finds the city and sends two tolls. Note the order and which steps they discover unaided.
3. After play, ask who rang the bell, who appears in the mural and why the village kept silent. Capture the player's own interpretation before explaining the story.
4. Keep the [earlier encounter questions](92-encounter-playtest.md#player-feedback) separate. Note recognition of damage, fruit use, understanding of the stun and recovery after defeat.

No first-time session has been reported for this build. The request to move the bell to a ruined winter city guided the design. The [earlier feedback](98-return-journey.md#player-feedback) predates the fight and covered mural.

## Beyond the dungeon

![The snowy ruins, broken tower and bell beside the castle steps](../games/grimoires/art/environments/winter-city/map.png)

[Winter City revision 02](../games/grimoires/art/environments/winter-city/README.md) gives the castle in the mural a present-day counterpart. The roofless tower stands to the left of the surviving red peaks. The broken street enters from the south. The bell and bareheaded bellringer stand east of the steps. Their old village cells are clear.

From the tablet, walk four tiles east and head north through the doorway at (28, 5). Release **Up** at the city gate. The gap on the south edge leads back to the dungeon. The city is open before learning Wind. The [two-toll reply](../../romkit/examples/grimoires/README.md#answer-the-bell) remains optional. Both stars, the bellringer's destination and his confession survive a return trip. The outdoor music continues in the snow. On the way back the ruins ambience resumes.

## Emulator observations

The ten controller routes below used the same 64 KiB cartridge in SMS Engine and Genesis Plus GX v1.7.4 20221128. GX used Master System II, NTSC-U at 59.922743 frames per second, BIOS and overscan disabled, and 44.1 kHz stereo. Frame numbers include startup. Each route ends with a reset and 100 more frames.

| Route | What both emulators showed |
|---|---|
| `tablet`, `gate` | Both clue orders reached the keeper without visiting the city or chamber. The gate route also took damage and recovered a heart. |
| `tabletChamber` | The lady spoke on entry (2154), warned the traveler (2388) and transformed (2448). The hair struck at 2643. Light freed her before the traveler learned Wind (4314). The curtain stayed shut. After collecting the page the traveler returned, parted the curtain (5846–5895), heard the confession in the city (6990) and returned to the keeper (8296). |
| `gateChamber` | The traveler answered first. The rescued lady said “I heard your two rings” (6336). The mural stayed open on reentry (6642). The keeper recognized both clues (7660). |
| `window` | With no cast, the star lasted 120 consecutive frames, GX 2992–3111 and SMS Engine 2993–3112. The demon hovered beside the lady. |
| `retry` | Walking south during the fight failed to leave the room. After a lost life, the traveler tried again, freed the lady (4722) and walked out (4892). |
| `city` | Light left the bell silent. Holding X with Wind gave one star (2202). A fresh press gave two (2298). Further casts left the reply intact. The bellringer confessed (2440) and stayed at his new spot on reentry. |
| `oneToll` | The first star survived a lost life at the tablet patrol (4018). The second toll moved the bellringer (4130). Losing the remaining lives led to the loss screen (5880). Z restarted at the village (6098). |
| `loss`, `cross` | Holding Z through defeat required a release and fresh press. The forest crossing, held landing, return and reset still worked. |

Of 302 pairs, 139 frames matched pixel for pixel at the same frame number after rounding channels to the Master System palette. The city transfer showed a dark blue frame at 1800 in GX and a black frame at 1801 in SMS Engine. Both showed the city by 1802. Comparing each GX frame from 2988 through 3115 to the following SMS Engine frame gave 109 exact matches out of 128. Moving sprites and ambient animation still differed in some captures.

## Cartridge budget

The source was the M132 change on top of `4738aa41`. The [game](../../romkit/examples/grimoires/cmd/main.go) SHA-256 was `19558f53790317951ecee23d6447cbd9b5d2c21917b1998348fe537457b80b31`. The [manifest](../../romkit/examples/grimoires/smsengine.json) SHA-256 was `4f703329c44ba13c7c78f62718f28351dfb21d0d5d032ca18f6901ce047c755a`. Two clean builds produced identical exports and 65,536-byte images with checksum `1210` and SHA-256 `c88d915d0db143417c7adfa11f0b112c4861fd813115cc82154ee786f904fb1e`.

| Resource | Measured use |
|---|---|
| Fixed banks | 25,708 bytes of code, 6,578 resident bytes and a 40-byte directory. 426 bytes free. |
| Switched banks | 621 and 7,066 bytes free. |
| RAM | 2,900 static bytes and 136 bytes of stack. |
| Background | 427 editable patterns plus 17 generated, 14,208 bytes. Four of 448 slots free. |
| Sprites | The city uses slots 0–9. The extended whips use up to 44 of 64 slots and eight sprites on the busiest scanline. |

Adding the fifth map initially exceeded the fixed space by 219 bytes. Comparing a byte with a constant using `LD A,L` and `CP n` for `==`, `!=`, `<` and `>=` saved 645 bytes. Word and reversed comparisons keep their previous implementation. The [compiler tests](../../internal/romkit/rombuild/gocompile/compiler_test.go) and [execution tests](../../internal/romkit/rombuild/go_integration_test.go) cover the change.

A local instrumented run used the two direct routes, both chamber routes, retry, the vulnerability window, a return after one toll and the forest crossing with 0–15 idle frames before each. The longest sampled update took 52,898 of 59,736 T-states. The last video write outside transfers reached 17,601 T-states, below the regression bound of 20,381 but beyond [nominal VBlank](98-return-journey.md#limits). The traces exclude startup and restart. Physical hardware remains untested.

## Sound editor check

In a disposable copy, [change Bell step 7](../../romkit/examples/grimoires/README.md#change-the-bell-sound), save, close and reopen. The desktop editor showed Tone 2 period 428 instead of 214. Build & Play booted the edited cartridge. The desktop and CLI images matched and only the two period bytes and cartridge checksum changed. The edited checksum was `1223` and SHA-256 was `099ca2a45778c597a95036d236e388bd522adf32dd0d468b520b7bb27e53f003`.

Replaying `city` on the edited build lowered the note from 522.7 to 261.4 Hz in both tolls. In the GX recording, compare frames 28–33 after each onset near 2072 and 2204. The images at 100, 1850, 2202, 2298, 2440 and 2924 stayed identical to the original in each emulator. The [bell regression test](../../internal/romkit/rombuild/grimoires_bell_test.go) checks the continuing melody. The example keeps the original pitch.

## Reproduce the checks

Both command builds, `go vet ./...` and all 41 packages with tests passed under Xvfb. The focused run is `go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires'`. See [independent ROM validation](../../.agents/skills/validate-rom/SKILL.md) for the GX core. Run from the repository root. The temporary directory holds both sets of frames, audio and reports.

<details>
<summary>Build twice and replay the ten routes</summary>

```sh
set -e
work=$(mktemp -d)
for copy in first game
do
  mkdir "$work/$copy"
  cp -R romkit/examples/grimoires/cmd romkit/examples/grimoires/smsengine.json "$work/$copy/"
  go run ./cmd/smsengine-cli rom build -o "$work/$copy.sms" "$work/$copy/smsengine.json"
done
cmp "$work/first.sms" "$work/game.sms"
diff -qr "$work/first" "$work/game"

replayJourney() {
  name=$1
  route=$2
  shift 2
  python3 .agents/skills/validate-rom/scripts/check.py --banked --expect-kib 64 \
    "$work/game.sms" --out "$work/$name" --route "$route reset:100" --capture 100 "$@"
}

book='wait:100 up:32 wait:6 left:8 wait:6 up:40 wait:6 right:16 wait:6 up:8 wait:6
1:8 wait:28 1:8 wait:28 1:8 wait:28 left:16 wait:6 down:24 wait:6 left:48 wait:6
up:8 wait:6 1:8 wait:28 1:8 wait:28 1:8 wait:28 down:16 wait:6'
road="$book right:184 wait:6 right:24 wait:28 right:112 wait:6 2:8 wait:28
right:136 wait:6 up:16 wait:6 up:24 wait:28"
gate="$book right:152 wait:6 up:16 wait:6 2:8 wait:28 1:8 wait:28 down:16 wait:6
right:32 wait:6 right:24 wait:28 right:112 wait:6 2:8 wait:28 left:40 wait:6
down:16 wait:390 right:48 wait:6 down:16 wait:6 up:16 wait:6 right:144 wait:6
up:40 wait:6 2:8 wait:24 up:48 wait:6 down:88 wait:6 right:32 wait:6 up:16 wait:6 up:24 wait:28"
tablet='right:104 wait:6 2:8 wait:28 right:88 wait:6 up:56 wait:6 1:8 wait:28
1:8 wait:28 1:8 wait:28 1:8 wait:28 down:48 wait:6 left:192 wait:6'
returnTrip='left:24 wait:28
down:16 wait:6 left:224 wait:6 left:24 wait:28 left:32 wait:6 up:40 wait:6 left:88
wait:6 up:8 wait:6 1:8 wait:28 1:8 wait:28 1:8 wait:28'
finish='right:88 wait:6 down:24 wait:6 2:8 wait:28 1:8 wait:28 up:24 wait:6
left:88 wait:6 up:8 wait:6 1:8 wait:28 1:8 wait:28 1:8 wait:28'
approach='right:104 wait:6 2:8 wait:28 right:88 wait:6 up:56 wait:6'
study='1:8 wait:28 1:8 wait:28'
learn='right:8 wait:6 up:8 wait:6 1:38 wait:6 1:8 wait:28 1:8 wait:28'
turn='1:24 wait:6'
cast='2:8 wait:28'
openDoor='right:56 wait:6 up:96 wait:6 2:8 wait:28 up:24 wait:28'
talk='1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:92'
start="$road $tablet $openDoor $talk"
dodge='wait:10 up:24 wait:16 left:72 wait:112 right:8 wait:152 left:8 wait:132'
first="$start $dodge right:96 wait:4"
next='2:6 wait:24 left:96 wait:74 right:8 wait:152 left:8 wait:146'
second="$first $next right:72 wait:4"
last='2:6 wait:24 left:72 wait:98 right:8 wait:152 left:8 wait:146'
third="$second $last right:48 wait:4"
win="$third 2:8 wait:134 1:8 wait:40 right:24 wait:6 down:24 wait:6 down:24 wait:28 up:24 wait:28"

stay="$start down:36 wait:408"
retryStart="$stay up:20 wait:4 left:68 wait:66 right:4 wait:156 left:4 wait:156 right:68 wait:10"
retryNext='2:6 wait:24 left:68 wait:102 right:4 wait:156 left:4 wait:150 right:68 wait:10'
retry="$retryStart $retryNext $retryNext 2:8 wait:134 1:8 wait:40 down:20 wait:10 down:24 wait:28"
climb='up:52 wait:10'
descend='down:52 wait:10 down:24 wait:28'
light="$win $climb $cast $descend"
fetch="down:84 wait:10 right:132 wait:10 up:44 wait:10 $learn"
home='left:8 wait:6 down:48 wait:6 left:136 wait:6 up:88 wait:6 up:24 wait:28'
again="$light $fetch $home"
ready="$again $turn $cast up:44 wait:10 2:44 up:8 wait:8"
open="$ready 2:8 wait:148"
visit="$open $descend up:24 wait:56"
cross='wait:100 up:32 wait:6 right:128 wait:6 right:24 wait:28 left:24 wait:28'
tap='1:8 wait:28'
village='left:24 wait:28 down:16 wait:6 left:224 wait:6 left:24 wait:28'
page="$road $approach $study $learn"
watch='down:24 wait:6 right:16 wait:6 up:8 wait:6'
dead='right:48 wait:6 down:16 wait:310'
hit='right:48 wait:6 down:16 wait:390'
loss="wait:100 up:32 wait:6 right:128 wait:6 right:24 wait:28 $hit $hit right:48 wait:6 down:16 1:390 wait:6 1:8 wait:100"
directTablet="$road $tablet $returnTrip $finish"
directGate="$gate $tablet $returnTrip"
backToPath='down:24 wait:28 down:84 wait:10 left:52 wait:10'
window="$first wait:48"

fromPage='right:24 wait:6 up:36 wait:10'
enterCity='up:24 wait:28'
square='up:72 wait:6 right:56 wait:6 up:8 wait:6'
intoCity="$page $fromPage $enterCity"
silent="$intoCity $square"
zero="$silent $cast $turn"
one="$zero 2:112 wait:20"
two="$one 2:8 wait:88"
repeatBell="$two $cast"
confession="$repeatBell $watch $tap $tap $tap $tap $tap"
leaveCity='down:24 wait:28'
toGate='left:72 wait:6 down:56 wait:6'
backRuins="$confession $toGate $leaveCity"
westExit='down:88 wait:6 left:224 wait:6'
againCity="$backRuins $enterCity"
exitAfterOne="left:56 wait:6 down:80 wait:6 $leaveCity"
afterLoss='right:224 wait:6 up:88 wait:6'
toMoth='down:56 wait:1030'
spent="$one $exitAfterOne $toMoth"
retryOne="$spent $afterLoss $enterCity $square"
retryBell="$retryOne left:8 wait:6 2:8 wait:88 down:24 wait:6 right:24 wait:6 up:8 wait:6 $tap $tap $tap"
againAfterLoss="$retryBell $toGate $leaveCity"
throughArch="down:88 wait:6 left:168 wait:6 up:88 wait:6 $cast up:24 wait:28"
gateTower="$gate $approach $study $learn $fromPage $enterCity $square $cast $turn 2:112 wait:20 2:8 wait:88 $watch $tap $tap $tap $toGate $leaveCity $turn $throughArch"
battleRun="$talk $dodge right:96 wait:4 $next right:72 wait:4 $last right:48 wait:4 2:8 wait:134"
gateRescue="$gateTower $battleRun"
gateOpen="$gateRescue 1:8 wait:40 right:20 wait:12 up:28 wait:12 $turn $cast wait:120"
keepEnd="left:32 wait:6 up:40 wait:6 left:84 wait:10 up:8 wait:6 $tap $tap $tap"
gateDetour="$gateOpen $descend up:24 wait:56 $backToPath $village $keepEnd"
lateGate="$visit down:24 wait:28 down:84 wait:10 right:164 wait:10 up:84 wait:10 $enterCity"
lateReply="$lateGate $square $cast wait:48 $cast $watch $tap $tap $tap"
tabletDetour="$lateReply $toGate $leaveCity $westExit $village left:32 wait:6 $turn $cast $tap up:40 wait:6 left:84 wait:10 up:8 wait:6 $tap $tap $tap"
restart="$againAfterLoss $westExit left:24 wait:28 down:16 wait:6 left:224 wait:6 $dead $dead wait:72 $tap wait:100"

replayJourney tablet "$directTablet" 1542 2486 2522 2718 2920 2958 3000 3100
replayJourney gate "$directGate" 808 1562 1638 1888 1942 2486 3420 3460 3502 3602
replayJourney tabletChamber "$tabletDetour" 1542 2066 2102 2154 2220 2286 2388 2408 2426 2448 2470 2560 2643 3000 3108 3624 4239 4314 4377 4522 4602 4690 5160 5270 5660 5792 5812 5846 5895 5970 6144 6510 6560 6612 6766 6826 6900 6990 7024 7250 7810 8000 8258 8296 8334 8434
replayJourney gateChamber "$gateDetour" 808 1562 1942 2486 2800 3026 3220 3410 3460 3740 4088 4380 4610 5560 5780 6336 6642 6810 7550 7624 7660 7700 7800
replayJourney window "$window" $(seq 2988 3116) 3148
replayJourney retry "$retry" 2470 2515 2591 2750 2892 2910 3010 3395 3570 3954 4168 4722 4772 4892 5026
replayJourney oneToll "$restart" 1850 2070 2202 2450 2550 2928 3260 3488 3718 3850 4018 4130 4260 4310 4502 5100 5380 5700 5880 6050 6098 6198
replayJourney loss "$loss" 324 778 1238 1698 1812 1918
replayJourney cross "$cross" 272 273 274 275 276 324 376 476
replayJourney city "$againCity" 1722 1798 1799 1800 1801 1802 1803 1804 1850 2004 2070 2105 2202 2216 2298 2394 2440 2480 2540 2580 2720 2772 2824 2924
SMS_REPLAY_DIR="$work" go test -count=1 -timeout 12m -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```

</details>
