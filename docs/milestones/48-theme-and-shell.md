# Milestone 48 — Configure the design system and application shell

[v1.9.0 roadmap and exit criteria](../roadmaps/v1.9.0.md#48-configure-the-design-system-and-application-shell) · [Component catalog](../frontend-catalog.md)

## Build-time design system

The [theme](../../internal/frontend/ui/theme.yaml) supplies semantic colors, interaction states, typography, spacing and dimensions. The generator emits typed Go records and constants for the workspace, standalone editors and Component Gallery. Changing a font size requires regeneration and a rebuild. Running the application never reads the YAML or changes the compiled metrics.

## Application shell

The [shell](../../internal/smsengine/gui/editor/shell/ui/shell.yaml) orders workspace navigation and global actions. Go owns window lifetime, active workspace state, status reporting and the transition into playback. The original migration included Restart in the shell. Its current home is the [Emulator toolbar](../../internal/smsengine/gui/editor/shell/ui/emulator-toolbar.yaml).

For the full set of packages to regenerate, follow the [frontend guide](../frontend-guide.md). The display-free validator checks the generated source against its inputs.

## Verification

Workspace tests covered action dispatch and geometry. The Gallery captured generated Emulator buttons. Focused Go tests, GUI builds and `validate-ui` passed. The automated Xvfb probe verified order, labels, icons, variants, spacing and Play hit testing at 1160×820 and 848×620. Shortcut registration was outside this check.
