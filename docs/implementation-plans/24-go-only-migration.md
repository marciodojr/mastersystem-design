# M24 Go implementation and test plan

Apply the [milestone plan](../milestones/24-go-only-migration.md) and [hardware decision](../hardware-decisions/24-go-only-migration.md). Keep the emulator and editor APIs, version 2 schema, and existing ROM contract.

1. Port the Mode 4 starter, tile export, and PSG export samples to Go using the existing SMS APIs. The video samples upload tile 0 and its palette during VBlank. The PSG sample starts once and advances once per VBlank. Retire the old pickup in favor of the Go pickup.
2. Remove the external build path, C asset generation, and Intel HEX ingestion. Reject version 1 with a migration diagnostic and reject non-Go sources in version 2. Keep Go linking, asset validation, atomic publishing, cartridge format, and IDE declarations.
3. Convert the existing starter, tile, PSG, and embedded-asset integration checks to the Go builder and run them by default with an isolated tool search path. Keep input, PCM, frame, header, and reproducibility checks. Check that rejected input preserves an existing output.
4. Update setup, build, customization, and migration instructions. Repoint historical links to historical source where appropriate.
5. Copy the source into a clean directory without prebuilt outputs. Build the builder with Cgo disabled, put it on a tool search path without SDCC, and build both clean output sets. Compare all maintained sample ROMs and run the headless integration checks. Run the full Go suite, vet, and command builds separately. Record environment, hashes, and emulator observations.
