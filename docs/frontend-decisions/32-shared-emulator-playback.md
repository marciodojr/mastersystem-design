# M32 — Shared playback entry and lifecycle

[Milestone plan](../milestones/32-shared-emulator-playback.md) · [Startup decision](31-smsengine-startup.md) · [M30 design](../rom-development/30-smsengine-design.md)

## Interaction and ownership

`smsengine rom play <rom-file>` starts a fresh machine from reset. Existing keyboard and gamepad mappings apply while the playback window is active. Existing focus handling releases held controls and suppresses playback audio on focus loss. Closing the window ends the session and closes the audio player. The window title is **SMS Engine — Play**.

The `play` handler parses arguments and starts the desktop window. The workspace embeds the playback surface and controls when it receives input. The Ebitengine loop stays outside emulated hardware and timing.

The current combined `smsengine` imports the GUI package, so package initialization requires a working graphical session even for `--help` and CLI subcommands. Use `smsengine-cli --help` and `smsengine-cli rom build` for display-free command-line use. This package split supersedes the earlier M32 proposal to defer native initialization for the combined app.

## Verification

- Check help, argument validation and ROM errors for `smsengine rom play` in a graphical session.
- Use a bundled original ROM to compare machine-level frame, controller, and audio results for equivalent inputs. Keep generated ROMs local.
- Under the documented host session, run `smsengine rom play`. Observe visible frames and exercise applicable controls, focus, resize, and close. Record audible evidence separately when available.
- Reuse the current controls and front-end handling. Report any observed limits and update the user and contributor guides for the entry point and checkout build.

At the M32 verification point, both installed binaries passed headless help checks and played the pickup ROM in isolated X11. The captured frames matched before and after pressing Z, and diagnostic samples agreed on the input transitions and generated sound sample counts. This is historical evidence from before the current combined-package structure. [Process record](../process/milestones/32-shared-emulator-playback.md)
