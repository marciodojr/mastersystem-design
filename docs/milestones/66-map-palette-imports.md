# 66. Assign map palettes and preserve imports

[Roadmap and exit criteria](../roadmaps/v1.11.0.md#66-assign-map-palettes-and-preserve-imports) · [Prerequisite 65](../roadmaps/v1.11.0.md#65-preview-indexed-tiles) · [User guide](../guides/use-asset-library.md#import-and-publish-tile-sets)

[Map](../../internal/smsengine/gui/editor/maps/palettes.go) owns the two project palette assignments. [Tile Set publication](../../internal/romkit/assetlibrary/tile_sets.go) stores the selected preview IDs in slot order. All seven bundled sets keep the original preview in slot 0 with slot 1 unset. The old single-ID field is rejected.

[Browse](../../internal/smsengine/gui/editor/tiles/tile_set_library.go) compares each available preview's ordered colors with its map slot. [Import](../../internal/romkit/tile/library.go) allocates local identities, preserves the indices and carries both optional references. Missing previews use map colors and remain available for repair. Publishing a new snapshot requires resolving or clearing any missing selection.

## Checks

- [Import tests](../../internal/smsengine/gui/editor/tiles/import_palettes_test.go) cover Forest and Autumn against Winter and Character, each individual mismatch, matching, unset and shared previews. Two adjacent cells use the same imported pattern with different slots. Composition and rasterization check all 64 pixels under two independent map configurations.
- [Publication tests](../../internal/romkit/assetlibrary/tile_sets_test.go) cover a missing second preview, rejected publication, corruption and obsolete formats. [Workspace tests](../../internal/smsengine/gui/editor/palettes_test.go) cover assignment history and preservation of later color edits.
- On MARCIO-DIAS under Xvfb with EGL_PLATFORM=x11, a temporary Asset pilot room set used Room scenery and Pickup Room as previews. Browse flagged both slots in Interactive pickup. Import opened the set with both selectors populated. After Save, the manifest matched the original palette catalog, all five source patterns and both preview IDs. Reopening showed all six tiles. Mesa reported unavailable DRI3 acceleration.
- The display-free CLI built that saved manifest from the project directory without a local library. At working tree base 1a5cc31, the test ROM SHA-256 was `2a7a1581266161024baa87ef958bd861bf8def05a5d07ea236c02b25a14042e1`. No ROM was added to the repository.
- Both executables built. The uncached suite passed across 31 tested packages. Vet, UI generation check mode, CLI dependency checks and display-free tests for tile, tilemap, assetlibrary, rombuild and the bundled library passed.
