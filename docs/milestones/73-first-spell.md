# Milestone 73 — Recover the first spell

Complete after [the ceremony](72-keeper.md). [Roadmap](../roadmaps/v1.12.0.md#73-recover-the-first-spell) · [Controller walkthrough](../../romkit/examples/grimoires/README.md#learn-light)

## Quest and artwork

The [cartridge](../../romkit/examples/grimoires/cmd/main.go) samples both buttons every frame. Interact while facing the pedestal from an adjacent cell. An early visit gives a clue. After the ceremony, collecting the page hides its sprite, plays the chime and teaches Light. The keeper now directs the player east.

Button 2 makes a brief spark after learning Light. A fresh press at columns 26–28, rows 13–16 reveals Velis. Over five frames the game uploads patterns 124–128 into arch slots 64–68. The map retains the original priority, collision and palette selections. The keeper admits erasing the name to hide the traveler. The book, spell and discovery last until reset.

## Verification

Run from the repository root with Go 1.27.4 on linux/amd64.

```sh
go test -count=1 -v ./internal/romkit/rombuild -run '^Test(GrimoiresVillage|VillageAudioLoop|ExampleTileSetsMatchBundledLibrary)$'
```

- Two clean builds matched. Code uses 9,864 bytes, assets 8,414 and the header 16, leaving 14,474 bytes in the 32 KiB cartridge.
- The [controller replay](../../internal/romkit/rombuild/grimoires_test.go) visited the gate before learning, examined the page early, completed the ceremony and recovered the page. It retried the pickup, cast elsewhere, revealed the inscription, cast again and walked through the gate. Pixel checks verified the changed conversation and persistent arch. Reset restored the page, initial arch and early clue.
- The [PSG trace](../../internal/romkit/rombuild/tracks_test.go) compared an identical route with and without the pickup presses. Only tone 2 changed during the 36-frame chime. Holding Button 1 and trying again after closing the panels produced no second cue.
- SMS Engine Build & Play under Xvfb on MARCIO-DIAS with process-local `EGL_PLATFORM=x11` produced the same ROM as the CLI. The full controller route ran in the machine test and independently in Genesis Plus GX (Ubuntu libretro 1.7.4+git20221128-2build1). Of 1,062 NTSC frames, captures at 503, 813 and 1,031 showed the spell, [inscription](../images/grimoires-light.png) and final conversation. Physical hardware, a first-time player and a full desktop walkthrough remain unverified.
