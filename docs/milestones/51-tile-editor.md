# Milestone 51 — Migrate the Tile Editor and its modes

[v1.9.0 roadmap and exit criteria](../roadmaps/v1.9.0.md#51-migrate-the-tile-editor-and-its-modes) · [Component catalog](../frontend-catalog.md)

## Tile Editor redesign

Standalone Tiles and the integrated workspace share the same view. A left rail switches between Editor, Generator and Library. Each mode selects its center content, inspector and bottom browser in [mode YAML](../../internal/smsengine/gui/editor/tiles/ui/modes.yaml).

### Editor

The centered icon-only toolbar groups history, drawing tools, transformations and view controls. At compact widths, the view controls and Swap colors wrap together onto a second row. The [shared canvas](../../internal/frontend/ui/canvas.yaml) provides its own scrollbars and panning. The pixel grid and tile boundaries can be toggled independently. Flips and rotations edit pattern data. Map placement transforms remain independent.

The right inspector groups preview, active colors, palette, shared color editing and SMS master colors. The resizable bottom browser filters sets and finds stable IDs independently of ROM slot order. A rectangular selection edits the tiles shown in the filtered browser. A stroke across those tiles creates one history entry. [Tile editing guide](../guides/smstile.md)

### Generator and Library

Generator pairs its room preview with settings and a candidate browser. Library pairs the Tile Set preview with search, publication and import controls. Mode switches preserve the pixel selection, Generator candidate and preview, and Library search, selection, and preview zoom. Library publication refreshes its local preview after edits. The standalone close dialog now waits for confirmation, including when the OS sends a second close request.

## Configuration and routing

Both entry points use the generated definitions for drawing, hit testing, and mode selection. The generator rejects unknown defaults and icons and duplicate modes. Mode changes still call the existing Editor, Generator, and Library handlers.

The default modes use the tile browser for Editor and Library and the candidate browser for Generator. The optional transform panel configures flip and rotation actions through the existing tile transforms, and the Component Gallery samples its production buttons. Editor remains the default, and the transform panel is disabled in the standard build.

[Control YAML](../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) supplies the compact toolbar geometry, shared history, standalone project actions, preview and palette controls, menus, Generator and Library controls. The [browser toolbar](../../internal/smsengine/gui/editor/tiles/ui/browser.yaml) has its own module. [Mode YAML](../../internal/smsengine/gui/editor/tiles/ui/modes.yaml) owns mode composition. The [inspector](../../internal/smsengine/gui/editor/tiles/ui/inspector.yaml) and [toolbar](../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) define sections and tool lists. Both entry points share `ui.CompactToolbar.Visit` for drawing and hit testing and `Theme.DrawHistoryButton` for history. Go retains domain data, handlers and specialized panel geometry.

## Verification

On `MARCIO-DIAS` under isolated Xvfb with `EGL_PLATFORM=x11`, a YAML variant started in Generator and moved Library to the first slot and Editor to the last. Both integrated and standalone windows highlighted Generator on startup, then switched to Library and Editor when the reordered buttons were clicked. Focused Tile Editor, workspace, and generator tests passed, and `validate-ui` checked the new generated file.

Xvfb checks at 980×716 for standalone and 1160×820 for the workspace exercised creation, tile and palette edits, publication, removal, selection and import from the library, save/reopen, and canceling and confirming discard. Workspace Undo and Redo restored the palette edit across mode changes. A YAML variant omitted the Editor browser and enabled horizontal flip. Both entry points applied the flip and saved the expected pixels. The Gallery opened and rendered its catalog. Generator candidates and Library mode state also have focused regression coverage.

On MARCIO-DIAS under Xvfb with `EGL_PLATFORM=x11`, standard and reordered builds displayed Editor, Generator and Library at 980×716 standalone and 1160×820 integrated. The overflow menu opened at 780×540 and 848×620 respectively. The variant increased tool size to 40 and reversed history, project, browser, preview, seed, candidate count, batch and Library groups. Focused tests passed with that configuration, including reordered grid clicks. The standard build passed `validate-ui`, the full Go suite (26 packages with tests), vet and command builds. This control audit tested presentation and routing. Export comparisons below are from the earlier migration.

The two-tile edited project and the 198-tile Pickup Room fixture produced byte-for-byte identical `tiles.bin` and `palette.bin` exports against the pre-M51 commit `c857c84`. The full Go suite under Xvfb, `validate-ui`, `go vet ./...`, and `go build ./cmd/...` passed. Desktop evidence is from isolated X11 on `MARCIO-DIAS`.
