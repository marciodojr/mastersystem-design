# 105. Import in the workspace

[Roadmap](../roadmaps/v1.17.0.md#105-import-in-the-workspace) · [Illustrated guide](../guides/smstile.md#import-artwork) · [Reference scene](104-tile-set-skills.md)

**Tiles → Import** on the left toolbar and **Editor → Set → Import artwork** both open the file chooser. Selecting one PNG or WebP opens its workspace preview automatically. The [workspace](../../internal/smsengine/gui/editor/import.go) takes live graphics, palettes, actors and room layers into the [converter](../../internal/romkit/artwork/convert.go) and [placement planner](../../internal/romkit/tileset/plan.go) shared with the CLI. Apply rereads the source and checks the recipe and plan before committing. Placement of an identical existing set has its own Tiles history entry even when the pattern slots stay fixed.

## Desktop evidence

Verified the integrated layout on Linux under Xvfb at 1160 × 820 and 848 × 620. The full 32 × 24 sheet fit at 1× in the smaller window. Scrolled the inspector, placed the 4 × 3 orientation sheet at (14, 10), switched to Editor and back to Import, and applied the resumed draft. Editor selected the new set with three stored patterns.

With the picker opening first, verified on Linux under Xvfb that cancelling the desktop chooser or the WebP review returned to Tiles. Selected the orientation PNG, set the dimensions to 4 × 3 and reproduced the [illustrated preview](../images/tiles-import.png) with 448 occupied slots. The earlier path field and Browse button have been removed.

On base `0f80392` with M105 changes, ran the desktop app on Linux under Xvfb with EGL on X11. Used the [orientation exercise](../../.agents/skills/convert-tile-set/SKILL.md#optional-orientation-exercise) to prepare disposable projects, then used the normal workspace controls. The review was checked at 1160 × 820 and 848 × 620.

- Selected the PNG from the file browser and also tried a project-relative path. Chose 4 × 3, palette 0, exact sampling, optimization and a base placement at (14, 10). The preview showed three new patterns, nine reused cells, twelve map changes and 448 occupied slots.
- A local correction at (0, 0) to index 2 exhausted capacity during rotation. Apply was disabled. Reset restored the reviewed result. Cancel returned to 444 tiles with no unsaved marker.
- Applied the combined import. Tiles showed three editable patterns and an unsaved marker. Undo restored the original count, clean state and empty map. Redo restored the sheet in Map. Saved, reopened and inspected the manifest with `tilesets inspect`.
- In a second project saved the set alone at 447 slots. Repeated the import with placement. All twelve cells reused saved IDs. Undo left the three patterns available and cleared the map change. Redo, Save and Open folder restored the placement without another set.

## Export and replay

The saved layout and isolated preview matched the M104 CLI files byte for byte. Both desktop workflows produced the same 32 KiB cartridge as M104. Its SHA-256 was `961a185f4097840c99cd343a46054c45e35251ac962c5070cf69ae07a6a12414`. SMS Engine passed the [scene test](../../internal/romkit/rombuild/tileset_scene_test.go). Genesis Plus GX captures at frames 100, 110, 120 and 220 and the silent audio matched the CLI replay across Button 1 input, release and reset.

[Workspace tests](../../internal/smsengine/gui/editor/import_test.go) also exercise the approved pillar WebP in a disposable dungeon preview, a local correction, unchanged neighboring rooms, rejected inputs, set-only creation, reuse on scenery and history across save points. These checks cover software emulation and disposable copies. The checked-in game remains unchanged. Saved-sheet painting is scheduled for milestone 106.
