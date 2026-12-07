# ROM Images and Master System Cartridges

**ROM** means **read-only memory**. In a game cartridge, ROM chips store program code and data such as graphics, maps, text, and sound patterns. The game console reads those bytes while the game runs.

## Cartridge, ROM, and ROM image

These terms are related, but they do not mean the same thing:

- A **cartridge** is the physical board and components that plug into the console. It may contain ROM and mapper hardware, and some cartridges also contain writable memory.
- **Cartridge ROM** is the read-only game data stored on the cartridge. A mapper can select which part of a larger ROM is visible in the console's address windows.
- A **ROM image** is a computer file containing a digital copy of cartridge data. In everyday emulator use, “ROM” often means this file. The emulator uses its bytes to create an emulated cartridge; it does not rewrite the game into the emulator program.

A ROM image is not the same as a save file or a save state. The current emulator does not provide save states or cartridge save-RAM support.

## ROM images in this emulator

The command-line emulator expects a raw, uncompressed ROM image. It does not unwrap archive files, strip copier prefixes, combine split files, or infer the console model or region from the filename. A `.sms` extension is a naming convention, not proof that the contents are valid.

The current loader accepts raw images of 8, 16, 32, or 48 KiB, and power-of-two sizes from 64 KiB through 1 MiB. A Sega mapper is supported for banked images. Header contents are not required or validated. These are file-format and implementation limits only: accepted size does not prove that a dump is complete, the mapper is supported, or the game will run correctly.

The current target is a North American SMS II / NTSC profile. Other Master System models, regions, display modes, mappers, and peripherals are not implied by accepting a ROM image. See the [user manual](../user-manual.md) for running a file and the [known compatibility limits](../compatibility/known-issues.md) for tested behavior and exclusions.

ROM images may be copyrighted. Use only files you are permitted to use. The project includes no game ROMs; its [ROM records](../rom-decisions/README.md) document permission for specific local test fixtures and do not grant rights to other files. The [user manual's homebrew sources section](../user-manual.md#free-homebrew-sources) lists a discovery catalog and individually reviewed examples with their limits.