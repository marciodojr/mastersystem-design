# Master System Emulator and ROM Development Kit

A Go emulator and development kit for the North American NTSC Sega Master System II. Run a ROM with `smsengine rom play <rom-file>`. `smsengine` combines ROM build and asset commands with the project workspace and playback in one app and requires a graphical session at startup. `smsengine-cli` is the separate display-free CLI. Run `smsengine project open <folder>` to open or create a game project in the workspace. [Command reference](docs/user-manual.md#command-scopes)

![The player walks past the village fountain, through the east gate into the forest, and back again.](docs/images/grimoires-walk.gif)

*Captured in SMS Engine. [Play the Grimoires example](romkit/examples/grimoires/README.md#open-the-village).*

## Try SMS Engine

[Install SMS Engine](https://omg.xyz.br/install.html) for Windows, macOS or Linux. The [v1.30.0 release](https://github.com/marciodojr/mastersystem-design/releases/tag/v1.30.0) includes the editor, emulator, compiler and full asset library. [Verify the signed Linux download](docs/user-manual.md#verify-a-signed-download). Windows signing and macOS Developer ID signing and notarization are coming soon. The Windows executable is unsigned and both Mac apps have ad hoc signatures only.

- **Compare palettes.** Try Fern and Ember on the sample gem or hatchling. Then [preview a Tile Set or sprite](docs/guides/use-asset-library.md#edit-and-share-palettes) from your project.
- **Learn as you edit.** Open **Help** or press **F1** in any workspace. Follow [32 offline tutorials](docs/guides/workspace-help/README.md) or [build The Last Hatchling with Pip](https://omg.xyz.br/videos.html) in nine YouTube episodes with editable projects.
- **Build a map.** [Browse 36 Tile Sets](https://omg.xyz.br/tilesets.html) across 18 themes. Find a bridge or a fox, then [import a PNG or use the library](https://omg.xyz.br/import-tilesets.html).
- **Build your own game.** Choose **Set up Red Suns**, pick a writable folder and follow the [seven lessons](https://omg.xyz.br/tutorials.html). Draw the astronaut, build three planets and edit the route home in VS Code or another plain-text editor.
- **Defend a lighthouse.** Choose **Tidewatch → Set up Tidewatch** to follow the [tower defense course](https://omg.xyz.br/tidewatch.html). Try **… → Play a fresh copy** or download the [complete Tidewatch project](https://github.com/marciodojr/mastersystem-design/releases/download/v1.30.0/tidewatch-complete-game.zip).
- **Play Red Suns first.** Download the optional [complete Red Suns project](https://github.com/marciodojr/mastersystem-design/releases/download/v1.30.0/red-suns-complete-game.zip) and extract it. On Welcome, choose **Open project**, select **complete-game** and confirm **Open project**. Choose **Emulator → Build & Play**. Tap **Z** to leave Earth.

The [Welcome screen](docs/reviews/welcome/README.md) puts recent projects, illustrated walkthroughs and [release highlights](docs/releases/v1.30.0.md) in one place. Click the picture beside a project to choose from [256 icons](docs/reviews/welcome/project-icons.md).

## Use the tools

- [User manual](docs/user-manual.md) for setup, ROM playback, controls, and troubleshooting.
- [Workspace guide](docs/guides/smsengine-workspace.md) to copy an example, edit it, and build and play your ROM.
- Follow the [Escape the Red Suns course](docs/guides/red-suns/README.md) to [create and share two palettes](docs/guides/red-suns/01-palettes.md), [draw and publish the game tiles](docs/guides/red-suns/02-tiles.md), [build three planet maps](docs/guides/red-suns/03-maps.md), [animate both walking directions](docs/guides/red-suns/04-sprites-and-animations.md), [place the crew](docs/guides/red-suns/05-entities.md) and [add sound effects](docs/guides/red-suns/06-sounds.md). Finish by [connecting your edits to Go](docs/guides/red-suns/from-editor-to-go.md). See the [complete example](romkit/examples/redsuns/README.md#escape-all-three-planets) for the source.
- Follow the [Tidewatch course](docs/guides/tidewatch/README.md) to build a tower defense game. [Defend Lantern Pier](romkit/examples/tidewatch/README.md) with a single Bolt, [save the fleet across 30 waves](docs/guides/tidewatch/06-fleet.md) and [edit a wave in Go](docs/guides/tidewatch/07-opening.md).
- [Bernadete's Adventures](romkit/examples/bernadete/README.md) for a twelve-phase side-scroller with four playable rescue stories.
- [ROM development kit reference](romkit/README.md) for command-line builds, assets, and the Go ROM API.

[Code signing policy](SECURITY.md) · [v1.30.0 roadmap](docs/roadmaps/v1.30.0.md)

## Contribute

- [Contribution guide](CONTRIBUTING.md) for development setup, tests, and a first change.
- [Architecture](docs/architecture.md) and [roadmap](docs/roadmap.md) for subsystem boundaries and milestone status.
- [Compatibility and known limitations](docs/compatibility/known-issues.md) for the tested hardware and software scope.

Licensed under the [MIT License](LICENSE).
