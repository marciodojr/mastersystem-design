# 124. Try two spells on two buttons

[Roadmap](../roadmaps/v1.20.0.md#124-try-two-spells-on-two-buttons) · [Prototype and tests](../../patches/grimoires-124.patch) · [Pillar baseline](107-dungeon-fragment.md#cartridge-measurements) · [Tiles review](123-end-to-end.md)

**Decision for the Wind page.** Hold Button 1 (Z) for 24 consecutive updates, about 0.4 seconds, while standing still with nothing to examine. Release before turning another page. Button 2 (X) casts the displayed spell on a fresh press. The D-pad still walks and turns. No menu or button combination is needed.

The [disposable build](#build-and-play) starts with the book and both spells. Read the name beside the hearts. Try Wind at the eastern arch, switch back to Light, then cast again. Only Light reveals Velis. A star after WIND and the existing page chime acknowledge the test cast. Wind’s own animation, sound, pickup, push and curtain interaction are later milestones. The bundled game still starts without the book.

## What the controller tests showed

| Input | Result in SMS Engine |
|---|---|
| Hold Z for 23 updates, then release | Light stays selected. |
| Hold for 24, then release, or hold well past 48 | Exactly one turn. The next fresh hold turns back. |
| Hold Z to speak to the keeper and again to close his answer | The dialogue advances once per press. Wind stays selected. |
| Press Z and X together, or press X partway through a hold | The selected spell casts. Keeping Z down cannot turn a page afterward. |
| Press Z during Light or X during Wind, then keep holding | No deferred turn or second cast when the 24-update cast ends. |
| Start walking through the east exit during a hold | Movement cancels the turn. A completed selection survives both crossings. Reset selects Light. |

The test sends controller states through Port 1 and checks the displayed letters, cast marker and dialogue against the project patterns. The Xvfb desktop check used `EGL_PLATFORM=x11` and keyboard Z/X in **SMS Engine → Play**. It showed Light, Wind, the Wind marker and then Light’s star above the traveler. Physical controllers, hardware video timing and the feel of the hold for first-time players remain untested.

## Budget and timing

Two builds from separate copies at `98da2441` plus the patch produced the same 65,536 bytes. The banked header check returned `7e73`. SHA-256 is `7902dc938ac671a5a7e4e3fdce76ffe875d2efea246940dc81bf75e47b1aff0e`.

| Build | Code bytes | Fixed bytes free | Static RAM | Stack bound | Background slots free |
|---|---:|---:|---:|---:|---:|
| Original | 17,690 | 10,377 | 816 | 98 | 126 |
| Two spells | 18,980 | 9,087 | 822 | 102 | 126 |

The exports were identical. Resident assets use 4,660 bytes, the directory uses 25 and the two switched banks have 1,419 and 14,831 bytes free. The prototype adds no patterns.

The first attempts wrote the spell label late or delayed the first visible room frame. A chamber transfer also reached 59,808 T-states. Both names share their second letter, so a turn now changes only four tiles. When the label, a reveal or dialogue needs video time, the game can postpone the fountain or torch refresh. It restores the full label before showing a destination.

The [ready-VBlank trace](../../romkit/examples/grimoires/audio_test.go) in the prototype test varies the starting delay from 0 to 15 updates and reaches the chamber and back. The longest interval between polls was 55,968 T-states against a 59,736 frame budget. The latest non-transfer video write was 19,216 against the existing 20,381 regression limit. This still exceeds the [nominal 15,960 blanking interval](98-return-journey.md#limits). With the Wind grant disabled, all six Grimoires and village audio tests passed, including the original quest, image and PSG checks.

## Build and play

From the repository root, apply the patch only inside a fresh export. Keep this shell for the route checks.

```sh
root=$PWD
work=$(mktemp -d)
git archive 98da2441 -- cmd internal romkit go.mod go.sum | tar -xf - -C "$work"
(
  set -e
  cd "$work"
  git apply "$root/patches/grimoires-124.patch"
  go test -count=1 -v ./internal/romkit/rombuild -run '^(TestTwoSpells|TestGrimoiresDungeonBudget)$'
  go run ./cmd/smsengine-cli rom build -o game.sms romkit/examples/grimoires/smsengine.json
)
check="$root/.agents/skills/validate-rom/scripts/check.py"
python3 "$check" --banked --expect-kib 64 "$work/game.sms"
go run ./cmd/smsengine rom play "$work/game.sms"
```

## Replay the same cartridge

Genesis Plus GX v1.7.4 20221128 ran as Master System II, NTSC-U, BIOS and overscan off. SMS Engine used its default machine. At SMS color precision 68 of 84 sampled frames matched at the same frame number. The other 16 showed differences during room transfers, movement, animation, dialogue or changes to the spell label. For example, the forest transfer blank was frame 310 in GX and 311 in SMS Engine with Wind selected. Both showed the forest with Wind at 312. Both preserved the dark gate after Wind, showed Velis after Light and returned to Light after reset.

```sh
runRoute() {
  name=$1
  route=$2
  shift 2
  python3 "$check" --banked --expect-kib 64 "$work/game.sms" \
    --out "$work/$name" --route "$route" --capture "$@"
}
runRoute turn 'wait:100 1:12 wait:8 1:60 wait:10 2:36 wait:10 1:30 wait:10 2:36 wait:10 reset:100' 100 116 142 143 144 145 146 147 148 179 190 191 192 193 195 204 214 215 216 226 235 245 259 262 270 276 280 289 290 291 301 302 303 312 422
runRoute keeper 'wait:100 1:30 wait:6 up:32 wait:6 left:8 wait:6 up:40 wait:6 right:16 wait:6 up:8 wait:6 1:60 wait:8 1:60 wait:8 2:8 wait:28 reset:100' 100 136 270 310 336 349 350 351 396 416 440 542
runRoute cross 'wait:100 1:30 wait:6 up:32 wait:6 right:128 wait:6 right:24 wait:28 left:24 wait:28 reset:100' 100 136 308 309 310 311 312 314 360 361 362 363 364 365 412 512
runRoute gate 'wait:100 1:30 wait:6 up:32 wait:6 right:96 wait:6 up:16 wait:6 2:8 wait:28 1:30 wait:6 2:8 wait:36 1:34 wait:6 reset:100' 100 292 300 308 328 368 386 400 406 430 448 548
runRoute road 'wait:100 up:32 wait:6 right:128 wait:6 right:24 wait:28 left:24 wait:28 reset:100' 100 272 273 274 275 276 324 376 476
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```

To replay the original progression with the prototype controls dormant, finish the comparisons first. Change only the startup grant in the exported copy.

```sh
(
  cd "$work" &&
  sed -i 's/var hasWind bool = true/var hasWind bool = false/' romkit/examples/grimoires/cmd/main.go &&
  go test -count=1 -v ./romkit/examples/grimoires -run '^(TestGrimoires|TestVillageAudioLoop)'
)
```
