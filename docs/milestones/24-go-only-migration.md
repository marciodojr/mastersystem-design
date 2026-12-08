# Milestone 24 — SDCC removal and Go-only workflow migration

## Purpose and scope

Make Go the supported source language for `smsbuild` and migrate the remaining maintained ROM examples for the [v1.3.0 roadmap](../roadmaps/v1.3.0.md#24-sdcc-removal-and-go-only-workflow-migration). Remove the legacy compiler, assembler, linker, and runtime invocation paths. Preserve the version 2 manifest and the tile, palette, and PSG export formats. Keep the standalone desktop editors and the emulator interfaces. Release readiness and publication belong to M25.

## Dependencies and decisions

M20 defines the Go subset and ROM target. M21 and M22 provide the compiler, hardware APIs, and asset linking. M23 established the Go pickup demo and verified its editor-to-ROM workflow. Apply the [M24 hardware decision](../hardware-decisions/24-go-only-migration.md) to the remaining examples.

## Implementation and verification

1. Migrate the Mode 4 starter, the tile example, and the standalone PSG example to the existing Go APIs. Each uses `main.go` and `project.json` under `romkit/examples/mode4`, `romkit/examples/gotiles`, and `romkit/examples/psg`, respectively. Keep the tile example in its own Go package. Retire the legacy pickup project in favor of `romkit/examples/gopickup`. Preserve the corresponding completed-frame, controller, and PSG checks through the emulator.
2. Remove the SDCC invocation and associated C and assembly build paths. Keep version 2 asset validation and deterministic cartridge packaging. Verify that the builder reports a clear migration error for an old manifest.
3. Update the maintained manifests, kit instructions, contribution guide, and user manual. Remove active SDCC setup and troubleshooting and document the Go subset, current commands, editor exports, and project migration. Preserve historical records with usable references.
4. Verify from a clean source copy without prebuilt ROM objects. Build `smsbuild` with `CGO_ENABLED=0`, run it with SDCC absent from `PATH`, and run the Go ROM integration checks. Repeat builds in clean output directories and compare ROM hashes. Record tooling versions, test results, and evidence limits.

## Risks and completion criteria

Preserve the observable behavior covered by existing checks while changing each sample's source and build path. Keep generated ROMs local under the [ROM provenance policy](../../testdata/roms/README.md). The milestone is complete when every supported sample builds from Go source and existing asset exports without SDCC or a separate native assembler or linker, and the documented workflow matches the verified commands.
