# 161. Follow the course and fly home

[Roadmap](../roadmaps/v1.24.0.md#161-follow-the-course-and-fly-home) · [Six lessons](../guides/red-suns/README.md) · [Play the game](../../romkit/examples/redsuns/README.md#escape-all-three-planets) · [Release notes](../releases/v1.24.0.md)

**Complete.** The reader report and the independent checks below cover the course from the first palette through the return to Earth. Used game and editor revision `d0310c56` with this milestone’s documentation, comparison recording and replay tests. No changes to the reference game or its checkpoints.

## Play before Lesson 1

After the course replay, replaced the original one-planet project with the complete game generated from the Lesson 6 checkpoint at `01e7e2a9`. The [guide now opens with the game](../guides/red-suns/README.md#play-the-finished-game-first). The [comparison test](../../romkit/examples/redsuns/maps/sound_test.go) checks the parsed manifest, all four source files and generated Go declarations against a fresh Lesson 6 copy. The starter and all six checkpoints stayed unchanged.

- Opened the [complete project](../../romkit/examples/redsuns/complete-game/) from the repository root using the original guide command and used **Emulator → Build & Play**. Also opened a working copy with an empty private library. Two clean CLI builds, the course setup copy and desktop output matched the 32 KiB image [measured below](#reproduce-the-builds). No generator or library installation is needed to play.
- Replayed the forward route in SMS Engine and Genesis Plus GX with the settings below. Both reached **HOME** at frame 2750. The independent reset screens matched and the full route’s audio matched the earlier Lesson 6 capture. [Pixel checks](../../romkit/examples/redsuns/game_test.go) cover all 72 ship positions against the star field and wormhole, facing left, the first escape into Shoal, retry and moving the cylinder.
- Recorded the [235-frame introduction](../guides/red-suns/images/00-getting-started/journey.gif) from SMS Engine. The preview follows the forward route from Earth through Cinder and the west bridge, then cuts to Shard. The [24-frame turn](../guides/red-suns/images/04-sprites-and-animations/turn.gif) uses the route `wait:100 1:4 wait:140 left:16 wait:12 down:8 wait:8 right:16 wait:10`, starting the close-up on Cinder at 244. The labels show held inputs and releases.
- Re-recorded the [ten-frame palette preview](../guides/red-suns/images/01-palettes/preview.gif) in the complete project. Suit now shows a piece of the helmet at Tile 18 before switching to Stride A and B. In a separate build, changing Dusk ink A from red to cyan changed 4,097 red pixels to cyan on the first landing at frame 244 in Genesis Plus GX. All other pixels matched.

## Reader feedback

The first-time reader feedback relayed by the maintainer was that the tutorials worked as planned. No step requiring help was reported. Readers wanted to understand how the editor’s assets interact with Go. The [new walkthrough](../guides/red-suns/from-editor-to-go.md) follows one placement into the cartridge, then changes a rule in the source. It also shows where all six lessons enter the code.

The report was qualitative. The controller timings, library checks and results of the new exercise below come from separate verification. The readers did not report on the new supplement.

## From the starter to a portable game

Used Go 1.27.4 on Linux amd64, the [course setup](../guides/red-suns/README.md#set-up-your-own-copies) with an empty library, and a second starter for imports. The scripted pass reconstructed the lesson data from the instructions in order. It reused project-generated IDs, storage order and asset declarations from the checkpoints. Each intermediate project matched its checkpoint after parsing JSON. This checked the recipes separately from clicking through the interface.

| Lesson and earlier editor evidence | What the repeat check covered |
|---|---|
| [Palettes](155-palettes.md) | Converted the two columns of 16 RGB triples into SMS colors and assigned Dusk and Suit. |
| [Tiles](156-tiles.md) | Read every eight-pixel row. Compared 272 World, 20 Crew and 128 Terrain drawings, both palette slots, group names, bounds and pose flags. The 53, 8 and 61 groups matched. |
| [Maps](157-maps.md) | Rebuilt Base, Scenery and collision cell by cell from the coastline keys, stamp lists, pads, walls and bridges. Cinder, Shoal and Shard had 273, 308 and 283 solid cells. |
| [Sprites and animations](158-sprites-and-animations.md) | Assembled the eight poses at the documented offsets. Walk, Patrol and Walk left looped after 16, 32 and 16 ticks. |
| [Entities](159-entities.md) | Matched three definitions, their graphics, rewards and 8 × 8 hitboxes. All nine placements matched the coordinates in the guide. |
| [Sounds](160-sounds.md) | Rebuilt 15 steps across the five effects. Checked the tone periods, white noise settings, attenuation, silent updates and holds. |

In the private library, published and loaded two palettes, three Tile Sets and five effects through ROMKit. Compared the imported sheets, groups, color slots and pixels with the originals. Editing the loaded colors left the publications intact. Setting the imported Warning’s first step to 12 frames left the publication at 10. Reopened the imports project in SMS Engine.

Separately ran each lesson’s recovery commands with the [starter source](../../romkit/examples/redsuns/starter/cmd/). Opened and saved all six in SMS Engine with a separate empty library under Linux Xvfb, software rendering and `EGL_PLATFORM=x11`. All six still matched after saving. A copy of just the completed game’s `cmd/` and `smsengine.json` opened and built with no course catalog. Its cartridge matched the two clean builds.

Rendered the ten course Markdown pages locally at an 876-pixel reading width. All images loaded, all tables fit and local links resolved. Reviewed the labels and holds across the 59 looping GIFs, including the [turn demonstration](../../romkit/examples/redsuns/README.md#watch-the-astronaut-turn) linked from the introduction. The new comparison uses paired SMS Engine frames, with the same controller input shown under both screens. The flight and part of the wait are omitted.

## What changed in the experiment

Follow the [editor-to-Go exercise](../guides/red-suns/from-editor-to-go.md) on a fresh copy. Choose **Pause** before rebuilding an active game. Checked the desktop builds against the CLI and compared the exported files. The generated asset names stayed unchanged throughout.

| Edit | Change in the cartridge | Visible result |
|---|---|---|
| Move Cinder Food from (8, 9) to (10, 9) | Only byte 7, counting from 1, in `room1entities.bin` changed among the exports. The low byte went from 40 to 42, moving cell 296 to 298. | At the old cell the display still said **GET BOTH**. Two steps later it said **GET AIR**. |
| Change `interval` from 300 to 150 | The game code changed. All exported asset files stayed identical. | The last light and **TOO LATE** arrived twice as fast in emulated time. |

With both edits the image SHA-256 was `1ff5859321fda156b06c0ff57bfe08477f879814179aaa6127306b1492b6c9cc`. In both emulators the original and edited games showed different prompts at frame 336 and the same **GET AIR** at 369. At 1150 only the edited game showed **TOO LATE**. In SMS Engine the first crunch began at 326 and 354 respectively. The edited warning sounded at 957–967 and 973–983. These are emulated frames, independent of desktop rendering speed.

## Reproduce the builds

Start at the repository root. Follow [ROM provenance](../../testdata/roms/README.md) and the [ROM check procedure](../../.agents/skills/validate-rom/SKILL.md). The game uses project artwork and effects. Keep ROMs and captures out of Git.

```sh
work=$(mktemp -d)
example=romkit/examples/redsuns
check=.agents/skills/validate-rom/scripts/check.py
for copy in a b; do
    go run ./romkit/examples/redsuns/maps -sounds "$example/checkpoints/06-sounds.json" "$work/$copy"
    go run ./cmd/smsengine-cli rom build -o "$work/$copy.sms" "$work/$copy/smsengine.json"
done
cmp "$work/a.sms" "$work/b.sms"
cmp "$work/a/cmd/manifest_assets.go" "$example/maps/cmd/manifest_assets.go"
python3 "$check" --kit "$work/a.sms" --out "$work/reset"
CGO_ENABLED=0 go test -count=1 -v ./romkit/examples/redsuns/maps
go test -count=1 ./romkit/examples/redsuns ./romkit/examples -run '^Test(RedSuns|ExampleAssetDeclarationsAreCurrent)'
```

Both builds produced 32,768 bytes, checksum `71c2`, SHA-256 `e8ae8806efbcf44b1d1dd73584c253d2ba69061e5f91969303f2d36f2b6f8285`. The linker counted 7,773 bytes of code and 20,845 bytes of assets, leaving 4,134 of 32,752 usable bytes. Static RAM was 95 bytes with an 88-byte stack budget.

The 13,600-byte pattern export uses 425 of 448 slots. Crew occupies 17–36, Flight 37–48 and World 49–320. [Landing](../../romkit/examples/redsuns/maps/cmd/game.go) enables seven hardware sprites on Cinder and eight on Shoal and Shard. The [moving ship](../../romkit/examples/redsuns/maps/cmd/flight.go) uses ten with up to three on a scanline.

## Replay the routes

The [Lesson 6 input script](160-sounds.md#independent-replay-and-measurements) defines the forward, reverse, collision, timeout and held-launch routes. Ran them again on the finished game. For these extra checks, keep the same `work` and `check` values, then copy the definitions from `enter=` through the closing brace of `replay` in that script. Durations count video frames. Button 1 is **Z**.

```sh
replay scenes "$c $s $i" 100 130 175 244 330 468 755 840 922 1064 1340 1570 1650 1736 1862 2180 2444 2527 2560 2630 2750
replay again "$c $s $i 1:24 wait:80 1:6 wait:180" 2750 2774 2830 2910 3040
loaded="$enter right:32 up:40 right:136 down:80 left:168 up:40"
replay last "$loaded wait:1255 1:24 wait:165" 1999 2015 2180
replay expired "$loaded wait:1256 1:24 wait:165" 1999 2015 2180
```

| Check | Outcome in SMS Engine and Genesis Plus GX |
|---|---|
| Forward | Earth at 100, wormhole at 130 and Cinder at 244. Collected both supplies through the ridge gap and returned below it. Crossed both Shoal bridges and both pairs of Shard gaps. Blasts at 840, 1650 and 2527. Both suns erupted by 2560. **HOME** at 2750. |
| Reverse | Reversed the walks and pickup order. Reached **HOME** at 2698. |
| Retry | Cinder showed **CAUGHT** at 557 or **TOO LATE** at 2048. A fresh press restored **GET BOTH** at 624 or 2100 respectively. |
| Final press | Pressing on frame 2004 reached Shoal. Frame 2005 lost to the clock. The [sound test](../../romkit/examples/redsuns/maps/sound_test.go) checks that only the successful run adds the launch sound. |
| Play again | Holding Button 1 at **HOME** returned to **START** without launching. Frame 2830 matched the original Earth screen. Releasing and pressing again reached a fresh Cinder at 3040. The [silent game test](../../romkit/examples/redsuns/maps/entities_test.go) checks the prompts and fresh clock after both orders. |

For the new walkthrough, apply the two edits to a separate project and build it as `"$work/edited.sms"`. Replay each image with `wait:100 1:4 wait:148 right:32 up:40 wait:12 right:16 wait:1050`, capturing 244, 336, 369, 400, 975, 1150 and 1390.

### Comparison limits

Used SMS Engine’s NTSC machine and Genesis Plus GX v1.7.4 20221128, core SHA-256 `40791618c03ea3f1fa04d925835b10671c8429c5ff9919ef58401303c57df920`, Master System II, NTSC-U, BIOS and overscan disabled. The independent reset screens at frames 100 and 200 matched and audio was silent.

Compared the first 244 frames after rounding the core’s RGB output to the four SMS channel levels. The first transient difference appeared at frame 19 during startup. The settled Earth frame matched at 100. After pressing Button 1, the first difference was at 102. The core’s moving rocket at 130 and 175 matched SMS Engine at 131 and 176. The route results above describe gameplay and selected screens. They do not establish frame-perfect synchronization or physical hardware behavior.
