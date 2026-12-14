# 98. Playtest the return journey

[Roadmap](../roadmaps/v1.16.0.md#98-playtest-the-return-journey) · [Controls and route](../../romkit/examples/grimoires/README.md#find-the-hidden-chamber) · [Art direction](../games/grimoires/art-direction.md)

## Player feedback

Players found the [original chamber](97-hidden-chamber.md) on their own. Feedback on the mural was that the boy and man did not resemble the traveler and keeper. One player suggested a boss fight followed by casting Light to reveal the mural. Keep that idea for a later release. The chamber remains safe.

The revised game requires reading the tablet. A light above the carving marks the change. The [new mural](../games/grimoires/art-direction.md#the-mural-in-tiles) repeats the traveler’s scarf and silver hair and the keeper’s beard and pale robe.

In the follow-up playtest, players read the tablet, opened the passage and found their way back. They recognized both the traveler and the keeper in the revised mural. This resolves the reported resemblance problem. The group report did not describe individual detours or further interpretations of the story.

**Help received.** Players opened the passage and returned without hints. No other assistance was reported. Keep the visual cue and the revised figures.

## Running a first-time session

Start the game directly with `go run ./cmd/smsengine play "$work/game.sms"` after the build step in [Reproduce the captures](#reproduce-the-captures). Show only the game. Give the player the arrow keys, Z and X and let them explore. Afterward ask what changed, where they went next and what they thought happened in the painting. Record any hints separately from unaided actions.

## Route checks

Use the directions to walk, **Z** (Button 1) to read and dismiss the tablet at (24, 10), and **X** (Button 2) to cast Light. Cross back west and cast at (7, 5). Press **Up** there to enter. Press **Down** at (15, 20) to return. Either clue order still works without the chamber.

SMS Engine at this revision (default machine, direct ROM boot) and Genesis Plus GX v1.7.4 20221128 (SMS II, NTSC-U, BIOS and overscan disabled) ran the same inputs. The four quest routes reached the keeper. Each detour visited twice. Frame numbers count from one and include the last 100 frames after reset.

| First clue | Visits | Frames | SMS Engine samples | GX stereo frames | Longest update in T-states |
|---|---:|---:|---:|---:|---:|
| Tablet | 0 | 3,100 | 2,281,436 | 2,281,437 | 51,492 |
| Tablet | 2 | 3,744 | 2,755,387 | 2,755,387 | 55,391 |
| Gate | 0 | 3,602 | 2,650,882 | 2,650,883 | 52,221 |
| Gate | 2 | 4,246 | 3,124,832 | 3,124,833 | 55,160 |
| Defeat and Z restart | 0 | 1,918 | 1,411,546 | 1,411,547 | Includes reboot |

- The original pre-tablet cast left the wall closed in both emulators (M97 route, frame 1,578). On the tablet-first detour the lintel glowed at 2,066, the door opened by 2,102 and the mural appeared by 2,154. A separate trip through forest thorns after opening the door allowed re-entry with two lives and no second cast.
- Across 55 captures, differences after reducing channels to two bits were confined to patrol positions and the blinking traveler. Each room change produced one uniform frame, four per direct route and eight per detour. Transition timing sometimes differed by one frame.
- The defeat run showed two lives at 778, one at 1,238 and YOU LOSE at 1,698. Releasing and pressing Z restarted the game with 13 blank frames during initialization. The village was visible at 1,812. Each run ended with the same image as frame 100 in its respective emulator.
- Both machines produced nonzero audio in each measured frame after frame 100 and before reset. The [audio test](../../internal/romkit/rombuild/tracks_test.go) compared PSG writes against waiting beside the open door. Four extra map transfers left the sequence unchanged.

At `0ebb933`, two fresh builds matched the hash below. Replaying all five routes in Genesis Plus GX reproduced all 55 captured frames and five WAV files byte for byte. SMS Engine reproduced its own 55 captured frames byte for byte and matched the previous audio sample counts. Direct playback opened in the village.

## Limits

Two clean builds produced 65,536 bytes, boot checksum `$6907` and SHA-256 `346485e9635e7013388419766c148a5e7413436acb4142c4641487b9892ddbd5`. Code uses 17,690 bytes, resident assets 4,660 and the directory 25. Fixed space remaining is 10,377 bytes. Bank 2 has 1,547 bytes free. The 1,553-byte chamber map occupies bank 3, leaving 14,831 bytes. Static RAM uses 816 bytes and the stack bound is 98. The 309 editable patterns and nine composites leave 130 of 448 background slots free.

A temporary ready-VBlank bus trace measured T-states between controller polls after the first 60 polls. Every quest interval fit within 59,736 NTSC T-states. Two intervals exceeded that during Z restart, including a 966,364 T-state initialization interval. The latest non-transfer VDP write reached 22,167 T-states, beyond the nominal 15,960 blanking window. As in [M95](95-switched-room-reads.md), visible results in emulators cannot establish safe hardware timing. BIOS boot and [physical cartridge tests](../implementation-plans/88-cartridge-layout.md#3-acceptance-evidence) remain unverified.

## Reproduce the captures

From the repository root at the M98 revision (parent `f0da631`), run the [game tests](../../internal/romkit/rombuild/grimoires_test.go) and the following Genesis Plus GX routes. The helper writes frames, audio and reports under the temporary directory. The table also includes measurements from separate local frame and timing probes.

```sh
go test -count=1 ./internal/romkit/rombuild -run '^(TestGrimoires|TestVillageAudioLoop)'
work=$(mktemp -d)
cp -R romkit/examples/grimoires/cmd romkit/examples/grimoires/smsengine.json "$work/"
go run ./cmd/smsengine-cli build -o "$work/game.sms" "$work/smsengine.json"
book='wait:100 up:32 wait:6 left:8 wait:6 up:40 wait:6 right:16 wait:6 up:8 wait:6
1:8 wait:28 1:8 wait:28 1:8 wait:28 left:16 wait:6 down:24 wait:6 left:48 wait:6
up:8 wait:6 1:8 wait:28 1:8 wait:28 1:8 wait:28 down:16 wait:6'
road="$book right:184 wait:6 right:24 wait:28 right:112 wait:6 2:8 wait:28
right:136 wait:6 up:16 wait:6 up:24 wait:28"
gate="$book right:152 wait:6 up:16 wait:6 2:8 wait:28 1:8 wait:28 down:16 wait:6
right:32 wait:6 right:24 wait:28 right:112 wait:6 2:8 wait:28 left:40 wait:6
down:16 wait:390 right:48 wait:6 down:16 wait:6 up:16 wait:6 right:144 wait:6
up:40 wait:6 2:8 wait:24 up:48 wait:6 down:88 wait:6 right:32 wait:6 up:16 wait:6 up:24 wait:28"
chamber='right:56 wait:6 up:96 wait:6 2:8 wait:28 up:24 wait:28 up:32 wait:8
down:32 wait:8 down:24 wait:28 up:24 wait:28 down:24 wait:28 down:88 wait:6 left:56 wait:6'
tablet='right:104 wait:6 2:8 wait:28 right:88 wait:6 up:56 wait:6 1:8 wait:28
1:8 wait:28 1:8 wait:28 1:8 wait:28 down:48 wait:6 left:192 wait:6'
returnTrip='left:24 wait:28
down:16 wait:6 left:224 wait:6 left:24 wait:28 left:32 wait:6 up:40 wait:6 left:88
wait:6 up:8 wait:6 1:8 wait:28 1:8 wait:28 1:8 wait:28'
finish='right:88 wait:6 down:24 wait:6 2:8 wait:28 1:8 wait:28 up:24 wait:6
left:88 wait:6 up:8 wait:6 1:8 wait:28 1:8 wait:28 1:8 wait:28'
hit='right:48 wait:6 down:16 wait:390'
replayJourney() {
  name=$1
  route=$2
  shift 2
  python3 .agents/skills/validate-rom/scripts/check.py --banked --expect-kib 64 \
    "$work/game.sms" --out "$work/$name" --route "$route reset:100" --capture 100 "$@"
}
replayJourney tablet "$road $tablet $returnTrip $finish" 1542 2486 2522 2718 2964 3100
replayJourney tablet-chamber "$road $tablet $chamber $returnTrip $finish" \
  1542 2066 2102 2154 2194 2286 2338 2390 3130 3166 3362 3608 3744
replayJourney gate "$gate $tablet $returnTrip" 808 1562 1638 1888 1942 2486 3430 3466 3602
replayJourney gate-chamber "$gate $tablet $chamber $returnTrip" \
  808 1562 1638 1888 1942 2486 3010 3046 3098 3138 3230 3282 3334 4074 4110 4246
replayJourney loss "wait:100 up:32 wait:6 right:128 wait:6 right:24 wait:28 $hit $hit
right:48 wait:6 down:16 1:390 wait:6 1:8 wait:100" 324 778 1238 1698 1812 1918
```
