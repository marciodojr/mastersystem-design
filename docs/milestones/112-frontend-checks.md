# 112. Automated frontend checks

[Roadmap](../roadmaps/v1.18.0.md#112-check-appearance-and-package-boundaries-automatically) · [UI workflow](../../.github/workflows/ui.yml) · [Verification commands](../../.agents/skills/verify-frontend/SKILL.md)

The [workspace catalog](109-workspace-catalog.md) supplies visual references. The [operation examples](110-editor-operations.md) define which logic belongs outside the frontend. The checks cover different failure modes.

| Check | Evidence from a deliberately broken copy |
|---|---|
| [Dependency audit](../../.agents/skills/verify-frontend/scripts/deps.py) | A temporary Go overlay added an external shared UI test that imported a helper. The audit failed with `internal/frontend/ui_test [internal/frontend/ui.test] -> internal/frontend/dependencyfixture -> internal/smsengine/gui/editor/project`. The [fixtures](../../.agents/skills/verify-frontend/scripts/test_deps.py) cover direct, transitive, test and valid dependencies. |
| [Binding validation](../../internal/uigen/) | The [Fit experiment](110-editor-operations.md#bind-an-existing-command) failed with `unknown shortcut action "tile.editor.broken"` from `go run ./internal/uigen -all -check`. |
| [Geometry](../../internal/smsengine/gui/editor/import_tools_test.go) | Enlarging Import buttons by 600 pixels on every side in a Go overlay failed `TestImportToolbarAndSectionGeometry`. It identified Pencil at (−218, −513)–(1018, 723) in the 1160 × 820 window. |
| [Live rendering and clicks](../../.agents/skills/verify-frontend/scripts/workspace.py) | Replacing the expanded body fill with the surrounding panel color in an overlay left Tiles unchanged and failed Import with 81,943 changed pixels at 1160 × 820. The saved difference identified the inspector. |

## Review a difference

Run the [probe](../../.agents/skills/verify-frontend/SKILL.md#tiles-and-import-references) in a private Xvfb display. It builds SMS Engine, copies Pickup Room to a temporary directory and supplies the orientation PNG through a test picker. It compares the actual application with the [reference images](../images/frontend/), omitting the timed status bar, tolerating 5% color variation and allowing 34 changed pixels for a blinking caret in text entry views. It switches between Original and Indexed at both sizes, clicks Crop, checks focus on Use crop, cancels and checks focus on Crop. Editing the name at minimum size must disable Apply. The project file must stay unchanged.

Inspect the actual frame alongside its `diff-` image and the reference. Check the application log and rendering environment for unexpected differences. Explain intentional changes in the change description, including the affected control, reason and effect at each size. Copy only reviewed frames into the catalog and rerun the probe. The workflow retains failure artifacts and never rewrites the references.

## Results

Ran the workflow's validation commands locally on Linux with software rendering under Xvfb and X11 EGL. The four audit tests, active Go import audit, generation check, Cgo-disabled tests, dependency inventory, desktop tests and visual probe passed. Tiles matched at both sizes. Import differed only by the caret and the disabled screen matched. These checks exercise the desktop adapter with a substitute picker. Hosted CI, the system file chooser and a physical display were outside this run.

The existing [Emulator toolbar probe](../../.agents/skills/verify-toolbar-visual/SKILL.md) used the retired top-level `open` command. Updated it to `project open` and ran `--case order`. The default and reordered toolbars passed at both sizes.

An import graph cannot catch a second copy of a conversion rule written in a click handler. Review [the operation](110-editor-operations.md#coordinate-multiple-editors) and its display-free tests alongside the GUI evidence.
