# 161 · From a desktop package to HOME

[Course](../guides/red-suns/README.md) · [Roadmap](../roadmaps/v1.24.0.md) · [Approved design](../reviews/red-suns/desktop-course/README.md) · [Build and verify a candidate](../../CONTRIBUTING.md#package-and-verify-the-desktop-release)

## Published downloads

[SMS Engine v1.24.0](https://github.com/marciodojr/mastersystem-design/releases/tag/v1.24.0) was published on 29 December 2026 from [`d8ef8205`](https://github.com/marciodojr/mastersystem-design/commit/d8ef8205e484e798f7c301480462500858cbf4c9fe69e49f99cb775a7bcc7158), the merge of [PR #22](https://github.com/marciodojr/mastersystem-design/pull/22). Its tree matched the tested head. Go vet, both executable builds, generated UI checks and the full Go suite under Xvfb passed.

The [four native builds](https://github.com/marciodojr/mastersystem-design/actions/runs/52435298040) extracted each package, checked the installed library against all 215 files in the checkout and reproduced the full game. The Apple silicon job passed on retry after a runner allocation failure. Checked the archive layouts, executable architectures, version, source revision, licenses and notices. Compared all seven files in the project ZIP with the checkout.

Downloaded all six public assets and compared them byte for byte with the uploaded files. All five archives matched [SHA256SUMS](https://github.com/marciodojr/mastersystem-design/releases/download/v1.24.0/SHA256SUMS).

| Download | SHA-256 |
|---|---|
| [red-suns-complete-game.zip](https://github.com/marciodojr/mastersystem-design/releases/download/v1.24.0/red-suns-complete-game.zip) | `16eeb3b504b6be092c339cc25f76e7d50e483e4539b6618b8ecdbc1931510f69` |
| [smsengine-v1.24.0-linux-amd64.tar.gz](https://github.com/marciodojr/mastersystem-design/releases/download/v1.24.0/smsengine-v1.24.0-linux-amd64.tar.gz) | `65ed558dd165c23b0231131e283e26a57b86597c30413826f79746e2862f721e` |
| [smsengine-v1.24.0-macos-amd64.zip](https://github.com/marciodojr/mastersystem-design/releases/download/v1.24.0/smsengine-v1.24.0-macos-amd64.zip) | `b51cd191fad00d9749108d89497950c2d0d9ad13cfde04af5df6511d645c53c7` |
| [smsengine-v1.24.0-macos-arm64.zip](https://github.com/marciodojr/mastersystem-design/releases/download/v1.24.0/smsengine-v1.24.0-macos-arm64.zip) | `51e91516370fe8bb216096d6b4ae9d851d274b6a9da252c170e09cb421ec9b65` |
| [smsengine-v1.24.0-windows-amd64.zip](https://github.com/marciodojr/mastersystem-design/releases/download/v1.24.0/smsengine-v1.24.0-windows-amd64.zip) | `27ea4306233f4926a1892e3c44f06a27beef3692d1302c577f0f1c3aceec996e` |

On Linux under Xvfb with networking blocked for SMS Engine, opened the extracted project, built the game and launched from Earth. Moved the project away, started a fresh course and recovered all six checkpoints. **Create game copy** produced the Cinder shortcut. With VS Code unavailable, the menu showed the manual editing hint. A scripted external edit restored Shoal and Shard. Rebuilding matched the full game [below](#flight-results).

After the [Pages deployment](https://github.com/marciodojr/mastersystem-design/actions/runs/52438580597), compared the [project root](https://aprendihoje.com.br/mastersystem-design/), all 12 HTML pages and 82 supporting files with the build from the tag. Checked internal links and fragments, all five [Install](https://aprendihoje.com.br/mastersystem-design/install.html) links and hashes, and the optional ZIP in [Tutorials](https://aprendihoje.com.br/mastersystem-design/tutorials.html). The matching local build passed the browser checks below from disk and at the project path.

## Earlier desktop checks

**28 December 2026.** The two starting paths produced the same game. The desktop checks below used a Linux virtual display, a fresh home directory and an extracted application. They used the supplied checkpoints to exercise recovery and the transitions between lessons. The earlier [full course replay and reader report](161-course-replay.md) cover the original workflow.

For the original checks, the **Desktop candidates** and **Course website** workflows supplied the review archives. [Preview instructions](../../CONTRIBUTING.md#preview-the-course-website) cover local builds.

| Check | Observed result |
|---|---|
| [Native packages](../../.github/workflows/desktop.yml) | Windows x64, Linux x64, Intel Mac and Apple silicon builds passed at revision `13f00ed4`. Each job extracted the archive, exercised the packaged binary with an empty tool search path, compared 215 installed files with the checkout and built the reference cartridge. The inventory includes 8 palettes, 14 Tile Sets, 78 effects, metadata, layouts and the library license. |
| [Website](../site/check.py) | All 12 pages passed content, link, media and archive checks. A browser opened the guide from disk and under the project path on a local server. At 320, 390, 768, 848, 1160 and 1280 pixels, both standard and reduced motion settings passed. The course includes 13 new labeled recordings. |
| [Release links](../site/test_downloads.py) | Staged the Linux candidate and the project ZIP with checksums. Only those downloads gained links. Changing a checksum stopped the build. The preview still works with no release files. |

## Two offline starts

Blocked network sockets for the application, kept local display access and cleared the executable search path. Launched the extracted binary without arguments outside the checkout.

1. **Build from scratch.** Chose **Set up Red Suns**, created a course and opened **Practice**. No finished project was present.
2. **Play first.** Extracted the website’s project ZIP into a second home directory. Opened **complete-game**, selected **Emulator → Build & Play** and compared the result with the reference. Moved the optional project away and restarted the app before setting up the course.

In each course, opened all six lesson results as new practice projects and chose **Create game copy**. Both images matched the full route below. Those offline runs at `0d1fc934` predate the change to VS Code. The current handoff is checked separately below.

## Save in VS Code and return to SMS Engine

On Linux under Xvfb, opened **Emulator → Red Suns → Open in VS Code** from **My game**. VS Code 1.151.1 opened the folder and **cmd/game.go** together. The isolated profile used Restricted Mode and disabled extensions. The game copy initially matched the Cinder-only image below. Saved the Shoal and Shard visits in VS Code, switched back and rebuilt in SMS Engine. The result matched the full image.

With the game paused, saved a deliberate typo in VS Code. The previous game remained loaded when the build failed. **Log** showed `cmd/game.go:313:9: undefined: shoall`. Corrected the name in VS Code and rebuilt to the full image again. Watch the [edit](../guides/red-suns/images/from-editor-to-go/write-route.gif) and [repair](../guides/red-suns/images/from-editor-to-go/repair-route.gif).

With VS Code unavailable, the project stayed open. The menu showed the project location and a manual editing hint at 1160 × 820 and 848 × 620. The [desktop tests](../../internal/smsengine/gui/editor/desktop_course_test.go) check separate path arguments, the active project, the starter’s **cmd/main.go** and copies made after an external save. Native Windows and macOS editor launches remain to be checked.

## What changed between lessons

| Lessons | Desktop checks and related evidence |
|---|---|
| [1 · Palettes](../guides/red-suns/01-palettes.md) | Ran the starter, switched between the supplied and course libraries, published Dusk and imported it in Imports. Recovered Lesson 1, restarted and reopened the new Practice. See the [palette checks](155-palettes.md) for assignment and independent edits. |
| [2 · Tiles](../guides/red-suns/02-tiles.md) | In a disposable Lesson 2 copy, returned Crew’s drawings to sheet storage to reproduce the pre-allocation state. Reviewed slots 17–36, applied, saved and repeated. Usage stayed at 37. [Editor tests](../../internal/smsengine/gui/editor/desktop_course_test.go) cover cancellation, changed files, capacity and undo. |
| [3 · Maps](../guides/red-suns/03-maps.md) | **Test maps** opened a playable copy of Lesson 3. The [map test](../../romkit/examples/redsuns/maps/main_test.go) checks routes on all three planets. The [bridge replay](157-maps.md) covers the blocked plank. |
| [4 · Sprites and animations](../guides/red-suns/04-sprites-and-animations.md) | Saved and reopened a copy called Walk timing. The course shows how to return to Practice and use the following lesson to check both directions in play. |
| [5 · Entities](../guides/red-suns/05-entities.md) | Opened a separate **Entity test** from Lesson 5. The [flight tests](../../romkit/examples/redsuns/maps/entities_test.go) check the effect of moving a pickup. |
| [6 · Sounds](../guides/red-suns/06-sounds.md) | Opened **Sound test** from Lesson 6. [Sound tests](../../romkit/examples/redsuns/maps/sound_test.go) reject missing and looping effects and measure audio during play. The virtual display session used a null audio device. |
| [7 · Go](../guides/red-suns/from-editor-to-go.md) | The [VS Code handoff](#save-in-vs-code-and-return-to-sms-engine) kept **My game** open through both builds. A [copy test](../../romkit/examples/redsuns/course_test.go) moves the ration two columns in Practice and checks that the new game inherits the edit without rewriting Practice. |

The full Go suite ran under Xvfb before the VS Code change. The editor checks, generated UI check, Go vet, frontend dependency check, Tiles Import comparison and toolbar hover checks passed. Visual comparisons used 1160 × 820 and 848 × 620.

## Flight results

Both images are 32 KiB. Used the [sound lesson’s replay inputs](160-sounds.md) with the repository ROM checker and Genesis Plus GX 1.7.4. For the shortcut, finish the Cinder inputs and wait 180 frames. For the full route, continue with Shoal and Shard. The final **HOME** images matched within each emulator. The full cartridge was byte-identical to the optional project build.

| Route | HOME frame sampled | SHA-256 |
|---|---:|---|
| Cinder → Earth | 1096 | `fea9b9e38e609d71fb6ae41243d63513d9ce58043274ec3d6184735cbc9ec3eb` |
| Cinder → Shoal → Shard → Earth | 2750 | `e8ae8806efbcf44b1d1dd73584c253d2ba69061e5f91969303f2d36f2b6f8285` |

## Remaining checks

- Launch the released packages on clean physical desktops. Check platform trust prompts, writable locations, folder selection, graphics and sound by ear. The macOS app has an ad hoc signature. Windows and Linux packages are unsigned.
- Have a new reader follow the installed course from the website through **HOME**, including their own edits, sharing and recovery. Record any extra downloads, missing controls or help requests.
- Physical console behavior remains unverified.
