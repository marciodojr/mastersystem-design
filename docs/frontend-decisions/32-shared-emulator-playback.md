# M32 — Shared playback entry and lifecycle

[Milestone plan](../milestones/32-shared-emulator-playback.md) · [Startup decision](31-smsengine-startup.md) · [M30 design](../rom-development/30-smsengine-design.md)

## Interaction and ownership

`mastersystem <rom-file>` keeps its launch contract and existing controls. `smsengine play <rom-file>` opens the selected ROM in the same playback surface, inside the engine process. Both start a fresh machine from reset. Existing keyboard and gamepad mappings apply while the playback window is active. Existing focus handling releases held controls and suppresses playback audio on focus loss. Closing the window ends the session and closes the audio player. Window title and command diagnostics identify the owning command.

Each command handles its own argument parsing and shell launch. Share ROM reads, default machine construction, coordinator, frame and input handling, PCM buffering, and presentation. Let the session receive the owning shell's active-input state so the future workspace can disable controls when Play is inactive. Keep the Ebitengine loop at the shell boundary and keep desktop APIs outside emulated hardware and timing. M34 will supply workspace views and restart behavior.

Noninteractive `smsengine --help` is available without a display. An invalid command or unreadable ROM returns a command diagnostic before desktop startup. A valid ROM without a working display reports a startup error without opening a session. Follow M31's deferred native initialization recommendation and check callers of display-dependent APIs before running the game.

## Verification

- Check both commands' argument and ROM error behavior, including help without `DISPLAY` or `WAYLAND_DISPLAY` with the documented checkout build.
- Use a bundled original ROM to compare machine-level frame, controller, and audio results for equivalent inputs. Keep generated ROMs local.
- Under the documented host session, launch the standalone command and the engine playback command, with the latter built into a directory that has no standalone binary. Observe visible frames and exercise applicable controls, focus, resize, and close. Record audible evidence separately when available.
- Reuse the current controls and front-end handling. Report any observed limits and update the user and contributor guides for the entry point and checkout build.

Both installed binaries passed headless help checks and played the pickup ROM in isolated X11. The captured frames matched before and after pressing Z, and diagnostic samples agreed on the input transitions and generated sound sample counts. [Process record](../process/milestones/32-shared-emulator-playback.md)
