# Integrated workspace

- Use the [workspace decision](../../docs/frontend-decisions/34-workspace.md) for project ownership, diagnostics, and build/play transitions. Check the affected success and failure paths, including what happens to the active ROM after a failed build.
- Reuse [composable editor components](../../docs/frontend-decisions/33-composable-editors.md). For interaction or playback changes, consult the [frontend guidance](../frontend/AGENTS.md) and exercise the normal workspace entry point.
- For the Emulator toolbar, inspect [`ui/emulator-toolbar.yaml`](ui/emulator-toolbar.yaml) and regenerate the Go source with `go generate ./internal/smsengine`. Keep action behavior in the workspace and presentation in YAML. Use the [toolbar visual verification skill](../../.agents/skills/verify-toolbar-visual/SKILL.md) for automated layout, rendering, and hit-region checks.
