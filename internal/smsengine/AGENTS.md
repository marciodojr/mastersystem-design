# Integrated workspace

- Use the [workspace decision](../../docs/frontend-decisions/34-workspace.md) for project ownership, diagnostics, and build/play transitions. Check the affected success and failure paths, including what happens to the active ROM after a failed build.
- Reuse [composable editor components](../../docs/frontend-decisions/33-composable-editors.md). For interaction or playback changes, consult the [frontend guidance](../frontend/AGENTS.md) and exercise the normal workspace entry point.
