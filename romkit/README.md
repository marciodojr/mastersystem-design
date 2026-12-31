# SMS ROM development kit

Use `smsengine` to create fixed 32 KiB cartridges for the North American NTSC Sega Master System II. The workspace combines Go ROM builds, tile and PSG sound editors, and integrated playback.

## Make a ROM

- [Workspace guide](../docs/guides/smsengine-workspace.md) for opening an example, editing assets, and building and playing a ROM.
- [Runnable examples](examples/) to copy and open as complete workspaces.
- [Bernadete's Adventures](examples/bernadete/README.md) for horizontal scrolling, jump physics, score, extra lives and boss rewards.
- [External Go project guide](../docs/guides/developing-roms-in-your-own-project.md) for installing the tools and building from your own repository.
- [Asset generation](../docs/guides/generate-assets.md) and the [curated asset library](library/README.md) for graphics and sound.

## Convert artwork into Tile Sets

Run `smsengine-cli tilesets convert --help` to inspect the options. The [command-line walkthrough](../docs/guides/import-tile-sets.md) converts a WebP into four editable tiles, reviews and places them in a disposable dungeon, then shares the set through a local library. Preview is the default. Applying a change requires its review token.

## Develop the kit

Run `go test -count=1 ./romkit/examples/tidewatch` or `go test -count=1 ./romkit/examples/redsuns/...` from the repository root. Each game keeps its tests beside the project. The [shared probes](romtest/) run headlessly. Use `go test -count=1 -timeout 30m ./romkit/examples/...` for all games and cross-project checks.

- [Go ROM compiler contract](../docs/rom-development/20-go-rom-contract.md) and [public SMS API](sms/sms.go).
- [Contribution guide](../CONTRIBUTING.md#roms-and-licenses) for ROM and asset integration tests.
