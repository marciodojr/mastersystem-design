# Master System Emulator User Manual

This manual covers [SMS Engine v1.30.0](https://github.com/marciodojr/mastersystem-design/releases/tag/v1.30.0) and the development checkout. See the [latest release](https://github.com/marciodojr/mastersystem-design/releases/latest) for newer versions.

This guide covers building and running the emulator with a ROM file you are permitted to use. ROM images are supplied by the user; none are included with the project.

For the kit tools and examples, see [Build your own SMS ROM](#build-your-own-sms-rom).

## Start SMS Engine from a desktop package

Choose your system on the [Install page](https://omg.xyz.br/install.html) or use the v1.30.0 links below. Extract the whole archive before opening the app. On macOS, check **About This Mac** for your processor.

| Download | How to launch |
|---|---|
| [Windows x64](https://github.com/marciodojr/mastersystem-design/releases/download/v1.30.0/smsengine-v1.30.0-windows-amd64.zip) | Choose **Extract All**, then open **SMS Engine.exe**. |
| [Mac with Apple silicon](https://github.com/marciodojr/mastersystem-design/releases/download/v1.30.0/smsengine-v1.30.0-macos-arm64.zip) or [Intel Mac](https://github.com/marciodojr/mastersystem-design/releases/download/v1.30.0/smsengine-v1.30.0-macos-amd64.zip) | Move **SMS Engine** to Applications and open it. |
| [Linux x64](https://github.com/marciodojr/mastersystem-design/releases/download/v1.30.0/smsengine-v1.30.0-linux-amd64.tar.gz) | Open **smsengine** in the extracted folder. |

The [SHA-256 checksums](https://github.com/marciodojr/mastersystem-design/releases/download/v1.30.0/SHA256SUMS) cover four desktop packages, both game projects and The Last Hatchling course. The [Linux download is signed](#verify-a-signed-download). The Windows executable is unsigned. Both Mac apps have ad hoc signatures only and no notarization. Windows and macOS signing are coming soon. Keep platform security checks enabled.

SMS Engine v1.30.0 uses the [three-stripe application icon](../internal/brand/icon-32.png). On Linux, choose **smsengine.png** from the extracted package when creating a desktop shortcut. Changing a project's picture on Welcome only affects that project.

Use a desktop session with graphics and audio. The app includes the compiler, emulator, full asset library and course resources.

Launch SMS Engine without arguments. [Version 1.30.0](releases/v1.30.0.md) opens **Welcome**. The older v1.24.0 packages show **Choose a project** with the same project actions in a list. In those packages, use **Open folder** for **Open project** and choose **Practice**, **Imports** or **Recover a checkpoint** directly from the list.

![Welcome showing project actions, recent projects, the release summary link and walkthroughs.](reviews/welcome/images/carousel-tide.png)

Welcome has a [two-game carousel](reviews/welcome/images/carousel-tide.png) above the illustration. Select **Red Suns** or **Tidewatch**, click either arrow, or focus the selector and press **Left** or **Right**. Click the illustration to open the selected lesson list. Each course has its own setup, Practice shortcut and **…** menu. Switching games leaves the current project and unsaved edits intact. Welcome starts on Red Suns at launch.

On Welcome, press **Tab** or **Shift+Tab** to move between controls. Use the arrow keys to move to a nearby control and **Enter** to activate it. **Esc** closes a dialog, returns to an open project or offers to quit on first launch. Use **Browse** to change the parent folder and check the destination before confirming. The bottom left shows the folder name when you open a project and can show its project name after a save. Use the path in the window title to tell copies apart.

| Action | Result |
|---|---|
| **New project** | Enter a name, keep or change the suggested icon and choose **Create project**. The project includes a small sample program. |
| **Open project** | Select a folder containing `smsengine.json`, check its icon and confirm **Open project**. If the folder is empty, you can create a named project inside it. Cancel to leave it unchanged. |
| **Tidewatch** | Choose **Set up Tidewatch → Create course** to make a separate Practice, Imports and Course library. Use **Open Practice** to return or **…** to choose **Imports**, **Recover Tidewatch** or **Play a fresh copy**. A fresh copy builds and starts the finished Lesson 7 game automatically in its own folder. Listen for the beacon bell when the pier appears. The game uses short sound effects with quiet gaps between them. [Guard the bend](guides/tidewatch/first-wave.md) or [draw your own route](guides/tidewatch/01-pier.md). Then [choose a tower](guides/tidewatch/02-towers.md), [animate and scout enemies](guides/tidewatch/03-enemies.md), [specialize a tower](guides/tidewatch/04-upgrades.md), [pack for a siege](guides/tidewatch/05-items.md) and [bring the fleet home](guides/tidewatch/06-fleet.md). Finish by [designing a wave in Go](guides/tidewatch/07-opening.md). |
| **Set up Red Suns** | Choose **Create course**. **Practice**, **Imports** and **Course library** are created together. To reuse that course, choose **Resume**. |
| **Recent projects** | Click a name or path to open the project. Click its picture to choose an icon. **View all** lists up to twelve projects. Hover over a name or give it keyboard focus to see the full path. If a project moved, choose **Locate folder**. |
| **Walkthroughs** | Select the game illustration for **Play first** and all seven lessons. The smaller cards preview Tiles, Sprites and Sound. **Read lesson** opens the full instructions in your browser. |
| **Open Practice** | Continue your current lesson in the selected course. Use **…** beside this button for **Imports**, recovery or setup in a different folder. |
| **What’s new** | Read the release date and highlights offline. **Full release notes**, **Downloads** and **Documentation** open in your browser. If it cannot start, the editor displays the address. |

**Choose a project icon.** Select **Change icon** to browse [256 icons in 32 categories](reviews/welcome/project-icons.md). Turn pages with the arrows beside the page number, the wheel or **Page Up** and **Page Down**. Hover over a picture or move with the arrow keys to read its name. Click it or press **Enter**, then choose **Use icon**. **Esc** cancels the picker. Confirm the project form to save your choice.

**Edit an icon from Welcome.** In **Recent projects** or **View all**, hover over the picture beside the name to reveal a pencil. Click the picture, pick an icon and choose **Use icon**. The change saves immediately without opening the game or disturbing your current work. With the keyboard, focus the project name, press **Left** and then **Enter**. **Right** moves focus back to the name.

Older projects show a [temporary picture](reviews/welcome/images/icons/choose-848.png) until you save the first icon. Keep `smsengine.icon` beside `smsengine.json` when moving or sharing a project. **Save a project copy** lets you choose a different picture for the copy.

Follow [Escape the Red Suns](https://omg.xyz.br/tutorials.html) to make your own game. Only **Play first** needs the [complete game ZIP](https://github.com/marciodojr/mastersystem-design/releases/download/v1.30.0/red-suns-complete-game.zip). Extract it to a writable location, choose **Open project** and select **complete-game**, confirm **Open project**, then choose **Emulator → Build & Play**. Tap **Z** at Earth.

Follow [Tidewatch](https://omg.xyz.br/tidewatch.html) to build a tower defense game. To start with the [complete Tidewatch project](https://github.com/marciodojr/mastersystem-design/releases/download/v1.30.0/tidewatch-complete-game.zip), extract the ZIP, open **Tidewatch-complete** and choose **Emulator → Build & Play**. Tap **X** on the empty left pad to start the campaign.

Use **Open folder** at the top right to return to Welcome. **Return to** takes you back to your current project. A dot next to the name marks unsaved changes. Save before switching. If you’re asked to discard edits, **Cancel** keeps them. Press **Esc** to back out one step at a time. **Recover a checkpoint** creates a fresh copy of one of six Red Suns lesson results. **Recover Tidewatch** offers seven lessons. Choose **Open as new practice** to move the shortcut. Earlier work remains in **Recent projects**. **Save a project copy** includes saved assets, source and generated declarations. The original stays open. Share the entire new folder.

- In **Palettes**, **Tiles** or **Sound**, go to **Library → Browse**. Use the buttons at the bottom right to switch between the course and bundled libraries. Switch back to **Course library** before publishing. The shared copy of the included catalog and project shortcuts live under **smsengine** in your operating system’s user configuration directory.
- In **Tiles → Editor**, save and select a sheet. Click **Review sprite patterns** at the bottom right. Check the proposed range and capacity. **Apply allocation** adds the patterns in one undoable step. Save again to keep it.
- In **Emulator**, click **Red Suns** at the bottom right. **Test maps**, **Test entities** and **Test sounds** use your saved project to create independent playable copies. Review the included assets and choose **Create and open**, then **Build & Play**. Return to **Practice** to continue drawing.
- **Create game copy** starts the [Go lesson](guides/red-suns/from-editor-to-go.md). With the copy open, pause playback and choose **Emulator → Red Suns → Open in VS Code**. SMS Engine opens the project in a separate [VS Code](https://code.visualstudio.com/download) window with **cmd/game.go** selected. A starter project opens **cmd/main.go**. Save in VS Code with **Ctrl+S** (**Command+S** on macOS), switch back to SMS Engine and choose **Build & Play**. Open **Log** for the file and line of a build error.
- If VS Code is unavailable, open the file manually in any plain-text editor. The Red Suns menu shows the project path. Keep the **.go** extension and leave **manifest_assets.go** to SMS Engine. VS Code is optional and installed separately. You can complete the course without installing Go, extensions or extra build tools.

## Workspace help

SMS Engine v1.30.0 opens projects in **Palettes**. From left to right, the tabs are **Palettes**, **Tiles**, **Sprites**, **Entities**, **Maps**, **Sounds**, **Emulator** and **Logs**. Animations stay in Sprites. A game launched for immediate play opens in Emulator. Earlier releases and recordings use the shorter labels Map, Sound and Log.

Each workspace offers a short guide the first time you enter it, whether you opened a project from **Welcome** or with `smsengine project open`. The first tutorial, **Basics**, explains the workspace with three illustrated articles. Choose any of the three tasks below it for a practical walkthrough, or click **Skip to Palettes** on the first screen to start editing immediately. **Enter**, **Esc** and the close button also dismiss the steps.

The app remembers dismissed guides for your user account across projects and restarts. If it cannot write your preferences, it remembers them for this session. To reopen the current guide, click **Help** in the bottom bar or press **F1**. Your project, selection and unfinished edits stay in place.

- Choose a tutorial on the left with the mouse, arrow keys, **Tab** or **Shift+Tab**. Click a numbered step or press **1**, **2** or **3** to open its article. **Start reading** or **Space** opens the first article.
- Scroll the text with the wheel, scrollbar, **Up**, **Down**, **Page Up** or **Page Down**. **Home** and **End** jump to the top and bottom. The illustration stays in view.
- Under **In this tutorial**, choose another article by title or number. **Right** or **Tab** moves forward. **Left** or **Shift+Tab** moves back.
- The GIF starts at the selected step. **Pause**, **Resume** or **Space** controls playback. **Replay** returns to that step. After the last frame the whole tutorial loops.
- Click the illustration, choose **Enlarge** or press **F** to see more detail. **Back to article** or **Esc** restores your reading position.
- Choose **Back to steps** or press **Esc** from an article to return to the same tutorial. **Enter** or **F1** returns directly to the workspace from any help screen.

All [96 articles in 32 workspace tutorials](guides/workspace-help/README.md) work offline. In **Palettes → Help → Palette basics**, press **2** to compare the dinosaur tiles in [Fern and Ember](guides/workspace-help/articles/palette-basics/2.md). Press **3** to read about [palette swapping](guides/workspace-help/articles/palette-basics/3.md) and see the night colors.

**[The Last Hatchling](guides/workspace-help/the-last-hatchling.md)** follows one dinosaur game from Palettes through a final Go programming lesson. In any guide, choose **Episodes** or press **V** to see the [series list](images/frontend/help-episodes-848.png). The list opens on the current workspace. Use the arrow keys or **Tab** and **Shift+Tab** to highlight another episode. Choose **Back to steps** or press **Esc** to return to the same tutorial.

Choose **Watch on YouTube** or press **Y** or **Space** to open the selected episode in your browser. Choose **Playlist** or press **P** for the [full YouTube playlist](https://www.youtube.com/playlist?list=PLKouJZgrvwW4). Videos require an internet connection. The [written lessons and illustrations](guides/workspace-help/the-last-hatchling.md) also work offline. From Palettes, open **Episodes** and press **Up** once to select **Go programming**. Follow [A family reunion](guides/workspace-help/the-last-hatchling.md#episode-9--a-family-reunion) to edit `cmd/main.go`, then return to **Emulator → Build & Play** to test the game.

Download [the editable projects](https://omg.xyz.br/videos.html#projects), extract `the-last-hatchling-course.zip` and open `index.html` in a browser. Start Palettes with a new empty project. From Tiles onward, choose **Open project** and select the lesson’s **Start → The Last Hatchling** folder. Keep **Finished** for comparison. To play the complete game, open **09-go → Finished → The Last Hatchling** in SMS Engine and choose **Emulator → Build & Play**.

To follow one example through the editors, start with [a coin in Tiles](guides/workspace-help/articles/tile-basics/1.md). See [how it turns](guides/workspace-help/articles/sprite-basics/3.md), [what makes it a pickup](guides/workspace-help/articles/entity-basics/3.md) and [where to place it](guides/workspace-help/articles/map-basics/3.md). Then explore [its sound](guides/workspace-help/articles/sound-basics/1.md), [testing an edit](guides/workspace-help/articles/emulator-basics/3.md) and [checking a build in Logs](guides/workspace-help/articles/log-basics/3.md). The examples in Help leave your project untouched.

## Verify a signed download

The Linux archive and its checksum file are signed with Sigstore. A valid signature identifies the signer and helps detect changes after signing. It cannot guarantee that software is safe.

**Linux.** Download the archive and its **Signature bundle** into the same folder. The bundle has the archive's name followed by `.sigstore.json`. With [Cosign 3](https://docs.sigstore.dev/cosign/system_config/installation/) installed, open a terminal there. The commands below use GitHub CLI to look up the full commit from the annotated release tag.

```sh
repo=marciodojr/mastersystem-design
tag=$(gh api "repos/$repo/git/ref/tags/v1.30.0" --jq .object.sha)
REVISION=$(gh api "repos/$repo/git/tags/$tag" --jq .object.sha)
file=smsengine-v1.30.0-linux-amd64.tar.gz
cosign verify-blob --bundle "$file.sigstore.json" \
  --certificate-identity 'https://github.com/marciodojr/mastersystem-design/.github/workflows/sign.yml@refs/heads/main' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-github-workflow-sha "${REVISION:?Set REVISION to the full release commit}" \
  --certificate-github-workflow-trigger workflow_dispatch "$file"
```

Look for **Verified OK** before extracting. If verification fails, discard the download and see the [code signing policy](../SECURITY.md). The Linux checksum file covers both the archive and the CycloneDX dependency inventory. To verify that file as well, repeat the command with `file=smsengine-v1.30.0-linux-amd64.tar.gz.sha256` and its matching bundle.

**Windows and macOS.** Check the SHA-256 value against the Install page. v1.30.0 has no Windows or Mac signature bundle. Windows signing and Apple Developer ID signing and notarization are coming soon. Keep operating system protections enabled if you receive a warning.

## Prerequisites

These build prerequisites are for contributors compiling the application from source.

- Go 1.25 or newer.
- A desktop session with working graphics and audio services for interactive use.
  - On Linux, CGO enabled, a C compiler such as GCC or Clang, `pkg-config`, and X11/GLX and ALSA development headers. On Debian-like systems, the required development packages are:

  ```sh
  sudo apt install build-essential pkg-config libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev libxrender-dev libxext-dev libxxf86vm-dev libgl-dev libasound2-dev
  ```

- On Linux at runtime, a configured PulseAudio-compatible server such as PulseAudio or PipeWire's `pipewire-pulse` is preferred. A configured ALSA device is the fallback.

The Linux package command above is for Debian-like systems; other distributions use their own package names. Other desktop platforms need their supported graphics and audio runtime services. They have not been validated as interactive targets for this project.

## Build And Test

Run these commands from the repository root:

```sh
go test -count=1 ./internal/smsengine/cli ./cmd/smsengine-cli
go vet ./...
mkdir -p romkit/build/bin
go build -o romkit/build/bin/ ./cmd/smsengine-cli ./cmd/smsengine
```

These commands test the display-free CLI packages and build both executables. `smsengine-cli` runs without a display. `smsengine` requires a desktop session, including for tests. Passing these checks does not establish that a particular ROM works, that a desktop window opens, or that audio is audible.

The `gallery` command was retired in v1.10.0. To inspect a shared control, use the [component catalog](frontend-catalog.md) to find the editor that uses it. The Tile Set and Sound libraries remain available in their editors.

## Choose A ROM

Use a raw Master System ROM image that you are permitted to use. If the terms ROM, cartridge, and ROM image are unfamiliar, see [ROM images and Master System cartridges](concepts/07-rom-images.md). ROMs are not bundled, downloaded, or redistributed by this project. For the project's recorded provenance and permission decisions, see [ROM acquisition decisions](rom-decisions/README.md).

The loader accepts raw images of 8, 16, 32, or 48 KiB, or power-of-two sizes from 64 KiB through 1 MiB. It does not validate header contents. Accepted size is only a file-format boundary: it does not establish that the image is intact, that its mapper is supported, or that its game is compatible. The current cartridge implementation supports the Sega mapper; other mapper behavior is not claimed.

ROM availability, your rights to use a file, mapper support, and game compatibility are separate questions. Keep personal ROM files out of version control. The local ROM records describe permissions for specific existing test fixtures only; they do not grant rights to other files.

### Free Homebrew Sources

There is no catalog whose entire contents can be assumed to have the same license. [SMS Power's Homebrew catalog](https://www.smspower.org/Homebrew/Index) is a place to discover titles, not a blanket grant of permission. Check the rights holder's terms for the specific title and ROM file; a free download or source-code license alone may not grant permission to use a compiled ROM.

Do not treat third-party ROM archives as legal-use sources unless the rights holder's permission for the specific binary is clear. For example, the reviewed ROMSFUN Sega Master System category page does not provide rights-holder permission evidence for its listed downloads, so this manual does not recommend it as a source. This describes the evidence available on that page, not the legal status of every individual listing; see the [source review](rom-decisions/2026-12-06-romsfun-source-review.md).

The author of [Cross-Lib](https://github.com/Fabrizio-Caruso/CROSS-LIB#license) explicitly permits noncommercial use and loading its games for personal use. Its official releases include these free-to-download Master System images:

- [Cross Horde 1.0 release](https://github.com/Fabrizio-Caruso/CROSS-LIB/releases/tag/XHorde1.0): [Master System ROM image](https://github.com/Fabrizio-Caruso/CROSS-LIB/releases/download/XHorde1.0/Xhorde_sms.sms).
- [Cross Snake 2.0 release](https://github.com/Fabrizio-Caruso/CROSS-LIB/releases/tag/XSnake2.0): [Master System ROM image](https://github.com/Fabrizio-Caruso/CROSS-LIB/releases/download/XSnake2.0/Xsnake_sms.sms).

These terms support personal, noncommercial use; they do not make the games public domain or grant general permission to rehost, redistribute, sell, or include the ROMs in preloaded products. Preserve the author's terms and attribution. These titles have not been tested with this emulator, so their availability is not a compatibility guarantee. See the [dated source review](rom-decisions/2026-12-06-user-manual-homebrew-sources.md) for the permission evidence and limits.

## Run One ROM

Use `smsengine rom play` to run a ROM without opening a workspace.

Follow the [build instructions](../CONTRIBUTING.md#build-and-test-shared-playback), then provide exactly one ROM path from a graphical session.

```sh
romkit/build/bin/smsengine rom play /path/to/your-game.sms
```

The engine accepts absolute or relative paths and starts the ROM from reset. Close the play window to end the session.

## Controls

Keyboard input is assigned to two emulated controller ports:

| Controller | Direction | Button 1 | Button 2 |
| --- | --- | --- | --- |
| Player 1 | Arrow keys | `Z` | `X` |
| Player 2 | `W` `A` `S` `D` | `F` | `G` |

Standard-layout gamepads are also supported. The first two connected gamepads with a standard layout are assigned to Player 1 and Player 2. Use the D-pad or left stick for directions, and the A and B face buttons for Button 1 and Button 2. The left stick has a dead zone. Keyboard and gamepad input can be combined.

The window must be focused for the emulator to read input. Manual pause is available in the workspace. Save states, controller remapping, and an in-app quit command are not implemented.

## Video, Audio, And Focus

The current target is a North American NTSC Sega Master System II profile using the 315-5246 VDP. Video output is 256 x 192 pixels in [Mode 4](concepts/18-master-system-video-modes.md). The frontend scales it with nearest-neighbor filtering and corrects for the documented 8:7 pixel aspect ratio. The emulator generates mono PSG audio.

### Example Gameplay

The following images show native emulator frames, without window decorations or display-aspect correction. These are individual observed scenes, not claims that the games or every feature are fully compatible. The ROMs are not included.

![Zig Saber SMS gameplay with a small ship flying above red canyon terrain](images/zig-saber-gameplay.png)

Zig Saber SMS 1.0, after a simulated Button 1 press (mapped to `Z` on the keyboard). Game by ABA Games; SMS port by the Zig Saber SMS contributors.

![Scorched SMS gameplay with tanks on green terrain beneath a blue sky](images/scorched-sms-gameplay.png)

Scorched SMS v1.1.0, after simulated Button 1 and directional input, then Button 2 at the equipment screen. Button 1 and 2 are mapped to `Z` and `X` respectively. Game by Haroldo de Oliveira Pinheiro.

See [screenshot sources and license notices](images/README.md) for attribution and permissions.

Emulation updates only while the window is focused. When the window loses focus, the last game frame dims and a [pause indicator](images/paused-workspace.png) appears. Focus the Play or Workspace window again to resume automatically. The audio reader returns silence if the host requests audio while unfocused; whether a host audio backend continues requesting reads, and how much audio it buffers, can vary. On the tested Ubuntu 26.04.1 host, the user confirmed sound stopped while unfocused and returned after refocus. Other host/audio-backend focus behavior has not been verified. On refocus, updates resume and controller state is resynchronized. A manual pause in the workspace stays in effect when focus returns.

The CPU is instruction-stepped, not bus-cycle accurate. Support for PAL, other VDP models or display modes, specialty peripherals, YM2413/FM sound, and non-Sega cartridge mappers is not claimed. A supported file size, a successful startup, or diagnostic output is not proof of broad ROM compatibility. See [known compatibility limits and test evidence](compatibility/known-issues.md).

## Optional Diagnostics

Diagnostics are off by default. To enable them for one launch, set `MASTERSYSTEM_DIAGNOSTICS=1`:

```sh
MASTERSYSTEM_DIAGNOSTICS=1 romkit/build/bin/smsengine rom play /path/to/your-game.sms
```

The program writes one startup event and then bounded frontend/machine snapshots about once per second to standard error. Snapshots include focus and frame state, CPU/VDP values, input changes, and audio sample/queue counters. Set the variable to `0` or unset it to disable diagnostics.

These values help investigate runtime behavior; they do not prove correct emulation, ROM compatibility, a visible or correct picture, or audible sound.

## Linux Runtime Guidance

Use the ordinary launch command first and leave graphics environment variables unchanged. The frontend's Linux backend uses X11/GLX; a Wayland desktop may provide XWayland for it. Linux display, graphics-driver, and audio-service configurations vary, and only the host described below has the documented interactive acceptance evidence.

**One-host workaround only:** On the inspected Ubuntu 26.04.1 GNOME Wayland/XWayland host with Intel HD Graphics 620 and NVIDIA GeForce 940MX (driver 580.196.07), the shell's inherited `EGL_PLATFORM=wayland` reproducibly crashes during window creation. On that exact host, `EGL_PLATFORM=x11` allowed the window to start through XWayland:

```sh
EGL_PLATFORM=x11 romkit/build/bin/smsengine rom play /path/to/your-game.sms
```

This is not a general Ubuntu or Linux fix. Do not copy the override to another machine unless that system has independently reproduced the same startup failure. The detailed [Ubuntu desktop decision](platform-decisions/ubuntu-desktop.md) records the host and limits of its validation.

## Build your own SMS ROM

A **project** is the game you are making. Its **project folder** contains Go sources and the **project manifest** (`smsengine.json`), which lists the sources and stores editable assets and build settings. The **workspace** is the SMS Engine window where you work on one project at a time. Each **editor**, such as Map or Sound, handles part of the project. Building produces a **ROM** (`build/game.sms`) that you can play separately.

The desktop app and CLI require version 3 project manifests. Earlier projects must be converted before opening. See the [palette format and migration steps](rom-development/14-kit-tooling-and-asset-contracts.md#named-project-palettes).

Projects build a fixed 32 KiB ROM by default. For more tile and map storage, add `"cartridge": "sega-64k"` at the top level of `smsengine.json` before opening the project. The CLI and **Build & Play** also accept `sega-128k`, `sega-256k`, `sega-512k` and `sega-1024k` (1 MiB).

Choose the smallest size that fits. If the build reports switched bank gaps, reorder assets or try the next size. Each tileset or map must fit in one 16 KiB bank including its prefix. Split an oversized asset. For fixed ROM overflow, reduce code or resident data such as audio and collision.

These [experimental sizes](milestones/96-cartridge-sizes.md) use a boot header declaring 32 KiB. A loader that relies on the header can discard the remaining banks. Check the actual file size and full SHA-256 before use. For example, [Bernadete's Adventures](../romkit/examples/bernadete/README.md#build-without-a-display) uses `sega-256k` and needs the full 262,144-byte file. Physical console startup remains unverified.

Run `smsengine project open path/to/folder` to open or create a project. Pass `.` to use the current directory. All editable assets load from `smsengine.json`. Use **Save** to persist changes, then open **Emulator** and choose **Build & Play** to build from the saved assets and boot the ROM. The status bar shows the project name and latest message. After Save it shows the destination file. If the path is too long, the middle is shortened with `...`. Open **Log** to see the full path. **Unsaved** indicates pending project edits, and **ROM loaded** indicates an available emulator session. Open **Log** and scroll to read earlier messages. [Workspace walkthrough](guides/smsengine-workspace.md)

In a text field, **Ctrl+A** selects the entire value. Click to position the caret or drag over text to select it. Typing replaces the selection.

Press **Ctrl+Z** to undo. To redo, press **Ctrl+Shift+Z** or **Ctrl+Y**. On macOS, use **Command** in place of **Ctrl**. These are the default bindings. If you build the editor from source, you can [customize shortcuts and mouse gestures](frontend-guide.md#keyboard-shortcuts-and-mouse-gestures).

Typing in a search or editing a draft field does not enable **Save**. Confirm a project edit to enable it. In Tiles, Sprites and Animations search fields, **Ctrl+S** saves project changes and keeps the current filter on screen. Searches are temporary and clear when you reopen the project. In Tiles, Palettes, Sprites, Animations, Map and Sound, **Undo** or **Redo** back to the last saved state clears **Unsaved** if no other edits are pending. Saving keeps the undo history.

Hover over a button or control to see a floating label. Icons show the action name and available shortcuts. Text controls give more detail about what they do. Open **Tiles**, **Palettes** or **Sound** inside the workspace. These editors use the same project folder and **Save** button. If you close the workspace or switch projects with unsaved changes, choose **Cancel** to keep editing.

Switching tabs keeps your completed Tile edits, current mode and zoom. Leaving **Tiles** cancels an unfinished stroke or pending deletion.

The hand cursor marks enabled buttons, dropdowns, swatches, and interactive canvases. It stays visible while you pan, even outside the canvas. Text fields and selectable Log text use an I-beam. Resize arrows mark draggable dividers.

In **Tiles** pixel view, **Map**, **Sprites**, **Animations**, and **Entities**, pan the canvas by dragging with the middle mouse button or holding **Space** while dragging with the left button. Horizontal and vertical scrollbars appear when the artwork exceeds the available width or height. Drag a thumb or click its track to move the view. In **Tiles** pixel view and **Map**, the header shows dimensions and zoom. Hover over the artwork to see coordinates below it.

While dragging the Tile pencil or painting Map artwork, press **Esc** to cancel the unfinished stroke.Tiles confirms with **Stroke cancelled** and keeps earlier unsaved edits. To keep a stroke as one undoable edit, release the mouse button without pressing **Esc**.

Follow [Give the two suns their red](guides/red-suns/01-palettes.md) to build a pair of palettes, confirm both game slots and test a library copy in another project. The lesson includes the exact ink values and a saved checkpoint.

In v1.30.0, new empty projects start with **Fern** in game slot **0** and **Ember** in slot **1**. You can edit them independently. Existing projects keep their saved assignments. Open [Palette basics](guides/workspace-help/README.md#palettes) to see how the same drawing looks in each palette.

Use **Palettes → Editor** to [edit and share colors](guides/use-asset-library.md#edit-and-share-palettes). The buttons above **Project palettes** are **+** for New palette, the pencil for Rename and the trash can for Delete. Hover over an icon to see its name. Each project can have many named palettes. **Game palettes** shows both slots. Full palettes in Palettes, Tiles, Sprites and Animations use the same swatch size and order as **Tiles → Import → Palette**. Inks **0–7** fill the top row and **8–F** fill the bottom row. Hover over a swatch to read its SMS color code. On a short screen, fold **Preview** to see both slots together. Slot 1 also supplies sprite colors. Project cards show **Slot 0**, **Slot 1** or **0 + 1** for game palettes. **Artwork** means a tile set uses the palette outside the game slots. **Unused** means neither a game slot nor a tile set references it. Select a card to see its usage. Editing an ink updates every use of that palette. To experiment safely, choose **New palette → Copy** and edit the unassigned copy. To put it in the game, choose **Assign here** beside the target slot, compare the room and confirm. **Undo** in Palettes reverses a color edit or an assignment.

In **Palettes → Preview**, switch between **Tile** and **Sprite**. A gem and a hatchling let you compare palettes before you draw anything. Choose another palette card to see the same picture in its colors. Ink 0 is a solid color on tiles and transparent on sprites.

Use the list below the picture or the arrows to browse your project’s Tile Sets or sprites. Click a tile in a sheet to enlarge it. The arrows now step through tiles. Click the enlarged tile to see the sheet again. Choose **Sample · Gem** or **Sample · Hatchling** to return to the built-in drawing. Browsing leaves artwork, game slots and Undo history unchanged. The samples stay out of the project and its exports.

In **Map → Visual**, press **Shift+M** to select. Then choose **Base tiles** and enable only **Visual** under **Affected layers**. Select one tile or a block, click **Copy**, select the top-left destination cell and click **Paste**. The destination can be inside the original selection. Click without dragging, then paste to replace visible artwork starting at that cell. **Ctrl+C** and **Ctrl+V** work the same way. To preview first, click **Paste** before choosing the destination. **Undo** restores the original tile.

In **Map → Visual**, press **Shift+M** to select. Then drag a selection or use the arrow keys to move it. You can drop a block partly over its original area. Only the cells left behind are cleared. Drag back to the starting cell before releasing to cancel the move. **Undo** restores both areas.

In **Map → Visual**, press **Shift+M** to select. Then click a cell. Under **Transforms → Tiles in place**, click a flip, rotation or **Reset** button to change its orientation. Hovering leaves the canvas unchanged. Scroll to **Tile attributes** to edit the palette and priority. The highlighted buttons show its palette and priority. Choose a named game slot or a priority value, then click **Apply attributes** and **Save**. For multiple cells, **Keep** preserves each cell’s existing value for that row. [Map layers and selection](guides/smsengine-workspace.md#work-with-map-layers)

In **Sprites**, choose **Sprites** or **Animations** on the left. The browser below the canvas lists project assets. In Animations it also lets you choose artwork for a frame. Returning from another tab reveals the selected card if it matches the search. Sprites and Animations keep separate pan and zoom settings but share Undo and Redo. Leaving Animations pauses playback. While dragging a sprite, check the message beside **Find sprite** to see what releasing it will do.

Type part of a name in **Find sprite** to filter the cards. **Enter** keeps the filter. Click a card to change the sprite on the canvas. **No sprites yet** means the project has no poses. If you see **No matching sprites**, click the field and press **Esc** to clear the search and reveal the current sprite.

Click a second card in **Project sprites** to open tabs above the canvas. Each tab remembers its zoom and pan. A dot marks an unsaved sprite. Hover over a tab and click **×** to close the view. Reopen its card to keep working on the same edits.

To save just the active pose, click **Save sprite** (the disk beside **+** in **Project sprites**). Other edits stay unsaved. The top **Save** button and **Ctrl+S** save the whole project. Use them when the pose needs new or changed tile artwork.

Hover over a shortened sprite name to see it in full. Select the card and click **Copy** to make a separate pose. Moving parts on the copy leaves the original in place. Click **Rename** to select the current name. Type or paste a single line and press **Enter**. If the name is blank, correct it or press **Esc**. Renaming keeps existing animation and entity references.

**Delete sprite** removes the selected pose. If an animation or entity still uses it, the status bar identifies the dependency. Change that reference first, or choose an unused pose.

In **Animations**, use **Find animation** in the right panel to filter the list by set, direction or name. Click a sequence to open its timeline. The **×** at the right end of the timeline stops playback and closes the timeline without deleting the animation. Click the sequence again to reopen it. Hover over the centered toolbar icons to see their names. Use the overlapping squares, pencil or trash icon to copy, rename or delete the open animation. If an entity uses it, change that reference before deleting. **Sets** organizes related sequences and can synchronize timing across members of equal length.

If the project has no animations, the timeline stays hidden. Pick poses from **Project sprites** at the bottom. Shift-click a range or Ctrl-click individual sprites. The numbers show their order. The **Create animation** split button at the right of the list stays disabled until you select a sprite.

- Click **+** to open a looping animation with one eight-tick frame per selected pose in numbered order.
- Click the arrow **▾** beside **+** to preview timing, order, patterns and templates. For a walk, select three poses in order, cycle **Template** to Walk and check the four-frame preview. Choose **Generate** to apply it or press Esc to cancel.
- Drag sprite cards to a block edge to insert, or past the last block to append. A green line marks the insertion point. Drop on a block’s center to replace artwork in the blue outlines. Durations, offsets and events stay in place.
- Drag a block to move it or drag its right edge to change the hold in whole ticks. Shift-click selects a range. Use **Frame** to change duration and offsets together for the selection. Click the trash icon or press Delete to remove selected frames. At least one frame must remain.
- Press Space to play or pause. Play selects just the active frame. When paused, the canvas and **Frame → Duration** show the pose under the playhead line. Select several frames after pausing to edit their holds together. If a duration is rejected, type a value in the displayed range or press Esc.
- Drag the ruler to scrub. Home returns to the first pose. A finished one-shot holds its final pose until you press Play to restart. A highlighted **Loop** arrow means the animation repeats in the game. Hover over the speed dial to see the current rate. Speed, **Onion** and **Parts** are preview settings.
- Click below a block to add a tick event or Shift-click for a frame event. Events are saved for editing and do not trigger gameplay. Scroll the right panel to **SMS inspector** for frame and sequence warnings. Other objects in the scene also consume sprite slots.

Try [making a coin turn in place](guides/smsengine-workspace.md#make-a-coin-turn-in-place) to use the same animation in the open and behind a tree. See [Composing animations](guides/animation-workspace.md) for shortcuts, templates, directional generation and an example project.

**Undo** (Ctrl+Z) reverses the last edit in either mode without switching modes. **Redo** (Ctrl+Shift+Z or Ctrl+Y) restores it. Finish or cancel a text field first. Confirming the same name or duration keeps Redo available; making a different edit clears it.

While editing a sprite name, animation name or frame duration, you can visit another workspace and return to the unfinished text. Press **Enter** to apply it or **Esc** to cancel before changing modes or using **Ctrl+S**. To save earlier edits without finishing the field, click **Save**. The status bar names the field left out of the save. Closing or replacing the project still asks before discarding that draft.

In the project browser, drag the top handle to see more cards. On the right, choose **Sprite source → Groups** to browse the same thumbnails as Map, including groups marked **Pose only** in Tiles. Choose a tile set from **All tile sets**. **Find group** searches only group names within that selection. Press **Esc** in the field to clear the search. Select a group, then click **+** above the project cards to make a new sprite, or click the canvas to stamp it onto the current sprite. After either action, **Edit** opens with all stamped parts selected and the stamp cleared. A second click on empty space does nothing. Choose the thumbnail again to place another copy. If a placement fails, the stamp stays ready for retry. **Undo** reverses the whole stamp.

Press **Esc** to clear the picked tile or group and the current selection together. If you’re dragging, editing text or using a menu, **Esc** handles that first. Drag from empty canvas to box-select placed tiles, including individual parts of a stamped group. You can also enter **Select parts** with the dashed square or **Shift+M**. **Ctrl+click** (**Command+click** on macOS) toggles one part. Drag any selected part to move the selection together. Press **Esc** to clear it. Click a single unselected part to work on it alone.

Keep the pointer inside the canvas and press **Delete** to remove the selected parts in one step. At least one part must remain. Right-click leaves placed parts alone and cancels an active drag.

Switch to **Tiles** for one 8 × 8 pattern. Choose a tile set and click a thumbnail. Each source remembers its own tile set, scroll, zoom and borders. Choosing a thumbnail changes the next placement. Click the canvas to apply it.

For both tiles and groups, **click to add or replace, drag to move**. With **Snap** on, click anywhere in the matching grid cell. With Snap off, click the exact top-left pixel to replace a part. A different offset adds a separate part, even if the two overlap. Empty group cells leave the artwork underneath intact. Use **Select parts** to click without painting. [Placement, limits and frames](guides/smsengine-workspace.md#create-sprites-and-entities)

**Fit** shows the 256 × 256 drawing area. The center cross marks the fixed origin (0, 0). **Edit** zooms in and returns to that point. Click inside the small overview to visit a distant part. Dropping a tile or part on the overview or its border cancels the drop. To pan over artwork, drag with the middle button or hold **Space** and drag with the left button. The footer shows the hovered part’s offset from the origin. Drag a part to move it. To align a whole pose, turn on **Move pose** (four arrows) in the top toolbar and drag any part. Turn off **Snap** (magnet) for one-pixel adjustments. A red outline means the move or stamp cannot be applied. **Esc** cancels a drag.

**Game · Map 1** at the upper right follows the same slot 1 palette as Animations, Map sprite preview and the game. Hover to see its name. When space is tight, **Sprite details** starts folded to keep the source pictures visible. Its header shows the part count. Expand it to see read-only swatches and the estimated pattern size. Each distinct sprite pattern slot counts once, at 32 bytes, even if several parts use it. Ink 0 is transparent. To try another palette, use the upper-right menu. **Preview** appears beside its name while you compare. Choose **Map 1** or leave Sprites to restore game colors. Only **Palettes** changes the game's assignment.

Across editor canvases, use the wheel to scroll vertically, **Shift+wheel** to scroll horizontally and **Ctrl+wheel** (**Command+wheel** on macOS) to zoom at the pointer. Scrolling stops at the content edges. An axis that already fits stays still.

The Tiles inspector puts both mouse inks and the artwork swatches in **Painting**. When a down chevron appears at the bottom, scroll over the inspector to reach more controls. Collapse it to see the left and right inks followed by the brush width in the header. Click anywhere on the header to reopen it. Expand **Selection** for dimensions, tile details, shortcuts and **Select all**. **Preview · 1:1** shows each artwork pixel as one screen pixel, independent of canvas zoom. It starts collapsed in compact views. A down arrow at the bottom of the inspector means you can scroll down for more content. The editor remembers which sections you open or close when you switch workspaces during the session.

In a narrow Tiles Editor window, Fit, Pixel grid and Tile boundaries move together to a second toolbar row when space runs out. In **Painting**, click the opposing arrows beside the swatches or press **X** to swap the left and right mouse inks. Hover over an icon to see its action and any shortcuts. **Pixel grid** is available at **20× zoom and above**. Zooming out hides the lines and disables the button. Zoom back in to restore your previous setting. **Tile boundaries** is available from **2×**. At 1× the lines disappear so every pixel stays visible. Zooming back in restores your boundary setting. Press **Esc** to remove the selection outline. The active tile coordinates remain available in **Tile information**. The faint blue-gray grid shows where the tileset can grow. Blank tiles already in the set keep their palette color. The artwork opens centered. Press **F** to fit and recenter the artwork.

Open **Tiles → Editor** to [edit several tiles together](guides/smstile.md#arrange-tiles). Drawing and [tile search](guides/smstile.md#edit-a-saved-sheet) share one Undo and Redo timeline. Changing focus leaves the order intact. One Undo removes a continuous run of typing. A pause of half a second starts a new step. Replacing selected text or using a recognized paste shortcut separates edits. Choose a sheet preview in **Project tile sets** and paint across the join. Hover over the canvas dimensions to check how many tiles will be saved, including blank tiles. If the final row is incomplete, the tooltip lists padding separately. For example, an 8 × 2 layout can contain nine saved tiles and seven padding positions. Press **F** to fit. If the sheet still extends beyond the view at 1×, pan with **Space+drag** or the middle mouse button. During the drag, **Panning** replaces the brush preview and shows the tile coordinates under the pointer. Drag the vertical or horizontal scrollbar to see the visible tile rows or columns. Drag the top edge of the browser to reveal more sets. Right-click a selection, then left-click Cut, Copy or Paste. Copy reports the selected pixel count. With nothing selected, **Ctrl+C** prompts you to select pixels or tiles and keeps the previous copy available. **Ctrl+V** prompts you to copy first if the clipboard is empty or to select a destination if nothing is selected. Irregular and disconnected selections keep their spacing. Select one pixel or tile to place the whole copied shape. Paste starts at the upper left of the selection, overwrites existing pixels and preserves gaps in the copied shape. The tile set grows automatically. One Undo reverses both the paste and growth. Right-click again or press Escape to dismiss the menu. If every selected pixel is index 0, **Cut** leaves the clipboard unchanged. Use **Copy** to copy those zeros. One **Undo** reverses the whole stroke. Other positions stay unchanged even when the artwork matches. After saving, open **Log** to [review pattern reuse](guides/smstile.md#review-hardware-patterns). The Map brush shows the ROM budget during placement. Over-budget artwork can be saved. Reduce usage before building.

In **Project tile sets**, point at a card and use **Ctrl+wheel** (**Command+wheel** on macOS) or **+** and **−** to resize the cards. The wheel alone scrolls rows. On the Tiles canvas, **Equal**, **Shift+Equal** and **keypad plus** zoom in around the pointer. **Minus** and **keypad subtract** zoom out around it. Outside the canvas, these shortcuts use the canvas center unless another control handles them.

Opening a second tile set shows tabs above the canvas. Click a tab or its card to return to that view. A dot indicates unsaved changes. Hover over a tab and click **×** to close the view. Edits stay in the project, including edits to closed tile sets. **Save** saves them together. The tab bar disappears when only one tile set remains open.

In **Tiles**, each [ink](guides/smstile.md#inspect-colors-and-save) is an index from 0 to F. A new tile set uses the current game pair. **Painting** keeps its swatches steady as you move the pencil. Only slots used on the sheet appear in Painting. Hover over a swatch to see which mouse buttons use it. **L** means left, **R** means right and **L + R** means both. Unassigned swatches have no button label. Hover with Pencil or Line to see the outlined tile, its slot and the primary ink result. An arrow such as **3 → 7** means the same color uses another index. **Unavailable** means painting there would cancel the stroke. In **Background**, index 0 shows the color in that slot. Choose **Sprite** above the sheet to see every tile in palette 1 with a checkerboard for index 0. The canvas, actual-size preview and inks change together. Each open tab remembers this choice until you close it. Switching views leaves the artwork, saved palette assignments and Undo history unchanged.

In **Background**, empty tiles adopt the chosen ink’s palette. On painted tiles Pencil, Line and Fill find the same color in the existing palette or cancel the edit. In **Tile colors**, the **Tile set** row counts all tiles in each slot. On short screens the counts appear beside the palette names. Scroll down for the selection controls. Use the dropdowns to choose the two artwork palettes. Compare the same ink position in the **Before** and **After** grids while checking the sheet. **Apply** changes the artwork palette for this set. **Cancel** keeps the original. Neither changes the game slots. If the list shows a slim bar on the right, scroll with the mouse wheel to see more choices. Enable **Show palette slots** to see blue (0) and gold (1) markers in Background view. Numbers appear at 3× zoom and above. Sprite view hides the markers and remembers your setting. To change a group’s default colors, use **Select tiles**, drag over whole tiles and choose a named slot under **Tile colors**. **Selected tiles** shows the common slot or **Mixed** when the selection uses both. When the palettes differ, the preview shows how many selected tiles will change and compares the old and new colors. The selection outline stays visible. The tint and slot markers disappear until you apply or cancel. Choose **Apply** to confirm or **Cancel** to keep the original slots. When both palettes have identical colors, the assignment takes effect immediately. The status bar shows the destination slot and how many tiles changed. Changing the slot leaves existing map placements alone.

To edit the active tile’s primary ink, left-click a swatch, then click the Palettes icon next to Swap in **Painting**. Review the palette’s usage before editing. Return to **Tiles** to continue drawing.

Try [Paint one tree in two seasons](guides/smsengine-workspace.md#paint-one-tree-in-two-seasons) to publish a tree, import it into a blank scene and recolor just one copy in the next build.

In Tiles, Import Artwork, Palettes, Map, Sprites and Animations, click a section title to expand **+** or collapse **−** its controls. The darker area below the title shows which controls belong to that section.

The group browsers in Tiles, Map and Sprites and the single-tile picker in Sprites start with seven columns. Tiles and Map show up to seven rows. Sprites starts with four rows at 1160 × 820 or two at 848 × 620. Scroll over the pictures to see more groups or use **Ctrl+wheel** (**Command+wheel** on macOS) to zoom them.

[Build a rocket from nine tiles](guides/red-suns/02-tiles.md) walks through drawing a sheet, naming a group, preparing sprite patterns and publishing to a private library. Use the [pixel grids](guides/red-suns/02-tile-grids.md) to recreate each drawing.

Expand **Groups** in the Tiles inspector to browse the current tile set by picture. The preview shows the artwork, name and dimensions. When another named group of the same size matches the filter, **Previous pose** and **Next pose** replace the tile set name. Use them to [compare frames](guides/smstile.md#fill-group-and-frame-a-drawing) without changing your drawing. In all three workspaces, filter by name with **Find group** and toggle thumbnail borders with the **Grid** icon beside it. Hover over a thumbnail to see its name and original dimensions.

In Map, you can collapse **Brush** and keep painting with the selected group. Reopen it to see the same preview and search. Clearing **Find group** scrolls the active brush’s thumbnail into view. When pictures extend below the panel, scroll over them, drag the scrollbar or click its track. Scrolling keeps the current brush active. The Brush preview and canvas outline follow the selected rotation.

In Tiles, click a thumbnail to select the region. Click **Whole set** or press **Ctrl+A** on the canvas to select all cells, including blank margins. Select a named thumbnail to enable **Pose only**, **Rename** and **Remove**, even when the group covers the entire sheet. To [create a group](guides/smstile.md), select a rectangle of whole tiles, click **Create group**, enter a name and press **Enter**. The status confirms the name and dimensions, including blank margins. Press **Esc** while naming to cancel and keep the selection. To rename a group, select its thumbnail and click **Rename**. Names must be unique within the tile set regardless of case. **Whole set** is reserved. Correct an invalid name in place or press **Esc** to cancel. Press **Enter** to confirm. The status shows the old and new names. Cancelling or confirming the original name clears any validation error without adding an Undo step.

To remove a group, select its thumbnail and hover over **Remove** to check the name. Click **Remove** and confirm. The artwork stays selected. If another group covers the same tiles, click its thumbnail or draw a fresh selection before removing it. **Undo** restores the removed group.

Select a named group and click **Zoom to** between **Find group** and **Grid**. Press **Esc** to clear the selection for drawing. Click the return arrow or press **F** to fit the canvas. Manual zoom or pan ends group framing. Large groups may still need scrolling at 1×.

In **Tiles → Editor**, [select a rectangle or connected area](guides/smstile.md#paint-and-select). From **Select pixels**, **Shift+drag** selects whole tiles. Press **Esc** during the drag to restore the previous selection and pixel tool, even with **Shift** held. Use **Fill** on the top toolbar, **G** or **Enter** to paint it. Hold **Shift** over **Fill** to see the outline hint. Click while holding Shift to paint a one-pixel border inside the selection, including around holes. Release Shift to see the selection count again. Drag with **Eraser** (**E**) to write ink 0 freehand. **Delete** writes ink 0 only to the selection. With no selection the drawing stays intact. To clear the entire sheet, press **Ctrl+A** and then **Delete**. **Esc** clears the selection and keeps the pixels. Open **Groups** to [name a rectangle, slice frames or set saved bounds](guides/smstile.md#fill-group-and-frame-a-drawing). With **Slice sheet**, press **Enter** to preview the group count, dimensions and frame names. Hover over a shortened name to see it in full. **Esc** returns to the prefix field. Press **Esc** again to cancel. If you try to close the project during the preview, cancelling the discard prompt returns you to the editable prefix. Choose **Set bounds** with a whole-tile rectangle selected to review the new dimensions and removal count before cropping. The rectangle must include every group. Select a named group and choose **Pose only** to hide it from the Map picker. This clears the group if it is the active brush and keeps existing placements intact. **Show in Map** restores the picker entry. Each placed copy of a group follows its source positions. Groups that overlap in the sheet share the actual overlapping pixels.

**If an older map still shows the original artwork**, the cell may refer to a pattern shared by several tiles. In **Map → Brush**, choose the intended group and the layer containing the old artwork. Preview the whole group over the original placement, release to place it again, then **Save**. Future edits to that group’s source tiles will appear in the new placement. Other placements keep their existing links.

Every bundled example with graphics has a saved sheet. Edit individual tiles directly in the drawing. A one-tile set opens as a 1 × 1 sheet. [Try the Pickup Room sheet](guides/use-asset-library.md#open-an-example-sheet).

In **Tiles → Library**, choose **Browse** under **Source**. Search **Library tile sets** in the bottom browser and select a card to show its complete sheet. Click a tile to inspect its colors. Use **Fit canvas** (F) to recenter the sheet. Zoom in to enable **Tile boundaries** at 2× and **Pixel grid** at 20×. Expand **Import to project** and enter a unique local name. A blank name disables the copy action. Import opens the sheet in Editor. To publish a set, choose **Source → Publish** and select a project card. Click a tile and switch between **Slot 0** and **Slot 1** under **Artwork palettes** to see the same drawing in each palette. The highlighted grid follows the preview, with slot 0 above slot 1. Scroll down if needed and expand **Publish to library** to review and confirm the copy. Publication writes to the shared library immediately and survives project Undo or discard. [Library walkthrough](guides/use-asset-library.md#import-and-publish-tile-sets)

Under **Preview colors**, switch between **Artwork**, **Game 0** and **Game 1** to see how many tiles would change if the whole sheet used that game slot. Both artwork palettes travel with the set regardless of the preview. Import preserves pixel indices and reuses identical local palettes. Your game slots stay unchanged. [Compare a group in Map](guides/use-asset-library.md#compare-a-group-in-map) to review the game colors, create an adapted copy or preview a game-wide palette change.

Search for `Review` in **Tiles → Library → Browse** to open the [five design review sheets](guides/use-asset-library.md#open-a-design-review-sheet). When a library entry includes a matching `layout.json`, the editor restores the complete sheet and its named groups on import. Hover over **Sheet** to see group names. Save and library publication both keep the group rectangles.

Open **Map** and choose **Visual**, **Env.** or **Entities** on the left toolbar. Click the icon or its label to switch layers.

For a clear view of the map, press **I** or click the magnifying glass beside **Select**. **Inspect** lets you hover without a brush preview. In **Entities**, point at an anchor to see its thumbnail, name and placement ID. Clicking pins the details without selecting or placing an entity. Right-click to unpin. Press **Esc** or **I** to resume editing. [Inspect a map cell](guides/smsengine-workspace.md#inspect-a-map-cell)

The dashed square beside **Grid** on the top toolbar toggles **Select** (**Shift+M**). In Visual it selects artwork, in Env. it selects properties and in Entities it selects placements by their anchor cells. Drag a box and check the inspector before moving it. Add other targets under **Affected layers** to move them together. Use **Visibility** to inspect any combination of artwork, collision, entities, priority, and palettes. In Visual mode, filter **Brush** by tile set or search for a named group. Hover a picture to see its group name. Click it to [preview the group](guides/smstile.md#place-tile-sets-and-groups-in-map), then click or drag directly in the room.

Center the pointer over the destination and check the translucent preview before painting. On Base, right-click any painted tile of a complete group to pick it up. Undo reverses the entire stroke, including any tile references created for it. Regrouping the source sheet preserves existing placements.

On the **Map** toolbar, the filled plane marks the layer that receives the stamp. Choose the lower plane to paint the base underneath scenery or the upper plane to paint scenery without replacing the base. Switching layers keeps the current group and orientation. Each combined cell must fit one SMS palette bank. If a palette conflict cancels a stroke, choose a compatible slot under **Placement colors** or move the group. The rejected stroke leaves the map unchanged. The whole group must fit inside the room. A no-drop cursor explains why a placement is blocked. Move the pointer to center the translucent group preview and click to stamp the outlined tiles. A 32 × 24 **Whole set** fills the room wherever you click.

Map starts with an empty brush. **Use tile colors** respects each tile’s slot. **Mixed** means a group uses both slots. Choose a named slot to override the whole group for subsequent placements. Return to **Use tile colors** to restore each tile’s slot while keeping the current orientation. Press **Escape** to clear the group. During a stroke, Escape cancels the stroke and clears the brush. Selecting a group or clicking **Reset** restores its original orientation and per-tile palettes. The layer, priority and **Skip blanks** setting stay unchanged. Select a group to enable transforms and priority. **Priority 0** draws behind sprites. **Priority 1** draws nonzero pixels in front of sprites. The choice applies to all cells in subsequent stamps and leaves earlier placements alone. One Undo removes the whole stroke. Hover any icon for its meaning. Use **Env.** to paint or erase Solid, **Entities** to place project sprites, and **Select** to move or copy the layers checked under **Affected layers**. Pickup Room includes four tree scenarios to try through **Build & Play**. [Map layers and walkthrough](guides/smsengine-workspace.md#work-with-map-layers)

Use `smsengine` to build, edit, and test a Go ROM. The [build instructions](#build-and-test) place both executables under `romkit/build/bin/`. The table uses the command names as they appear when that directory is on your `PATH`.

| Tool | What it does | When to use it |
|---|---|---|
| `smsengine rom build` | Builds a `.sms` ROM from Go source and the asset configuration. | For command-line builds |
| [Tiles](guides/smstile.md) in `smsengine project open <folder>` | Edits patterns and their default color slots. | To create or edit graphics |
| [Sound](guides/smssound.md) in `smsengine project open <folder>` | Edits and previews project PSG effects, including a read-only Piano Roll. | To create or edit audio |
| [`smsengine-cli tilesets`](guides/import-tile-sets.md) | Previews PNG or WebP artwork, creates editable Tile Sets and places blocks in Map. | To review and apply artwork from the command line |
| `smsengine-cli tilesets generate` and `smsengine-cli sounds generate` | Generate terrain and audio batches. | To review candidates |
| `smsengine-cli palettes generate` | Prints a terrain palette as JSON. | To review 16 ordered colors |
| `smsengine-cli library install` | Copies the bundled catalog. | To start a shared library |
| `smsengine rom play` | Runs the built ROM. | To play and test it |

The editors and emulator require desktop graphics, and sound playback requires configured audio. On Linux, use the separately built `smsengine-cli` to build ROMs, generate asset declarations, and manage batches and libraries without a display. The combined `smsengine` includes the GUI dependency and is used from a desktop session. The examples write local output to `romkit/build/`. [Prerequisites](#prerequisites) · [ROM kit setup and manifests](../romkit/README.md) · [Build from your own Go project](guides/developing-roms-in-your-own-project.md)

### Migrate project assets for v1.16.0

[Update older project files](rom-development/project-format-migration.md) before opening them. Saved tiles require catalogs, map cells use stable IDs, and each placement needs an explicit actor definition. Sound libraries require version 2.

Before opening a project with a `roomdata` binding in v1.16.0, [replace it with environment and entity assets and update the Go source](rom-development/room-asset-migration.md). Projects already using separate assets need no changes.

### Command flags in v1.17.0

Both executables now use Cobra and pflag. Update scripts to use two dashes for named options, including single-letter coordinates. For example, change `-source art.png -x 5 -y 10` to `--source art.png --x 5 --y 10`. You can put flags before or after the project file. Use `--optimize=false` to disable optimization.

Run `smsengine-cli tilesets convert --help` for the [artwork import options](guides/import-tile-sets.md). Use `-h` for help or `-o` for the build command’s `--output`. The asset commands use `--out` for directories. Run `smsengine-cli completion --help` for shell setup.

### Command scopes

Choose a resource and an action. The old top-level commands and generic asset commands have no aliases. Use `smsengine-cli --help` to list scopes and append `--help` to any path for inputs, outputs and side effects. Both executables support the same headless operations. Only the desktop executable provides `project open` and `rom play`.

| Scope | Actions |
|---|---|
| `project` | `open` a folder or print Go `declarations` from a manifest |
| `rom` | `build` from a manifest or `play` a cartridge |
| `tilesets` | `generate` terrain, `convert` artwork, `inspect` a saved sheet or `place` it on a map |
| `sounds` | `generate` a batch of error cues |
| `palettes` | `generate` a terrain palette |
| `library` | `install` the curated catalog |
| `library tilesets` | `publish` a set or `import` it with its layout |
| `library palettes` | `publish` a reviewed palette file or named project palette |

For example, generate a palette and inspect the JSON before publishing it. Publication writes immediately. Repeating the same ordered colors reuses the original library entry.

```sh
smsengine-cli palettes generate --material stone --name Dungeon > stone.json
cat stone.json
smsengine-cli library palettes publish stone.json --library ./library
```

To publish a project palette by name, use `smsengine-cli library palettes publish smsengine.json --name Primary --library ./library`. Replace `Primary` with a name from your project.

### Illustrated ROM examples

| Example | What you build | Step-by-step guide |
|---|---|---|
| Green-screen Go ROM | A first Go program with a solid green display. | [Build the green-screen ROM](guides/first-go-rom.md) |
| Mode 4 starter | A repeating red and green pattern from bundled tiles. | [Build the starter ROM](guides/mode4-starter.md) |
| Pickup gem | An editable gem that repeats across the screen. | [Draw and export the gem](guides/pickup-gem.md) |
| Pickup chime | A one-shot PSG chime in a ROM. | [Edit and export the chime](guides/pickup-chime.md) |
| Tile and sound | A gem and a chime triggered by one button press. | [Combine both exports](guides/tile-and-sound-rom.md) |
| Interactive pickup demo | A movable gem with two forms and two cues. | [Build and play the pickup demo](guides/interactive-pickup-demo.md) |
| Pickup Room starter game | A single room with solid trees, hidden pickups, and a win condition. | [Play and edit Pickup Room](guides/smsengine-workspace.md#play-and-edit-pickup-room) |
| Asset pilot review room | An assembled room and four bundled cues. | [Build the pilot room](guides/asset-pilot-room.md) |
| Tidewatch practice | Open a copy of `romkit/examples/tidewatch/starter` and choose **Emulator → Build & Play**. Tap Right, then Z three times to build a Bolt at the bend and send the wave. Press Z after the result to retry. From the empty left pad press Left to scout. Use X to switch defenses, Z to send and Up to leave the preview. In a preview, press Down to refit with eleven coins. Buy a tower, move back over it and press Up to compare branches. Z buys an upgrade. At START press Right to open the pack. Use Up or Down to change rows, Left or Right to browse and Z twice to buy. X cancels or closes the pack. During combat, tap Z or X to use a supply. After a refit wave, Z retries and Right advances with surviving defenses if a heart remains. Down during planning returns to scouting. | [Compare placements and try the storm](../romkit/examples/tidewatch/README.md) |
| Tidewatch campaign | Press **X** on the empty starting pad. Spend eleven coins at each new shore. When **R NEXT** appears, press **Right** to advance or **Z** to retry from that wave's planning budget. **Down** during planning leaves the run. At **FLEET HOME**, **Z** starts a new campaign and **X** returns to practice. Saving the project preserves your edits. The campaign runs in memory. | [Wave chart and boss counters](guides/tidewatch/06-fleet.md) |
| Tidewatch wave editing | Save Lesson 6 and choose **Open folder → Save a project copy**. Open the new copy from **Recent projects**. In a plain-text editor open its `cmd/opening.go`. Set `openingGap` to 40 pixels and `piercePrice` to 2 coins. Save the file, pause any running game and choose **Emulator → Build & Play**. Check **Log** if the build fails. Return to the original with **Tidewatch → Open Practice**. | [Compare both runs and recover Lesson 7](guides/tidewatch/07-opening.md) |
| Escape the Red Suns | Open `romkit/examples/redsuns/complete-game` for the complete three-planet game with sound. Choose **Emulator → Build & Play**. Use the arrow keys to move and Z to start, launch or retry. | [Follow the seven lessons](guides/red-suns/README.md) · [Play all three planets with sound](../romkit/examples/redsuns/README.md#escape-all-three-planets) · [Use the current checkout](../romkit/examples/redsuns/README.md#escape-all-three-planets) · [Resume from a lesson checkpoint](../romkit/examples/redsuns/README.md#lesson-checkpoints) |
| Bernadete's Adventures | A twelve-phase side-scroller with [five editable music loops](../romkit/examples/bernadete/README.md#listen-to-the-soundtrack). Press X to advance dialogue or help animals. After the two opening panels, Grandpa asks for bandages on the first garden hill. Release X and press it again. Movement starts when he walks off to the left. Take the bandages, key or grain with X. The next phase starts after a five-second fanfare. Walk with the arrow keys and tap Z to jump. After the cage keeper falls, walk into the boots in the middle of the yard. Press Z again in midair to double jump. Only high double jumps lift the view slightly. The score and hints stay fixed. After Grandpa tells you the dog is safe, meet Uncle on the farm. Release X and press it again. You can move once he walks off to the left. A hit takes one of three hearts. Bernadete hops backward and blinks while she recovers. Jump over rows of three spikes. Clear the red beetles with a jump or press X in midair to drop onto one from above. Jump over boulders and use the platforms to cross water. Falling in costs a whole life. After losing a life, wait two seconds for the restart prompt. Press Z or X to retry the phase or start a new run at Game Over. At the end of each third phase, Bernadete and the boss approach each other and speak on the map. Release X and press it again to begin the fight. When a puff of breath appears, jump above the boss and press X in midair to drop onto it. Each boss takes three hits. In the orchard, reach the marker on the upper branch to enter the North Wind map automatically. Jump over the North Wind’s leaves and avoid touching the moving cloud. It rests after three round trips. Pick up the rope on the hill after it falls. Climb to the brown hen on the upper branch. Press X to feed her, dismiss the message, then press X again to lower the basket. Advance Uncle’s thank-you in the orchard to meet Gramma on the loading dock. After Gramma leaves, press X under the hook and again on the landing to climb the stairs. Jump the short roof gap and double jump the wide one. Climb ten platforms and press X by the first cat on the chimney. After the sorter falls, walk into the cloak on the hill. When the music resumes, press X to turn invisible, walk past the sensor and press X beside the second cat. Press X again to meet Aunt at the pharmacy. Collect three pills by touching them. Jump from the last hill for the high pill. Escort Dot to the end of the road and press X to enter the vet’s clinic. The tick fires five blood balls in a fan. Jump over the low shots and double jump over the tick as it walks across the room. After three volleys, drop onto the shrunken tick. Repeat for three hits. Walk into the collar and press X by Dot to take her home. | [Play, rescue the animals and edit a phase](../romkit/examples/bernadete/README.md) |
| Grimoires | Tap Z to interact. After learning [Wind](../romkit/examples/grimoires/README.md#recover-the-wind-page), hold Z while idle to switch spells. Press X to cast. Light stuns a nearby moth. Wind pushes one away from farther out. | [Follow the passage beside the revealed mural to the winter ruins](../romkit/examples/grimoires/README.md#meet-the-bellringer) · [Answer the bell](../romkit/examples/grimoires/README.md#answer-the-bell) · [Walk to the forest](../romkit/examples/grimoires/README.md#walk-to-the-forest) · [Avoid the thorns](../romkit/examples/grimoires/README.md#avoid-the-thorns) · [Lives and restart](../romkit/examples/grimoires/README.md#lives-and-restart) · [Collect the healing fruit](../romkit/examples/grimoires/README.md#collect-the-healing-fruit) · [Pass the moth](../romkit/examples/grimoires/README.md#pass-the-moth) · [Meet the keeper](../romkit/examples/grimoires/README.md#meet-the-keeper) · [Learn Light](../romkit/examples/grimoires/README.md#learn-light) · [Open the forest trail](../romkit/examples/grimoires/README.md#open-the-forest-trail) · [Enter the ruins](../romkit/examples/grimoires/README.md#enter-the-ruins) · [Cross the broken floor](../romkit/examples/grimoires/README.md#cross-the-broken-floor) · [Pass the dungeon patrols](../romkit/examples/grimoires/README.md#pass-the-dungeon-patrols) · [Read the tablet](../romkit/examples/grimoires/README.md#read-the-tablet) · [Enter the hidden chamber](../romkit/examples/grimoires/README.md#find-the-hidden-chamber) · [Dodge the orbs and hair whips, then cast Light](../romkit/examples/grimoires/README.md#drive-out-the-demon) · [Draw back the curtain](../romkit/examples/grimoires/README.md#draw-back-the-curtain) |
| Library Room | A playable room with bundled Stone tiles, a gem, music, and event cues. | [Build and play Library Room](../romkit/examples/golibraryroom/README.md) |

## Switch projects

In the [desktop app](#start-sms-engine-from-a-desktop-package), choose **Open folder → Open project** or click a recent project’s name. In v1.24.0, choose **Open folder** twice. The explicit `project open` command keeps the direct folder picker and its original creation behavior. The directions below describe that command.

Choose **Open folder** and select the directory containing `smsengine.json`. On Linux this uses the same desktop chooser as Import when Zenity is available. Without Zenity, click a subfolder to enter it. A double-click also enters just one level. Long lists show the visible range and total folder count at the bottom. Use the arrow keys to move the outline and press **Enter** to enter the outlined folder. Choose **Up** to browse the parent directory. At the filesystem root, **Up** is disabled. The bottom **Open folder** button opens the directory shown at the top, even if a child row is outlined.

**Enter path** starts with the directory you are browsing. Press **Ctrl+A** to select it, then type or paste one folder path with **Ctrl+V** or **Shift+Insert**. **Ctrl+C** copies the selected text. Use **Command** instead of **Ctrl** on macOS. Click **Open** or press Enter. If the editor reports an error, correct the path and retry.

To keep editing, choose **Cancel** or press **Escape**. In the browser, one press returns from any subfolder. Your selected part or frame and any unfinished name or duration stay in place.

If you have unsaved changes, check the destination shown before choosing **Discard changes**. After typing a path, **Cancel** returns to that field. Press **Escape** again to resume editing. After picking a folder, **Cancel** returns directly to the editor. If the picked directory disappears while the prompt is open, the editor keeps your edits and shows a path error.

An empty folder starts a new project. Double-clicking **Open** leaves the discard question open when confirmation is needed. A second click on **Cancel**, **Open** or **Discard changes** cannot paint through the dialog.

Closing the window asks before discarding unfinished fields, unsaved project edits, unapplied artwork changes or a combination of these. **Cancel** keeps your work and history. **Discard changes** exits without saving. [Workspace guide](guides/smsengine-workspace.md#edit-and-save)

## Switch or create rooms

Open **Map** and choose a card in **Project maps** at the bottom. Search by name or ID. The second open map reveals tabs above the canvas. Close a tab with **×** and reopen its card to recover the edits and undo history. A dot on a tab and an asterisk on a card mark unsaved work.

The four icons above the cards are **Save map**, **New map**, **Duplicate map** and **Rename map**, from left to right. Use **+** for a blank 32 × 24 map. Confirm a name with **Enter** or cancel with **Esc**. Renaming preserves the room ID. **Save map** saves the active room. If it needs new bindings or shared edits, confirm the whole-project save or cancel to keep working. The top **Save** button and **Ctrl+S** save the entire project. [Room editing guide](guides/smsengine-workspace.md#switch-or-create-rooms)

## Build, play, and inspect workspace logs

Open **Emulator** and choose **Build & Play** to start a new session. During playback, **Play** becomes **Pause**, **Build & Play** is disabled and **Restart** resets the loaded game. Choose **Pause** to freeze the game and silence audio. Choose **Play** to resume or load a newer build. **Restart** is available only during playback.

In **Log**, open the dropdown on the right of the secondary toolbar and check any combination of **Trace**, **Debug**, **Info**, **Warning** and **Error**. Use **All levels** to clear or restore all five. Press **Esc** or click outside to close the menu. Log entries wrap at spaces where possible. Copying preserves the original lines. Drag over text and use your system’s copy shortcut. Use **Ctrl+A** or **Command+A** to select every visible entry. [Workspace guide](guides/smsengine-workspace.md)

## Import artwork into Tiles

The [illustrated Tile Set tutorial](tilesets/README.md) covers two starting points.

- **[From the library](tilesets/README.md#from-the-library)**. In **Tiles → Library → Browse**, select a bundled or previously published sheet, preview its colors and choose **Import set and open in Editor**. The editable copy includes any saved groups. Import leaves your game palette slots and map unchanged.
- **[From a PNG](tilesets/README.md#from-a-png)**. On the website, choose [Tile Sets](https://omg.xyz.br/tilesets.html) and search for “bridge” or “fox”. Open a result to check its grid, palette and group coordinates. **Download PNG** saves the original sheet. If your browser opens the image, save it at its original size. Choose **Tiles → Import** in SMS Engine.

To use the same groups in another project, [publish a copy to your library](tilesets/README.md#reuse-a-sheet-in-another-project). Downloading the PNG alone leaves your library unchanged.

Try [Woodland Crossing](tilesets/woodland-crossing/README.md) to download a sheet, match its colors with a bundled palette and place a timber bridge in a new map. Use [Woodland Pines](tilesets/woodland-pines/README.md) to plant pines and berry bushes, then place a fox on the bank. Both sheets use **Village daylight** in slot 0.

Use **Clear filters** before switching themes. Search for “path” to find both Woodland and Snow village. Select **Snow village** to narrow the results to Snow Lane. Open a result and follow **All Tile Sets** to return to the same search.

| Theme | Try searching for | Terrain | Objects | Slot 0 |
|---|---|---|---|---|
| Woodland | path, bridge, fox | [Woodland Crossing](tilesets/woodland-crossing/README.md) | [Woodland Pines](tilesets/woodland-pines/README.md) | Village daylight |
| Seaside | seagull, rocks, boat | [Seaside Shore](tilesets/seaside-shore/README.md) | [Seaside Pier](tilesets/seaside-pier/README.md) | Design review |
| Desert | pyramid, scorpion, palm | [Desert Canyon](tilesets/desert-canyon/README.md) | [Desert Oasis](tilesets/desert-oasis/README.md) | Village daylight |
| Snow village | path, lantern, snowman | [Snow Lane](tilesets/snow-lane/README.md) | [Snow Cabins](tilesets/snow-cabins/README.md) | Design review |
| Underground | trestle, minecart, crystal | [Mine Rails](tilesets/mine-rails/README.md) | [Mine Carts](tilesets/mine-carts/README.md) | Village daylight |
| Space station | airlock, robot, shuttle | [Station Airlock](tilesets/station-airlock/README.md) | [Station Cargo](tilesets/station-cargo/README.md) | Classic |
| Deep ocean | reef, shipwreck | [Ocean Reef](tilesets/ocean-reef/README.md) | [Ocean Wreck](tilesets/ocean-wreck/README.md) | Design review |
| Lava caves | basalt, vent | [Lava Crossing](tilesets/lava-crossing/README.md) | [Lava Vents](tilesets/lava-vents/README.md) | Village daylight |
| Metropolis | railway, train | [Metro Junction](tilesets/metro-junction/README.md) | [Metro Express](tilesets/metro-express/README.md) | Design review |
| Medieval village | cobbles, waterwheel | [Medieval Square](tilesets/medieval-square/README.md) | [Medieval Mill](tilesets/medieval-mill/README.md) | Village daylight |
| Viking village | fjord, longship | [Viking Fjord](tilesets/viking-fjord/README.md) | [Viking Longship](tilesets/viking-longship/README.md) | Design review |
| Greek village | terraces, fountain | [Greek Terraces](tilesets/greek-terraces/README.md) | [Greek Fountain](tilesets/greek-fountain/README.md) | Design review |
| Oriental village | canal, moon gate | [Lantern Canal](tilesets/lantern-canal/README.md) | [Lantern Garden](tilesets/lantern-garden/README.md) | Design review |
| Heaven | cloud, winged gates | [Heaven Ascent](tilesets/heaven-ascent/README.md) | [Heaven Gates](tilesets/heaven-gates/README.md) | Design review |
| Hell | ash pit, iron gates | [Furnace Descent](tilesets/furnace-descent/README.md) | [Furnace Gates](tilesets/furnace-gates/README.md) | Village daylight |
| Mansion | gravel, chandelier | [Mansion Drive](tilesets/mansion-drive/README.md) | [Mansion Hall](tilesets/mansion-hall/README.md) | Design review |
| Asylum | brick, ward signs | [Asylum Courtyard](tilesets/asylum-courtyard/README.md) | [Asylum Reception](tilesets/asylum-reception/README.md) | Village daylight |
| Skyscraper | glass, elevators | [Skyscraper Plaza](tilesets/tower-plaza/README.md) | [Skyscraper Lobby](tilesets/tower-lobby/README.md) | Design review |

Import the terrain first and follow its layout. Use the objects guide to place groups on the matching background. Use a separate project for each palette to avoid recoloring a finished room.

Search for “interior” or “exterior” and choose **Mansion**, **Asylum** or **Skyscraper**. Both sheets for each building include artwork for both views. Follow **Pair with** to get the other sheet. In **Map**, [create a second room](#switch-or-create-rooms) and place the same **Doorway** group at column 12, row 4 in both rooms. Switch between the two map cards to check the alignment. **Ctrl+S** saves both rooms.

In the importer, **Tab** and **Shift+Tab** move the blue border between enabled controls. Text fields put the caret at the end. Press **Enter** or **Space** to activate a focused button. While **Original** is active, Tab skips the read-only canvas. Focus **Indexed**, press **Space**, then press **Tab** to enter the grid. Use the arrow keys to move and **Space** to apply the current tool. In the palette, the arrow keys scroll the focused swatch into view.

Opening an empty folder with `smsengine project open` creates `smsengine.json` and `cmd/main.go`. If the file chooser shows only `cmd/`, the project has no PNG or WebP files at its root. You can select an image anywhere on your computer without copying it into the project.

In the built-in picker, use Tab, Shift+Tab or the vertical arrows to move focus. Scrolling keeps the focused row visible. Press Enter to open the outlined item. If the picker cannot read the first image’s header, it names the file and keeps the list open so you can choose another image. Cancel or Escape returns you to the editor or the draft you were replacing.

Choose a room in **Map** if you want to place the artwork. In **Tiles**, click **Import** on the left toolbar or the **Import artwork** icon in **Project tile sets** at the bottom of the editor. Both show “Choose an image to convert to tiles” on hover. Select a PNG or WebP. The importer converts unsupported colors to the nearest of the 64 SMS colors and preserves transparency. **Crop** shows this image. The canvas starts in **Indexed**, showing editable tiles in the selected 16-color palette. Click **Original** above the canvas to see the same crop before color conversion. Both views share pan and zoom. Switch back to **Indexed** to edit pixels. **Apply** uses the indexed result in either view. Use **+** and **−** to expand or collapse the right inspector panels. **Import info** shows the source image, conversion statistics and remaining slots. Switching tools keeps the draft in memory. To replace the current draft, click the active **Import** tool again and confirm with **Choose image**. Cancelling either dialog keeps your work.

Hover over an icon in the toolbar below the workspace tabs to see its name. To trim margins, click **Crop**, drag over the area to keep, adjust the edges or corners and choose the **Use crop** check mark. **Uncrop** restores the full image. Changing the crop clears pixel corrections and leaves the source file untouched. Use **Pencil**, **Pick** and **Eraser** to adjust individual pixels after sizing.

In **Indexed**, click the checkerboard beside **Grid** to **Show transparency and padding**. Checkerboard marks fully transparent source pixels, diagonal stripes mark tile padding, and dots mark partial coverage. Opaque artwork and painted corrections keep their indexed colors. Hover over a pixel to see its source and current index in the canvas footer, even with the overlay off. Toggle it off to see the final colors. The overlay leaves saved artwork and history unchanged.

The preview starts at the largest size that fits 32 columns × 24 rows, rounded to whole tiles. Choose **Original size** to skip scaling and pad incomplete tiles with ink 0. **Set only** stores oversized sheets in the project. Select a smaller area for placement to stay within the 448 background slots. **Log** records opening the image and applying the import separately. Drag either slider to resize. Clear **Keep aspect ratio** to set the dimensions independently. Choose one of the two named game slots to index the image. The outlined swatch is the current ink. The swatches and canvas footer use the same hexadecimal indices as Tiles, from **0** to **F**. Transparent source pixels and padding use ink 0 automatically.

For sprites, enable **Sprite artwork · Palette 1** in **Palette**. This conversion uses indices 1–F for all samples with visible coverage, even if an opaque color matches ink 0. Ink 0 stays transparent. Clear the option to return to your previous background palette. **Apply** opens a sprite import in Sprite view. You can reuse the same set for backgrounds.

Import automatically reuses flipped and rotated copies. Each tile keeps its orientation and remains independently editable. Preview the indexed pixels, correct individual colors and check the pattern budget. Choose **Set only**, **Base** or **Scenery**. For placement, click the top-left cell in **Scene 1×**. A no-drop cursor and floating label explain blocked destinations. Clicking one keeps the previous placement.

In **Indexed**, **Pencil** paints individual pixels with the selected ink. Drag **Eraser** (**E**) to paint ink 0. **Undo** reverses a stroke. **Reset edits** restores the conversion by removing all corrections.

For a region, choose **Select pixels** (M) or **Select tiles** (Shift+M). Drag between opposite corners to replace the selection. Ctrl+drag toggles another rectangle. From Select pixels, Shift+drag previews a whole-tile range. Release the mouse to switch to Select tiles. Press Esc during a drag to restore the previous selection and tool, even while holding Ctrl for a toggle or Shift for a range. Press Esc after release to clear the selection. Switching to Pencil also clears it.

- **Fill** (bucket) paints the selection with the current ink. In Editor and Import Artwork, the magic wand (**W**) always selects connected pixels of the same ink, even after **Select tiles**. Switching to Wand clears a whole-tile selection. Click a pixel, then **Ctrl+click** to toggle additional regions. Press **G** to recolor the selection.
- **Delete** clears only the selection to ink 0, including opaque pixels. Press **Ctrl+A**, then **Delete**, to clear the whole indexed grid.

Both commands keep the selection and leave unselected copies of the same tile untouched. In Import, **L** selects a line and **W** selects a connected ink region. **Shift+click Fill** outlines the selection. Press **Enter** with the canvas focused to fill it.

Switch to **Editor**, **Generator** or **Library** to leave a draft open. Hover over **Import** or the **Import artwork** icon in **Project tile sets** to see “Resume artwork import”. Either button returns to the same draft, including corrections. Saving the project excludes unapplied corrections.

Use the import toolbar’s **Undo** and **Redo** or **Ctrl+Z** and **Ctrl+Y** outside text fields to reverse or restore a fill, pencil correction, eraser stroke, selection deletion or reset. Each stroke or selection action counts as one edit. Changing the crop or grid dimensions clears this draft history. **Cancel** or Escape asks before dropping a changed import. Choose **Discard import** to drop only the draft or **Cancel** to resume it. Escape clears an active selection first. An untouched preview or a draft restored to its original settings closes without a warning. **Apply** records one project edit. **Save** is disabled when the project is clean. Saving keeps project history available.

In **Tiles → Editor**, choosing Pencil, Eraser, Pick color, Line or the magic wand clears the previous selection. Choosing Select pixels or Select tiles cancels the active tool and any unfinished stroke. To paint a selected area, use Fill.

In the Tiles editor, hover with Pencil to see the tile and pixel coordinates before painting. Use **Ctrl+wheel** to zoom at that pixel. Pencil (**B**), Line (**L**) and Eraser (**E**) share one size. Under **Painting → Brush size**, use **−** and **+** to choose a width from **1** to **8 px**. Click once for a square of that width or drag for a continuous stroke. The default is **1**. Even sizes extend one pixel farther right and down. A selection limits the painted pixels. For Line, drag from the first endpoint to the last. Release to paint with the chosen ink. Without a selection, Pencil and Line can grow the sheet across an edge. Eraser stays within the artwork and writes index 0, which appears transparent in Sprite preview. Press **Esc** during a drag to cancel or **Undo** after release. Size changes stay in the editor session.

**Apply** opens the assembled **Sheet**. Redoing the import reopens that sheet. For a blank canvas, choose **Project tile sets → New tile set**. This opens a 32 × 24 drawing immediately with the first available name such as **Tile set 01**. The status bar confirms the new name and dimensions. Choose **Rename tile set** and press Enter to confirm or Escape to cancel. Rename and Duplicate accept up to 96 characters. At the limit, select text to replace it or delete characters to make room. Leading and trailing spaces are trimmed. Use **Save** to write the change to the project. Confirming the same name preserves Undo and Redo. Use **Project tile sets → Resize tile set** to grow or trim the right and bottom edges. Drag Columns or Rows to change one dimension at a time. Left and Right adjust columns, and Up and Down adjust rows. Right and Down can extend the range beyond 64 tiles. The preview counts tiles that will be removed, excluding trailing padding. If an increase would exceed 65,536 cells, reduce the other dimension first. If shrinking would cut off a group, the warning names it. Adjust the dimensions until all groups fit or press Escape to cancel. Confirming the current size closes the preview without adding an Undo step. Resizing keeps your zoom and panel position and reports the new dimensions. Paint directly on any copy. The editor isolates repeated artwork automatically. With no selection, draw in the outer grid with a nonzero Pencil color to expand the saved rectangle. In Editor and Import, use **M** for pixels or **Shift+M** for whole tiles. Drag to replace a rectangle or **Ctrl+drag** to toggle an area. In Editor, **Flip horizontally** and **Flip vertically** mirror a selected rectangle or the entire tile set when nothing is selected. If the selection has gaps, the tooltip explains how to fix it and the command leaves the artwork unchanged. Select a square without gaps and choose **Rotate right** to turn it 90° clockwise or **Rotate left** to turn it 90° counterclockwise. Clear the selection to rotate an entire square tile set. The right arrow beside **Rotate right** shifts each row right by one pixel. The last pixel wraps to the left edge of the selected rectangle or, with no selection, the entire tile set. For placement, open **Map → Brush** and choose **Whole set** or a named group. Hold the mouse button to see changed cells and pattern usage. Release to place, then **Save**. [Edit and place a saved sheet](guides/smstile.md#edit-a-saved-sheet). [Illustrated import guide](guides/smstile.md#import-artwork)

## Organize Tile Sets

[Paint across tiles, set tile colors and use keyboard shortcuts](guides/smstile.md#paint-and-select).

In **Tiles**, select a tile set and choose **Project tile sets → Duplicate tile set** in the bottom browser. Name the copy and press **Enter** to open it. Undo returns to the source. Redo selects the copy so you can draw on it. Existing Map and sprite placements retain their original tiles. Choose **Project tile sets → Remove tile set** to remove the active set. Check its name and dimensions, then press **Enter** to confirm or **Escape** to cancel. If a Map cell or sprite part uses a tile in the set, removal stops without changing the project. Undo selects the restored set. Redo returns to the surviving set. To clear selected pixels without removing a set, press **Delete**. Review numeric pattern references in Go source and external files before confirming. [Workspace guide](guides/smsengine-workspace.md)

## Audition sound effects

In **Sound → Editor**, select a timeline block and hover over the playback controls to find **Play selected step**, **Play from step** or **Play selected channel**. Use **M** and **S** to mute and solo tracks during preview. [Sound audition guide](guides/smssound.md#audition-an-effect)

Choose [Piano Roll](guides/smssound.md#see-the-melody-in-piano-roll) beside the step arrows to inspect pitch and duration in Editor, Generator or Library. Choose **PSG Timeline** to return to the channel controls. **Import and edit** opens a local copy in the editable timeline.

## Generate tiles and sounds

Open **Tiles → Generator**. Choose terrain, props, pickups or hazards in **Tile**. Set a seed and count in **Variations**, then click a variation below the canvas. Click or drag on the canvas to stamp it. Ctrl-click more variations to place a strip. Change the type or seed to add different artwork to the same draft. **Preview → Scene → Ground** changes only the sample behind an object.

**Create tile set** opens the gold rectangle in Editor with blank tiles in any gaps. **Undo** returns to the draft. Create the sheet before saving. The Generator draft stays available while you work in other modes and is discarded when you leave the project. [Build a tile set from variations](guides/generate-assets.md#generate-a-hazard-tile)

In **Sound**, choose **Generator**, select a role and style in the right inspector, then use the play icons on the bottom cards to compare sounds. **Add to project** copies the selected sound into Editor. [Guided tile and sound generation](guides/generate-assets.md)

## Compose sprites and place entities

Open **Entities** to [edit a player or pickup](guides/smsengine-workspace.md#edit-entity-definitions). Click a card in **Project entities** or **+** to create one. Choose **Kind** and **Graphic** on the right. Use **Preview** to compare animation frames and **Hitbox** to move or resize the gold collision box. Expand **Used in maps** to check which instances share your changes. The disk above the cards saves one definition. **Ctrl+S** saves the project.

Use [Map → Entities](guides/smsengine-workspace.md#work-with-map-layers) to place or move individual instances. Enable **Sprite preview** to see their artwork and **Entities** to locate hidden placements.

## Use the asset library

The shared library stores published Tile Sets, sound effects, and music. Open **Tiles → Library** to browse, import, or publish a Tile Set. Use **Sound → Library → Browse** to find, preview and import the [sounds published from the examples](../romkit/library/README.md#go-example-sounds). To share a generated cue, first choose **Add to project**. Only **Sound → Library → Publish** adds a sound to the shared library. Select a local effect, give it a unique name and choose **Publish copy**. [Guided library example](guides/use-asset-library.md) · [Library terms and audio roles](concepts/19-the-asset-library.md) · [Install the library in another repository](guides/developing-roms-in-your-own-project.md#install-the-editors-and-copy-the-asset-library)

## Troubleshooting

- **The command reports that exactly one ROM path is required:** pass one file path and no extra arguments.
- **The ROM cannot be read:** check that the path is correct and that your user can read the file.
- **The loader reports an unsupported image size:** check that the file is a raw image with one of the sizes listed above. Do not assume a renamed, wrapped, or otherwise modified file is supported.
- **No window appears or startup fails on Linux:** confirm that you are in a desktop session with working X11/GLX or XWayland and that the Linux build prerequisites are installed. The `EGL_PLATFORM=x11` override applies only to the exact host documented above.
- **Controls do not respond:** focus the emulator window and use the listed keys. For a gamepad, check that it is detected with a standard layout; arbitrary controller layouts and remapping are not supported.
- **There is no sound:** keep the window focused and check that the desktop has a configured PulseAudio-compatible service or ALSA device. Generated audio counters in diagnostics do not confirm sound at the speakers.
- **The screen is blank, graphics are wrong, or a game does not respond:** successful loading and startup do not guarantee compatibility. The current profile, supported hardware, and known accuracy boundaries are summarized in the [compatibility record](compatibility/known-issues.md).
