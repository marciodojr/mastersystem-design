# 167. Review the Red Suns course visuals

[v1.27.0 roadmap](../roadmaps/v1.27.0.md) · [Course](../guides/red-suns/README.md) · [Previous desktop check](162-welcome.md)

**Complete locally, 30 December 2026.** Compared the guide at `3ef96fdf` with SMS Engine v1.26.0 built from that checkout. The ten Markdown pages use 79 distinct visuals in 83 places. Re-recorded 12 GIFs and kept 67 visuals. Also replaced the two shared Map screenshots used by the website and frontend catalog.

## What changed

- **Welcome.** Four recordings showed the v1.25.0 release badge. Setup, checkpoint recovery and saving a copy also predated the **Change icon** button. The new recordings show the current forms and project shortcuts. The [opening instructions](../guides/red-suns/README.md#set-up-your-own-copies) cover the **…** menu when a course already exists.
- **Sound.** The earlier full-window recordings omitted **Course library** and **Bundled library**. The old build clip showed **Escape the Red Suns** and lacked the **Red Suns** action in Emulator. The replacements show the course projects, the library selection, the separate **Sound test** and a failed launch at the empty hatch.
- **Shoal.** The website overview showed an earlier narrow channel between two strips of land. Captured the current complete game with the Rocket brush selected and the grid off at [1160 × 820](../images/frontend/map-1160.png) and [848 × 620](../images/frontend/map-848.png). Both show the sandy islands, palms and two bridges. The overview uses the wide capture. The narrow view fits the same room at 1×. The project manifest was unchanged.

## All course visuals

Each row counts files in one linked folder. Names without an extension are GIFs. The [tile grids](../guides/red-suns/02-tile-grids.md) reuse the two sheet diagrams, one of which is also linked inside the Tiles lesson. Lesson 7 reuses the Food move from Lesson 5. The [terrain plans](../guides/red-suns/03-terrain.md) use text grids. The introduction links directly to the walking close-up.

| Folder | Files | Re-recorded | Kept |
|---|---:|---|---|
| [Introduction](../guides/red-suns/images/00-getting-started/) | 6 | [open-and-play](../guides/red-suns/images/00-getting-started/open-and-play.gif), [create-course](../guides/red-suns/images/00-getting-started/create-course.gif), [recover](../guides/red-suns/images/00-getting-started/recover.gif) | first-edit, journey, walk |
| [Palettes](../guides/red-suns/images/01-palettes/) | 8 | — | assign, change, copy, create, preview, publish, switch-library, strips.svg |
| [Tiles](../guides/red-suns/images/02-tiles/) | 16 | — | allocate-crew, colors, copy, draw, lagoon-colors, pose, publish, reopen, rocket, slots, terrain-group, terrain-import, terrain-publish, wave, sheets.svg, terrain.svg |
| [Maps](../guides/red-suns/images/03-maps/) | 12 | — | bridges, cinder-map, gap-fix, new-map, ridge-art, rocket, solid, test-bridge, test-maps, cinder.png, shoal.png, shard.png |
| [Sprites and animations](../guides/red-suns/images/04-sprites-and-animations/) | 11 | [share-project](../guides/red-suns/images/04-sprites-and-animations/share-project.gif) | boots, crew, drift, hold, inspect, preview, reopen, turn, walk, crew.svg |
| [Entities](../guides/red-suns/images/05-entities/) | 10 | — | build, cargo, define, hitbox, launch, move, pickup, place, preview, test-entities |
| [Sounds](../guides/red-suns/images/06-sounds/) | 11 | [tone](../guides/red-suns/images/06-sounds/tone.gif), [gap](../guides/red-suns/images/06-sounds/gap.gif), [roll](../guides/red-suns/images/06-sounds/roll.gif), [noise](../guides/red-suns/images/06-sounds/noise.gif), [audition](../guides/red-suns/images/06-sounds/audition.gif), [publish](../guides/red-suns/images/06-sounds/publish.gif), [import](../guides/red-suns/images/06-sounds/import.gif), [build](../guides/red-suns/images/06-sounds/build.gif) | escape, supplies, test-sounds |
| [Go](../guides/red-suns/images/from-editor-to-go/) | 5 | — | create-game, ration-and-clock, repair-route, short-flight, write-route |

## Comparison and checks

Used Linux amd64, Go 1.27.5, Xvfb, X11 EGL and disposable home directories. Launched the desktop without arguments, using the built-in folder browser. Compared representative frames from every loop with the lesson and current workspace. The review covered controls, project context and game outcomes. It did not replay every recorded keystroke or require identical pixels across versions.

- **Kept recordings.** Some close-ups end above the status bar or use that space for input labels. The relevant editor controls remain visible. [Switching libraries](../guides/red-suns/images/01-palettes/switch-library.gif) and [allocating Crew](../guides/red-suns/images/02-tiles/allocate-crew.gif) show the full controls for those steps. The Map recordings show **Red Suns practice**, which is still a valid saved project name. On opening a desktop copy the footer shows its folder name. After saving it can show the manifest name. The [manual](../user-manual.md#start-sms-engine-from-a-desktop-package) now points to the window path to distinguish copies.
- **Artwork.** Compared the four SVGs with the [complete project](../../romkit/examples/redsuns/complete-game/smsengine.json). Both 16-ink strips, all 420 cells of World, Crew and Terrain, and the eight poses agreed, including transparent ink and part offsets. Compared each 256 × 192 map PNG with Base and Scenery after rounding captured RGB values to the nearest SMS channel level. Each differed only in the 64 pixels of the white test square at the hatch, as described in [Maps](../guides/red-suns/03-maps.md).
- **New recordings.** Opened the complete game, reached Cinder, created Practice, ran the swatches, recovered Lesson 1, restarted and reopened it. Saved **Walk timing** from Lesson 4. Used Lesson 5 to create Warning and start Ration. Used Lesson 6 to audition Launch, publish all five effects, import Warning in Imports and build a Sound test. Checked the empty cargo blink and **GET BOTH**.
- **Media.** Decoded all 72 looping GIFs, totaling 1,600 frames. Of these, 63 recordings include the workspace and nine show gameplay alone. Compared all 97 new frames with the corresponding desktop captures, allowing for GIF color reduction and click markers. The new clips reserve 72 pixels below the 1160 × 820 window for labels. Each opens for at least 1.48 seconds and holds its result for 2.05 seconds.
- **Preview.** The [site build and check](../../CONTRIBUTING.md#preview-the-course-website) passed for 12 pages. All guide images resolved, every file in the image folders was referenced, and the preview copies matched the originals. The overview matched the wide screenshot. Five site unit tests passed.

The following focused checks passed from the repository root.

```sh
xvfb-run -a env EGL_PLATFORM=x11 go test -count=1 ./internal/smsengine/gui/editor -run '^Test(Welcome|Desktop|Course|Map)'
go test -count=1 -v ./romkit/examples/redsuns/... ./internal/romkit/rombuild -run '^Test(PracticeAndShortRoute|CompleteGameMatchesCourse|RedSuns.*|EntityFlight|MapFlight|SoundFlight|ExampleAssetDeclarationsAreCurrent)$'
romkit/build/site-env/bin/python docs/site/build.py
romkit/build/site-env/bin/python docs/site/check.py
romkit/build/site-env/bin/python -m unittest discover -s docs/site
cmp docs/images/frontend/map-1160.png romkit/build/website/map-1160.png
```

This review did not change ROM sources, checkpoints or audio. It did not cover native Windows or macOS, physical audio, a fresh reader run, independent emulator replay or live publication. Recheck the Welcome and Emulator recordings when a second course is added.
