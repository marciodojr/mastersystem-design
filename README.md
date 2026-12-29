# Master System Emulator and ROM Development Kit

A Go emulator and development kit for the North American NTSC Sega Master System II. Run a ROM with `smsengine rom play <rom-file>`. `smsengine` combines ROM build and asset commands with the project workspace and playback in one app and requires a graphical session at startup. `smsengine-cli` is the separate display-free CLI. Run `smsengine project open <folder>` to open or create a game project in the workspace. [Command reference](docs/user-manual.md#command-scopes)

![The player walks past the village fountain, through the east gate into the forest, and back again.](docs/images/grimoires-walk.gif)

*Captured in SMS Engine. [Play the Grimoires example](romkit/examples/grimoires/README.md#open-the-village).*

## Try SMS Engine

Launch the desktop app to choose a project folder. **Set up Red Suns** creates the practice projects, private library and recovery shortcuts. The [seven lessons](docs/guides/red-suns/README.md) take you from drawing the astronaut to editing the Go route in VS Code or another plain-text editor. Only **Play first** uses the extra **red-suns-complete-game.zip** download.

The [desktop candidates and website](docs/milestones/161-desktop-course.md) are under test for v1.24.0. See [desktop setup](docs/user-manual.md#start-sms-engine-from-a-desktop-package) or [build the site locally](CONTRIBUTING.md#preview-the-course-website).

## Use the tools

- [User manual](docs/user-manual.md) for setup, ROM playback, controls, and troubleshooting.
- [Workspace guide](docs/guides/smsengine-workspace.md) to copy an example, edit it, and build and play your ROM.
- Follow the [Escape the Red Suns course](docs/guides/red-suns/README.md) to [create and share two palettes](docs/guides/red-suns/01-palettes.md), [draw and publish the game tiles](docs/guides/red-suns/02-tiles.md), [build three planet maps](docs/guides/red-suns/03-maps.md), [animate both walking directions](docs/guides/red-suns/04-sprites-and-animations.md), [place the crew](docs/guides/red-suns/05-entities.md) and [add sound effects](docs/guides/red-suns/06-sounds.md). [Play all three planets now](romkit/examples/redsuns/README.md#escape-all-three-planets) from `romkit/examples/redsuns/complete-game` or [see how Go uses your edits](docs/guides/red-suns/from-editor-to-go.md).
- [Bernadete's Adventures](romkit/examples/bernadete/README.md) for a twelve-phase side-scroller with four playable rescue stories.
- [ROM development kit reference](romkit/README.md) for command-line builds, assets, and the Go ROM API.

## Contribute

- [Contribution guide](CONTRIBUTING.md) for development setup, tests, and a first change.
- [Architecture](docs/architecture.md) and [roadmap](docs/roadmap.md) for subsystem boundaries and milestone status.
- [Compatibility and known limitations](docs/compatibility/known-issues.md) for the tested hardware and software scope.

Licensed under the [MIT License](LICENSE).
