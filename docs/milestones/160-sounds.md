# 160. Hear the last light

[Roadmap](../roadmaps/v1.24.0.md#160-sounds) · [Lesson 6](../guides/red-suns/06-sounds.md) · [Entities prerequisite](159-entities.md) · [Sounds checkpoint](../../romkit/examples/redsuns/checkpoints/06-sounds.json)

**Complete.** The [playable copy](../../romkit/examples/redsuns/README.md#escape-all-three-planets) binds five saved effects to the three-planet game. The [copy command](../../romkit/examples/redsuns/sound.go) checks each name and rejects looping effects. [Game events](../../romkit/examples/redsuns/maps/cmd/game.go) start one-shots. [The frame loop](../../romkit/examples/redsuns/maps/cmd/sound.go) advances the PSG during gameplay, retry prompts and flight. A new event replaces the previous effect.

## Workspace checks

Used SMS Engine from `8e77a938` with the Lesson 6 example changes, Go 1.27.4, Linux amd64, Xvfb at 1160 × 820, `EGL_PLATFORM=x11`, software rendering and a private library. The tree for `romkit/examples/redsuns` was `fc5175ef4f2e7fec1121579cd6e88e2d995934a59cc3ae7f2b669fce34a9bcc2`.

- Started from the Entities checkpoint and starter source. Created all five effects in the desktop editor. The six-frame Hold on Warning carried Tone 1 through the gap. Updating attenuation to 15 restored the gap in the waveform and Piano Roll.
- Saved, closed and reopened. Auditioned each card with Space. All five previews finished. Checked Launch using **Play selected step**, **Play selected channel** and full playback. The parsed Sounds checkpoint matches the saved project. Removing only `sound` reproduces Lesson 5.
- Published all five under their card names. Compared each snapshot to the source. In another starter project, searched for `warn`, previewed Warning and chose **Import and edit**. Saved a 12-frame first pulse. The import lasted 28 frames while the source and publication stayed at 26.
- Reviewed [ten looping GIFs](../guides/red-suns/images/06-sounds/) against the steps. Eight use the desktop, including **Build & Play**. Two use SMS Engine frames from the desktop-built image at 3× scale. Checked pointer positions, typed keys, click and release labels, frame delays and controller state. The labels sit below the controls. Each first frame lasts at least 1.3 seconds and each result at least 1.55 seconds.

## Listening

Listened separately to the [editor previews](../guides/red-suns/audio/06-sounds/effects.wav) and to excerpts of the running cartridge from SMS Engine and Genesis Plus GX. The ration made a short, broken crunch. Oxygen gave a longer, brighter hiss that faded. The gap separated two clear warning beeps, the second higher. Contact sounded like a sharp hit with a low tail. Launch sounded rough at first, rose in pitch and cut to silence before Shoal.

The guide’s WAV joins the original `Effect.Preview()` streams in that order, taking one of the identical stereo channels at 44.1 kHz and padding each effect with 0.25 seconds before and 0.35 seconds after. For the listening comparison the game excerpts were level-adjusted and resampled separately. No physical speaker, console or volume calibration test was performed.

## Cartridge and checks

From the repository root, build in new directories. The [automated tests](../../romkit/examples/redsuns/maps/sound_test.go) also check missing names, reordered cards, a looping cue, silent early launch, contact, the gap in the warning and a sustained launch press.

```sh
example=romkit/examples/redsuns
check=.agents/skills/validate-rom/scripts/check.py
mkdir -p romkit/build
work=$(mktemp -d romkit/build/sounds.XXXXXX)
for copy in a b; do
 go run ./romkit/examples/redsuns/maps -sounds "$example/checkpoints/06-sounds.json" "$work/$copy"
 go run ./cmd/smsengine-cli rom build -o "$work/$copy.sms" "$work/$copy/smsengine.json"
done
cmp "$work/a.sms" "$work/b.sms"
cmp "$work/a/cmd/manifest_assets.go" "$example/maps/cmd/manifest_assets.go"
python3 "$check" --kit "$work/a.sms"
go vet ./...
CGO_ENABLED=0 go test -v -count=1 ./romkit/examples/redsuns/maps
go test -short -tags smsrom ./romkit/examples/redsuns/...
go test -tags 'smsrom probe' ./romkit/examples/redsuns/maps/cmd
go test -tags 'smsrom quiet' ./romkit/examples/redsuns/maps/cmd
CGO_ENABLED=0 go test -count=1 ./internal/romkit ./internal/romkit/sound ./internal/playback
go test -count=1 ./romkit/examples/redsuns ./romkit/examples -run '^Test(RedSuns|ExampleAssetDeclarationsAreCurrent|ExampleSoundsMatchBundledLibrary)'
export EGL_PLATFORM=x11 LIBGL_ALWAYS_SOFTWARE=1 LP_NUM_THREADS=4
xvfb-run -a -s '-screen 0 1280x960x24' go test -count=1 ./internal/smsengine/gui/editor/sound
xvfb-run -a -s '-screen 0 1280x960x24' go test -short ./...
```

The tests, both command builds and Go vet passed. Two clean builds, **Build & Play** and an independent copy with only `cmd/` and `smsengine.json` produced the same 32,768-byte image. SHA-256 was `e8ae8806efbcf44b1d1dd73584c253d2ba69061e5f91969303f2d36f2b6f8285`, kit checksum `71c2`. The linker reported 7,773 bytes of code and 20,845 bytes of assets, leaving 4,134 of 32,752 usable bytes. Static RAM used 95 bytes with an 88-byte stack budget. The five exports add 86 bytes. The 425 patterns and sprite layouts are unchanged.

The [silent implementation](../../romkit/examples/redsuns/maps/cmd/quiet.go) keeps the earlier lessons independent of sound assets. Sharing frame calls changed their image hashes. The rebuilt map probe was `07f0d9d3fe03d6980991d6474837e324e458a90d8b327d62b7b0cfc075cadde9` and the silent crew was `cd61fe93f299a82e78839e044f0da009da9abe87aff371c482ef1a73aeb7ae5f`. Both passed their route tests. In Genesis Plus GX the silent crew produced zero audio and matched all 15 sampled screens of the forward journey with sounds.

## Independent replay and measurements

Ran [check.py](../../.agents/skills/validate-rom/scripts/check.py) with Genesis Plus GX v1.7.4 20221128, core SHA-256 `40791618c03ea3f1fa04d925835b10671c8429c5ff9919ef58401303c57df920`. Master System II, NTSC-U, 59.922743 frames per second, BIOS and overscan disabled. Continue in the same terminal. Each run starts fresh. Durations count frames and `1` holds Button 1.

```sh
python3 "$check" --kit "$work/a.sms" --out "$work/reset"
enter="wait:100 1:4 wait:140 1:4 wait:4"
c="$enter right:32 up:40 right:136 down:80 left:168 up:40 wait:10 1:4 wait:160"
s="right:24 up:104 right:136 down:56 wait:64 down:32 right:24 down:16 left:184 wait:10 1:4 wait:160"
i="down:32 right:88 down:16 wait:108 right:96 up:96 down:16 left:96 up:16 left:56 down:48 left:32 wait:10 1:4 wait:300"
revC="$enter down:40 right:168 up:80 left:136 down:40 left:32 wait:10 1:4 wait:196"
revS="right:184 up:16 left:24 up:88 left:136 down:104 left:24 wait:10 1:4 wait:244"
revI="right:32 up:48 right:56 down:16 right:96 up:16 down:96 left:96 up:16 left:88 up:32 wait:10 1:4 wait:300"
replay() {
    destination=$1
    route=$2
    shift 2
    python3 "$check" --kit "$work/a.sms" --out "$work/$destination" --route "$route" --capture "$@"
}
replay journey "$c $s $i" 244 330 468 755 860 922 1064 1340 1570 1736 1862 2180 2444 2560 2750
replay reverse "$revC $revS $revI" 550 958 1540 1792 2275 2390 2620 2698
replay caught "$enter right:32 up:40 right:80 down:32 wait:160 1:4 wait:50" 330 428 557 624
replay late "$enter right:32 up:40 right:136 down:80 left:168 up:40 wait:1100 1:120 wait:140" 755 1700 1730 1760 1780 1840 1860 1920 2020
replay timeout "$enter wait:1800 1:4 wait:50" 1720 1996 2048 2100
```

The opening Earth frames at 100 and 200 matched across reset and the samples were silent. Both emulators reached **HOME** on the forward and reverse routes at frames 2750 and 2698. Each planet had two pickup sounds and one launch. Retrying after **CAUGHT** or **TOO LATE** restored **GET BOTH**.

The following are inclusive frame windows, using the late run except for Contact. SMS Engine windows include any nonzero sample in a frame. For Genesis Plus GX, split the first channel’s 44.1 kHz samples across the reported frame count and count blocks with a standard deviation above 45 PCM16 units. Block boundaries can straddle writes. The step tables give the authored durations.

| Event | SMS Engine | Genesis Plus GX |
|---|---|---|
| Ration | 326–329, 331–335 | 326–329, 331–335 |
| Oxygen | 462–486 | 462–485 |
| Warning | 1707–1717, 1723–1733 | 1706–1717, 1722–1733 |
| Contact | 415–429 | 415–429 |
| Launch | 1859–1899 | 1859–1899 |

The timeout run contained just the same two warning pulses. On the late run, holding Button 1 for 120 frames started one launch. Audio stopped while the button was still down. The new landing at 2020 was quiet. In a separate copy, extending the fourth Launch step to 20 frames changed only `launch.psg` among the exports. The cartridge SHA-256 became `5728acd835ac189881d101f7fdf4983caa5fb339d1d37602a2979081b19fa806`. Replaying `$c` in Genesis Plus GX moved the end of the first launch from frame 809 to 819 while images at 755, 860 and 922 stayed identical.

All ROM images, raw exports and replay captures stayed outside Git. The [full course walkthrough](../roadmaps/v1.24.0.md#161-follow-the-course-and-fly-home) remains a separate milestone.
