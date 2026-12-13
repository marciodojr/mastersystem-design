---
name: contribute-editor
description: Add or change an SMS Engine editor command, panel or gesture across domain code, YAML, desktop assembly and history. Use for editor behavior and integration work.
---

1. Read the applicable nested guidance, [frontend catalog](../../../docs/frontend-catalog.md) and [contribution example](../../../docs/frontend-guide.md#contribute-an-editor-operation). Trace one similar action from the [generator inventory](../../../internal/uigen/catalog.go) through the host. Identify who owns the editable asset, history, persistence and preview. Tiles and Sound run only inside a project. The workspace owns the window, saves and history.
2. Start with an observable domain result and a rejection case. Keep encoding and reference checks display-free. For multi-asset changes validate all affected assets before mutation. Capture a baseline export if output could change.
3. Bind the operation to its owning module and instance. Reuse existing panels and controls. Resolve local YAML actions within their group. Derive availability, clicks and shortcuts from the registered command. For a drag, capture the initial state once, route until release and restore it on cancellation. Verify undo, redo, saved state and conflicts where applicable.
4. Follow [generation and assembly checks](../../../CONTRIBUTING.md#generate-and-check-the-ui). Exercise the production registration and an invalid binding. Run display-free tests separately from graphical packages. Check that the CLI stays free of desktop imports.
5. Use the [desktop procedure](../verify-frontend/SKILL.md) with a disposable project. Check the affected entry points, navigation, preview cleanup and exported data. If build/play changes, check failure with an active ROM. Report observed results and unverified platforms. Update the user manual for changed procedures.
