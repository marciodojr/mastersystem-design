# M34 — Workspace interaction and lifecycle

[Milestone plan](../milestones/34-integrated-workspace.md) · [Shared playback](32-shared-emulator-playback.md) · [Composable editors](33-composable-editors.md)

`smsengine project open <folder>` opens one window with the tabs in [navigation order](../../internal/smsengine/gui/editor/shell/ui/navigation.yaml). Pass `.` to use the current directory. The workspace reads its name, source and asset declarations, and editable graphics and sound from `smsengine.json`, then activates the first tab, Palettes. Use **Open folder** to switch workspaces in the same window.

The toolbar provides **Save**, **Build**, **Build & Play**, and **Restart**. Save writes both editor snapshots to the workspace configuration. Build encodes assets from the saved configuration and compiles the saved Go sources. Build & Play starts a new machine after a successful build, while Restart starts the playing image from reset. Build errors leave playback available. Switching away from Play releases emulated input and stops playback audio. Switching away from Sound stops preview. The Open folder modal keeps the active editor visible and captures input while a path is entered. Closing or replacing a workspace with unsaved edits requires explicit confirmation. Canceling preserves the active editor and its edits.

The status bar shows the workspace name and latest message. The Logs tab shows workspace and editor messages, with the mouse wheel and paging keys for scrolling. This leaves room for each editor's original canvas. The workspace owns storage and compilation. The embedded editor views work with in-memory assets, and their direct-entry commands still support independent editable projects.
