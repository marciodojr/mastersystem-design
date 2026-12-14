# Milestone 47 — Establish the declarative foundation

[v1.9.0 roadmap and exit criteria](../roadmaps/v1.9.0.md#47-establish-the-declarative-foundation) · [Component catalog](../frontend-catalog.md)

The [Emulator toolbar](../../internal/smsengine/gui/editor/shell/ui/emulator-toolbar.yaml) was the first end-to-end test of declarative controls. Build, Play and Build & Play exercise the existing queue and playback handlers without moving project or emulator state into the configuration.

## Configuration boundary

Each button has a scoped ID, an explicit icon, a label, a variant and an action from a fixed list. The toolbar computes button bounds once for drawing and pointer routing. The initial version supported a centered horizontal row. The parser rejected unsupported versions, unknown fields, duplicate IDs and unregistered actions before opening a window.

The prototype embedded its YAML. [M48](48-theme-and-shell.md) moved that work to generation. The current executable uses compiled records.

## Verification

Validation passed with `go test ./internal/smsengine ./internal/smsenginegui`, `go run ./cmd/smsengine-gui validate-ui`, `git diff --check`, and the automated visual probe across both sizes for order, label, icon, variant, spacing, and Play hit testing. The probe used isolated Xvfb/X11 and generated empty workspaces. Build success/recovery, audio, native desktop rendering, and timing/allocation comparisons were outside this milestone check.

The [automated toolbar probe](../../.agents/skills/verify-toolbar-visual/SKILL.md) compared default and modified configurations at 1160×820 and 848×620 with `EGL_PLATFORM=x11`.
