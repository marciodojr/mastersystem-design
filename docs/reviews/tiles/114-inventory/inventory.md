# M114 · Tiles control inventory

[Checklist](../../../milestones/tiles-control-checklist.md) · [Milestone](../../../roadmaps/v1.19.0.md)

## Walkthrough plan

Locate each group of controls without editing a project. Use the working tree based on `46dff0b` with the revised Fill and Erase selection toolbar and typing history. Start in Editor with a clean disposable gopickuproom project, an empty private library and no selection edits. Exercise the rail, group inspector, Generator, Library browse and publish views and the Import preview. Expect each view to expose its own controls and leave the manifest unchanged. Do not publish or apply anything.

S01 uses 848 × 620 and checks More actions. S02 uses 1160 × 820 and checks the full toolbar. Linux Xvfb, X11, real pointer events and paced snapshots. A picker double supplies the 9 × 9 mark from the [backdrop pilot](../114-set-backdrop/review.md). Compare the saved bytes at every frame. These runs establish where to review controls. Individual lifecycle checks belong to the linked milestones.

### S01 — Compact rail and overflow at 848 × 620

![Open More, dismiss it, inspect Groups, Generator, Library and Import](S01.gif)

**Result** Pass. Frames 2–3 show More actions opening and closing with Escape. Frame 4 shows Groups, frame 5 shows the candidate dock and frames 6–7 show empty Browse and a local Publish preview. Returning to Editor restored Groups. The final Indexed view leaves room for both selection actions. All ten manifest snapshots matched the clean original.

### S02 — Standard toolbar at 1160 × 820

![Full Editor toolbar, Groups, candidate dock, empty library, publication preview and Import](S02.gif)

**Result** Pass. The full toolbar exposed the controls that moved into More in S01. The Groups inspector and Generator occupied the same regions at both sizes. Browse had no shared entries. Publish showed the local sheet and its contents without confirming a publication. Import opened the expected image. All eight manifest snapshots matched the clean original.

## Coverage and gaps

The [workspace manifest](../../../../internal/smsengine/gui/editor/tiles/ui/workspace.yaml) declares three persistent [modes](../../../../internal/smsengine/gui/editor/tiles/ui/modes.yaml). Import is a draft owned by the workspace. Count repeated IDs within their owning mode. The counts below describe declarations, including labels and help text. They do not count distinct buttons.

| Source | Review destination and conditions |
|---|---|
| [Toolbar](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) · 33 entries | M116 covers 21 Editor actions, M121 covers eight Generator actions, M122 covers four Library actions. M115 reviews More. At compact width compare Zoom in, Pixel grid, Tile boundaries and Swap colors with their direct routes. Check dismissal and shortcuts separately. |
| [Browser](../../../../internal/smsengine/gui/editor/tiles/ui/browser.yaml) · four entries | M115 covers Set menu, Cut, Copy and Paste. The [context menu](../../../../internal/smsengine/gui/editor/tiles/browser.go) is on the canvas. The [dock](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) holds complete sets, search, first match on Enter, arrow navigation, wheel and resize grip. |
| [Inspector](../../../../internal/smsengine/gui/editor/tiles/ui/inspector.yaml) · ten entries | M117 covers six headers and four optional transforms. [Sheet mode](../../../../internal/smsengine/gui/editor/tiles/inspector.go) skips Preview, including Region, Repeat and Compare. Verify reachability before testing those controls. Master and information start collapsed. Test the hidden transform panel separately from the toolbar. |
| [Controls](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) · 107 entries | M114 owns history. M117 covers preview, both palette slots, mirrored fallback, selectors, both mouse buttons, all 16 ink indices, RGB levels and master swatches. M118 owns sheet controls and six Set actions, including the artwork entry to M119. M121 owns seed, counts and batch. M122 owns Browse and Publish. M119 owns importer controls except placement Skip blanks in M120. Source, title, read-only status, selection hints and crop instructions are assertions on the containing view. |
| [Dialogs](../../../../internal/smsengine/gui/editor/tiles/ui/dialogs.yaml) and [shell dialogs](../../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml) | M114 covers project replacement and close. M118 covers set removal and group confirmations. M119 covers image replacement, hidden drafts, picker cancellation, corrected draft discard and returning from a warning. Test the picker with and without a native chooser. |

### Conditional routes added to the checklist

- **M115–M118.** Distinguish [Fill in the sheet inspector](../../../../internal/smsengine/gui/editor/tiles/sheet.go) from Flood fill and Import Fill. Editing in place is the default behavior. The manifest still includes an unused switch caption. With [Groups](../../../../internal/smsengine/gui/editor/tiles/groups.go) open, test empty selection versus a whole-tile rectangle, active group, pose visibility in both directions, text fields, batch and crop confirmation, cancellation and scrolling. A generated layout exposes [Sheet and Room](../../../../internal/smsengine/gui/editor/tiles/canvas.go), room navigation and picking a pattern. Do not look for the retired Rows or Size buttons.
- **M119.** [Import input](../../../../internal/smsengine/gui/editor/import_input.go) separates reselecting Import from leaving via another rail mode. [Focus and availability](../../../../internal/smsengine/gui/editor/import_focus.go) depend on Original versus Indexed, source size, draft history, selection and destination. Compare valid, stale and invalid previews. [Crop](../../../../internal/smsengine/gui/editor/import_crop.go) replaces the normal toolbar with Full image, Cancel and Use crop. The former bucket label in the [historical hover capture](../114-floating-labels/inventory.md) predates [Fill and Erase](../114-set-backdrop/review.md#file-review).
- **M120.** Compare To Map from Colors and Groups, including masks. The [placement toolbar](../../../../internal/smsengine/gui/editor/sheet_placement.go) has its own Skip blanks. Review [Map group pictures](../../../../internal/smsengine/gui/editor/maps/groups.go), search, grid, scrolling, picking and [brush controls](../../../../internal/smsengine/gui/editor/maps/ui/inspector.yaml) separately. The [Map icon and initial palette follow-up](../114-tiles-tab/review.md#file-review) remains pending. Do not infer acceptance from Tiles tab navigation.
- **M121.** [Generator](../../../../internal/smsengine/gui/editor/tiles/generation.go) changes type and material choices with the role. Check editable and locked seed, 2/4/8 counts, multi-selection, preview scrolling and Escape inside and outside seed entry. Test Open, Add selected and Add all separately.
- **M122.** [Library](../../../../internal/smsengine/gui/editor/tiles/tile_set_library.go) switches between shared and project sources. Verify empty, unavailable and populated galleries, list and grid, search focus, loading, name conflicts, thumbnail scroll versus zoom and both publication stages. M123 combines approved workflows. Planned controls stay identified as proposals.

### Keyboard and gesture routes

The [Tiles bindings](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) contain 27 nonempty shortcut lists, 15 empty lists and two modifier gestures. Empty lists have no default shortcut. Check each bound command against its pointer route and test [focus and overflow](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) before attributing a key to the project.

| Destination | Routes to exercise |
|---|---|
| M114 and text fields | [Shell bindings](../../../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml) include Ctrl+S, Ctrl+Z, Ctrl+Y and Ctrl+Shift+Z. Check Enter, keypad Enter, Escape, select all, paste, deletion, caret and range edits with and without focus. |
| M115–M118 | Ctrl+X/C/V for the canvas menu. Arrows for set navigation and sheet sizing. B/E/I/G/L/R/U for Pencil, Eraser, Pick, Flood fill, Line, Rectangle and Filled rectangle. M and Shift+M select pixels or tiles. Ctrl toggles. Delete clears, X swaps inks and F fits. Space-drag pans the editor canvas. |
| M119 | Tab and Shift+Tab move focus. Space and Enter activate. M and Shift+M choose selection mode. Test Ctrl toggling and Escape during and after selection. Arrows move the cursor or adjust a focused slider. Arrows move a crop and Shift+arrows resize it. Right-drag pans the preview. |
| M120–M122 | Enter and Escape apply or cancel placement. Generator uses Ctrl to toggle a candidate and F to fit. Editor, Generator and Library route Equal, Shift+Equal, NumpadAdd, Minus and NumpadSubtract to the active mode. Check wheel, Shift-wheel and Ctrl-wheel in [room previews](../../../../internal/smsengine/gui/editor/tiles/preview.go). Library thumbnail zoom uses Ctrl-wheel. |

## Verification

All 15 M114 rows have seven linked passes. The [floating label](../114-floating-labels/review.md) and [backdrop](../114-set-backdrop/review.md) reviews retain the original feedback and fixes. These inventory runs give no additional lifecycle passes. Check each conditional variant at both sizes in its destination review.

- Compared all toolbar and browser IDs with checklist rows. Checked the 16 direct edges in the [milestone graph](../../../milestones/114-tiles-review.md#direct-package-dependencies) with `go list`. The project, artwork and tileset dependency closures contained neither frontend nor Ebitengine packages.
- The [workspace configuration tests](../../../../internal/smsengine/gui/editor/ui_config_test.go), [mode tests](../../../../internal/smsengine/gui/editor/tiles/modes_test.go) and [Map tests](../../../../internal/smsengine/gui/editor/maps/ui_config_test.go) passed alongside the workspace, shared UI, interaction and generator suites. This covers cross-tab regressions separately from the two recorded rail walkthroughs.

```sh
go run ./internal/uigen -all -check
env EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/... ./internal/frontend/ui ./internal/frontend/interaction ./internal/uigen
python3 -B .agents/skills/verify-frontend/scripts/deps.py
```
