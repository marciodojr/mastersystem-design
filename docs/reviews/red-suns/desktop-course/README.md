# SMS Engine · From the website to a playable game

**Proposal for [v1.24.0](../../../roadmaps/v1.24.0.md)** · [Website preview](website.html) · [Desktop preview](preview.html) · [Current guide](../../../guides/red-suns/README.md)

A new reader should be able to discover SMS Engine, install it, play Escape the Red Suns and build their own version. The only work outside the desktop app after installation is reading the guide and editing Go in the last lesson.

| Where | What belongs there |
|---|---|
| **GitHub Pages** | Explain SMS Engine, show how to install it and teach the full course. |
| **GitHub Releases** | Host versioned desktop downloads with the entire library bundled, plus checksums and release notes. |
| **SMS Engine** | Create projects, author every asset, publish and import, save copies, restore checkpoints, test and play. |
| **Text editor** | In Lesson 7, add two lines of Go in the learner’s game copy. |

These are local design previews. No website or binary release has been published as part of this review.

## GitHub Pages

The proposed project site is `marciodojr.github.io/mastersystem-design/`. The website is independent of the desktop window. Readers can keep it open beside the editor.

![Website proposal with an introduction to SMS Engine, the Map workspace and three Red Suns planets.](images/website-overview.png)

[Installation page](images/website-install.png) · [Tutorial view](images/website-tutorials.png)

| Page | Reader’s question | Proposed content |
|---|---|---|
| **Overview** | What can I make? | Introduce the Master System game editor, emulator and built-in compiler. Show a real workspace, a finished game and paths to Install and Tutorials. |
| **Install** | Which file do I need? | Match operating system and processor to a verified GitHub Releases asset. Show how to extract it, open the app, choose a folder and confirm that the library is available. |
| **Tutorials** | How do I make this game? | Lead with the Red Suns playthrough, six workspace lessons and the final Go lesson. Include previous and next navigation, a direct link to each lesson, a recovery point and a way back to installation. |

Use the [existing Markdown course](../../../guides/red-suns/README.md) as the single source of the published lessons. Generate the site from the matching release revision. Preserve the subject folders for labeled GIFs, reference drawings and sound samples. Resolve page and asset links under the project path, including direct visits to a lesson. Include readable text steps when animation is disabled. The website mockup uses short excerpts to review the layout and sequence.

## Try the proposal

Open **website.html** and **preview.html** locally from the checkout. GitHub shows the HTML source, so this review also includes screenshots. No network connection is needed for either preview.

1. On the website, open **Install** to review the planned packages. Choose **Start the course** to watch the original flight. Use **Tutorials** to inspect a sample from any lesson.
2. Follow **Desktop preview** to **Choose a project**. Choose **Set up Red Suns**. Try the read-only destination, then select **Games → Create course**.
3. Choose **Build & Play** to watch the current recording. Choose **Open folder → Practice**. Try **Tiles → Review sprite patterns**, cancel once, then apply. Try **Save a project copy** from the folder menu or recover a checkpoint.
4. Try **Test maps**, **Test entities** and **Test sounds**. From the seventh lesson, choose **Create game copy → Create and open → Build & Play → Open Go source**. Add the two visits below, save and build again.

The desktop preview simulates folders and builds. Its size selector switches between 1160 × 820 and 848 × 620. **Hide GIFs** replaces motion with a still. The lesson list, text editor and expanded toolbar labels help review the sequence. In the finished product the guide will be on GitHub Pages and the existing workspace toolbars will keep their icons.

## Download and first launch

### On GitHub Pages · Play first

**Proposed opening copy**

> A wormhole drops your ship into a galaxy with two dying red suns. Your next landing is always the next planet to explode. Can you find food and oxygen, slip past the patrol and return to the hatch in thirty seconds?
>
> Fly the whole journey first. Then build the islands, draw the astronaut and write the route home.

![The current labeled flight from Earth through the wormhole to Cinder, Shoal and Shard.](../../../guides/red-suns/images/00-getting-started/journey.gif)

*Keep this recording at the start of the Red Suns course. The yellow labels show held controls. The clip jumps ahead from Shoal to Shard.*

Follow the clip with links to Install and [first launch](#in-sms-engine--choose-a-project). Anyone who already has SMS Engine can go directly to the project chooser.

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

![Proposed first launch with New project, Open folder, and a Red Suns course card showing the lava map.](images/start-1160.png)

[Compact startup at 848 × 620](images/start-848.png)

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

![Proposed walkthrough of Crew with the current labeled editor clip and the new pattern review step.](images/tiles-848.png)

[Lesson view at 1160 × 820](images/tiles-1160.png)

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

**Why did the ship skip two planets?** The maps say what a planet looks like. The game loop chooses which ones you visit.

1. From the saved **practice** project or a recovered Lesson 6 copy, choose **Emulator → Red Suns → Create game copy**. Keep the complete **cinder** reference and Lesson 6 sound test. The new **my-game** exercise contains all three maps, all five effects and a deliberately short route.
2. Choose **Build & Play**. Launch from Earth, collect both supplies on Cinder and escape. You arrive **HOME** early. Pause and choose **Open Go source**. SMS Engine opens the copy’s **cmd/game.go** in a graphical text editor, prompting for an editor if needed. This is the only external editing step.
3. Find the last loop in `main`. Between `visit(cinder)` and `returnHome()`, add `visit(shoal)` and `visit(shard)` on separate lines. The finished loop should match the [game source](../../../../romkit/examples/redsuns/cinder/cmd/game.go).

```go
for {
    departure()
    visit(cinder)
    visit(shoal)
    visit(shard)
    returnHome()
}
```

4. Save the text file. Return to **my-game** in SMS Engine and choose **Build & Play** again. If the build fails, use **Log** to find the line, check spelling and parentheses, save and retry. If you see the color strips, reopen **my-game**. If you skip Shoal, check which copy you saved and where you put the two calls.
5. Look for one personal edit on the flight. Cross the islands on Shoal and the ice on Shard. After the third escape, check **HOME** and press **Z** to start over. Reopen the project and build again.

![The reader can edit the shortened route and check where the game will stop. The text editor represents an external application.](images/code-1160.png)

[Compact code exercise at 848 × 620](images/code-848.png)

**Explain the connection.** Each call to `visit` waits for a successful escape. A retry stays on the same planet. `land` loads that room’s map, both palettes and the crew. The player’s boots meet a saved placement, the actor definition determines the reward and `rationSound` starts the named effect. Use the [ration and clock experiment](../../../guides/red-suns/from-editor-to-go.md) as a follow-up. Leave generated asset declarations alone.

## What the review found

At `1ba42bf0`, the introduction has five shell blocks, Lessons 1–6 have 4, 8, 5, 5, 5 and 5, and the optional Go walkthrough has two. **39 blocks** cover setup, switching, pattern allocation, preview generation, sharing and recovery. The tile grids and terrain reference have none. A GitHub CLI review found Pages disabled and 24 releases through v1.23.0 with no attached files. The [existing workflow](../../../../.github/workflows/ui.yml) verifies UI assembly.

| Area | Reuse | Work to plan after review |
|---|---|---|
| Website | [Guide Markdown and media](../../../guides/red-suns/README.md) | Build a static preview for review. Validate navigation, media and links. Deploy only the public site to GitHub Pages after authorization. |
| Distribution | [Version workflow](../../../../CONTRIBUTING.md#version-roadmap-branches) | Package the reviewed revision for each target, verify the bundled inventory, and attach the tested archives and checksums to GitHub Releases. |
| Startup | [Desktop entry](../../../../internal/smsengine/app.go), [folder browser](../../../../internal/smsengine/gui/editor/file_browser.go) and [project storage](../../../../internal/smsengine/gui/editor/project/project.go) | Handle direct launch before the command dispatcher. Keep explicit commands working. Use the desktop picker where available and the built-in browser otherwise. Distinguish opening and creating before any write. |
| Library and projects | [Embedded catalog](../../../../romkit/library/bundle.go), [starter, checkpoints and reference](../../../../romkit/examples/redsuns/README.md) | Seed a writable catalog on first use and include the course source and assets in the app. Resolve paths independently of the working directory. Keep existing and partially installed destinations safe. |
| Patterns | [Current allocation review](../../../../internal/smsengine/cli/patterns.go) | Use the existing pattern planner in Tiles. Revalidate the reviewed state on apply. Reject a stale plan or overflow. Treat a successful change as one undoable operation. |
| Game copies | [Flight preparation](../../../../romkit/examples/redsuns/maps/main.go), [crew checks](../../../../romkit/examples/redsuns/maps/crew.go) and [sound bindings](../../../../romkit/examples/redsuns/maps/sound.go) | Share the underlying Go operations between the desktop and existing command. Package the templates. No external helper process, Go installation or repository paths should be required. |
| Screen and state | [Workspace shell](../../../../internal/smsengine/gui/editor/shell/ui/workspace.yaml) and [Emulator toolbar](../../../../internal/smsengine/gui/editor/emulator/ui/toolbar.yaml) | Keep the startup choices above the course card at both sizes. Wrap text and scroll folder results. Keyboard focus, Escape and cancellation belong to the visible dialog. Keep the previous project, drafts and working playback available after a failure. |

### Preview checks

**Website.** In Chrome, checked Overview, Install, Play first and all seven lesson samples at widths of 320, 390, 768, 848, 1160 and 1280 pixels with standard and reduced motion. Course navigation, recording visibility and local media passed. Followed the Install link into the desktop preview, the return link to Overview and the Lesson 7 link to the code exercise.

**Desktop.** Checked the local preview in Chrome at both proposed sizes. First launch and Reset both showed **Choose a project**. Tested ordinary and course folder selection, cancellation, read-only and occupied destinations, saving a project copy, imports, all six recovery points and the Go editor handoff in the simulation. The exercise distinguished an unsaved change, a bad line, the short route and the restored route. All preview image references loaded. The screenshots show the proposal with review navigation hidden.

### Evidence for the proposed exercise

A feasibility check used a disposable copy from the [Lesson 6 checkpoint](../../../../romkit/examples/redsuns/checkpoints/06-sounds.json) at `1ba42bf0`. Removing just the two visits made the short exercise. Putting both back produced the **same 32 KiB image** as the full reference. The [existing forward inputs](../../../milestones/160-sounds.md#independent-replay-and-measurements) through Cinder plus 180 idle frames reached HOME at frame 1096. The full route reached HOME at frame 2750. In each emulator the two HOME images matched.

| Route | Kit checksum | SHA-256 |
|---|---|---|
| Cinder only | `8129` | `fea9b9e38e609d71fb6ae41243d63513d9ce58043274ec3d6184735cbc9ec3eb` |
| Restored route | `71c2` | `e8ae8806efbcf44b1d1dd73584c253d2ba69061e5f91969303f2d36f2b6f8285` |

Checks used SMS Engine and Genesis Plus GX v1.7.4 with Master System II, NTSC-U, BIOS and overscan disabled as in the [replay notes](../../../milestones/161-course-replay.md#replay-the-routes). The code box in this preview checks the order of the five lines. It does not run Go. No proposed packages, installed desktop sessions or physical consoles were tested.

### Before offering downloads

- Build versioned candidate archives from the same reviewed revision. Include the executable, catalog, course data, licenses and notices. Exclude private files, build output and ROM images. Record the asset inventory and archive checksums.
- Validate each target on a clean desktop with no Go installation or source checkout. Check normal launch, folder permissions, paths with spaces and accented characters, cancel, restart, upgrade, library availability, audio and a complete build from the reader’s files. Record signing and platform trust checks and any unverified targets.
- Verify the [course requirements](../../../roadmaps/v1.24.0.md#review-the-release-proposal) from the packaged app, including a first-time reader run. Keep any developer commands in contributor documentation.
- Follow the [version workflow](../../../../CONTRIBUTING.md#version-roadmap-branches) after separate release authorization. Use GitHub CLI to attach archives and checksums to GitHub Releases. Download and verify each published file before enabling its Install link. Deploy the approved website to GitHub Pages and recheck the public paths, lesson media and release links. Keep previous version links working.
