# 110. Editor operations

[Roadmap](../roadmaps/v1.18.0.md#110-establish-reference-implementations-for-editor-operations) · [Editor guide](../frontend-guide.md#contribute-an-editor-operation)

Building on [the ownership review](108-editor-references.md#which-code-should-change), these examples distinguish four changes that can look similar on screen. The first two were experiments in a disposable copy. The shipping controls and bindings stay in their original order.

## Move a control

Move the full Grid entry, including `map.toggle_grid`, in [Map toolbar YAML](../../internal/smsengine/gui/editor/maps/ui/toolbar.yaml). [Regenerate](../../CONTRIBUTING.md#generate-and-check-the-ui) and check that the click moves with it. In the [running experiment](108-editor-references.md#move-grid-in-the-map-toolbar), only the YAML and generated toolbar changed. The canvas was identical in both orders.

## Bind an existing command

In [Tiles shortcuts](../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml), change `tile.editor.fit: [F]` to `tile.editor.fit: [F, Shift+F]`. Regenerate the [shortcut table](../../internal/frontend/interaction/shortcuts_gen.go). Leave `tile.generator.fit`, the toolbar and the handler alone.

In the disposable workspace, both key combinations reached Fit via [Input.Pressed](../../internal/frontend/interaction/shortcuts.go) and reset the editor zoom. [TestFitButtonAndShortcut and TestModeCommandsAndFocus](../../internal/smsengine/gui/editor/tiles/commands_test.go) passed. They exercise the active canvas, text focus and modal blocking. Generation rejected the unknown ID `tile.editor.broken`.

## Add an asset operation

Follow [Sound Duplicate](108-editor-references.md#duplicate-a-sound-step) from the inside out. Start with [InsertStepAfter](../../internal/romkit/sound/library.go) and its [copy and rejection tests](../../internal/romkit/sound/library_test.go). The command owns availability, selection and dirty state. The [workspace transaction test](../../internal/smsengine/gui/editor/project_history_test.go) checks undo and redo. Keep the same command for every way of invoking it. Extend the generator only when a new action needs registration.

## Coordinate multiple editors

1. The [desktop adapter](../../internal/smsengine/gui/editor/import.go) reads the file, gathers typed options and [snapshots the unsaved project](../../internal/smsengine/gui/editor/sheet.go). The active room index includes the primary room at zero.
2. [ReviewArtwork](../../internal/smsengine/gui/editor/project/import.go) resolves the selected palette, copies corrections and calls [ConvertWithSource](../../internal/romkit/artwork/convert.go) and [PlanImport](../../internal/romkit/tileset/plan.go). Those ROMKit functions also serve the [CLI](../../internal/smsengine/cli/tileset.go). A conversion failure yields no review. A rejected placement keeps the editable grid and current room visible, with no applicable plan.
3. Preview renders the scene. Apply reads the source and snapshot again and compares the recipe, including the source digest, and the complete plan. It prepares the Tiles restore before changing Map, then records one history entry. Cancel discards the draft. No rendering is needed for revalidation.

## Verification

- [Display-free tests](../../internal/smsengine/gui/editor/project/import_test.go) passed with Cgo and the display disabled. They cover palette choice, room cells, an unchanged snapshot, changed source bytes with identical pixels, moved placement, independent corrections, invalid room and palette, invalid input and a repeated set with no new placement.
- [Workspace tests](../../internal/smsengine/gui/editor/import_test.go) passed under Linux Xvfb with X11 EGL, including rejection after an unsaved palette edit, fresh preview, cancellation, room selection, undo, redo, save and reopen. All SMS Engine packages and shared UI tests passed. The generator check and editor `go vet` passed.
- For a direct comparison, make two copies of the [orientation fixture](108-editor-references.md#capture-and-verification) from `$work/scene`. In one, import `orientations.png` as **orientations**, 4 × 3, Exact pixel grid, slot 0, background 0, reuse enabled, Base at (14, 10). Apply and save. In the other, use `tilesets convert` with `--name orientations --columns 4 --rows 3 --exact --background 0 --layer base --x 14 --y 10` and the same source. Review and apply the returned token as in the [walkthrough](../guides/import-tile-sets.md). Run `tilesets inspect` on both saved sets. The two manifests, exported layouts and PNGs each matched byte for byte. The desktop run used the test file picker.
