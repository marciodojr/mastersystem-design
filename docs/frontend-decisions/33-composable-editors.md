# M33 — Tile and sound editor views

[Roadmap](../roadmaps/v1.5.0.md#33-consolidate-rom-authoring-tools) · [Engine design](../rom-development/30-smsengine-design.md) · [Shared playback](32-shared-emulator-playback.md)

The `smsengine tiles` and `smsengine sound` commands open the existing editor views. They preserve their project, export, library, and preview or batch options. The editor layouts, pointer interactions, save, reopen, export, and preview controls retain their behavior. A missing project path starts a new editable project. An invalid saved project or preview layout reports an error before opening a window.

Each editor exposes a view constructor that loads its model without starting the host loop. The direct-entry wrapper sets the window size and title, forwards window-close requests, and starts a single Ebitengine loop. A close request still allows users to save or confirm discarding changes. The workspace can later host the same views and own navigation, focus, and close decisions. The active view receives pointer and keyboard updates from that host.

The sound editor borrows an existing Ebitengine audio context when its sample rate matches the PSG preview. It creates a context on the first preview when none exists, reports an incompatible rate, and closes its player when the direct-entry window exits. The shared context remains available to the next view.

## Verification

The tile and sound editor package tests passed through `scripts/go-desktop test` with `DISPLAY` and `WAYLAND_DISPLAY` unset. In an isolated Xvfb session using X11, built the previous editor executables from the M32 checkout and ran them alongside the migrated commands with the same project inputs. Opened `pickup-gem.json` and clicked Export. Opened `pickup-effects.json` and pressed Ctrl+E. The `tiles.bin`, `palette.bin`, `01-Pickup.psg`, and `02-Restore.psg` exports matched the prior snapshots byte for byte. After painting a tile and adding a sound step in the respective migrated views, each first close request left the editor open and each second request exited cleanly.

The walkthrough covered editor launch, export, and dirty-close handling. Audible preview and switching between editor and playback views remain outside this walkthrough. Workspace navigation and asset publishing belong to M34.
