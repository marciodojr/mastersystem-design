# Milestone 71 — Village audio

Complete for emulator playback. [Roadmap](../roadmaps/v1.12.0.md#71-play-village-music-and-sound-effects-together) · [Play and edit the village](../../romkit/examples/grimoires/README.md) · [Track API](../rom-development/20-go-rom-contract.md#concurrent-psg-tracks)

## Cartridge

Source revision `24555dbd81650ecd4ddf401d823b09dcc79ac3349ee2dcf697e64319edaed445`, Go 1.27.4 linux/amd64. Two clean builds matched. The 32 KiB ROM has SHA-256 `1fff47d70a30af59d7775982e7d3bf98b1d2f3a0bdc97405d85e3c5e4c8e6a75`. Code occupies 6,523 bytes, assets 7,294 and the header 16, leaving 18,935 bytes. The driver reserves 19 RAM bytes. Game globals including the water fade use 66 more, excluding stack.

```sh
go run ./cmd/smsengine-cli build -o romkit/build/grimoires.sms romkit/examples/grimoires/smsengine.json
go test -count=1 -v ./internal/romkit/rombuild ./romkit/examples/grimoires ./romkit/examples/golibraryroom -run 'Test(GrimoiresBanked|VillageAudioLoop|TrackPriorityAndResume|LibraryRoomROM)$'
```

## Playback checks

The [port trace](../../romkit/examples/grimoires/audio_test.go) compares 608 updates against music alone. The 576-frame score uses tone 0 for melody, 1 for bass and 2 for harmony. The 43-frame fountain loop uses noise on frames 540–599. The test plays the page chime on tone 2 for frames 560–595. Melody and bass stay aligned across the loop and harmony returns on frame 596. The game reserves this cue for milestone 73.

The longest measured interval including test controls was 2,570 Z80 T-states for the village tracks and 3,335 for the fade and tone-2 noise stress test. The full cartridge trace with VBlank ready peaked at 16,769 of 59,736 NTSC T-states after startup. These are observed maxima. The machine replay also passed movement, collision and sprite checks. Library Room passed with its existing single-effect driver.

On MARCIO-DIAS, SMS Engine at the revision above ran **Build & Play** under Xvfb with process-local `EGL_PLATFORM=x11`. The resulting ROM matched the CLI build. In a workspace copy, changing the first Village melody period to 300 survived save and reopen. Rebuilding changed the captured PCM near frame 10.

Genesis Plus GX (Ubuntu libretro 1.7.4+git20221128-2build1, amd64) ran the same ROM for 720 NTSC frames at 256×192. A local libretro harness captured stereo samples at 44.1 kHz and compared idle input with Up on frames 101–140 and Down on 170–209. The traveler moved and returned south. Audio diverged from idle near frame 135 as water entered the mix. Verification used samples and PSG writes without a listening review.

## Physical follow-up

- [ ] Load the matching build on a flash cartridge in an NTSC Master System II. Walk north and south past the fountain over two loops. Check for missing notes, stuck noise and movement stalls. Record console revision, cartridge, input and result before claiming hardware compatibility.
