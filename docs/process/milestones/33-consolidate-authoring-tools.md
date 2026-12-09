# M33 process record

The orchestrator prepared the [milestone plan](../../milestones/33-consolidate-authoring-tools.md) and [implementation plan](../../implementation-plans/33-consolidate-authoring-tools.md), captured the pre-migration command outputs, and implemented the new command routing. The ROM Development Specialist moved the batch generator and regenerated the asset declarations. The Ebitengine Specialist extracted the reusable editor views and preserved the standalone window behavior for the editor subcommands. The User Manual Specialist migrated the current authoring instructions. [Batch migration](../../rom-development/33-authoring-migration.md) · [Editor decision](../../frontend-decisions/33-composable-editors.md)

The four old authoring entry points were retired. The compiler, library formats, cartridge layout, and ROM Go API remain compatible. For the parity comparison, staged export-dependent manifests in temporary directories. The pilot used bundled valid assets under the expected filenames to check command migration. Its original manual exports are required to reproduce the documented pilot presentation.

## Verification

- `./scripts/go-desktop build -o <temporary-bin>/ ./cmd/...` produced only `mastersystem` and `smsengine`. The installed engine passed help, ROM builds, IDE declarations, seeded generation, and library installation with both display variables unset and audio endpoints redirected to unavailable paths. A malformed flag exited 2. A missing manifest exited 1 and left the previous ROM byte-identical. Reinstalling the library into its existing destination failed as expected.
- Compared the M32 builder and M33 engine outputs for all eight maintained manifests, including four staged with local asset inputs. Every ROM matched byte for byte with identical inputs. All seven declaration files matched the engine output, and Grass and Error batches reproduced all 19 files with seed 42 and eight candidates per batch.
- Opened the existing pickup tile and sound projects with the legacy tools and engine subcommands in isolated X11. The two tile and palette files and two PSG files matched byte for byte. With pending edits, the migrated editors stayed open after the first close request and closed on confirmation. Audible preview and workspace switching were outside this walkthrough.
- Installed both binaries from the checkout wrapper into an independent Go project. The external project built its 32 KiB ROM and installed the catalog without a display.
- The full Go suite passed through the checkout wrapper with `DISPLAY` and `WAYLAND_DISPLAY` unset. Vet, changed-document link targets, and whitespace checks passed.

The Roadmap Tracker reviewed the command surface, two-command installation, ROM comparisons, editor evidence, and external workflow. The review supported marking M33 complete.
