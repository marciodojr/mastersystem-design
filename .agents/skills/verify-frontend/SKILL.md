---
name: verify-frontend
description: Verify Master System desktop frontend behavior when a check opens an Ebitengine window, including workspace, editor, and playback interaction checks.
---

# Verify the desktop frontend

For the YAML Emulator toolbar, start with the [automated visual probe](../verify-toolbar-visual/SKILL.md).

Build GUI commands with ordinary Go commands. `smsengine` includes both application packages and requires a graphical session even for CLI subcommands. `smsengine-gui` and `smsemulator` are also desktop applications. In a checkout, use `go run ./cmd/smsengine-gui <command>` for GUI-only checks, and run the combined `smsengine` app for integrated command behavior. Exercise the normal entry point and check the specific behavior affected by the change.

Apply the host workaround when `git config --local --get smsengine.eglX11Host` matches the current `hostname`. For any check that opens a window on that host, start with a command-scoped override:

```sh
env EGL_PLATFORM=x11 go run ./cmd/smsengine workspace /path/to/project
```

If window startup or rendering fails, retry the same command once with the variable unset:

```sh
env -u EGL_PLATFORM go run ./cmd/smsengine workspace /path/to/project
```

On other hosts, use the normal launch environment. Keep the override scoped to window-opening commands. Run headless tests only for CLI packages that do not import the frontend. The combined `smsengine`, `smsengine-gui`, and `smsemulator` are GUI applications; do not run their tests headlessly.

Record the host, launch variant, behavior checked, and any limits. When both launches fail, record both outcomes and retain the desktop check as unverified. [Platform records](../../../docs/platform-decisions/README.md)
