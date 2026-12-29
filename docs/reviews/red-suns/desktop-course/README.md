# SMS Engine · From the website to a playable game

**Proposal for [v1.24.0](../../../roadmaps/v1.24.0.md)** · [Open the website preview](#try-the-website) · [Course Markdown](../../../guides/red-suns/README.md)

A new reader should be able to discover SMS Engine, install it, play Escape the Red Suns and build their own version. The only work outside the desktop app after installation is reading the guide and editing Go in the last lesson.

| Where | What belongs there |
|---|---|
| **GitHub Pages** | Explain SMS Engine, show how to install it and teach the full course. |
| **GitHub Releases** | Host versioned desktop downloads with the entire library bundled, plus checksums and release notes. |
| **SMS Engine** | Create projects, author every asset, publish and import, save copies, restore checkpoints, test and play. |
| **Text editor** | In Lesson 7, add two lines of Go in the learner’s game copy. |

**Available for review.** The website renders the complete guide for the development checkout. The Install page describes the planned release. The GUI actions below are requirements for that release. The site and binary packages have not been published.

## GitHub Pages

The proposed project site is `marciodojr.github.io/mastersystem-design/`. The website is independent of the desktop window. Readers can keep it open beside the editor.

![Website proposal with an introduction to SMS Engine, the Map workspace and three Red Suns planets.](images/website-overview.png)

[Installation page](images/website-install.png) · [Tutorial view](images/website-tutorials.png)

| Page | Reader’s question | Proposed content |
|---|---|---|
| **Overview** | What can I make? | Introduce the Master System game editor, emulator and built-in compiler. Show a real workspace, a finished game and paths to Install and Tutorials. |
| **Install** | Which file do I need? | Match operating system and processor to a verified GitHub Releases asset. Show how to extract it, open the app, choose a folder and confirm that the library is available. |
| **Tutorials** | How do I make this game? | Lead with the Red Suns playthrough, six workspace lessons and the final Go lesson. Include previous and next navigation, a direct link to each lesson, a recovery point and a way back to installation. |

## Try the website

1. Open the **Course website** check on the pull request. In the run summary, download **sms-engine-website** from **Artifacts**. Extract the archive and open **index.html**. Contributors can also [build the preview locally](../../../../CONTRIBUTING.md#preview-the-course-website).
2. Choose **Tutorials**. Watch the flight and hear the five effects. Open **On this page** to jump to setup or a recovery section. On a phone, expand **Escape the Red Suns** to see the lessons.
3. Follow a link from Tiles into the [tile grids](../../../guides/red-suns/02-tile-grids.md) or from Maps into the [terrain plans](../../../guides/red-suns/03-terrain.md). Check that you can return to the lesson. Finish with [Lesson 7](../../../guides/red-suns/from-editor-to-go.md) and compare the two routes.

The [guide](../../../guides/red-suns/README.md) is the only place to edit the tutorials. Its course table determines the sidebar, lesson count and previous and next links. The [site builder](../../../site/build.py) renders the introduction, seven complete lessons and two reference sheets. It keeps the original media paths, heading links, tables and code blocks. Readers can browse the course, watch the GIFs and play the sound sample offline. Links outside the course, including source and checkpoint references, open the matching revision on GitHub.

The current guide still uses a terminal for setup and some project operations. When the missing editor actions are ready, change those steps and recordings in the same Markdown files. Rebuild the website for the release revision.

## Download and first launch

### On GitHub Pages · Play first

Keep the [guide opening](../../../guides/red-suns/README.md#play-the-finished-game-first) and its labeled journey ahead of setup. Link to Install for new readers. Readers with the app can go straight to [project setup](#in-sms-engine--choose-a-project).

### On GitHub Releases · Desktop packages

Attach each supported binary archive to the corresponding **GitHub Release**, starting with v1.24.0. These are **candidate names**. Each package must include the editor, emulator, compiler, entire library, original Red Suns projects and required notices. The website links to the verified release assets. Neither the website nor a source checkout is required to load assets, build or play.

| Computer | Candidate asset | Reader action after download |
|---|---|---|
| Windows x64 | `smsengine-v1.24.0-windows-amd64.zip` | Choose **Extract All**, then open **SMS Engine.exe**. |
| Mac with Apple silicon | `smsengine-v1.24.0-macos-arm64.zip` | Unzip, move **SMS Engine** to Applications and open it. |
| Mac with Intel processor | `smsengine-v1.24.0-macos-amd64.zip` | Use the Intel package and follow the same steps. |
| Linux x64 | `smsengine-v1.24.0-linux-amd64.tar.gz` | Extract the archive with the file manager and open **smsengine**. |

Help readers identify the processor using **About This Mac** or the system **About** panel. Link each tested package directly and provide a versioned release page as a fallback. Explain how to recognize the application archive among the source downloads. If a package is missing or the operating system blocks it, identify the affected target and list the available verified packages. Keep platform security controls enabled.

### In SMS Engine · Choose a project

Opening the application goes straight to **Choose a project** on every platform. The only location the reader needs to choose here is where to keep the project.

| Startup choice | What the reader sees |
|---|---|
| **New project** | Pick a parent folder, name the new project, check the destination and create it. The ordinary Tiles workspace opens with the included library available. |
| **Open folder** | Pick an existing project. Reopen the saved work. An empty folder offers an explicit path to project creation. |
| **Set up Red Suns** | Pick a writable parent folder and confirm the new **Red Suns** folder. Open **cinder** in Emulator. Choose **Build & Play**, tap **Z** on Earth and use the arrow keys. The entire reference game is ready before Lesson 1. |

**One place for the course.** Inside a course project, **Open folder** offers shortcuts to **Practice**, **Imports**, **Cinder**, **Recover a checkpoint**, **Save a project copy** and **Browse folders**. Keep the existing unsaved-change prompt. Leave other projects’ folder navigation alone. If the selected folder already contains a course, offer to reopen it or create a different folder. Cancel, failed writes and duplicate clicks must leave existing projects intact.

**Full library included.** Embed every entry in the [bundled library](../../../../romkit/library/README.md) in each desktop build. The current snapshot has 8 palettes, 14 Tile Sets and 78 sounds. Compare paths and file contents against the release revision, including layouts, metadata and the library license. Counts alone cannot show that an asset arrived intact.

**Private practice.** Make the included catalog available on first launch without a second download. Keep its originals intact. In a course project, default to the initially empty **Course library** shared by Practice and Imports. Let readers switch to **Bundled library** from Browse. Publish to the writable library and preserve user publications on upgrade. All the data needed to play travels with the project.

## Six editor lessons without a terminal

Every lesson teaches one SMS Engine workspace. Keep the guide open in the browser and create everything in **practice**. Save before switching. To test a publication, switch to **imports** and come back. A checkpoint opens a fresh practice copy at the end of the selected lesson. A playtest uses a fresh copy of the reader’s own saved work. Each result shows its project name and location so the reader can return to the right copy.

| Lesson | Replace the current manual step | What proves it worked |
|---|---|---|
| [1 · Palettes](../../../guides/red-suns/01-palettes.md) | Open **practice**, assign Dusk and Suit, save, then publish and switch to **imports** from the folder menu. | Changing ink A on the import leaves both the saved palette and publication red. |
| [2 · Tiles](../../../guides/red-suns/02-tiles.md#make-the-poses-available-to-sprites) | Select **Crew** in Tiles and choose **Review sprite patterns → Apply allocation**. Show the sheet, current and proposed slots and capacity. Use the same review for the optional imported left-facing repair. | The 17 sample slots keep their order. The 20 Crew cells occupy 17–36. Repeating the review adds nothing. |
| [3 · Maps](../../../guides/red-suns/03-maps.md#fly-your-maps) | Save the three rooms. Choose **Test maps**, then **Emulator → Build & Play** in the test copy. | The white square stops at a blocked bridge. Fix the plank in practice, make another test copy and cross. |
| [4 · Sprites and animations](../../../guides/red-suns/04-sprites-and-animations.md) | Continue from Maps in practice. Preview Walk, Patrol and Walk left, then open Cinder for comparison. | The boots stay planted. After a left step the visor still points left when stopped or walking vertically. |
| [5 · Entities](../../../guides/red-suns/05-entities.md#make-a-playable-copy) | Save a moved ration and choose **Test entities**. Check the silent game, restore the original position in practice and try again. | Only the current location grants food. The hatch requires both supplies. |
| [6 · Sounds](../../../guides/red-suns/06-sounds.md#connect-the-sounds-to-the-game) | Publish and audition the five effects. Choose **Test sounds** to bind them to a full three-planet test copy. | Two beeps announce the last light. Holding Z through launch starts the roar once. |

For the three test actions and **Create game copy**, offer a **Red Suns** menu in the Emulator workspace of course projects. Keep **Build & Play** bound to the open project. A test opens a new copy and identifies its source. If something is missing, show the lesson, item and editor that can fix it. A misspelled Warning, for example, should lead back to Sound. Rebuilding a test must never overwrite a learner’s edited Go files.

For sharing, use **Open folder → Save a project copy** and choose a new destination. SMS Engine should include the manifest, source and all required assets, leave the original open and refuse to overwrite existing work. Reopen the copy without the course library. The reader should never have to copy folders, edit JSON, generate files manually or run a command. In every lesson show how to save, reopen, recover and continue, including the optional exercises. Retain the existing drawings, step tables, terrain plans and useful clips. Record changed steps at reading width with synchronized button labels for clicks, held keys and releases.

## Lesson 7. Write the route

[Lesson 7](../../../guides/red-suns/from-editor-to-go.md) now teaches the route, how a saved placement reaches the cartridge and how the countdown works. The current copy starts with all three planets. The reader removes two calls to try the shortcut and restores them to fly home.

For the packaged course, **Create game copy** should start the reader at the shortcut in a new **my-game** project. Keep the six saved lessons, previous game copies and finished reference intact. **Open Go source** should open that copy’s **cmd/game.go** in the reader’s text editor. Keep the [same route exercise](../../../guides/red-suns/from-editor-to-go.md#fly-all-three-planets) and return to SMS Engine for **Build & Play**. Replace the copy command in the guide when the actions ship.

## What the review found

At `1ba42bf0`, the introduction has five shell blocks, Lessons 1–6 have 4, 8, 5, 5, 5 and 5, and the optional Go walkthrough has two. **39 blocks** cover setup, switching, pattern allocation, preview generation, sharing and recovery. The tile grids and terrain reference have none. A GitHub CLI review found Pages disabled and 24 releases through v1.23.0 with no attached files. The [existing workflow](../../../../.github/workflows/ui.yml) verifies UI assembly.

| Area | Reuse | Work to plan after review |
|---|---|---|
| Website | [Guide Markdown and media](../../../guides/red-suns/README.md) | Rebuild the same site from the release revision and verify navigation, media and links on GitHub Pages after authorization. |
| Distribution | [Version workflow](../../../../CONTRIBUTING.md#version-roadmap-branches) | Package the reviewed revision for each target, verify the bundled inventory, and attach the tested archives and checksums to GitHub Releases. |
| Startup | [Desktop entry](../../../../internal/smsengine/app.go), [folder browser](../../../../internal/smsengine/gui/editor/file_browser.go) and [project storage](../../../../internal/smsengine/gui/editor/project/project.go) | Handle direct launch before the command dispatcher. Keep explicit commands working. Use the desktop picker where available and the built-in browser otherwise. Distinguish opening and creating before any write. |
| Library and projects | [Embedded catalog](../../../../romkit/library/bundle.go), [starter, checkpoints and reference](../../../../romkit/examples/redsuns/README.md) | Seed a writable catalog on first use and include the course source and assets in the app. Resolve paths independently of the working directory. Keep existing and partially installed destinations safe. |
| Patterns | [Current allocation review](../../../../internal/smsengine/cli/patterns.go) | Use the existing pattern planner in Tiles. Revalidate the reviewed state on apply. Reject a stale plan or overflow. Treat a successful change as one undoable operation. |
| Game copies | [Flight preparation](../../../../romkit/examples/redsuns/maps/main.go), [crew checks](../../../../romkit/examples/redsuns/maps/crew.go) and [sound bindings](../../../../romkit/examples/redsuns/maps/sound.go) | Share the underlying Go operations between the desktop and existing command. Package the templates. No external helper process, Go installation or repository paths should be required. |
| Screen and state | [Workspace shell](../../../../internal/smsengine/gui/editor/shell/ui/workspace.yaml) and [Emulator toolbar](../../../../internal/smsengine/gui/editor/emulator/ui/toolbar.yaml) | Keep the startup choices above the course card at both sizes. Wrap text and scroll folder results. Keyboard focus, Escape and cancellation belong to the visible dialog. Keep the previous project, drafts and working playback available after a failure. |

### Preview checks

The [preview build](../../../../.github/workflows/website.yml) checks local page links and heading fragments, then compares each page and its media with the Markdown guide. It uploads a static website archive for review. It has read-only repository access and no deployment step.

Checked all 12 pages in Chrome at 320, 390, 768, 848, 1160 and 1280 pixels with standard and reduced motion. Opened the site both from disk and under a local `/mastersystem-design/` path. Tested the lesson sequence, the Crew grid link and return, the recovery link, keyboard control of GIFs and playback of the five effects. The ten Markdown pages retained all lesson text, 38 tables, 100 code and grid blocks, 59 embedded recordings and the original media files.

### Evidence for the route exercise

Replayed the edited [Lesson 7](../../../guides/red-suns/from-editor-to-go.md#take-a-shortcut-to-earth) against the [Lesson 6 checkpoint](../../../../romkit/examples/redsuns/checkpoints/06-sounds.json) at `a3760206` in a disposable project. Removing just the two visits made the short exercise. Putting both back produced the **same 32 KiB image** as the full reference. The [existing forward inputs](../../../milestones/160-sounds.md#independent-replay-and-measurements) through Cinder plus 180 idle frames reached HOME at frame 1096. The full route reached HOME at frame 2750. In each emulator the two HOME images matched.

| Route | Kit checksum | SHA-256 |
|---|---|---|
| Cinder only | `8129` | `fea9b9e38e609d71fb6ae41243d63513d9ce58043274ec3d6184735cbc9ec3eb` |
| Restored route | `71c2` | `e8ae8806efbcf44b1d1dd73584c253d2ba69061e5f91969303f2d36f2b6f8285` |

Checks used SMS Engine and Genesis Plus GX v1.7.4 with Master System II, NTSC-U, BIOS and overscan disabled as in the [replay notes](../../../milestones/161-course-replay.md#replay-the-routes). No proposed packages, installed desktop sessions or physical consoles were tested.

### Before offering downloads

- Build versioned candidate archives from the same reviewed revision. Include the executable, catalog, course data, licenses and notices. Exclude private files, build output and ROM images. Record the asset inventory and archive checksums.
- Validate each target on a clean desktop with no Go installation or source checkout. Check normal launch, folder permissions, paths with spaces and accented characters, cancel, restart, upgrade, library availability, audio and a complete build from the reader’s files. Record signing and platform trust checks and any unverified targets.
- Verify the [course requirements](../../../roadmaps/v1.24.0.md#review-the-release-proposal) from the packaged app, including a first-time reader run. Keep any developer commands in contributor documentation.
- Follow the [version workflow](../../../../CONTRIBUTING.md#version-roadmap-branches) after separate release authorization. Use GitHub CLI to attach archives and checksums to GitHub Releases. Download and verify each published file before enabling its Install link. Deploy the approved website to GitHub Pages and recheck the public paths, lesson media and release links. Keep previous version links working.
