# 68. Verify the authoring workflow

[Roadmap and exit criteria](../roadmaps/v1.11.0.md#68-verify-the-authoring-workflow) · [Prerequisite 67](67-indexed-export.md) · [Reproducible walkthrough](../guides/smsengine-workspace.md#paint-one-tree-in-two-seasons)

## Desktop and CLI

On the v1.11.0 working tree based on `1a5cc31`, the bundled app opened copies of the [source](../../internal/romkit/rombuild/testdata/trees/source/smsengine.json) and [scene](../../internal/romkit/rombuild/testdata/trees/scene/smsengine.json) under Xvfb on MARCIO-DIAS with `EGL_PLATFORM=x11`. A private library held the Forest palette and the Tree set. Forest was assigned to preview slot 0 and slot 1 was unset. Browse flagged slot 0 only. Import left Summer and Autumn assigned to the scene.

The two cells at row 8, columns 9 and 10 saved the same local tile ID 2 with different slots. Build & Play showed green and orange trees. Changing Autumn index 2 from `$07` to `$03`, saving, reopening and rebuilding turned the right tree red. Introducing invalid Go in the temporary scene produced a compilation error while the frame stayed visible and the saved ROM remained byte-identical. The temporary source was restored.

With the library moved offline, display-free builds from the two saved manifests matched the respective desktop ROMs and all four generated assets byte for byte.

| Output | SHA-256 |
|---|---|
| Green and orange ROM | `ee590604b524b94c8d5344437df983d76cff3164b63ca3e21a2634d1cb1c6c15` |
| Green and red ROM | `dde83341995af06c563766a183bdd3f478023d10d5dd10a9291b98b814d74aa7` |
| Both copies of tiles.bin | `e9d8ee243a3eb26aa7ed19729571c0cd00136ac8850347af438b52583083b45b` |

Only byte offset 2 of `palette1.bin` changed across the four exports. The name table, primary colors and both patterns stayed identical. No ROM binaries were added.

## Regression checks

- [TestTreePaletteOwnership](../../internal/romkit/rombuild/asset_ownership_test.go) creates a library, imports the tree, saves local references, moves the library offline, reopens the project and compares exports and every emulated pixel before and after the edit. Run `CGO_ENABLED=0 go test -count=1 ./internal/romkit/rombuild -run '^TestTreePaletteOwnership$'`.
- [TestWorkspaceBuildFailureKeepsPlayingROM](../../internal/smsengine/gui/editor/workspace_test.go) verified session identity and ROM contents through a failed build. [TestIndexedMapMatchesROM](../../internal/smsengine/gui/editor/indexed_frame_test.go) verified Map and emulator agreement, including sprites.
- Built all nine maintained examples in separate directories with their matching CLI and sources from `1a5cc31` and the current working tree. All nine ROMs and 35 generated files matched byte for byte. There were no intentional example output changes.
- Both executables built. All 31 tested packages passed uncached, along with the display-free ROM builder suite, vet, UI generation check mode and CLI dependency checks. The [manual](../user-manual.md), [workspace guide](../guides/smsengine-workspace.md#paint-one-tree-in-two-seasons) and [asset contracts](../rom-development/14-kit-tooling-and-asset-contracts.md#named-project-palettes) describe the workflow. Contributor commands are unchanged.

Mesa reported unavailable DRI3 acceleration. These checks cover the Linux virtual display and emulated Mode 4 output. Physical hardware and other desktop platforms were untested.
