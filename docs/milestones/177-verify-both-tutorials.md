# 177 · Verify both tutorials

[Roadmap](../roadmaps/v1.27.0.md#177-verify-both-tutorials) · [Red Suns](../guides/red-suns/README.md) · [Tidewatch](../guides/tidewatch/README.md) · [Lesson 7 comparison](176-design-a-wave.md)

**Blocked on the reader session.** Both local courses, their editable downloads and the Linux desktop passed the checks below. The maintainer confirmed that no independent reader report is available yet. Milestones 169–176 supplied the two courses and their checkpoints.

## Welcome and recovery

The agreed [carousel](../reviews/welcome/README.md#two-game-carousel) keeps the skyline, project actions, recent projects and three short walkthroughs in place. Both game names and arrows fit above one illustration at 1160 × 820 and 848 × 620. The selector has no timer. It changes only the current desktop session. Project creation, switching, discard confirmation and recovery still go through the project hub.

- On Linux under Xvfb with X11 EGL, launched the extracted package with a disposable home and an empty tool search path. Tested both window sizes, both names, wraparound, keyboard focus, Escape, the two lesson lists and project menus. Reopened a saved Red Suns Practice after a restart. The shorter Tiles, Sprites and Sound walkthroughs retain their Red Suns lessons.
- Opened the extracted Red Suns game, built it in Emulator and launched from Earth. Created Red Suns Practice, verified the three starter strips, recovered Lesson 1 and made a separate Walk timing project from Lesson 4.
- Created Tidewatch alongside Red Suns. Recovered Lessons 7 and 6, saved Lesson 6 as Long Pier, changed the opening gap to 40 pixels and Pierce to two coins, won with seven coins and returned to Practice 06 with Patter intact. The recovered Lesson 7, Long Pier and **… → Play a fresh copy** produced the same cartridge as the website download. The original Tidewatch starter retained its six-coin board.
- [Course isolation tests](../../internal/smsengine/gui/editor/desktop_course_test.go) also exercised fresh and older Red Suns preferences, private libraries, Imports, all seven Tidewatch recoveries and the most recent Practice after relaunch. [Welcome tests](../../internal/smsengine/gui/editor/welcome_test.go) cover focus, hit bounds, cancellation, lesson targets and switching with different setup states.

Refreshed the Red Suns [opening](../guides/red-suns/images/00-getting-started/open-and-play.gif), [setup](../guides/red-suns/images/00-getting-started/create-course.gif), [recovery](../guides/red-suns/images/00-getting-started/recover.gif) and [copy](../guides/red-suns/images/04-sprites-and-animations/share-project.gif) recordings. Added a Tidewatch [setup and first build](../guides/tidewatch/images/welcome.gif) and refreshed [copying Long Pier](../guides/tidewatch/images/07-opening/duplicate.gif) and [returning to Practice](../guides/tidewatch/images/07-opening/back.gif). The development desktop still displays the last release badge, v1.26.0.

## Editable projects

Used `f5240cd6` with these changes. No game source or checkpoint changed. Built the site and checked 21 local pages, navigation, lesson text, media, source files and download contents. The archives contain the editable manifest, Go files, declarations and license. Tests stay outside the cartridge sources. The [site builder](../site/build.py) uses the Lesson 6 manifest and the worked Lesson 7 opening for Tidewatch. Neither file replaces the starter on disk.

| Download | Extracted folder | SHA-256 of ZIP |
|---|---|---|
| `red-suns-complete-game.zip` | `complete-game` | `16eeb3b504b6be092c339cc25f76e7d50e483e4539b6618b8ecdbc1931510f69` |
| `tidewatch-complete-game.zip` | `Tidewatch-complete` | `50da6094eef85e500fd93cd04db9768109169dbe77e834c5eac05c8ee786beea` |

Built each game twice from separate extractions. Both builds matched the earlier completed project byte for byte. The [package check](../../internal/release/package.py) also verified 215 installed library files and both builds without Go on the executable search path.

| Game | Bytes | Kit checksum | SHA-256 of ROM |
|---|---:|---|---|
| Escape the Red Suns | 32,768 | `71c2` | `e8ae8806efbcf44b1d1dd73584c253d2ba69061e5f91969303f2d36f2b6f8285` |
| Tidewatch | 65,536 | `7c4d` | `e61c2d0a5d67d54837de52cce3f5a18259824aaf9d47fc5c74f556392d83b6dd` |

## Replay evidence

Replayed those images on SMS Engine and Genesis Plus GX v1.7.4 20221128, Master System II NTSC-U with BIOS and overscan off. Used the [recorded core and comparison method](161-course-replay.md#comparison-limits). Rounded RGB565 channels to the four SMS levels and compared each sampled GX frame with the next completed engine frame.

| Route | Frames run | Matching samples | Result |
|---|---:|---:|---|
| [Echo](175-bring-the-fleet-home.md#replays) | 38,640 | 151 / 151 | All 30 waves, deliberate losses and retries at 10, 20 and 30, rescue |
| [Fuse](175-bring-the-fleet-home.md#replays) | 37,416 | 142 / 142 | All 30 waves and rescue |
| [Red Suns forward](160-sounds.md#independent-replay-and-measurements) | 2,754 | 17 / 17 | HOME at 2,750 |
| Red Suns reverse | 2,702 | 8 / 8 | HOME at 2,698 |

Use the [fleet inputs and sample schedule](175-bring-the-fleet-home.md#replays) with the finished image. For Red Suns use `$c $s $i wait:4` and `$revC $revS $revI wait:4` from the linked script. Sample the forward journey at 100, 130, 244, 330, 468, 755, 860, 922, 1064, 1340, 1570, 1736, 1862, 2180, 2444, 2560 and 2750. Sample the reverse at 550, 958, 1540, 1792, 2275, 2390, 2620 and 2698.

These are sampled video comparisons. They do not cover every transient frame, audio equivalence or the separate reset observations in [Lesson 7](176-design-a-wave.md). No physical console, Windows, macOS, live site or published package was tested in this pass.

## Running the checks

Use the [website preview commands](../../CONTRIBUTING.md#preview-the-course-website) and [ROM validation instructions](../../.agents/skills/validate-rom/SKILL.md). Each game owns its tests under [romkit/examples](../../romkit/examples/). The shared [romtest helpers](../../romkit/romtest/) build disposable cartridges, drive inputs and inspect video and sound. The ROM builder keeps its compiler, linker and synthetic fixtures. The generic GX route runner remains there for recorded replays.

```sh
go run ./internal/uigen -all -check
go vet ./...
go test -count=1 -timeout 30m ./internal/romkit/... ./romkit/...
go test -count=1 ./romkit/examples/redsuns/... ./romkit/examples/tidewatch
python3 .agents/skills/verify-frontend/scripts/deps.py
env EGL_PLATFORM=x11 xvfb-run -a -s '-screen 0 1280x960x24' go test -count=1 ./internal/smsengine/... ./cmd/smsengine ./cmd/smsengine-cli
```

The full ROM kit and examples passed, as did the desktop suite, generation checks, repository-wide vet, headless dependency checks and all 57 tested packages in the repository-wide short run. The general kit run skips the GX route runner and Tile Set scene without external inputs. Replayed the four GX routes separately as described above. The optional Tile Set scene was outside this change. All 213 existing top-level kit and example test names are accounted for. The synthetic room driver now runs as `TestTwoRoomTransition`. Seven website tests passed, including the final Tidewatch checkpoint contents and both download links.

## Independent reader session

Keep this check open until a new reader works through the development build without the finished project or a supplied winning route.

1. Record the build, platform and starting point. Ask the reader to find Tidewatch on Welcome and recover a lesson. Record which copy opened and how they located their original work.
2. Ask which enemy caused trouble, what tower, item or upgrade they chose and why it helped. Record their explanation before offering a hint.
3. Record the last boss attempt, retries and outcome. Separate unassisted steps from any help given.
4. Log confusing instructions and controls, the changes made and a repeat attempt. Attach the report here before closing the milestone or proposing publication.
