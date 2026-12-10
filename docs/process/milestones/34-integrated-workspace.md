# M34 process record

Before planning or delegating M34, the orchestrator verified that completed M33 commit `81253ee` was pushed and visible at the head of the open [version PR](https://github.com/marciodojr/mastersystem-design/pull/3). The agent workflow and contribution guide now require the previous milestone's verified commit and PR in every next-milestone handoff. The frontend, implementation, and documentation specialists received that evidence before starting. Their sessions stopped at the usage limit, so the orchestrator completed the [interaction decision](../../frontend-decisions/34-workspace.md), [implementation](../../implementation-plans/34-workspace.md), and [walkthrough](../../guides/smsengine-workspace.md) locally.

## Verification

- Workspace tests cover nondestructive project creation, staged tile and palette publication, named-effect replacement confirmation, build failure and recovery, and Restart of the loaded image.
- In an isolated X11 session, opened a temporary copy of the pickup demo. Edited and saved the tile and sound projects in the workspace and published both to their manifest destinations. The tile and PSG bytes changed. Edited the Go source externally and used Build & Play. The Play tab presented frames and registered the Z press. An invalid source edit produced a compiler diagnostic, left the output byte-identical, and kept the previous playback session. Repairing the source produced a different ROM. Restart booted another session from the loaded ROM. The resulting cartridge also ran in `mastersystem`.
- Captured 44.1 kHz stereo PCM from the host's PipeWire/PulseAudio sink monitor with one playback stream. The capture was silent before and after the chime. Peak amplitude was 970 on the signed 16-bit scale after the Z press. This verifies signal delivery to the host sink. Physical speaker output was not independently checked.
- Both commands built through `scripts/go-desktop`. The full suite passed with `DISPLAY` and `WAYLAND_DISPLAY` unset. Vet, headless workspace help, link checks, and whitespace checks passed.

The workspace serializes its own build and publish operations. Its two-file publication stages writes and uses rollback on a reported rename failure. The walkthrough instructs users to wait for publication before building from a separate process.

## Single-file workspace follow-up

Verified M34 commit `3d92f35` in the open PR before assigning the frontend, ROM tooling, and documentation work. The revised workspace requires a folder, loads the editable assets from `smsengine.json`, saves them together, and generates build inputs under `build/assets/`. The [updated walkthrough](../../guides/smsengine-workspace.md) uses a direct copy of a bundled example.

All eight example workspaces opened in isolated X11 and built from clean copies. Seven matched the previous ROM outputs byte for byte. The historical pilot now uses bundled representative assets so it can build without the original local editor exports. In X11, the pickup workspace loaded both editors, preserved saved tile output during an unsaved edit, rebuilt changed tile and PSG data after global Save, and accepted controller input in the integrated player. The status bar and Log tab showed workspace activity. The full headless Go suite passed.
