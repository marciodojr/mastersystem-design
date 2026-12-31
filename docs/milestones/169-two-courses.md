# 169 · Two independent courses

[Roadmap](../roadmaps/v1.27.0.md#169-offer-two-independent-courses) · [Dependency 168](168-lantern-pier.md) · [Tidewatch preview](../guides/tidewatch/README.md) · [Escape the Red Suns](../guides/red-suns/README.md)

**Complete locally.** The development desktop and local site offer both games. Tidewatch currently has one playable exercise. The full lessons and release checks follow separately.

## Where work is saved

- **Welcome** keeps the Red Suns illustration, actions and shortcuts. **Tidewatch · Tower defense** uses the same heading link as **View all**. Its setup, project list, icon picker and recovery reuse the [existing controls and hit bounds](../../internal/smsengine/gui/editor/welcome_layout.go). Back cancels a draft. The workspace still checks for unsaved changes before a switch.
- The [shortcut file](../../internal/smsengine/gui/editor/project/desktop.go) retains the old Red Suns field. Tidewatch has its own root. Practice history is keyed by root. The [offline installer](../../romkit/examples/tidewatch/course.go) creates a marker with no paths, two editable projects and a private library. A renamed course can still be identified. Setup cannot resume the other game. Each recovery requires a new directory.
- **Play a fresh copy** opens a separate project in Emulator. Choose **Build & Play**. The Practice shortcut stays on the last working copy. No ZIP, network request or separate Go installation is needed to set up a course.
- The [site builder](../site/build.py) reads each guide's table and reserves different page, media and ZIP names. Red Suns keeps `tutorials.html` and all its existing lesson URLs. Tidewatch starts at `tidewatch.html`. Each course links to the other and has its own paging and optional editable download.

## Evidence

- Ran [TestCourseIsolation](../../internal/smsengine/gui/editor/desktop_course_test.go) from Red Suns preferences and from an empty profile starting with Tidewatch. Used Welcome actions, saved and built both projects, reopened each after loading preferences, checked Imports, rejected the wrong root, recovered both checkpoints and opened a play copy. The original folders, library test files and recovered shortcuts survived. The existing Red Suns switch, cancellation, activity and copy tests passed.
- Exercised the Linux desktop under Xvfb with EGL on X11. Checked the header and setup at 848 × 620, then the project menu, recovery, first checkpoint and play copy at 1160 × 820. The lighthouse icon appeared on setup. After creating Lantern Pier the recorded Practice remained **Practice 01**.
- Ran generation and check mode, the frontend dependency check, headless interaction, playback, project, history, ROMKit and generator tests, the graphical SMS Engine suite, both command packages, focused cartridge tests for both games and Go vet on the changed packages. The [website commands](../../CONTRIBUTING.md#preview-the-course-website) rendered 14 pages and verified the links, media, Markdown and archive contents. All five download tests passed.
- Extracted and built both local ZIPs. Red Suns reproduced `e8ae8806efbcf44b1d1dd73584c253d2ba69061e5f91969303f2d36f2b6f8285`. The preview reproduced the [168 cartridge](168-lantern-pier.md#replays) at 2489e912.

This covers development builds on Linux. The installed v1.26.0 desktop still shows the original Welcome screen. Other platforms, finished downloads, updated release recordings, a new reader and publication remain open.
