# Master System Emulator and ROM Development Kit

A Go emulator and development kit for the North American NTSC Sega Master System II. Run a ROM with `smsengine rom play <rom-file>`. `smsengine` combines ROM build and asset commands with the project workspace and playback in one app and requires a graphical session at startup. `smsengine-cli` is the separate display-free CLI. Run `smsengine project open <folder>` to open or create a game project in the workspace. [Command reference](docs/user-manual.md#command-scopes)

![The player walks past the village fountain, through the east gate into the forest, and back again.](docs/images/grimoires-walk.gif)

*Captured in SMS Engine. [Play the Grimoires example](romkit/examples/grimoires/README.md#open-the-village).*

## Use the tools

- [User manual](docs/user-manual.md) for setup, ROM playback, controls, and troubleshooting.
- [Workspace guide](docs/guides/smsengine-workspace.md) to copy an example, edit it, and build and play your ROM.
- [Bernadete's Adventures](romkit/examples/bernadete/README.md) for a nine-phase side-scroller with an editable game and three animal rescues.
- [ROM development kit reference](romkit/README.md) for command-line builds, assets, and the Go ROM API.

## Contribute

- [Contribution guide](CONTRIBUTING.md) for development setup, tests, and a first change.
- [Architecture](docs/architecture.md) and [roadmap](docs/roadmap.md) for subsystem boundaries and milestone status.
- [Compatibility and known limitations](docs/compatibility/known-issues.md) for the tested hardware and software scope.

Licensed under the [MIT License](LICENSE).
