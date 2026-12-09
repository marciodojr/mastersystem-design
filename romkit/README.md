# SMS ROM development kit

Use `smsengine` to create fixed 32 KiB cartridges for the North American NTSC Sega Master System II. The workspace combines Go ROM builds, tile and PSG sound editors, and integrated playback.

## Make a ROM

- [Workspace guide](../docs/guides/smsengine-workspace.md) for opening an example, editing assets, and building and playing a ROM.
- [Runnable examples](examples/) to copy and open as complete workspaces.
- [External Go project guide](../docs/guides/developing-roms-in-your-own-project.md) for installing the tools and building from your own repository.
- [Asset generation](../docs/guides/generate-assets.md) and the [curated asset library](library/README.md) for graphics and sound.

## Develop the kit

- [Go ROM compiler contract](../docs/rom-development/20-go-rom-contract.md) and [public SMS API](sms/sms.go).
- [Contribution guide](../CONTRIBUTING.md#roms-and-licenses) for ROM and asset integration tests.
