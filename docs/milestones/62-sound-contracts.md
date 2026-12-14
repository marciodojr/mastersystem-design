# 62. Prove the contracts in Sound

[Roadmap and exit criteria](../roadmaps/v1.10.0.md#62-prove-the-contracts-in-sound) · [Prerequisite milestone 61](61-edit-history.md)

## Integration

The [Sound module](../../internal/smsengine/gui/editor/sound/module.go) assembles Editor, Generator and Library panel factories and a command registry for each view. It checks the compiled controls before returning the view. The workspace assembles the module when opening a project. Panel callbacks capture their owning view.

The [Duplicate example](../frontend-guide.md#contribute-an-editor-operation) follows a step from the [PSG model](../../internal/romkit/sound/library.go) through `sound.step.duplicate`, the compiled control, undo, redo and export. [Timeline boundaries](../../internal/smsengine/gui/editor/sound/timeline.go) and [sliders](../../internal/smsengine/gui/editor/sound/numbers.go) use shared pointer capture. Escape and deactivation cancel an adjustment. Workspace transactions include the effect bindings and reject a conflicting restore before moving the cursor.

## Ownership and scaffolding

| Editor | Shared contracts in use | Editor-specific responsibilities |
|---|---|---|
| [Tiles](../../internal/smsengine/gui/editor/tiles/module.go) | Panel factories, commands, gesture capture and history | Tile IDs, art selection, catalog remapping and notifications to dependent views |
| [Map](../../internal/smsengine/gui/editor/maps/bindings.go) | Panel factories, commands, placement gestures and history | Workspace-owned layers, brush coordinates, selections, clipboard and entity references |
| [Sound](../../internal/smsengine/gui/editor/sound/module.go) | Panel factories, commands, numeric and timeline gestures and history | PSG holds and updates, frame scaling, monitoring, audition ranges, preview player and waveform cancellation |

Sound keeps its mode-specific layout, text inputs, scrollbars and read-only candidate timeline. The workspace owns project Save and cross-editor history. The preview player borrows the compatible audio context and stops on navigation. No shared contract needs a tile index, pixel grid or PSG channel.

Defer an editor scaffolding command. The editors share small Go contracts, while their host lifetimes, asset identities and transaction boundaries differ. A template would still require decisions about those boundaries. The [contribution skill](../../.agents/skills/contribute-editor/SKILL.md) and production examples cover the repeatable work. Reconsider generation if future modules repeat the same assembly code.

## Verification

These checks predate the [project-only editor cleanup](../roadmaps/v1.10.0.md#project-only-editors).

Compared local milestone 61 and 62 builds on the `v1.10.0` branch based on `9d75d15`. Both builds include the preceding local roadmap work. Tests used temporary copies of example data.

- [Domain tests](../../internal/romkit/sound/library_test.go) covered duplicate independence, held settings and invalid insertion. [Module tests](../../internal/smsengine/gui/editor/sound/module_test.go) covered missing actions and panels, independent views, command availability, encoded bytes across undo and redo, saved positions, canceled adjustments and pending preview shutdown. [Workspace tests](../../internal/smsengine/gui/editor/project_history_test.go) covered binding conflicts and restoration after Save.
- On MARCIO-DIAS under Xvfb with `EGL_PLATFORM=x11`, ran `smsengine sound` and `smsengine workspace`. Both initial Pickup Room Sound screenshots matched their earlier builds pixel for pixel. In both hosts, duplicating the first step, undoing and redoing restored the duplicate screenshot exactly. The workspace also restored the saved screenshot after undo and redo. Opened Generator and Library and returned to Editor.
- The looping preview reported playback, then stopped on switching to Map and stayed stopped on return. The test used an ALSA null output. Mesa reported unavailable DRI3 acceleration and ALSA reported an unavailable hardware control. Audible output, other platforms and hosted CI remain unverified.
- In the Library Room example, Escape during a slider drag restored the initial screenshot. A committed drag changed 21 frames to 157, one undo restored 21 and redo restored the edited screenshot. All seven Library Room PSG files and the Pickup Room PSG file matched the previous exports byte for byte.
- [TestWorkspaceBuildFailureKeepsPlayingROM](../../internal/smsengine/gui/editor/workspace_test.go) built and started a ROM, injected invalid Go into the disposable project and verified that failed Build & Play preserved the playback instance, ROM bytes and output file.
- All four builds, vet and the uncached suite passed with 30 tested packages. The [UI workflow](../../.github/workflows/ui.yml) passed actionlint and both local test stages. With CGO disabled and display variables unset, generation checks, dependency checks, CLI tests, help and a gofill build passed. The ROM matched the previous baseline. The repository skill passed the skill validator.
