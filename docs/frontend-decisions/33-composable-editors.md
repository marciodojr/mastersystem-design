# M33 — Tile and sound editor views

[Roadmap](../roadmaps/v1.5.0.md#33-consolidate-rom-authoring-tools) · [Engine design](../rom-development/30-smsengine-design.md) · [Shared playback](32-shared-emulator-playback.md)

Both editors run in the workspace. Open a project with `smsengine project open <folder>`. The workspace loads the manifest, prepares the views and owns the window, input routing, history and project saves. The active view receives pointer and keyboard updates. Switching or closing a project uses the workspace discard prompt. The original direct-entry commands and their separate file dialogs have been retired.

The sound editor borrows an existing Ebitengine audio context when its sample rate matches the PSG preview. It creates a context on the first preview when none exists, reports an incompatible rate, and closes its player when leaving Sound or closing the workspace. The shared context remains available to the next view.

## Original milestone verification

The tile and sound editor package tests passed through `scripts/go-desktop test` with `DISPLAY` and `WAYLAND_DISPLAY` unset. In an isolated Xvfb session using X11, built the previous editor executables from the M32 checkout and ran them alongside the migrated commands with the same project inputs. Opened `pickup-gem.json` and clicked Export. Opened `pickup-effects.json` and pressed Ctrl+E. The `tiles.bin`, `palette.bin`, `01-Pickup.psg`, and `02-Restore.psg` exports matched the prior snapshots byte for byte. After painting a tile and adding a sound step in the respective migrated views, each first close request left the editor open and each second request exited cleanly.

The walkthrough covered editor launch, export, and dirty-close handling. Audible preview and switching between editor and playback views remain outside this walkthrough. Workspace navigation and asset publishing belong to M34.
