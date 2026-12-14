# M31 implementation plan — Unified SMS ROM development

[Milestone](../milestones/31-smsengine-artifact-plan.md) · [M30 design](../rom-development/30-smsengine-design.md) · [Frontend startup decision](../frontend-decisions/31-smsengine-startup.md) · [Architecture](../architecture.md)

## Context and sequencing

The release provides two installable commands, `mastersystem` for standalone playback and `smsengine` for authoring and integrated playback. The [hardware scope](../hardware-decisions/00-hardware-scope-and-core-interfaces.md), [Go ROM contract](../rom-development/20-go-rom-contract.md), and version 2 manifest remain the baseline. Host UI, audio, and input stay outside device implementations.

M32 owns shared playback and a minimal engine shell with an in-process playback path. M33 owns the authoring command surface and composable editor views. M32 and M33 can develop their shared and authoring packages independently, but M32 establishes the shell boundary and M33 adds its authoring dispatch through a coordinated handoff. M34 joins project state, exports, compilation, and playback in the complete workspace, then M35 verifies and publishes the release. Each implementation milestone writes its scoped plan before source changes.

## Code, tests, and build configuration

Suggested new names below identify ownership and expected responsibility. Resolve any filename changes in the owning milestone's plan.

| Path | Owner | Change and verification |
|---|---|---|
| `cmd/mastersystem/main.go`, `cmd/mastersystem/main_test.go` | M32 | Delegate ROM loading and session construction to shared frontend code. Preserve one ROM argument, help, documented controls, diagnostics, and exit behavior. Update injection tests and smoke-test a real compiled example. |
| `cmd/smsengine/main.go`, `cmd/smsengine/main_test.go` (add) | M32, M33 | Establish desktop entry and shell in M32. Add argument dispatch, usage and error handling in M33. Verify invalid arguments, help, direct editor view entry, and built-binary headless execution before retiring old entry points. |
| `internal/frontend/ebiten.go`, new shared session files in `internal/frontend/` | M32 | Extract the ROM-loader/playback surface from the current standalone setup. Expose update, draw, close and active-input behavior. Preserve shared frame presentation, queue lifecycle and reset semantics. Confirm both app paths use this surface and that installed `smsengine` can play without installed `mastersystem`. |
| `internal/frontend/orchestrator.go`, `controller.go`, `audio_queue.go`, `video.go`, `diagnostics.go`, `frontend_test.go` | M32 | Reuse the coordinator, keyboard and gamepad mapping, PCM queue, frame handling and diagnostics. Add targeted regression coverage for new session lifecycle through the shared boundary. Compare the same ROM and input trace across entry paths. |
| `internal/emulator/machine.go`, `profile.go`, existing `internal/emulator/*_test.go` | M32 | Reuse default configuration and ROM machine construction. Run the machine tests to verify timing, input, video and PSG contracts as they stand. |
| `go.mod`, `go.sum`, dependency/build metadata identified in the startup decision | M32, M33, M35 | Introduce the startup mechanism from the frontend decision where required. Confirm desktop launch still works and prove that noninteractive subcommands in the same installed binary run without a display or audio server. Record applicable source and license changes. |
| `cmd/smsbuild/main.go` | M33 | Move build and asset declaration argument handling into engine dispatch, preserving defaults, stdout, stderr and exit codes. Remove the retired package after migration checks. |
| `cmd/smsasset/main.go`, `cmd/smsasset/main_test.go` | M33 | Move batch writing and preview rendering behind a reusable headless package, proposed `internal/romkit/assetgen/batch.go`. Move batch tests with the implementation. Route library installation to `romkit/library` and remove the retired entry point. Verify repeated seeds, output directories, and nonempty-destination handling. |
| `cmd/smstile/main.go`, `cmd/smssound/main.go` | M33 | Migrate flags and validation to `smsengine tiles` and `smsengine sound`, open the corresponding engine view, test each launch with existing project paths and optional flags, then retire these commands. |
| `internal/smsengine/gui/editor/tiles/run.go`, `editor.go`, `draw.go`, `generation.go`, `library.go`, `preview.go` and editor tests | M33, M34 | Extract a composable Tiles view from the existing single-window runner. Reuse load, save, draw, room preview, generation and library behavior. Connect publish, focus, and dirty-state handling when the workspace lands. Verify both an existing snapshot and an in-workspace publication. |
| `internal/smsengine/gui/editor/sound/editor.go`, `draw.go`, `effects.go`, `batches.go`, `generation.go`, `library.go`, `numbers.go` and editor tests | M33, M34 | Extract a composable Sound view and supply a shared desktop audio context. Retain effect editing, audition, generated batches and snapshot export. Connect named-effect publication and sound preview arbitration. Verify that switching to Play clears preview audio and avoids overlapping ownership. |
| `internal/romkit/rombuild/build.go`, `project.go`, `assets.go`, `cartridge.go`, `gocompile/` | M33, M34 | Route CLI and workspace through the same compiler and atomic ROM output. Reuse strict manifest loading and asset declaration generation, and retain source and asset order. Verify file, line, and column diagnostics and byte-identical cartridge output across command migration. |
| `internal/romkit/assetgen/`, `assetlibrary/library.go`, `tile/project.go`, `sound/project.go`, `sound/library.go`, `sound/preview.go`, `romkit/library/`, `romkit/sms/` | M33, M34 | Reuse generators, catalog and notices, editable project formats, PSG and tile encoding, and the public API. Add focused coverage only where CLI migration or paired publication crosses a new boundary. |
| Proposed `internal/smsengine/gui/editor/` workspace, build, publish and play state files and tests | M34 | Open or create projects without overwriting existing content. Read sources relative to the manifest, keep bindings in separate workspace metadata, publish paired tile and palette assets coherently with workspace builds, and resolve PSG by effect name. Ensure build failure or a failed playback replacement preserves the previous session. Test recovery, dirty-state prompts, explicit restart, input ownership and shutdown. |
| `internal/romkit/rombuild/go_assets_test.go`, `go_integration_test.go`, `go_input_test.go`, `tile_integration_test.go`, `psg_integration_test.go`, `pickup_integration_test.go`, `library_room_integration_test.go`, `build_integration_test.go` | M33, M34 | Keep the existing deterministic ROM integrations and declarations parity tests. Add command-level and workspace integration only where the current compiler tests do not exercise the new entry point or state transition. |
| `romkit/examples/{gofill,goassets,gotiles,mode4,psg,gopickup,golibraryroom,goassetpilot}/` | M33, M34 | Inventory and run all version 2 manifests and maintain declaration files and editable assets. Migrate the Library Room README and guide invocations. Use Library Room and Pickup to verify integrated editing and playback. Change source or sample data only if required for a verified workflow. |
| `.gitignore`, `CONTRIBUTING.md`, `docs/contributor-setup.md`, release preparation checklist in M35 plan | M33, M35 | Keep local binaries and cartridge outputs out of version control. Update explicit install/build commands and release checks to two entry points. The current tree has no checked-in CI workflow, Makefile, or release packaging script to migrate. Require any new automation that builds the tools to use the two command paths. |

## Command migration

For checkout use, replace each old `go run ./cmd/<tool>` prefix with `go run ./cmd/smsengine` and the corresponding subcommand once the startup decision's build setup is active. For installed tools, use the same subcommands with `smsengine`. Document the supported installation method, including any build-time overlay. A checkout overlay does not apply to `go install ...@version`; verify a versioned command installation before advertising it. External ROM projects can keep their own Go modules and invoke the installed binaries.

| Existing usage | Replacement | Verification |
|---|---|---|
| `mastersystem game.sms` | `mastersystem game.sms` | Verify the same exit status, startup, controls and diagnostic option. |
| `smsbuild [-o game.sms] project.json` | `smsengine build [-o game.sms] project.json` | Compare output paths and cartridge bytes. A failed build preserves the last ROM. |
| `smsbuild -asset-declarations project.json > manifest_assets.go` | `smsengine asset-declarations project.json > manifest_assets.go` | Verify stdout contains only declarations and generation needs no asset binaries. |
| `smstile -project ... -export-dir ... -preview-layout ... -library-dir ...` | `smsengine tiles` with the same flags | Open a saved project, select a tile, verify preview, save and export. |
| `smssound -project ... -export-dir ... -batch-dir ... -library-dir ...` | `smsengine sound` with the same flags | Open and audition a saved effect, browse batches, save and export. |
| `smsasset -theme ... -seed ... -count ... -out ...` | `smsengine assets generate` with the same flags | Compare batches with the same recipe, inputs and seed. Verify the output path and manifest. |
| `smsasset -install-library destination` | `smsengine assets install-library destination` | Check a clean install, rejection of existing target, license and catalog integrity. |

Update the declarations banner in `internal/romkit/rombuild/gocompile/api.go` and regenerate `manifest_assets.go` in `goassetpilot`, `goassets`, `golibraryroom`, `gopickup`, `gotiles`, `mode4`, and `psg`. Update the regeneration hint in `internal/romkit/rombuild/go_assets_test.go` and the host stub message in `romkit/sms/sms.go` to name the active builder. Verify declarations parity and unchanged ROM bytes.

## Documentation migration

| Path | Owner | Change and verification |
|---|---|---|
| `README.md`, `docs/architecture.md` | M32, M33 | Describe the two commands, shared playback surface, and headless/desktop boundary. Verify package links, directory tree, build and launch snippets. |
| `CONTRIBUTING.md`, `docs/contributor-setup.md` | M33 | Update Linux and Windows build instructions where supported, asset declaration generation, focused test paths, batch verification, and output hygiene. Run the supported-host instructions. Record host-specific verification limits. |
| `docs/user-manual.md`, `romkit/README.md` | M33, M34 | Replace standalone authoring installation and usage. Explain workspace controls, editor subcommands, exports, CLI automation, diagnostics, and troubleshooting. Use the installed tools for the walkthrough. |
| `docs/guides/developing-roms-in-your-own-project.md` | M33, M35 | Update installation and command snippets, keep the library-install and export examples usable, and test in an external project. Use the release's verified installation method and pin the Go API to the matching version when published. |
| `docs/guides/first-go-rom.md`, `mode4-starter.md`, `pickup-gem.md`, `pickup-chime.md`, `tile-and-sound-rom.md`, `interactive-pickup-demo.md`, `asset-pilot-room.md`, `romkit/examples/golibraryroom/README.md` | M33, M34 | Substitute command paths and show integrated playback where it serves the walkthrough. Keep standalone launch available. Verify fresh editor exports with the existing integration flags and verify that named library assets still match. |
| `docs/guides/smstile.md`, `smssound.md`, `generate-assets.md`, `use-asset-library.md` | M33, M34 | Update launch, navigation, generation and snapshot export instructions. Add publish steps where relevant. Retain guide paths unless inbound links and anchors migrate together. Check command examples and any affected visuals. |
| `docs/concepts/README.md`, `13-from-source-to-sms-rom.md`, `14-developing-the-go-pickup-demo.md`, `16-tiles-palettes-and-the-smstile-editor.md`, `17-steps-frames-and-the-smssound-editor.md`, `18-master-system-video-modes.md`, `19-the-asset-library.md`, `docs/rom-development/20-go-rom-contract.md` | M33, M34 | Refresh current command examples and links. Preserve technical explanations, hardware scope, and filenames used as link targets. |
| `docs/images/README.md` and guide-linked screenshots | M34 | Preserve capture provenance. Update live reproduction commands or screenshots where the demonstrated navigation or controls changed. |
| `docs/releases/v1.5.0.md` (add) | M35 | Describe install, command migration, verified platform scope, compatibility, and known limits. Check against release-candidate evidence. |
| `docs/roadmaps/`, `docs/milestones/`, `docs/process/`, `docs/releases/v1.2.0.md` through `v1.4.0.md`, historical plans, decisions and ROM development records | M35 | Preserve contemporaneous legacy command names and evidence. Audit current instructions separately from historical references when checking for obsolete commands. |

## Verification and acceptance

The commands below are future milestone checks. M31 reviews their coverage and the startup spike evidence.

| Gate | Procedure and pass condition |
|---|---|
| M32 playback and startup | Run `go test ./internal/emulator ./internal/frontend ./cmd/mastersystem` in the supported test environment. Build desktop-capable binaries following the startup decision. Use the same original ROM and controller trace to compare machine-level output across both entry paths. Launch desktop playback in each, then verify that engine playback also works in an install containing only `smsengine`. |
| M33 migration | Run `go test -count=1 ./internal/romkit/... ./romkit/...` and the new engine command tests. Before retiring old commands, build old and new ROMs into separate temporary directories and compare bytes for every maintained manifest. Check diagnostics, generated declarations, legacy project open/export and seeded batches. Use a clean install containing exactly the two project executables. |
| M33 true headless use | In a Linux environment without display and audio services, run the same installed desktop-capable `smsengine` for help, build, declaration generation, batch generation and library installation. Verify output and error cases and exit statuses. An unset display variable on a desktop host provides a narrower diagnostic and should be recorded as such. |
| M34 workspace | Open a clean sample project, edit Go externally, change and publish graphics and a named effect, and Build & Play. Exercise Restart, an invalid edit, repair and successful recovery. Check no mixed tile/palette generation is compiled, the old play session survives failure, and standalone playback opens the final ROM. Record desktop input, focus, audible audio and visible frame evidence. |
| M35 candidate | Run `go test ./...`, `go vet ./...`, and build both commands with the approved setup from a clean checkout. Repeat ROM builds into independent directories, rerun the no-display command suite and desktop walkthrough, and verify docs and versioned links before publication. Keep ROMs local. |

M31 is complete when the reviewed inventory links every M30 decision to owned code or documentation and specifies migration and verification for each authoring and playback entry point.

## Risks and open questions

- **Desktop initialization.** M32 must carry the startup spike into the supported build path and repeat both desktop and headless checks. Document any dependency patch and its provenance, maintenance and installation implications before retiring the existing headless path.
- **Shared workspace state.** A pair of file renames does not make an atomic publication. Coordinate builds and paired writes within the workspace and demonstrate rollback for a failed publish. Avoid promising an external CLI lock unless implementation and tests establish one.
- **Audio and input ownership.** One desktop loop and one audio context manage editor preview and playback. Test view switching, inactive input release, playback reset and shutdown through the shell boundary.
- **Historical commands and install instructions.** Keep historical evidence. Check current guides in clean external and checkout projects so they do not accidentally depend on hidden overlays, stale binaries or local ROMs.
