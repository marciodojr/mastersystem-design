# Image Attribution and Licenses

The gameplay screenshots are native 256x192 frames produced by the emulator. The ROMs remain local. See the [M12 process record](../process/milestones/12-user-manual-screenshots.md) for the homebrew capture procedures, image hashes, and verification limits.

## SMS Engine workspace references

The workspace captures in [frontend](frontend/) show [Pickup Room](../../romkit/examples/gopickuproom/) under Linux Xvfb at 1160 × 820 and 848 × 620. The import captures use the project's [orientation test image](../../internal/romkit/rombuild/orientation_integration_test.go) with Pickup Room's palette. The [interaction examples](../milestones/109-workspace-catalog.md) also show overflow, disabled actions and draft replacement. See the [capture conditions and review](../milestones/108-editor-references.md). The images use the [repository license](../../LICENSE).

The [comparison example](../milestones/113-artwork-comparison.md) uses captures in `frontend/comparison/` from the running desktop editor. The source is the repository’s [dungeon concept](../games/grimoires/art/environments/dungeon/README.md). The indexed view uses the default project palette. The automated comparison uses the orientation fixture in `frontend/original-*.png` and `frontend/import-*.png`.

## Tile Set import

`tiles-import.png` and `tiles-import-crop.png` show the repository's [orientation fixture](../milestones/105-workspace-import.md) in the SMS Engine desktop application. Both were captured under Xvfb at 1160 × 820 after the [Import toolbar and inspector review](../milestones/108-editor-references.md#visual-review). The import capture also shows the [comparison buttons](../milestones/113-artwork-comparison.md).

## Master System II motherboard

`sms-ii-motherboard-top.jpg` and `sms-ii-motherboard-bottom.jpg` use photographs by **Evan-Amos**, who dedicated them to the public domain. This repository added numbered callouts and legends. Component identification follows the PAL board schematic and parts list. [Component-side original](https://commons.wikimedia.org/wiki/File:Sega-Master-System-MkII-Black-Motherboard-1.jpg) · [Solder-side original](https://commons.wikimedia.org/wiki/File:Sega-Master-System-MkII-Black-Motherboard-3.jpg) · [Sega service manual](https://www.smspower.org/Development/SegaMasterSystemIIServiceManual)

## Zilog Z80A CPU

`zilog-z80a-package.jpg` is **Zilog Z80A CPU 1** by **Christian Bassow**, redistributed without changes under CC BY-SA 4.0. [Original photo on Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Zilog_Z80A_CPU_1.jpg) · [CC BY-SA 4.0 license](https://creativecommons.org/licenses/by-sa/4.0/)

`zilog-z80a-pinout.svg` is an original repository diagram based on the pin assignments in Zilog's data book. It is covered by the [repository license](../../LICENSE). [Zilog Z8400 data book, Figure 2](https://ftpmirror.your.org/pub/misc/bitsavers/components/zilog/_dataBooks/1983_84_Components_Data_Book.pdf#page=17)

## Master System cartridge

`sms-cartridge-closed.jpg` and `sms-cartridge-open.jpg` show a *Space Harrier* cartridge. **Evan-Amos** dedicated both photographs to the public domain. This repository uses the 960-pixel-wide versions. [Closed cartridge original](https://commons.wikimedia.org/wiki/File:Sega-Master-System-Game-Cartridge-1.jpg) · [Opened cartridge original](https://commons.wikimedia.org/wiki/File:Sega-Master-System-Game-Cartridge-2.jpg)

## Master System controller signals

`sms-controllers.jpg` shows two Sega Master System control pads. **Evan-Amos** dedicated the photograph to the public domain. This repository uses a resized copy. [Original photo on Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Sega-Master-System-Controllers.jpg)

`sms-controller-to-cpu.png` is an original repository diagram based on the Master System controller port mapping. It is covered by the [repository license](../../LICENSE). [Peripheral port reference](https://www.smspower.org/Development/PeripheralPorts)

## Interactive pickup demo

`pickup-demo-original.png` and `pickup-demo.png` show the cyan and green forms of the gem in the [Go pickup demo](../../romkit/examples/gopickup/cmd/main.go). Both use the repository's [MIT license](../../LICENSE). Each capture advances the updated ROM to completed frame 3 and holds logical Player 1 Right until frame 16. For the cyan capture, Right is released. For the green capture, input switches to Button 1. Both save frame 18. [M23 build and verification record](../process/milestones/23-go-pickup-demo.md#pickup-demo-follow-up)

- Cyan frame SHA-256 `c0899d4d5d95fed728a1173c92750d39ac66747ee2694d92cea5b6fd83a9cfd8`
- Green frame SHA-256 `ac8fe001fd303ee7f87c51ed81973ac9d0e8bd6342d09422dc19ae612b2a3fe6`

`pickup-smstile.png`, `pickup-smssound-chime.png`, and `pickup-smssound-restore.png` are desktop captures of the gem project in the tile editor and the Pickup and Restore effects in the [combined sound project](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/examples/psg/pickup-effects.json). `pickup-demo-controls.gif` uses emulator window captures from the same ROM recorded in the M23 follow-up. Keyboard input was sent through an isolated Xvfb display, and key labels were added below the captured frames. The GIF has no audio. These captures and annotations use the [repository license](../../LICENSE).

## SMS tile examples

`sms-tile-examples.png` illustrates the repository's editable gem and starter pattern under the [MIT license](../../LICENSE). The green gem uses the palette values from the Go pickup demo. [Gem project](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/examples/mode4/pickup-gem.json) · [Starter pattern](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/examples/mode4/starter-pattern.json) · [Pickup source](../../romkit/examples/gopickup/cmd/main.go)

## Zig Saber SMS

`zig-saber-gameplay.png` depicts Zig Saber SMS 1.0, an unofficial port of ABA Games' Zig Saber. The original and port contributors' [MIT license](https://github.com/haroldo-ok/zig-saber-sms/blob/f93290728e27237fd9aac187422457a2e2dda9fe/LICENSE) and [third-party notices](https://github.com/haroldo-ok/zig-saber-sms/blob/f93290728e27237fd9aac187422457a2e2dda9fe/THIRD_PARTY_NOTICES.md) identify the original-derived work and derived tile artwork. Third-party components retain their own licenses; the port's MIT license does not replace them.

Copyright (c) 2026 ABA Games — original Zig Saber<br>
Copyright (c) 2026 Zig Saber SMS port contributors — new port code and tools

## Scorched SMS

`scorched-sms-gameplay.png` depicts Scorched SMS v1.1.0 by Haroldo de Oliveira Pinheiro. Its [project](https://github.com/haroldo-ok/scorched-sms/tree/be26855daf6b1b51fd29046252427a0d2d295ef0) states that its code and graphics are original, and its [MIT license](https://github.com/haroldo-ok/scorched-sms/blob/be26855daf6b1b51fd29046252427a0d2d295ef0/LICENSE) applies to the project. Its README identifies the 5x7 font as public domain.

Copyright (c) 2026 Haroldo de Oliveira Pinheiro

## MIT Permission Notice

The following notice applies to the MIT-covered works identified above:

```text
Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## ROM kit walkthroughs

The green-screen, Mode 4 starter, tile export, tile-and-sound, asset pilot, and Library Room images are native emulator frames from this repository's original examples. The Generate and Library images show the repository's desktop editors. [Illustrated ROM examples](../user-manual.md#illustrated-rom-examples)

`sound-workspace.png` shows the Sound tab of a temporary Pickup Room project under Xvfb.

`generate-audio.png` shows the workspace Sound Generator with the Error role and seed 42 under Xvfb. **Add to project** places a candidate in the local editor.

`sound-library.png` shows the workspace Sound Library under Xvfb with the bundled sample library filtered by `Library room`.

## Forgotten Village workspace

The [public reading](grimoires-names-public.png) and [private list](grimoires-names-private.png) are native SMS Engine frames from the [two decisions](../milestones/137-names.md) under the [repository license](../../LICENSE).

The [forest approach](grimoires-bramble.png), [burning shell](grimoires-bramble-fire.png) and [return](grimoires-bramble-return.png) are native SMS Engine captures from the [guard replays](../milestones/136-bramble-guard.md) under the [repository license](../../LICENSE).

The [Fire page](grimoires-fire-page.png), [gate clue](grimoires-fire-gate.png) and [scribe reminder](grimoires-fire-scribe.png) show the [revised teaching route](../milestones/138-journey.md#fire-feedback-and-revision) in SMS Engine at native resolution under the [repository license](../../LICENSE).

The [lit brazier](grimoires-fire.png) is a native SMS Engine capture from the [Fire route](../milestones/135-fire.md) under the [repository license](../../LICENSE).

The [early](grimoires-scribe.png) and [post-Light](grimoires-scribe-velis.png) village conversations are native SMS Engine captures from the [scribe replay](../milestones/134-scribe.md), under the [repository license](../../LICENSE).

`grimoires-demon-battle.gif` shows the [first miniboss](../milestones/129-drive-out-the-demon.md) in SMS Engine at 256 × 192 under the [repository license](../../LICENSE). It samples every third frame of the `battle` route from 2331 through 4449 at 20 frames per second.

`grimoires-curtain-scene.gif` records the [chamber encounter](../milestones/128-lady-at-curtain.md#replay-the-chamber) in SMS Engine at 256 × 192 under the [repository license](../../LICENSE). It samples every third frame from 2107 through 3523 of the `speech` route at 20 frames per second.

`grimoires-curtain.png`, `grimoires-shadow.png`, `grimoires-warning.png`, `grimoires-possession.png` and `grimoires-possessed.png` are 256 × 192 SMS Engine captures of the original [chamber scene](../milestones/128-lady-at-curtain.md#replay-the-chamber) under the [repository license](../../LICENSE). They show frames 2155, 3028, 3232, 3409 and 3430 of the `speech` route.

`grimoires-wind.png` shows the green Wind cast at 256 × 192 in SMS Engine, frame 1776 of [the page route](../milestones/126-wind-page.md#replay-the-page). `grimoires-wind-bridge.png` shows both patrols during the return crossing at 256 × 192 in SMS Engine, frame 1889 of [the Wind route](../milestones/127-wind-moths.md#replay-the-crossing). The game artwork uses the [repository license](../../LICENSE).

`grimoires-bell.png` and `grimoires-bellringer.png` are 256 × 192 SMS Engine frames from [the bellringer routes](../milestones/125-bellringer.md#replay-the-village). They show frame 100 before the ceremony and frame 842 after learning Light. The original game artwork uses the [repository license](../../LICENSE).

`forgotten-village.png` is a 900 × 680 SMS Engine workspace capture of the original [Grimoires project](../../romkit/examples/grimoires/README.md) under the [repository license](../../LICENSE). See the [milestone 70 capture details](../milestones/70-village-exploration.md#verification).

`grimoires-traveler.png` shows the 12 original traveler poses rendered at 10× scale from the [project tiles and sprite palette](../../romkit/examples/grimoires/smsengine.json). The artwork uses the [repository license](../../LICENSE).

`grimoires-page.gif` shows one 64-frame cycle of the original village page sprite, captured from the emulator at 4× scale under the [repository license](../../LICENSE).

`grimoires-fountain.gif` shows one 32-frame cycle of the original fountain, captured from the emulator at 4× scale under the [repository license](../../LICENSE).

`grimoires-cape.gif` shows one 32-frame cycle of the original traveler cape, captured from the emulator at 8× scale under the [repository license](../../LICENSE).

`grimoires-light.png` shows the original [Grimoires](../../romkit/examples/grimoires/README.md) gate reveal under the [repository license](../../LICENSE). See the [milestone 73 capture details](../milestones/73-first-spell.md#verification).

`grimoires-cast.gif` shows the original Light animation in the [Grimoires example](../../romkit/examples/grimoires/README.md#learn-light) under the [repository license](../../LICENSE). The preview uses every third frame of a Genesis Plus GX replay at 5× scale, with a short hold between loops.

`grimoires-roof-edit.png` shows the original [Grimoires example](../../romkit/examples/grimoires/README.md) after the [palette lesson](../guides/grimoires-opening.md#69--change-the-hall-roof). The SMS Engine workspace capture uses the [repository license](../../LICENSE).
