# M31 — Separate command-line and desktop applications

The project provides three engine command binaries. `smsengine` imports and combines the CLI and GUI application packages in one process, retaining the integrated command surface. `smsengine-cli` imports only the CLI package and runs without Ebitengine. `smsengine-gui` contains only windowed workspace, gallery, editor, and playback commands. The standalone ROM player is `smsemulator`, which is always a GUI application.

## Decision

Build the three commands from separate Go application packages:

- `internal/smsenginecli` owns ROM build and asset command handling. `cmd/smsengine-cli` calls this package and does not import Ebitengine or frontend packages, so this binary can run and be tested without a display.
- `internal/smsenginegui` owns workspace, gallery, tile and sound editor, and playback command handling. `cmd/smsengine-gui` calls only this package and requires a graphical session.
- `cmd/smsengine` imports both application packages and dispatches in-process. Because the combined app includes Ebitengine, it requires a graphical session even when the selected command is a CLI operation. This preserves the original single-process command surface for final desktop validation.

The command packages use shared ROM, asset, workspace, and emulator packages under `internal/`; the CLI package does not import GUI code. `smsemulator` remains GUI-only. Do not run its command tests as headless tests. Compile it as part of build verification and use a desktop session for interactive validation.

This package separation gives display-free command-line work a dedicated executable without changing Ebitengine or emulated hardware. The combined `smsengine` retains the original single-app behavior and therefore retains the GUI startup dependency. Use it in a desktop session for final user validation.

## Verification

Run headless command tests for `internal/smsenginecli` and verify that `go list -deps ./cmd/smsengine-cli` contains no Ebitengine or frontend package. Build all four executables directly. Run `smsengine-cli` help and a representative ROM build with both display variables unset. Do not run `smsengine`, `smsengine-gui`, or `smsemulator` tests headlessly; validate their command paths in a graphical session.

Run GUI interaction checks through `smsengine`, `smsengine-gui`, or `smsemulator` in a graphical session. On the recorded Ubuntu host, set `EGL_PLATFORM=x11` for window-opening checks when the inherited Wayland EGL setting prevents startup; if that fails, retry without the override as documented in the frontend verification skill.
