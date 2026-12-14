# 57. Validate assembled workspaces

[Roadmap and exit criteria](../roadmaps/v1.10.0.md#57-validate-assembled-workspaces) · [Prerequisite milestone 56](56-tile-module.md)

## Tile assembly

The [Tile capability descriptions](../../internal/romkit/tileui/capabilities.go) define the panels allowed in each mode, editing tools and commands by scope. The [mode generator](../../internal/uigen/tile_modes.go) validates panel placement and resolves each toolbar action in its own mode. For example, the local ID `fit` produces `tile.editor.fit` or `tile.generator.fit`. Buttons and shortcuts use that generated command. The [control generator](../../internal/uigen/tile_controls.go) checks history, project and browser groups against the same descriptions.

The [desktop module](../../internal/smsengine/gui/editor/tiles/module.go) checks panel factories, including optional browsers. Preparing a view verifies renderers, inspector input and [command handlers](../../internal/smsengine/gui/editor/tiles/commands.go), including commands hidden in YAML. Failed preparation releases constructed panels. The [CI workflow](../../.github/workflows/ui.yml) separates display-free generation and dependency checks from desktop tests under Xvfb.

## Verification

- With display variables unset and CGO disabled, the generator check, [assembly fixtures](../../internal/uigen/catalog_test.go), [capability tests](../../internal/romkit/tileui/capabilities_test.go) and command tests passed. Two clean generations from repository YAML produced identical bytes for every output. Check mode reported a stale theme without rewriting it.
- Eight invalid Tile fixtures covered missing targets, wrong kinds and scopes, duplicate IDs, conflicting keys and invalid panel placement. Diagnostics identified the source and offending ID. All output bytes stayed unchanged, including the stale theme.
- [Desktop tests](../../internal/smsengine/gui/editor/tiles/module_test.go) rejected missing and duplicate registrations and exercised cleanup. On MARCIO-DIAS with Xvfb and `EGL_PLATFORM=x11`, clicking Generator zoom and pressing F restored the original preview pixels in standalone Tiles and a temporary Pickup Room workspace. Mesa reported unavailable DRI3 acceleration.
- All four commands built, vet passed and the full uncached suite passed with 28 tested packages. The generator, capability package and CLI dependency lists contained no Ebitengine, GLFW or internal frontend packages. CLI help and the gofill build succeeded without a display. ROM bytes matched the earlier baseline.
- The workflow passed actionlint v1.7.7. Local checks covered both test stages. GitHub-hosted execution remains unverified.
