# 181 · Import a Tile Set

[Roadmap](../roadmaps/v1.28.0.md#181-teach-the-first-import) · [Illustrated tutorial](../tilesets/README.md) · [User manual](../user-manual.md#import-artwork-into-tiles) · [Catalog](180-tile-set-catalog.md)

**Complete on the version branch.** The catalog and each sheet offer **From a PNG** and **From the library** under **How to import**. Both link to the same offline guide at `import-tilesets.html`. The [Woodland Crossing](179-woodland-crossing.md) example starts with a download. [Review · Furniture](../guides/use-asset-library.md#open-a-design-review-sheet) starts with the bundled library. The guide also shows how to publish a local snapshot of the bridge and reuse its group.

## Verification

- The [website checks](../../CONTRIBUTING.md#check-the-tile-set-catalog) found 25 canonical pages. All 18 site tests and 11 release tests passed. The checks compare the rendered guide text, image alternatives and four local images with the Markdown and source files. Both paths, sheet links and navigation worked from an extracted ZIP in Chrome at 320, 390, 848 and 1280 pixels, with scripting disabled at 320 and 848.
- A fresh Linux desktop session under Xvfb used an empty home and configuration directory. From Welcome, **New project** opened the full library. **Tiles → Library → Browse** found **Review · Furniture**. After checking **Artwork**, **Game 0** and **Game 1**, importing and saving, **Map → +** opened the name dialog. The **Chest** brush offered a color comparison. Applying the artwork palettes, stamping, undoing, moving the stamp and reopening kept all six groups and the 30 painted cells.
- A separate [library round trip](../guides/import-tile-sets.md#share-through-a-local-library) published Woodland Crossing to a temporary library and imported the reviewed snapshot into a second project. The source project, destination map and game slots stayed unchanged. With the library removed from the search path, inspection reproduced the native PNG, both artwork palettes, all 256 cells and **Timber bridge** at (0, 8), size 12 × 6.
- Workspace tests at 1160 × 820 and 848 × 620 used both PNGs from the extracted website. They preserved the bridge and [fox](182-outdoor-themes.md) after saving and reopening. These checks supplied the file path, palette assignment and group definitions directly. The system file chooser, manual group naming and an independent reader walkthrough remain untested.

Repeat the focused library checks from the repository root.

```sh
CGO_ENABLED=0 go test -count=1 ./internal/smsengine/cli -run '^TestGroupedLibraryRoundTrip$'
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles -run '^Test(ReviewLibraryCardOpensSavedSheet|ImportPreviewSlots|FurnitureLibraryRoundTrip)$'
```
