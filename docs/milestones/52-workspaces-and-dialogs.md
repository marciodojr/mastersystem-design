# Milestone 52 — Migrate the remaining workspaces and dialogs

[v1.9.0 roadmap and exit criteria](../roadmaps/v1.9.0.md#52-migrate-the-remaining-workspaces-and-dialogs) · [Component catalog](../frontend-catalog.md)

## Sprites, Animations and Entities

The first increment uses [actor workspace YAML](../../internal/smsengine/gui/editor/actorview/ui/workspaces/actors.yaml) for the Sprites, Animations, and Entities canvases, shared asset actions, inspector titles and ordered buttons. These views use the same canvas as Map and Tiles. The Gallery samples their production controls. [Generator tests](../../internal/uigen/actors_test.go) cover invalid actions and component references. [Workspace tests](../../internal/smsengine/gui/editor/actor_controls_test.go) reverse button order, create linked assets, exercise editing and preview actions, and check signed panning with and without scrollbars.

On MARCIO-DIAS under Xvfb with `EGL_PLATFORM=x11`, the Pickup Room workspace at 1160×820 displayed all three views. A variant moved Play to the second slot, renamed it Run and disabled only the animation scrollbars. Clicking Run displayed Pause, which persisted after visiting Entities and returning. Sprites and Entities retained both scrollbars. The Gallery rendered at 1000×680. The full Go suite passed under Xvfb (26 packages with tests), along with `validate-ui`, `go vet ./...` and `go build ./cmd/...`.

A follow-up Xvfb check on the same host reproduced ignored middle-button drags in Sprites, Animations and Entities. After connecting `ui.CanvasPan`, a 73 px right and 41 px down drag shifted each preview by exactly that displacement. A reverse Space + left drag restored the original 300×260 crop pixel for pixel. Focused UI and workspace tests and `validate-ui` passed.

## Sound Editor redesign

The [Sound Editor](../guides/smssound.md) uses the same mode rail pattern as Tiles. The [layout](../../internal/smsengine/gui/editor/sound/layout.go) places a four-track timeline beside the inspector and above a horizontal browser. Editor, Generator and Library share the timeline and waveform. Only Editor changes the local steps. The [preview mix](../architecture.md#sound-authoring-and-playback) leaves saved effects and PSG exports unchanged.

### Initial migration

The [Sound configuration](../../internal/smsengine/gui/editor/sound/ui/sound.yaml) supplies both editor toolbars, standalone project actions, ordered effect, step and candidate controls, field labels and shared confirmation prompts. The [routing tests](../../internal/smsengine/gui/editor/sound/toolbar_test.go) exercise reordered groups, preservation of edits during generation and repeated close requests. [Schema tests](../../internal/uigen/sound_test.go) reject invalid actions, icons and missing effect placeholders.

On MARCIO-DIAS under Xvfb with `EGL_PLATFORM=x11`, the standalone window opened Generator, saved a two-step effect and exported an identical project JSON and PSG file to the pre-Sound-migration build. Canceling Reopen preserved three steps and confirming restored the saved two. Two OS close requests in Generator left the prompt open. Escape canceled and a subsequent confirmation exited. Loop preview started and stopped using an ALSA null device. Audible output remains unverified. In the integrated Pickup Room workspace the original and reordered Generate buttons opened Generator and Back returned to Sound. The Gallery rendered at 1000×680.

### S1 — Workspace standardization

Share the Tile mode rail, use a resizable step canvas, right inspector and horizontal effects browser, and centralize preview and loop controls. Generator and Library open the existing batch and approval tools.

S1 desktop checks on MARCIO-DIAS used Xvfb with `EGL_PLATFORM=x11`. The standalone editor displayed the four Pickup steps totaling 25 frames. Adding steps, saving the loop flag, starting preview and reopening worked. In Pickup Room, switching to Generator and back at 848×620 left the mode rail below the native toolbar. The full suite passed (26 packages with tests), along with YAML checks, vet and executable builds. Preview used an ALSA null device. Audible output remains unchecked.

### S2 — PSG timeline

Replace the step table with four tracks on one frame ruler. Add semantic channel colors, proportional shared boundaries, accessible selection, zoom, fit, scrolling and duration drags with one history entry. Distinguish Update, inherited Hold and effective silence.

S2 checks on the same host used Xvfb and xdotool with the Pickup effect. Its 3, 6, 6 and 10 frame steps totaled 417.2 ms. A continuous drag changed the total to 28 frames standalone and 27 in Pickup Room. One undo returned each to 25 and redo restored each edit. Zoom displayed a horizontal scrollbar in both. [Timeline tests](../../internal/smsengine/gui/editor/sound/timeline_test.go) cover proportional boundaries, inherited sound and silence, independent duplication, navigation of narrow steps, history and unchanged encoded bytes after navigation. S3 used the preview stream to align the cursor and waveform.

### S3 — Audio visualization and audition

Cache mixed PSG samples and thumbnails. Align cursor and waveform with configured timing. Add clock-derived pitch, noise dependency and attenuation feedback, step and channel preview, mute and solo. Test inherited state, Tone 3 clocking and unchanged exports.

S3 adds peak-scaled waveforms, thumbnails, a player-position cursor, frequency and note feedback, and preview-only track controls. [Audition tests](../../internal/smsengine/gui/editor/sound/audition_test.go) compare step and suffix playback with the corresponding full-stream PCM, check cache invalidation and verify unchanged encoded data. [Mix tests](../../internal/romkit/sound/mix_test.go) verify that muting preserves Tone 3 clocked noise, oscillator phase and loop behavior. Both packages passed under the race detector.

On MARCIO-DIAS with Xvfb, xdotool and `EGL_PLATFORM=x11`, Pickup showed a moving cursor and a waveform that excluded the initial noise burst when Tone 1 was soloed. Pickup Room showed isolated Tone 1 playback and stopped preview on switching to Tiles. The compact workspace was also checked at 848×620. Audio used an ALSA null device. Speaker output and physical audio latency were not measured.

### S4 — Generator integration

Reuse the read-only timeline and waveform, move settings into the inspector and candidates into a scrollable strip. Preserve seeds, saved batches, approval and explicit insertion.

S4 [candidate view tests](../../internal/smsengine/gui/editor/sound/cue_view_test.go) covered all 13 roles, reordered inspector actions, approval identity, read-only boundaries and independent insertion. On MARCIO-DIAS with Xvfb, xdotool and `EGL_PLATFORM=x11`, standalone Sound selected Falling Beep 02, saved the batch, approved the candidate in a temporary library and inserted it as an unsaved local copy. The Ruins Echo loop showed the playback cursor and the strip scrolled to candidate eight. Pickup Room saved seed 42, advanced to 43 and restored 42 from the inspector. The compact layout opened at 848×620. Audio used an ALSA null device. The full suite (26 tested packages), race checks for Sound Editor and asset library, YAML validation, vet and command builds passed.

### S5 — Library integration

Extend shared asset storage for independent publication and import. Add search, preview and conflict handling. Test cross-project isolation and reference safety.

S5 [library tests](../../internal/smsengine/gui/editor/sound/library_view_test.go) cover search, paging, publication conflicts, independent copies, reference safety and reordered YAML controls. On MARCIO-DIAS using Xvfb, xdotool and `EGL_PLATFORM=x11`, standalone Sound published Pickup to a temporary shared catalog and rejected a second publication with the same name. Pickup Room imported it as Pickup 2, duplicated a step and saved five steps. The original retained four, the Chime binding stayed on Pickup, deletion of the referenced effect was blocked, and the shared project checksum stayed unchanged. Search found eight cues for `error falling`. Preview used an ALSA null device. The full Go suite, race checks for both editors, shared UI and asset storage, YAML validation, vet and command builds passed.

### S6 — Final validation

Exercise existing Pickup, melodic and noise edits, history, save/reopen, audition, generation, library reuse and gameplay sound through ROM execution. Compare exports, check responsiveness, retire superseded views and update architecture and catalog evidence.

S6 [editing tests](../../internal/smsengine/gui/editor/sound/workflow_test.go) saved and reopened Rise (Tone 1 periods 254, 202 and 170) and Burst (white noise with a Hold and increased attenuation). Burst preview peaks were 815, 815 and 129. With Pickup and both new effects in one project, standalone Ctrl+E under xdotool produced byte-identical PSG files against `2a8dae3` (22, 16 and 11 bytes respectively). The three PCM previews also matched byte for byte. [Pickup Room](../../internal/romkit/rombuild/room_gameplay_test.go) ran in the emulator with the original chime and with Chime rebound to a separate eight-frame noise fixture. The first gem triggered the replacement at attenuation 4 and stayed silent at 15. The full suite (26 tested packages), focused race checks, UI validation, vet and command builds passed.

On MARCIO-DIAS under Xvfb with `EGL_PLATFORM=x11` and VSync disabled, a temporary Ebitengine test measured 120 idle Pickup draws after 30 warmup frames. In the same 1080×770 window the old fixed surface was 1000×716 and the new surface was 1080×770. Median Draw time rose from 2.3 to 6.9 ms, p95 from 6.1 to 12.5 ms, and process allocations from 38 to 116 kB per frame. Mean loop time rose from 43 to 64 ms. These figures include different amounts of visible UI. Xvfb reported unavailable DRI3 acceleration. Hardware-accelerated frame pacing, speaker output and audio latency remain unverified. See [sound architecture](../architecture.md#sound-authoring-and-playback).

## Emulator, Log and dialogs

[Session YAML](../../internal/smsengine/gui/editor/shell/ui/workspaces/session.yaml) configures Emulator, Log and workspace dialogs. Tiles and Sound share prompt generation and confirmation behavior. The former Gallery sampled the [production dialogs](../../internal/smsengine/gui/editor/workspace_dialog.go). [Session validation](../../internal/uigen/session_test.go) rejects invalid bindings, references, options and geometry.

On MARCIO-DIAS under Xvfb, two 1160×820 Pickup Room builds exercised a missing ROM, severity filtering, folder focus, Build & Play and Restart. The variant changed playback padding, captions, filter width, order and default. Errors only isolated the missing-ROM diagnostic in both builds. Both produced identical ROMs (SHA-256 `4db02cd2181550a59e48ae5a8f84d38d85ab408d0c26049d19c903247e4b1845`). The standalone emulator responded to Right and the score reached 0200. Audio checks covered focus and queue behavior with a null device for desktop runs.

## Integrated verification

[Workspace tests](../../internal/smsengine/gui/editor/workspace_test.go) saved and reopened co-located spawn and pickup placements, built the edited room into a changed playing ROM and covered failed builds and recovery. The full suite passed under Xvfb (26 packages with tests), along with alternate session configuration tests, `validate-ui`, vet and command builds.
