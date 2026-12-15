# Desktop frontend

- For UI changes, follow the [editor skill](../../.agents/skills/contribute-editor/SKILL.md). For a new panel, layout or interaction convention, use its [design step](../../.agents/skills/design-frontend/SKILL.md). Shared theme and canvas YAML live in `ui/`. Reuse `ui/typography.go`, `ui/dropdown.go` and secondary toolbars. Keep menu layout in the control and values in the editor. Use standard icon sizes and icon-only Grid, Undo and Redo. Center controls across the short axis.
- Sample editor input in `ui.ReadInput`. Keep shortcut matching, text editing and gestures in `interaction` with display-free tests.
- The [Ebitengine adapter](ebiten/) handles emulator devices. Keep [playback sessions](../playback/) display-free. Both players share the adapter. The command owns its window. Audio callbacks must never advance emulation or block on diagnostics.
- Verify assumptions against [go.mod](../../go.mod). Use [frontend verification](../../.agents/skills/verify-frontend/SKILL.md) for import checks, startup and affected desktop interactions. Record platform evidence and limitations.
