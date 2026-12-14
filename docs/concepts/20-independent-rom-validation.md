# Checking a Master System ROM with Genesis Plus GX

When the Grimoires traveler first crossed into the forest, a replay in Genesis Plus GX showed the new map appearing **partway down the screen**. Looking only at the destination would have missed the problem. The game now starts the transfer at vertical blank, keeps the display off while it replaces the map and shows the destination with the traveler in place. The [forest crossing replay](../milestones/78-forest-crossing.md) recorded one blank frame in each direction.

That bug illustrates why we run the same cartridge in two emulators. This repository contains both the tools that produce game code and the machine that executes it. They can share a mistaken assumption about how much work fits between frames. A separate implementation gives us another way to catch it.

## What runs where?

[Genesis Plus GX](https://github.com/libretro/Genesis-Plus-GX) emulates several Sega systems, including the Master System. A **libretro core** is a library that runs the emulated machine. A **frontend** provides the ROM and controls, then receives video frames and audio samples. RetroArch is one frontend. Our optional [replay helper](../../.agents/skills/validate-rom/scripts/check.py) is a small frontend for scripted checks.

SMS Engine runs its own [Go emulator](../architecture.md). Genesis Plus GX is external to both the engine and the cartridge. Contributors who want the second opinion supply their own local core. Building a game, playing it in SMS Engine and running the ordinary Go tests require no Genesis Plus GX installation.

| Question | Evidence to collect | What remains open |
|---|---|---|
| Did we build the intended cartridge? | Compare two builds, record size and SHA-256, check the applicable header and checksum. | Identical builds can both contain the same bug. |
| Does the game work in SMS Engine? | Replay the affected action and check the screen, input, sound or state the change should affect. | A headless test leaves the desktop and speakers untested. |
| Does an independent implementation agree? | Replay the same image and controller sequence in Genesis Plus GX. Compare specific events. | Two emulators can agree and still differ from hardware. |
| Does it work on a console? | Record the exact image, console model, region, cartridge or flash cartridge, mapper and observed route. | Results apply to the configuration and behavior actually exercised. |

## Try a controlled comparison

Use the original **Go Fill** example. It turns every visible pixel green and produces no sound. This gives the comparison a clear expected result without an external game download. From the repository root, run the following commands with Go and Python 3.

```sh
work=$(mktemp -d)
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGoFillROM$'
go run ./cmd/smsengine-cli rom build -o "$work/fill.sms" romkit/examples/gofill/smsengine.json
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/fill.sms"
```

The [Go test](../../internal/romkit/rombuild/go_integration_test.go) builds twice and checks all 49,152 pixels using the project emulator. Compare its logged SHA-256 to the helper's digest. Matching digests connect that test to the file you will play. If they differ, check the source revision, local edits and asset exports before comparing screenshots.

The [kit writer](../../internal/romkit/rombuild/cartridge.go) currently produces 32,768 bytes. Its last 16 bytes begin with `TMR SEGA` at offset `0x7ff0`. The little-endian value at `0x7ffa` holds the low 16 bits of the sum of all preceding **payload** bytes, including padding and excluding the entire header. The last byte is `0x4c`. These are kit-specific checks. The [raw image loader](07-rom-images.md) also accepts other sizes and does not require this header. A checksum can miss compensating changes to different bytes. A digest identifies the contents for comparison even when the checksum stays the same.

### Run the same file independently

In RetroArch, load the Genesis Plus GX core and open the exact `fill.sms` from the previous step. Match the [project target](../architecture.md) with **Master System II** and **NTSC-U**. Disable BIOS startup, overscan, side cropping and video filters for this comparison. Start from a fresh boot without a saved state. The [core options reference](https://docs.libretro.com/library/genesis_plus_gx/) describes these hardware and display settings.

With the [Ubuntu core installed](../contributor-setup.md#install-genesis-plus-gx-for-rom-validation), run this in the same shell. Adding `--out` runs the game for 100 frames, resets the core and runs another 100 frames. The [ROM validation skill](../../.agents/skills/validate-rom/SKILL.md#independent-replay) covers custom routes and core paths.

```sh
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/fill.sms" --out "$work/replay"
```

Inspect `100.ppm` and `200.ppm` in the replay directory. Both should show one solid green 256 × 192 image. The first follows startup and the second follows core reset. The WAV should contain silence. The JSON report records the core version and hash, requested options served to the core, timing, route and ROM identity. A capture can succeed even when the screen is wrong.

## Move from a test screen to a game

For a game, choose a short action that could expose the suspected bug. The [Grimoires example](../../romkit/examples/grimoires/README.md#walk-to-the-forest) lets you test a crossing without completing the quest. Start from reset, walk to the east road, hold Right across the boundary, release it, then return. Compare the last village frame, the transfer, the first complete forest frame and the landing after a held direction. Record input durations in emulated frames. Different frontends can number the first frame differently, so align the input event before comparing frame counts.

For audio, a PSG register trace can show whether the score kept advancing while a spell borrowed a channel. A captured waveform can reveal an unexpected gap or a level change. Human listening tests answer whether the spell is easy to hear. Compare the same time windows at the same gain. Independent audio implementations can produce different samples for the same musical event.

If the results diverge, keep the first differing frame or audio interval, reduce the route and compare against a known working revision. Check region, mapping, controller bindings and display settings before assigning the problem to the ROM or emulator. Consult the [known limits](../compatibility/known-issues.md) and record any unresolved disagreement. A physical cartridge test remains a separate step.

Use the [ROM provenance policy](../../testdata/roms/README.md) for external fixtures. Keep ROMs and local replay outputs outside Git. Share a reproducible route and a hash when the image itself cannot be shared.
