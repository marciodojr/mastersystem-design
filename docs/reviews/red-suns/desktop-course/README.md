# SMS Engine · From the website to a playable game

**Approved design for [v1.24.0](../../../roadmaps/v1.24.0.md)** · [Open the website](https://aprendihoje.com.br/mastersystem-design/) · [Course Markdown](../../../guides/red-suns/README.md)

**Lessons 1–6 use SMS Engine alone.** The editable **Red Suns** project is an optional download for people who want to play first. Both paths end with a Go lesson in VS Code or a plain-text editor already on the reader’s computer. The course requires no terminal, repository checkout, account, separate Go installation or extension.

| Where | What belongs there |
|---|---|
| **GitHub Pages** | Explain SMS Engine, show how to install it and teach the full course. |
| **GitHub Releases** | Host one SMS Engine package per supported platform, a single optional project ZIP for all platforms, the checksums and release notes. |
| **SMS Engine** | Create projects, author every asset, publish and import, save copies, restore checkpoints, test and play. |
| **Open in VS Code** | Open the active game and its Go file in VS Code. Save changes there, then return to SMS Engine to build and play. |

**Released in [v1.24.0](https://github.com/marciodojr/mastersystem-design/releases/tag/v1.24.0).** See the [desktop verification record](../../../milestones/161-desktop-course.md#published-downloads) for the download checks, recordings and remaining tests.

## GitHub Pages

The [SMS Engine website](https://aprendihoje.com.br/mastersystem-design/) runs on GitHub Pages. Readers can keep it open beside the editor. The images below show the original design review.

![Website proposal with an introduction to SMS Engine, the Map workspace and three Red Suns planets.](images/website-overview.png)

[Installation page](images/website-install.png) · [Tutorial view](images/website-tutorials.png)

| Page | Reader’s question | Proposed content |
|---|---|---|
| **Overview** | What can I make? | Introduce the Master System game editor, emulator and built-in compiler. Show a real workspace, a finished game and paths to Install and Tutorials. |
| **Install** | Which file do I need? | Match operating system and processor to a verified GitHub Releases asset. Show how to extract it, open the app, choose a folder and confirm that the library is available. |
| **Tutorials** | How do I make this game? | Lead with the Red Suns playthrough, six workspace lessons and the final Go lesson. Include previous and next navigation, a direct link to each lesson, a recovery point and a way back to installation. |

## Try the website

1. Open the [SMS Engine website](https://aprendihoje.com.br/mastersystem-design/). Contributors can also [build the preview locally](../../../../CONTRIBUTING.md#preview-the-course-website).
2. Choose [**Install**](https://aprendihoje.com.br/mastersystem-design/install.html). Follow **Start from scratch** to skip the optional project. For the other path, choose **Get the Red Suns project** under **Play first** and extract the ZIP. The [current checkout instructions](../../../../romkit/examples/redsuns/README.md#escape-all-three-planets) still work for developers.
3. Follow a link from Tiles into the [tile grids](../../../guides/red-suns/02-tile-grids.md) or from Maps into the [terrain plans](../../../guides/red-suns/03-terrain.md). Check that you can return to the lesson. Finish with [Lesson 7](../../../guides/red-suns/from-editor-to-go.md) and compare the two routes.

The [guide](../../../guides/red-suns/README.md) is the only place to edit the tutorials. Its course table determines the sidebar, lesson count and navigation. The [builder](../../../site/build.py) renders all ten course files. The guide and Install page link to the same project ZIP. In a local preview both use the bundled ZIP. The recordings, diagrams, grids and sound are part of the site. Optional background references can open GitHub. All steps for the game are on the course pages.

## Download and first launch

### On GitHub Pages · Play first

Keep the [opening flight](../../../guides/red-suns/README.md#play-the-finished-game-first) before setup. **Start from scratch** goes to Practice. **Play first** offers the separate project, then rejoins the course at Practice. Platform selection belongs on Install.

### On GitHub Releases · Desktop packages

Each [v1.24.0 desktop archive](https://github.com/marciodojr/mastersystem-design/releases/tag/v1.24.0) includes the editor, emulator, compiler, entire asset library, notices and local course resources. [Install](https://aprendihoje.com.br/mastersystem-design/install.html) shows the verified downloads and checksums.

| Computer | Release asset | Reader action after download |
|---|---|---|
| Windows x64 | `smsengine-v1.24.0-windows-amd64.zip` | Choose **Extract All**, then open **SMS Engine.exe**. |
| Mac with Apple silicon | `smsengine-v1.24.0-macos-arm64.zip` | Unzip, move **SMS Engine** to Applications and open it. |
| Mac with Intel processor | `smsengine-v1.24.0-macos-amd64.zip` | Use the Intel package and follow the same steps. |
| Linux x64 | `smsengine-v1.24.0-linux-amd64.tar.gz` | Extract the archive with the file manager and open **smsengine**. |

Help readers identify the processor using **About This Mac** or the system **About** panel. Clearly mark unverified packages as unavailable. Keep platform security controls enabled.

### What belongs in each download

| Download | Contents | First use |
|---|---|---|
| SMS Engine | Full library, [starter](../../../../romkit/examples/redsuns/starter/), [six checkpoints](../../../../romkit/examples/redsuns/checkpoints/), test and game [source templates](../../../../romkit/examples/redsuns/maps/cmd/), local build tools and notices. | **Set up Red Suns** creates the learning projects on disk without a network request. |
| [red-suns-complete-game.zip](https://github.com/marciodojr/mastersystem-design/releases/download/v1.24.0/red-suns-complete-game.zip) | One [complete-game](../../../../romkit/examples/redsuns/complete-game/) folder containing the saved project, four Go source files, generated asset declarations and license. No ROM, build directory, tools or private library. | Extract the ZIP, select **Open folder → complete-game**, then **Emulator → Build & Play**. |

Keep the optional project independent. Renaming, moving or deleting the extracted folder must leave every lesson, checkpoint, test and Go edit usable. A missing course resource in the app should report the affected action and package version. Never fetch it silently or ask the learner to find a source file.

### In SMS Engine · Choose a project

Opening the application goes straight to **Choose a project** on every platform. The only location the reader needs to choose here is where to keep the project.

| Startup choice | What the reader sees |
|---|---|
| **New project** | Pick a parent folder, name the new project, check the destination and create it. The ordinary Tiles workspace opens with the included library available. |
| **Open folder** | Pick an existing project. Reopen the saved work. An empty folder offers an explicit path to project creation. |
| **Set up Red Suns** | Pick a writable parent folder, check the proposed destination and choose **Create course**. Open **Practice** in Tiles. **Ink samples** and two rows of sprite colors after building confirm the starter works. |

**One place for the course.** Offer **Set up Red Suns** from **Open folder** even when the finished project is open. Create **Practice**, **Imports** and a private **Course library** together. Remember the course location and recent projects across restarts. In an existing location offer **Resume** or a new destination. Check permissions, prevent duplicate creation and preserve open drafts on failure or cancellation.

**Recovery.** In **Open folder → Recover a checkpoint**, list the six included lesson results by number, name and contents. **Open as new practice** combines the chosen checkpoint with the included starter source in a new folder. Only switch the Practice shortcut after a successful save and open. Keep the previous project under **Recent projects**. Imports and the course library survive recovery. All project switches must honor the unsaved-change prompt.

**Full library included.** Embed every entry in the [bundled library](../../../../romkit/library/README.md) in each desktop build. The current snapshot has 8 palettes, 14 Tile Sets and 78 sounds. Compare paths and file contents against the release revision, including layouts, metadata and the library license. Counts alone cannot show that an asset arrived intact.

**Private practice.** Make the included catalog available on first launch without a second download. Keep its originals intact. In a course project, default to the initially empty **Course library** shared by Practice and Imports. Let readers switch to **Bundled library** from Browse. Publish to the writable library and preserve user publications on upgrade. All the data needed to play travels with the project.

## Six editor lessons without a terminal

Every lesson teaches one SMS Engine workspace. Keep the guide open in the browser and create everything in **Practice**. Save before switching. To test a publication, switch to **Imports** and come back. A checkpoint opens a fresh practice copy at the end of the selected lesson. A playtest uses a fresh copy of the reader’s own saved work. Each result shows its project name and location so the reader can return to the right copy.

| Lesson | Replace the current manual step | What proves it worked |
|---|---|---|
| [1 · Palettes](../../../guides/red-suns/01-palettes.md) | Open **Practice**, assign Dusk and Suit, save, then publish and switch to **Imports** from the folder menu. | Changing ink A on the import leaves both the saved palette and publication red. |
| [2 · Tiles](../../../guides/red-suns/02-tiles.md#make-the-poses-available-to-sprites) | Select **Crew** in Tiles and choose **Review sprite patterns → Apply allocation**. Show the sheet, current and proposed slots and capacity. Use the same review for the optional imported left-facing repair. | The 17 sample slots keep their order. The 20 Crew cells occupy 17–36. Repeating the review adds nothing. |
| [3 · Maps](../../../guides/red-suns/03-maps.md#fly-your-maps) | Save the three rooms. Choose **Test maps**, then **Emulator → Build & Play** in the test copy. | The white square stops at a blocked bridge. Fix the plank in practice, make another test copy and cross. |
| [4 · Sprites and animations](../../../guides/red-suns/04-sprites-and-animations.md) | Continue in Practice. Compare Walk, Patrol and Walk left in the preview. Use the Lesson 5 test for actual movement. | Boots stay planted. The astronaut faces left after a left step and keeps that facing when stopped or moving vertically. |
| [5 · Entities](../../../guides/red-suns/05-entities.md#make-a-playable-copy) | Save a moved ration and choose **Test entities**. Check the silent game, restore the original position in practice and try again. | Only the current location grants food. The hatch requires both supplies. |
| [6 · Sounds](../../../guides/red-suns/06-sounds.md#connect-the-sounds-to-the-game) | Publish and audition the five effects. Choose **Test sounds** to bind them to a full three-planet test copy. | Two beeps announce the last light. Holding Z through launch starts the roar once. |

In **Emulator → Red Suns**, use **Test maps**, **Test entities**, **Test sounds** and **Create game copy** on saved Practice data. The preview identifies the source, destination and included items. **Create and open** builds a fresh **Map test**, **Entity test**, **Sound test** or **My game**. Include the appropriate local Go templates, artwork, declarations and bindings. The last option starts with a short route. Keep **Build & Play** bound to the open project. Rebuilding must preserve source edits. A missing or misspelled item should point to its workspace. Cancellation or failure must leave earlier projects usable.

For sharing, use **Open folder → Save a project copy** and choose a new destination. SMS Engine should include the manifest, source and all required assets, leave the original open and refuse to overwrite existing work. Reopen the copy without the course library. The reader should never have to copy folders, edit JSON, generate files manually or run a command. In every lesson show how to save, reopen, recover and continue, including the optional exercises. Retain the existing drawings, step tables, terrain plans and useful clips. Record changed steps at reading width with synchronized button labels for clicks, held keys and releases.

## Lesson 7. Write the route

[Lesson 7](../../../guides/red-suns/from-editor-to-go.md) starts in **My game** with a route that returns home after Cinder. The learner adds the missing stops, checks a personal edit in the restored journey and can try the ration and clock experiments. The game copy uses the templates shipped with the app and the learner’s own saved assets.

**Open in VS Code** opens a separate window with the project folder and **cmd/game.go**. Use the [project’s declared Go sources](../../../../internal/smsengine/gui/editor/project/source.go) to choose the file. VS Code owns editing, search, undo and saving. Keep the game in SMS Engine open. If [the launcher](../../../../internal/smsengine/gui/editor/vscode.go) cannot find VS Code, keep the menu open and identify the file to edit manually. A reader can use any existing plain-text editor. On a failed build, keep the last playable image and show the file and line in **Log**. Rebuilding after a save must use the new route.

## What the review found

The previous guide had 39 shell blocks. The new course moves setup, switching, pattern allocation, test preparation, sharing and recovery to the approved controls above. The [developer example](../../../../romkit/examples/redsuns/README.md) retains the current commands. The website check rejects shell blocks and direct lesson dependencies on project, source or checkpoint downloads.

| Area | Reuse | Implementation requirements |
|---|---|---|
| Website | [Guide Markdown and media](../../../guides/red-suns/README.md) | Rebuild the same site from the release revision and verify navigation, media and links on GitHub Pages after authorization. |
| Distribution | [Version workflow](../../../../CONTRIBUTING.md#version-roadmap-branches) | Package the reviewed revision for each target, verify the bundled inventory, and attach the tested archives and checksums to GitHub Releases. |
| Startup | [Desktop entry](../../../../internal/smsengine/app.go), [folder browser](../../../../internal/smsengine/gui/editor/file_browser.go) and [project storage](../../../../internal/smsengine/gui/editor/project/project.go) | Handle direct launch before the command dispatcher. Keep explicit commands working. Use the desktop picker where available and the built-in browser otherwise. Distinguish opening and creating before any write. |
| Library and projects | [Embedded catalog](../../../../romkit/library/bundle.go), [starter and checkpoints](../../../../romkit/examples/redsuns/README.md) | Package the whole catalog, local templates and practice data in the app. Resolve paths independently of its working directory. Protect user projects and publications during upgrades. |
| Patterns | [Current allocation review](../../../../internal/smsengine/cli/patterns.go) | Use the existing pattern planner in Tiles. Revalidate the reviewed state on apply. Reject a stale plan or overflow. Treat a successful change as one undoable operation. |
| Game copies | [Flight preparation](../../../../romkit/examples/redsuns/maps/main.go), [crew checks](../../../../romkit/examples/redsuns/crew.go) and [sound bindings](../../../../romkit/examples/redsuns/sound.go) | Share the underlying Go operations between the desktop and existing command. Package the templates. No external helper process, Go installation or repository paths should be required. |
| Screen and state | [Workspace shell](../../../../internal/smsengine/gui/editor/shell/ui/workspace.yaml) and [Emulator toolbar](../../../../internal/smsengine/gui/editor/emulator/ui/toolbar.yaml) | Keep the startup choices above the course card at both sizes. Wrap text and scroll folder results. Keyboard focus, Escape and cancellation belong to the visible dialog. Keep the previous project, drafts and working playback available after a failure. |

### Preview checks

The [preview build](../../../../.github/workflows/website.yml) checks local page links and heading fragments, then compares each page and its media with the Markdown guide. It uploads a static website archive for review. It has read-only repository access and no deployment step.

Checked all 12 pages in Chrome at 320, 390, 768, 848, 1160 and 1280 pixels with standard and reduced motion. Opened the site both from disk and under a local `/mastersystem-design/` path. Checked navigation, recovery links, recording controls and audio. The ten Markdown pages retain 38 tables, 61 code and grid blocks and 59 embedded recordings.

**Play first archive.** Extracted the project twice into paths with spaces outside the checkout. Built both with the local CLI and an empty tool search path. Both 32 KiB images matched the full game below. Replayed the three planets to HOME in SMS Engine and Genesis Plus GX. The original project at `719fbf45` moved to **complete-game** without changing the manifest or source contents. This checks the project independently of the proposed GUI.

### Evidence for the route exercise

Tested the [Lesson 7 route](../../../guides/red-suns/from-editor-to-go.md#take-a-shortcut-to-earth) against the [Lesson 6 checkpoint](../../../../romkit/examples/redsuns/checkpoints/06-sounds.json) at `a3760206` in a disposable project. Removing just the two visits made the short exercise. Putting both back produced the **same 32 KiB image** as the full reference. The [existing forward inputs](../../../milestones/160-sounds.md#independent-replay-and-measurements) through Cinder plus 180 idle frames reached HOME at frame 1096. The full route reached HOME at frame 2750. In each emulator the two HOME images matched.

| Route | Kit checksum | SHA-256 |
|---|---|---|
| Cinder only | `8129` | `fea9b9e38e609d71fb6ae41243d63513d9ce58043274ec3d6184735cbc9ec3eb` |
| Restored route | `71c2` | `e8ae8806efbcf44b1d1dd73584c253d2ba69061e5f91969303f2d36f2b6f8285` |

Checks used SMS Engine and Genesis Plus GX v1.7.4 with Master System II, NTSC-U, BIOS and overscan disabled as in the [replay notes](../../../milestones/161-course-replay.md#replay-the-routes). This earlier route check predated the [desktop package tests](../../../milestones/161-desktop-course.md). Physical consoles remain untested.

### Release checklist

The [release record](../../../milestones/161-desktop-course.md#published-downloads) separates the completed package and site checks from the outstanding desktop and reader tests.

- Build versioned candidate archives from the same reviewed revision. Include the executable, catalog, course data, licenses and notices. Exclude private files, build output and ROM images. Record the asset inventory and archive checksums.
- Validate each target on a clean desktop with no Go installation or source checkout. Check normal launch, folder permissions, paths with spaces and accented characters, cancel, restart, upgrade, library availability, audio and a complete build from the reader’s files. Record signing and platform trust checks and any unverified targets.
- Start on a clean machine with only the app and the guide open. Block network access for SMS Engine. Create a course, publish, import, recover every checkpoint, prepare each test, edit the route in VS Code or another installed text editor and reach HOME. Compare one saved asset with the result on screen. Repeat from the optional ZIP, then move it away before starting Practice.
- Run the [course requirements](../../../roadmaps/v1.24.0.md#review-the-release-proposal) with a first-time reader on each supported platform. Record downloads, any requests for tools or files, launch errors and recovery results. Check that a reader with a plain-text editor can finish without downloading VS Code, an extension or a separate compiler.
- Follow the [version workflow](../../../../CONTRIBUTING.md#version-roadmap-branches) after separate release authorization. Use GitHub CLI to attach archives and checksums to GitHub Releases. Download and verify each published file before enabling its Install link. Deploy the approved website to GitHub Pages and recheck the public paths, lesson media and release links. Keep previous version links working.
