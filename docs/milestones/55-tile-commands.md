# 55. Route Tile commands

[Roadmap and exit criteria](../roadmaps/v1.10.0.md#55-route-tile-commands) · [Prerequisite and desktop baseline](54-tile-session.md)

## Scope and ownership

Both Tile constructors register [commands](../../internal/smsengine/gui/editor/tiles/commands.go) for one view. Handlers capture their owner and receive the current layout at invocation. They use its viewport for zoom and Fit. The display-free [registry](../../internal/command/registry.go) rejects invalid and duplicate definitions before publishing a registry. Execution checks availability again and rejects unknown or disabled IDs before calling a handler. The editor reports command errors to the existing status and notification channel. Disabled commands are ignored by input handlers.

| Input | Command scope | Owner |
|---|---|---|
| Mode toolbar, overflow menu and mode keys | `tile.editor.*`, `tile.generator.*`, `tile.library.*` | Active mode |
| Browser controls, tile menu and copy, paste and duplicate shortcuts | `tile.browser.*` | Editor mode |
| Standalone Undo and Redo | `tile.history.*` | Local history |
| Standalone Save, Reopen and Export | `tile.project.*` | Standalone project |

The workspace continues to handle embedded project and history operations. Dialogs and text input retain priority over shortcuts. A tool selection is a command. The existing canvas code continues to process strokes. YAML names, keys and file formats are unchanged. Generator allow-lists and desktop registrations remain separate until [assembly validation](../roadmaps/v1.10.0.md#57-validate-assembled-workspaces).

## Verification

Working tree based on `9d75d15` including milestone 54, on MARCIO-DIAS.

- [Registry tests](../../internal/command/registry_test.go) cover duplicate and malformed definitions, unknown and disabled commands, changing availability, context delivery and error propagation. [Tile tests](../../internal/smsengine/gui/editor/tiles/commands_test.go) compare Fit clicks and F for Pixels, Room and Generator, check inactive modes and focus, verify generated action coverage, separate browser and canvas grids, and exercise Duplicate, Undo, Redo and a failed Save.
- With display variables unset, UI check mode, generator, registry and CLI tests and CLI help passed. The CLI and registry dependency lists had no frontend, Ebitengine or GLFW imports. The gofill ROM matched the milestone 54 build byte for byte.
- All four commands built, `go vet ./...` passed and `go test -count=1 ./...` passed under Xvfb with `EGL_PLATFORM=x11` (27 packages with tests).
- Repeated the [milestone 54 desktop checks](54-tile-session.md#verification) with the rebuilt combined binary. In both standalone Tiles and the Pickup Room workspace, the Pixel and Generator samples matched the baseline, changed on zoom and returned to the baseline after F. Room and error paths were covered by Go tests. Virtual X11 checks do not establish physical desktop behavior.
