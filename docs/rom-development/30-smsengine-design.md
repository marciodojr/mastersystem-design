# M30 — smsengine design

[v1.5.0 roadmap](../roadmaps/v1.5.0.md#30-define-smsengine-scope-and-architecture) · [ROM kit](../../romkit/README.md) · [Emulator architecture](../architecture.md)

## Scope and entry points

The release ships `smsemulator` and three SMS Engine commands. `smsengine` imports both the CLI and GUI app packages and runs either command family in one process. `smsengine-cli` contains only build and asset operations and has no Ebitengine dependency. `smsengine-gui` contains only workspace, gallery, editor, and playback commands. `smsemulator <rom-file>` opens a ROM in the standalone GUI. Go source stays in an external editor. The workspace lists the manifest's sources and shows source paths and locations from compiler diagnostics. A starter project supplies a version 2 manifest and minimal Go source. Creation in a nonempty directory must preserve existing files.

| Current entry point | Workspace access | Planned command-line access |
|---|---|---|
| `smsbuild` | Build and Build & Play | `smsengine build [-o output.sms] project.json` |
| `smsbuild -asset-declarations` | Generate IDE declarations on request | `smsengine asset-declarations project.json` writes Go source to stdout |
| `smstile` | Tiles view with project open, save, room preview, generation, library and exports | `smsengine tiles` accepts the existing project, export, layout and library options |
| `smssound` | Sound view with project open, save, preview, generation, saved batches, library and exports | `smsengine sound` accepts the existing project, export, batch and library options |
| `smsasset` | Library installation and candidate generation | `smsengine assets generate` accepts theme, seed, count and output options. `smsengine assets install-library <directory>` copies the catalog |

Scriptable operations dispatch directly to shared tooling functions and preserve their success and failure exit statuses. Build and library commands print their output path on success and errors to stderr. An explicit output path keeps existing scripted destinations stable. Commands for opening an individual editor enter the corresponding view within the engine's desktop application. The project workspace and library remain available to developers working outside this repository.

## Project and playback lifecycle

Open the existing `project.json` and use its directory as the workspace root. Resolve sources and assets relative to that file. Store editor-to-export bindings separately from the strict version 2 manifest. Keep saved editable assets and build inputs distinct. An explicit export or publish action selects the tile project or named effect to use as a ROM input. Keep snapshot exports available. Publish selected exports to stable manifest paths, and use the selected effect's name when resolving its export. Report a renamed or removed effect before replacing its previous export. Treat the tile and its palette as one publish operation. Serialize publishing with workspace builds so a build cannot observe a half-published pair, and retain the previous files if publishing fails. Prompt before discarding unsaved editor changes when switching projects or closing.

**Build** compiles the saved inputs, updates the local ROM output on success, and presents diagnostics. It leaves a running play session alone. **Build & Play** compiles first, then starts a fresh machine from the successful build. **Restart** boots the current play session's ROM from reset. A failed build leaves the last successful output and running session available. Changing source or assets while playing takes effect at the next explicit Build & Play. Save-triggered watch and restart are outside the initial release scope.

Stage a new cartridge and playback session before replacing the current session. Close or stop the old session, clear its audio queue and held input, and isolate editor shortcuts from controller input. Switching away from Play or losing window focus releases emulated controls and suspends playback audio. Resume only when the Play view owns input again. Project switching clears the selected build and play session after outstanding work has settled. Reuse the current emulator's machine construction, default hardware profile and clocking for every fresh boot.

## Package ownership

- `internal/emulator` owns machine construction, device wiring and emulated timing. Existing device packages continue to implement the CPU, video, input and PSG. ROM compilation and asset packages retain their own headless APIs.
- Extract shared ROM loading and playback session setup from the standalone entry point and Ebitengine frontend. Reuse the frontend coordinator, controller mapping, frame presentation, PCM buffering and player lifecycle. Give application shells a playback surface with update, draw and close operations and let the shell supply its active-input state. The standalone command remains a thin shell for the same surface.
- The `smsengine` shell owns project state, build and publish coordination, and switching workspaces. Tile and sound editor views reuse their existing editor and export implementations. Keep one top-level Ebitengine game loop for each desktop process. Current editor and emulator `Run` functions each start a loop, so extract reusable views before composing them. The shell arbitrates sound preview and playback through one desktop audio context, with explicit cleanup when switching views.
- The combined `smsengine` app imports the CLI and GUI application packages. The CLI app and GUI app remain independently buildable, and the CLI has no frontend dependency. Host graphics, sound and controller adapters stay outside the hardware and build packages.

## Compatibility and verification

Keep the version 2 manifest, Go subset and SMS API, cartridge format, editable tile and sound project formats, snapshot exports, library data and license notices. Existing projects can build with the new command and keep their assets and relative paths. Scripts migrate to `smsengine` command names. Keep the standalone emulator's documented controls and diagnostics. The target remains the fixed 32 KiB North American NTSC Master System II cartridge described in the [Go ROM contract](20-go-rom-contract.md).

Use the documented [desktop prerequisites](../user-manual.md#prerequisites) for editor and play views. Keep builds, asset declarations, generation and library installation usable without a graphical session or audio server, and keep automated Go ROM tests independent of the desktop. The pinned Ebitengine 2.9.8 UI package initializes GLFW from a package initializer on desktop hosts, before command dispatch. M31 must plan how to avoid display initialization for scripted operations and verify that the same installed engine binary can run them with no display or audio server. Building the desktop-capable binary can require the documented host development libraries. Keep core compiler and exporter verification independent of those libraries. Compare both playback paths with the same original ROM and input trace. Verify ROM reproducibility from clean outputs and check desktop focus, input, video and audible sound separately on the documented host.
