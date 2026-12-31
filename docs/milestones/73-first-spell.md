# Milestone 73 — Recover the first spell

Complete after [the ceremony](72-keeper.md). [Roadmap](../roadmaps/v1.12.0.md#73-recover-the-first-spell) · [Controller walkthrough](../../romkit/examples/grimoires/README.md#learn-light)

## Quest and artwork

The [cartridge](../../romkit/examples/grimoires/cmd/main.go) samples both buttons every frame. Interact while facing the pedestal from an adjacent cell. An early visit gives a clue. After the ceremony, collecting the page hides its sprite, plays the chime and teaches Light. The keeper now directs the player east.

After learning Light, Button 2 triggers a 24-frame cast. A star grows and fades above the traveler while two sparks rise from the shoulders. Each of the six stages lasts four frames. The Light cue borrows tone 2 for those same 24 frames. The animation countdown blocks new casts until the final frame completes. A held button must be released before another cast. A fresh press at columns 26–28, rows 13–16 reveals Velis. On frame nine the game begins copying patterns 124–128 into arch slots 64–68, one per frame. The map retains the original priority, collision and palette selections. The keeper admits erasing the name to hide the traveler. The book, spell and discovery last until reset.

## Verification

Run from the repository root with Go 1.27.4 on linux/amd64.

```sh
go test -count=1 -v ./romkit/examples/grimoires ./romkit/examples -run '^Test(GrimoiresBanked|VillageAudioLoop|ExampleTileSetsMatchBundledLibrary)$'
```

- Two clean builds matched. Code uses 10,847 bytes, assets 8,660 and the header 16, leaving 13,245 bytes in the 32 KiB cartridge.
- The [controller replay](../../romkit/examples/grimoires/game_test.go) visited the gate before learning, examined the page early, completed the ceremony and recovered the page. It retried the pickup, cast elsewhere, revealed the inscription, cast again and walked through the gate. Pixel checks verified all six star patterns, both side sparks at peak brightness, the changed conversation and persistent arch. Reset restored the page, initial arch and early clue.
- The [PSG trace](../../romkit/examples/grimoires/audio_test.go) compared an identical route with and without the pickup presses. Only tone 2 changed during the 36-frame pickup chime and each 24-frame Light cue. Presses on frames 0 and 24 played two complete casts. Taps on frames 3, 12 and 22 and a hold from frame 47 produced no extra cue. Holding Button 1 and trying again after closing the panels produced no second cue.
- SMS Engine Build & Play under Xvfb on MARCIO-DIAS with process-local `EGL_PLATFORM=x11` produced the same ROM as the CLI. The full controller route ran in the machine test and independently in Genesis Plus GX (Ubuntu libretro 1.7.4+git20221128-2build1). Of 1,062 NTSC frames, captures at 503, 813 and 1,031 showed the spell, [inscription](../images/grimoires-light.png) and final conversation. Physical hardware, a first-time player and a full desktop walkthrough remain unverified.
