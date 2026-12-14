# M31 — Separate command-line and desktop applications

The project builds two executables. Use `smsengine-cli` for display-free work and `smsengine` for the bundled CLI and GUI.

## Decision

- `cmd/smsengine-cli` imports `internal/smsengine/cli` for ROM builds and asset operations. It has no frontend or Ebitengine dependency.
- `cmd/smsengine` calls `internal/smsengine.Run`, which routes build and asset operations to the same CLI package. It routes `open` and `play` to `internal/smsengine/gui`. Tiles and Sound open within the workspace.
- Ebitengine initializes before command dispatch, so the bundled app requires a graphical session even for help and CLI operations.

## Verification

Run headless command tests for `internal/smsengine/cli` and verify that `go list -deps ./cmd/smsengine-cli` contains no Ebitengine or frontend package. Build both executables directly. Run `smsengine-cli` help and a representative ROM build with both display variables unset. Do not run `smsengine` tests headlessly; validate their command paths in a graphical session.

Run GUI interaction checks through `smsengine` in a graphical session. On the recorded Ubuntu host, set `EGL_PLATFORM=x11` for window-opening checks when the inherited Wayland EGL setting prevents startup; if that fails, retry without the override as documented in the frontend verification skill.
