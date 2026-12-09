# M34 — Workspace interaction and lifecycle

[Milestone plan](../milestones/34-integrated-workspace.md) · [Shared playback](32-shared-emulator-playback.md) · [Composable editors](33-composable-editors.md)

`smsengine workspace [project.json]` opens one window with Project, Tiles, Sound, and Play tabs. The Project view accepts a manifest path to open or a directory path to create a starter. It shows the sources for external editing and accepts paths to existing editable tile and sound projects. Use the tab strip to switch views. The workspace reserves a toolbar and renders each editor with its original coordinates beneath it.

Build uses saved Go source and published assets. Build & Play starts a new machine after a successful build. Restart starts the same playing image from reset. Build errors leave the existing output and playback available. Switching away from Play releases its input and stops playback audio until it regains ownership. Switching away from Sound stops preview. Closing or replacing a project asks before discarding dirty editors.

The editor toolbar selects typed manifest bindings and publishes the current tile and palette together or the selected named effect. The editor's regular export action still produces snapshots. Workspace operations run sequentially on the host loop. Two-path asset publication stages and validates both outputs before replacing either file and rolls back the first replacement if the second fails. External processes that use the same files should wait for publication to finish.
