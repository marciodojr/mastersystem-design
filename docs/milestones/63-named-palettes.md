# 63. Persist named palettes

[Roadmap and exit criteria](../roadmaps/v1.11.0.md#63-persist-named-palettes) · [Prerequisite 62](../roadmaps/v1.10.0.md#62-prove-the-contracts-in-sound) · [Version 3 format](../rom-development/14-kit-tooling-and-asset-contracts.md#named-project-palettes)

## Ownership

The workspace holds named color arrays and two project-local IDs. Every background cell selects one of those slots. A set can reference two immutable library previews by digest. The Tile editor resolves these references for display. Missing IDs remain visible and replaceable. Map and the display-free builder depend only on the project palettes.

## Evidence

- Relative to `1a5cc31`, all nine migrated examples built byte-identical ROMs and 35 identical generated assets. Six graphics examples share one ID across slots. Pickup Room uses two IDs. The other two projects omit graphics.
- [Model tests](../../internal/romkit/projectassets/palettes_test.go) cover invalid sizes, values and IDs, repeated colors and unused assets. [Workspace tests](../../internal/smsengine/gui/editor/tile_removal_test.go) exercise independent and shared edits, reopening and rejected saves. [Build tests](../../internal/romkit/rombuild/go_integration_test.go) reject earlier manifest versions.
- [Preview tests](../../internal/smsengine/gui/editor/tiles/palette_choices_test.go) exercise history, partially assigned sets, equal colors at distinct indices, session-only switching and missing library recovery. On MARCIO-DIAS under Xvfb with `EGL_PLATFORM=x11`, a copy of Pickup gem tiles saved Room scenery and Pickup Room on its first set. Both choices returned on reopen. Switching slots recolored the gem while the second set retained its own colors. The CLI built identical ROMs before and after assignment.
- Both executables built. The uncached suite passed across 31 tested packages. Vet, display-free generation checks and focused tests passed. The CLI dependency list excluded Ebitengine, GLFW and the internal frontend. Mesa reported unavailable DRI3 acceleration.

[Milestone 64](64-palette-editor.md) adds named asset editing. [Milestone 66](66-map-palette-imports.md) extends publication to both preview references.
