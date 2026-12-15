---
name: contribute-editor
description: Edit SMS Engine workspace YAML, controls, shortcuts, commands or gestures.
---

Start at `internal/smsengine/gui/editor/<owner>/ui/workspace.yaml`. Follow the relevant role and [catalog row](../../../docs/frontend-catalog.md). Find an unknown owner by ID with `rg -n -F 'project.save' internal/smsengine/gui/editor -g '*.yaml'`. Shared styles and canvas defaults live in `internal/frontend/ui`. Skip generated Go during discovery.

Before editing, identify the closest [screen](../../../docs/frontend-catalog.md#workspace-references), the operation and its owner, the state that may change and the checks. For a routine change, follow the existing example directly. For a new panel, layout or interaction convention, use [design-frontend](../design-frontend/SKILL.md) to agree on the design in context.

- **Presentation or bindings** — Reuse [existing controls](../../../docs/frontend-guide.md#common-changes). Keep shared shortcuts in Shell and local bindings in the owning manifest’s shortcuts file. Keep IDs and bindings together when moving controls.
- **New capability** — Trace one [registration](../../../docs/frontend-guide.md#register-a-go-capability) through [uigen](../../../internal/uigen/catalog.go) and its owner. Test production wiring and a rejected binding.
- **Interaction** — Follow the [interaction standard](../../../docs/frontend-guide.md#interaction-standard). Separate feedback, work scheduling and history boundaries. Check rapid input, cancellation, focus loss and retry.
- **Behavior** — Route clicks, keys and availability through [one command](../../../docs/frontend-guide.md#contribute-an-editor-operation) in the owning group. Consume `view.Input.Events` and test gestures with `interaction.Input`. Test success and rejection in ROMKit. Validate all affected assets before mutation. Capture drags once, restore on cancel and check undo, redo and saved state. Compare exports if affected.

After YAML or generator edits, run `go run ./internal/uigen -all` and `go run ./internal/uigen -all -check`. Review source and generated diffs together. Run focused tests first. Use [frontend verification](../verify-frontend/SKILL.md) for import changes and observable desktop behavior.
