# M32 — Shared playback entry and lifecycle

[Milestone plan](../milestones/32-shared-emulator-playback.md) · [Startup decision](31-smsengine-startup.md) · [M30 design](../rom-development/30-smsengine-design.md)

## Interaction and ownership

`smsemulator <rom-file>` opens a ROM in the standalone GUI application. `smsengine play <rom-file>` dispatches in-process through the combined `smsengine` app; `smsengine-gui play` exposes the GUI-only command separately. Both use the same playback surface and start a fresh machine from reset. Existing keyboard and gamepad mappings apply while the playback window is active. Existing focus handling releases held controls and suppresses playback audio on focus loss. Closing the window ends the session and closes the audio player. Window title and command diagnostics identify the owning command.

Each command handles its own argument parsing and shell launch. Share ROM reads, default machine construction, coordinator, frame and input handling, PCM buffering, and presentation. Let the session receive the owning shell's active-input state so the future workspace can disable controls when Play is inactive. Keep the Ebitengine loop at the shell boundary and keep desktop APIs outside emulated hardware and timing. M34 will supply workspace views and restart behavior.

The current combined `smsengine` imports the GUI package, so package initialization requires a working graphical session even for `--help` and CLI subcommands. Use `smsengine-cli --help` and `smsengine-cli build` for display-free command-line use. In a desktop session, `smsengine play` dispatches to the same playback handler used by `smsengine-gui play`. This package split supersedes the earlier M32 proposal to defer native initialization for the combined app.

## Verification

- Check both commands' argument and ROM error behavior, including help without `DISPLAY` or `WAYLAND_DISPLAY` with the documented checkout build.
- Use a bundled original ROM to compare machine-level frame, controller, and audio results for equivalent inputs. Keep generated ROMs local.
- Under the documented host session, launch the standalone command and the engine playback command, with the latter built into a directory that has no standalone binary. Observe visible frames and exercise applicable controls, focus, resize, and close. Record audible evidence separately when available.
- Reuse the current controls and front-end handling. Report any observed limits and update the user and contributor guides for the entry point and checkout build.

At the M32 verification point, both installed binaries passed headless help checks and played the pickup ROM in isolated X11. The captured frames matched before and after pressing Z, and diagnostic samples agreed on the input transitions and generated sound sample counts. This is historical evidence from before the current combined-package structure. [Process record](../process/milestones/32-shared-emulator-playback.md)
