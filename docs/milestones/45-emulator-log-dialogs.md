# Milestone 45 — Standardize Emulator, Log, and dialogs

[Roadmap and exit criteria](../roadmaps/v1.8.0.md#45-standardize-play-log-and-dialogs)

Emulator already uses the shared secondary toolbar and hosts the same playback surface as standalone Play. Log now uses the shared scrollbar for wrapped entries. Its scroll position follows the newest event by default, and text selection remains independent of scrollbar input.

Log now offers four severity levels in the secondary toolbar. Selection and copying follow the visible entries. The user reports playback handoff, audio, and performance checks work. Standalone Sound close prompting is implemented, with its final desktop confirmation still unverified.

On `MARCIO-DIAS` in Xvfb with `EGL_PLATFORM=x11`, a workspace with more than 40 log entries scrolled to older entries by dragging the thumb and returned to the newest entries with a track click. Dragging over the log text afterward still highlighted a selection. The full Go suite and vet passed.

On the same host and launch configuration, an attempted Play before the first build generated an error. Selecting **Errors only** kept the error and excluded **Project opened** from the clipboard. Selecting **All levels** restored the original copied entries.

Dropdown appearance and option geometry now come from the shared frontend component. On `MARCIO-DIAS` under Xvfb with `EGL_PLATFORM=x11`, the Log filter passed the clipboard check again. Map accepted changes to the artwork layer, tile set, and individual artwork priority checkboxes. Tiles, Entities, and the gallery were covered by the Go suite only.

The Map inspector now uses the same trigger dimensions for **Priority art** and **Paint base tiles / Paint scenery**. The layout check covers their size and spacing. On `MARCIO-DIAS` under Xvfb with `EGL_PLATFORM=x11`, the priority checkbox and paint-layer selection both responded after the size change.

All dropdown triggers now use the same 30-pixel default and center vertically in their assigned slots. The Log clipboard and Map selection checks passed again on the same Xvfb host after applying the shared height. Tiles, Entities, and the gallery were covered by the Go suite.

The shared trigger height was then set to the original Log toolbar height of 50 logical pixels. Map and Entities reserve space for the taller triggers. Log copying and the three Map dropdown interactions passed again on the same Xvfb host.

SMS Engine and the Component Gallery use shared Go Regular typography with 13-pixel button text and larger label and heading sizes. Log uses 16-pixel Go Mono for fixed-width selection. On `MARCIO-DIAS` under Xvfb with `EGL_PLATFORM=x11`, workspace and gallery screenshots showed the larger text, including Build & Play and the Sound numeric controls. The Log clipboard and Map dropdown interaction checks passed.

Checkboxes now use an 18-pixel indicator and 17-pixel labels. Dropdown text uses 14 pixels, with a wider toolbar trigger. On the same Xvfb host, Map visibility and priority checkboxes responded to clicks, Map and Log dropdown checks passed, and the larger controls rendered in the gallery. The minimum-size Map layout test passed.

The workspace and Component Gallery now share modal layout, rendering, and keyboard and pointer actions. **Open folder** keeps the active editor visible and captures input while entering a path. Project switches and window close requests use explicit confirmation when edits are unsaved.

On `MARCIO-DIAS` in Xvfb with `EGL_PLATFORM=x11`, a dirty Map remained open while the folder dialog blocked Save, Ctrl+S, and tab navigation. Escape returned from confirmation to folder entry, then to Map, and the project file stayed unchanged. Confirming discard switched to a separate fixture. Canceling its subsequent close prompt kept its window open, and confirming discard closed it. The Go regression test covers the cancel and confirm project-switch paths.

The workspace and Component Gallery now render the shared status bar. Status messages distinguish progress, success, information, warnings, and errors. The workspace derives the **Unsaved** and **ROM loaded** indicators from editor and playback state. Build requests render the progress message before running the existing synchronous compiler.

On `MARCIO-DIAS` under Xvfb with `EGL_PLATFORM=x11`, creating a Map showed **Unsaved**, saving cleared it, and Build & Play showed **Success** and **ROM loaded**. A subsequent syntax error showed **Error** while **ROM loaded** stayed visible. A temporary local source fixture with extra comments made the **In progress · Compiling ROM** frame observable. The Go tests cover warning selection and persistence of **Unsaved** across the build result.

Tile and Sound standalone views now share the common confirmation modal for dirty reopen and close requests. Tile removal and Sound effect removal use the same component. Regression tests cover removal cancel and confirmation. The workspace Xvfb check showed the Tile removal dialog. The standalone Tile reopen check canceled and confirmed. The standalone Sound removal dialog rendered and canceled.

The standalone Sound close dialog rendered in Xvfb. The prior automated input script did not complete its final discard click. The user later confirmed M45 behavior worked, including playback handoff, audio, performance, and the remaining behavior. A follow-up attempt used `EGL_PLATFORM=x11` on `MARCIO-DIAS`, but the CUA inventory exposed no native app windows, so this agent could not independently repeat the final discard click. This remains user-confirmed rather than independently reproduced in that run.

The command applications now share importable implementation packages. `cmd/smsengine` imports both and dispatches in-process; `cmd/smsengine-cli` imports only the display-free CLI package; `cmd/smsengine-gui` imports only the GUI package. `smsemulator` is GUI-only. The combined `smsengine` must run in a desktop session, while `smsengine-cli` remains available for display-free command work. The former Ebitengine dependency patch and wrapper remain removed. See the [startup decision](../frontend-decisions/31-smsengine-startup.md) and updated M46 follow-up.
