# 132. Playtest the homeward journey

[Roadmap](../roadmaps/v1.20.0.md#132-playtest-the-homeward-journey) · [Player card](132-player-card.md) · [Game guide](../../romkit/examples/grimoires/README.md#meet-the-bellringer) · [Previous bell behavior](131-answer-the-bell.md)

**In progress.** Both emulators completed the journey in either clue order, with and without the optional encounters. The first report identified confusion about the bell. We still need to see a first-time player free the lady, uncover the mural and answer the bell without a walkthrough on the revised build.

## Player feedback

Players were unsure what the bell was for on the build with the passage beside the mural. We do not know which clues the players saw, whether they rang the bell, what help they received or how they interpreted the painting. The report leaves open whether the difficulty was understanding the story, finding the action or both.

The old page referred to “one” and “two” without naming the signal. The lady said she rang the bell without saying why. The revised dialogue keeps the same number of button presses.

| Moment | What the traveler learns |
|---|---|
| Find the Wind page | “One ring asks if you arrived.” “Two rings mean you are safe.” |
| Free the lady | “I rang the bell that night to ask if you got home safe.” |
| Speak to the bellringer before ringing | “Tell Velis you are safe.” “Cast Wind at the bell twice.” |
| Speak to him with one star above the bell | “Tell Velis you are safe.” “Ring it once more with Wind.” |
| Speak to him after the confession | “Now Velis knows you are safe.” The lady confirms hearing both rings on the return trip. |

The reply stays optional. Players can find the page before or after the rescue and can send the reply before speaking to the bellringer.

## First-time session

Give the player only the cartridge and the [controls and goal](132-player-card.md). Start at the village entrance. Let the player explore even if they head straight home. Use a fresh game for each participant.

1. Record an anonymous session ID, build digest, device, prior familiarity and elapsed time. Write down what the player tries before receiving any help. For every hint, record its wording, time and the next action.
2. Watch for the page by the tablet, the star over the exhausted lady, the moving hem and the sound and location of the opening passage. Record whether the player switches spells, frees the lady, reveals the mural, finds the city and sends two tolls. Note the order and which steps they discover unaided.
3. After play, start with “What did you think the bell was for?” Record the answer in the player's words. Note whether they explain the original call, the two-ring reply and who was waiting for it. Then ask who rang the bell, who appears in the mural and why the village kept silent. Keep prompted answers separate.
4. Keep the [earlier encounter questions](92-encounter-playtest.md#player-feedback) separate. Note recognition of damage, fruit use, understanding of the stun and recovery after defeat.

The request to move the bell to a ruined winter city guided the design. The [earlier feedback](98-return-journey.md#player-feedback) predates the fight and covered mural.

## Beyond the dungeon

![The snowy ruins, broken tower and bell beside the castle steps](../games/grimoires/art/environments/winter-city/map.png)

[Winter City revision 02](../games/grimoires/art/environments/winter-city/README.md) gives the castle in the mural a present-day counterpart. The roofless tower stands to the left of the surviving red peaks. The broken street enters from the south. The bell and bareheaded bellringer stand east of the steps. Their old village cells are clear.

The tablet wall is sealed. The only way into the snow starts in the mural room. Rescue the lady and cast Wind at the top of the carpet. The curtain takes 96 updates to clear. On updates 97, 105 and 113 the arch to the right of the mural opens from top to bottom. The final tile unlocks the crossing. Press **Up** at (28, 13). The south gate returns the traveler to that spot. Release the crossing direction on arrival.

The [chamber map](../../romkit/examples/grimoires/smsengine.json) keeps the doorway and mural on the base layer with masonry and cloth on scenery. Both stay open across room changes and lost lives. A new game restores both covers. The [reply](../../romkit/examples/grimoires/README.md#answer-the-bell) remains optional. After two tolls, return through the south gate and ask the lady what she heard.

## Sound in the snow

[Passage and Winter City](../../romkit/examples/grimoires/README.md#listen-to-the-passage-and-the-city) are editable PSG effects in the game and [bundled library](../../romkit/library/README.md#go-example-sounds).

- **Passage** plays once after the last fold moves. A low scrape starts with the lintel. As the threshold opens, a rising G–D chime rings out. The 44-update cue lasts about 0.73 seconds.
- **Winter City** replaces the ruins on entry. A high C falls through B-flat to G over a low open fifth. The second phrase settles on the lower C. A distant answer trails off into wind before the 725-update loop begins again, about 12.1 seconds later. The bell borrows the backing voices and leaves the melody running.
- **Ruins** returns on the way back. The [controller and PSG test](../../internal/romkit/rombuild/grimoires_bell_test.go) checks both room changes, the timing of the scrape, both bell strikes and the absence of another opening sound on reentry. The [mural test](../../internal/romkit/rombuild/grimoires_wind_test.go) checks the covered wall, intermediate opening, return after losing a life and reset.

In the GX recording for `tabletChamber`, listen near frames 5894, 5910 and 5916 for the scrape and the two notes. The pitched notes measured about 392 and 589 Hz. Both tolls sounded in the plaza. The ruins drone returned by 7018. On `city`, the first three melody notes measured about 523, 466 and 392 Hz, with the opening note back by 6796.

## Emulator observations

The thirteen controller routes below used the same 64 KiB cartridge in SMS Engine and Genesis Plus GX v1.7.4 20221128. GX used Master System II, NTSC-U at 59.922743 frames per second, BIOS and overscan disabled, and 44.1 kHz stereo. Frame numbers include startup. Each route ends with a reset and 100 more frames.

| Route | What both emulators showed |
|---|---|
| `tablet`, `gate` | Both clue orders reached the keeper without visiting the city or chamber. The gate route also took damage and recovered a heart. |
| `oldDoor`, `blocked` | The page explained one ring (1650) and two rings (1686). Holding Up east of the tablet left the traveler in the dungeon (1842). After rescue, the arch at the right side of the covered mural still blocked travel (4838). |
| `tabletChamber` | The lady spoke (2154), warned the traveler (2368) and transformed (2448). The hair struck (2643). Light freed her before the traveler learned Wind (4314). After collecting the page the traveler revealed the mural (5846–5893). The arch opened (5894–5918). Light left the bell silent (6334). Holding X with Wind gave one star (6496). A fresh cast gave two (6592). The bellringer confessed (6730). The south gate led back to the painting (7066). Both clues reached the keeper (8160). |
| `gateChamber` | After the gate clue and the Wind page, the traveler heard why the lady rang (5306), opened the passage (5612) and heard the bellringer ask for two casts of Wind (5980, 6016). After two tolls the lady said “I heard your two rings” (6772). The mural stayed open on reentry (7000). The keeper recognized both clues (7856). |
| `hint` | With one star (6496), the bellringer named Velis (6568) and asked for one more ring (6604). The star stayed after dismissal (6640). One more cast completed the reply (6770). The bellringer confessed (6872, 6908) and confirmed that Velis knew (6980). |
| `window` | With no cast, the star lasted 120 consecutive frames, GX 2992–3111 and SMS Engine 2993–3112. The demon hovered beside the lady. |
| `retry` | Walking south during the fight failed to leave the room. After a lost life, the traveler tried again, freed the lady (4722) and walked out (4892). |
| `city` | The traveler stood at the south gate through a complete loop of the city music. The bell and bellringer stayed in place. |
| `oneToll` | The open passage and first star survived a lost life at the bridge patrol (7778, 8156). The second toll moved the bellringer (8264). After losing the remaining lives (10156), Z restarted at the village (10292). |
| `loss`, `cross` | Holding Z through defeat required a release and fresh press. The forest crossing, held landing, return and reset still worked. |

The dialogue rows matched in all 11 checks of the Wind page, the rescue and the bellringer’s instructions, confession and confirmation. Across all scenes, 178 of 340 full frames matched pixel for pixel at the same frame number after rounding channels to the Master System palette. The city transfer showed a dark blue frame at 6064 in GX and a black frame at 6065 in SMS Engine. Both showed the city by 6066. Comparing each GX frame from 2988 through 3115 to the following SMS Engine frame gave 109 exact matches out of 128. Moving sprites and ambient animation still differed in some captures.

## Cartridge budget

The dialogue and compiler changes were built on `68dc9cbf`. The [game](../../romkit/examples/grimoires/cmd/main.go) SHA-256 was `65afb8271d9fdcb005595b0ab1705152f1b7a04f71cb229ddef4f6ce8ce9f32e`. The [manifest](../../romkit/examples/grimoires/smsengine.json) SHA-256 was `5823aaa173e6fc46eff593e5128ba4bfe400f24fc34b7803923147d4b5e5f21f`. Two clean builds produced identical exports and 65,536-byte images with checksum `c048` and SHA-256 `7b9d7a3bac04cc9f473bd0ba2d9f8c1ab32e8fec69d71d48e307eee5def11055`.

| Resource | Measured use |
|---|---|
| Fixed banks | 25,090 bytes of code, 6,879 resident bytes and a 40-byte directory. 743 bytes free. |
| Switched banks | 621 and 7,066 bytes free. |
| RAM | 2,956 static bytes and 126 bytes of stack. |
| Background | 427 editable patterns plus 17 generated, 14,208 bytes. Four of 448 slots free. |
| Sprites | The city uses slots 0–9. The extended whips use up to 44 of 64 slots and eight sprites on the busiest scanline. |

The revised dialogue initially exceeded fixed space by 108 bytes. [Startup](../../internal/romkit/rombuild/gocompile/runtime.go) already clears static RAM. For nonzero initial values up to 255, writing just the low byte saved 851 bytes across the cartridge. Larger values still use word stores. The [compiler test](../../internal/romkit/rombuild/gocompile/compiler_test.go) starts with nonzero RAM and verifies zero, 255, 256 and a boolean on the emulated Z80.

In the earlier passage build, sharing a single upload loop for background and sprite patterns saved 175 bytes. Adding the fifth map initially exceeded the fixed space by 219 bytes. Comparing a byte with a constant using `LD A,L` and `CP n` for `==`, `!=`, `<` and `>=` saved 645 bytes. Word and reversed comparisons keep their previous implementation. The [compiler tests](../../internal/romkit/rombuild/gocompile/compiler_test.go) and [execution tests](../../internal/romkit/rombuild/go_integration_test.go) cover the change.

A local instrumented run used the two direct routes, both chamber routes, retry, the vulnerability window, a return after one toll, the bellringer’s one-star reminder and the forest crossing with 0–15 idle frames before each. The longest sampled update took 52,821 of 59,736 T-states. The last video write outside transfers reached 17,601 T-states, below the regression bound of 20,381 but beyond [nominal VBlank](98-return-journey.md#limits). The traces exclude startup and restart. Physical hardware remains untested.

## Standalone playtest check

The playtest archive contained only `Grimoires.sms` and a copy of the player card named `Controls.md`. The extracted ROM matched the clean build. In **Play** under Xvfb the traveler walked north. Closing and reopening the cartridge returned the traveler to the village entrance.

## Sound editor check

On Linux under Xvfb, **Sound → Editor** showed the six-step Passage and 17-step Winter City. **Build & Play** reached the village and produced the same image as the CLI.

After [changing Bell step 7](../../romkit/examples/grimoires/README.md#change-the-bell-sound) in a disposable copy, saving and reopening, the desktop editor showed Tone 2 period 428 instead of 214. Build & Play booted the edited cartridge. The desktop and CLI images matched and only the two period bytes and cartridge checksum changed. The edited checksum was `c05b` and SHA-256 was `d0523caf4031e99f54b696bac793d1af7530145451b4b19bc31c55d0c7b9f87d`.

Replaying `tabletChamber` on the edited build lowered the note from 522.7 to 261.4 Hz in both tolls. In the GX recording, compare frames 28–33 after each onset near 6364 and 6496. The images at 100, 5918, 6114, 6496, 6592 and 6730 stayed identical to the original in each emulator. The [bell regression test](../../internal/romkit/rombuild/grimoires_bell_test.go) checks the continuing melody. The example keeps the original pitch.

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
east='right:104 wait:6 up:24 wait:28'
west='left:104 wait:6'
square='up:72 wait:6 right:56 wait:6 up:8 wait:6'
leaveCity='down:24 wait:28'
toGate='left:72 wait:6 down:56 wait:6'
oldDoor="$page right:24 wait:6 up:70 wait:20"
blocked="$win $climb $east"
entrance="$open $east"
silent="$entrance $square"
zero="$silent $turn $cast $turn"
one="$zero 2:112 wait:20"
two="$one 2:8 wait:88"
confession="$two $cast $watch $tap $tap $tap $tap $tap"
back="$confession $toGate $leaveCity"
homeward="$west $descend down:84 wait:10 left:52 wait:10"
keeper="left:32 wait:6 $turn $cast $tap up:40 wait:6 left:84 wait:10 up:8 wait:6 $tap $tap $tap"
tabletDetour="$back $homeward $village $keeper"
escape="$one left:56 wait:6 down:80 wait:6 $leaveCity $west $descend"
spent="$escape down:84 wait:10 right:68 wait:480 right:52 wait:10 up:84 wait:10 up:24 wait:36"
retryOne="$spent $climb $east $square"
retryBell="$retryOne left:8 wait:6 2:8 wait:88 down:24 wait:6 right:24 wait:6 up:8 wait:6 $tap $tap $tap"
againAfterLoss="$retryBell $toGate $leaveCity $homeward"
restart="$againAfterLoss left:24 wait:28 down:16 wait:6 left:224 wait:6 $dead $dead wait:72 $tap wait:100"
fromPage="left:8 wait:6 down:48 wait:6 left:136 wait:6 up:88 wait:6 $cast up:24 wait:28"
battleRun="$talk $dodge right:96 wait:4 $next right:72 wait:4 $last right:48 wait:4 2:8 wait:134"
gateRescue="$gate $approach $study $learn $fromPage $battleRun"
gateOpen="$gateRescue 1:8 wait:40 right:20 wait:12 up:28 wait:12 $turn $cast wait:120"
listen="$gateOpen $east up:72 wait:6 right:72 wait:6 up:8 wait:6 $tap $tap $tap"
gateReply="$listen left:16 wait:6 $cast wait:48 $cast $watch $tap $tap $tap $toGate $leaveCity"
heard="$gateReply $west down:16 wait:6 right:24 wait:6 up:8 wait:6 $tap"
returnAisle="$tap wait:12 left:24 wait:6 down:40 wait:6 down:24 wait:28 up:24 wait:56"
keepEnd="left:32 wait:6 up:40 wait:6 left:84 wait:10 up:8 wait:6 $tap $tap $tap"
gateDetour="$heard $returnAisle $backToPath $village $keepEnd"
alone="$entrance wait:900"
hint="$one right:16 wait:6 up:8 wait:6 $tap $tap $tap left:16 wait:6 2:8 wait:100 $watch $tap $tap $tap $tap $tap"

replayJourney tabletChamber "$tabletDetour" 1542 2066 2102 2154 2187 2223 2259 2295 2331 2368 2408 2426 2448 2470 2560 2643 3000 3108 3624 4239 4314 4377 4522 4602 4690 5160 5270 5660 5792 5812 5846 5890 5893 5894 5900 5902 5908 5910 5918 5952 6062 6063 6064 6065 6066 6067 6114 6268 6334 6364 6496 6592 6710 6730 6766 6838 6874 7066 7288 7420 7480 7650 8030 8120 8160 8204 8304
replayJourney gateChamber "$gateDetour" 808 1562 1942 2486 2800 3220 3410 3770 4560 5306 5612 5774 5980 6016 6052 6150 6310 6400 6560 6772 7000 7250 7532 7820 7856 7892 7992
replayJourney oneToll "$restart" 6114 6496 6700 6920 7220 7590 7778 8156 8264 8412 8448 8640 9020 9500 9844 10080 10156 10292 10392
replayJourney oldDoor "$oldDoor" 1650 1686 1718 1780 1842 1942
replayJourney blocked "$blocked" 4522 4676 4786 4838 4938
replayJourney city "$alone" 5894 5910 6066 6114 6380 6554 6775 6960 7014 7114
replayJourney tablet "$directTablet" 1542 2486 2522 2718 2920 2958 3000 3100
replayJourney gate "$directGate" 808 1562 1638 1888 1942 2486 3420 3460 3502 3602
replayJourney window "$window" $(seq 2988 3116) 3148
replayJourney retry "$retry" 2470 2515 2591 2750 2892 2910 3010 3395 3570 3954 4168 4722 4772 4892 5026
replayJourney loss "$loss" 324 778 1238 1698 1812 1918
replayJourney cross "$cross" 272 273 274 275 276 324 376 476
replayJourney hint "$hint" 5150 5180 5210 5250 5290 6114 6496 6568 6604 6640 6770 6872 6908 6980 7016 7116
SMS_REPLAY_DIR="$work" go test -count=1 -timeout 12m -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```

</details>
