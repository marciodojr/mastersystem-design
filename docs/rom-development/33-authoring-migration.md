# M33 — Authoring command migration

[Roadmap](../roadmaps/v1.5.0.md#33-consolidate-rom-authoring-tools) · [Artifact plan](../implementation-plans/31-smsengine-artifact-plan.md) · [Go ROM contract](20-go-rom-contract.md) · [ROM provenance](../../testdata/roms/README.md)

Move batch writing and preview rendering from `cmd/smsasset` into the existing headless `assetgen` package. The new `smsengine assets generate` command will call the package function, and `smsengine assets install-library` will reuse `romkit/library.Install`. Preserve seed interpretation, unique batch directories, candidate metadata, editable project bytes, PNG rendering, and cleanup on batch failure. Update the generated declaration banner and regenerate maintained declarations when the new command is available.

The command migration retains the existing version 2 manifests, compiler, startup and hardware operations, cartridge layout, and graphics and sound encoders. The target remains North American NTSC SMS II. Project scaffolding and integrated workspace publishing are outside this tooling slice. No source, assets, or runtime dependencies are being imported from another project.

Build the existing asset command before retiring it. Run the relocated round-trip tests and compare old and new batch contents for both themes with the same seed and count. Run the ROM builder tests to verify generated declarations and existing ROM workflows. Keep binaries, ROMs, and generated batches in temporary directories.

For the current CLI, see [command scopes](../user-manual.md#command-scopes). The original command names below describe the v1.5.0 migration.

## Verification

Built `cmd/smsasset` from the M32 sources and compared its outputs with the migrated `assetgen.GenerateBatch` using seed 42 and eight candidates per theme. All 17 Grass files and both Error files matched byte for byte. The declarations for all seven asset-backed maintained examples were regenerated with the updated compiler banner. `go test -count=1 ./internal/romkit/assetgen ./internal/romkit/rombuild/...` passed, including declaration parity and existing ROM integration checks.
