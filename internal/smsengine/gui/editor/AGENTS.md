# Integrated workspace

- Follow the [independent drawing rule](../../../../docs/frontend-guide.md#independent-drawing-in-tiles) for every Tiles feature. Target displayed pixels by position. Keep pattern reuse in ROMKit and test that identical and transformed neighbors remain untouched.

- Use the [editor skill](../../../../.agents/skills/contribute-editor/SKILL.md) for manifest lookup, shared controls and generation. Follow its [design step](../../../../.agents/skills/design-frontend/SKILL.md) for new panels, layouts or interaction conventions. Keep presentation in YAML and behavior in the owning module.
- The [workspace](../../../../docs/frontend-decisions/34-workspace.md) owns the window, project saves, history and Build & Play. Check failure with an active ROM when that flow changes.
- Reuse the [editor lifecycle](../../../../docs/frontend-decisions/33-composable-editors.md). Keep project storage display-free. For interaction or playback changes follow [frontend guidance](../../../frontend/AGENTS.md) and exercise the normal workspace entry point.
- For the [Emulator toolbar](emulator/ui/toolbar.yaml), keep action behavior in the workspace and run the relevant [visual probe](../../../../.agents/skills/verify-toolbar-visual/SKILL.md).
