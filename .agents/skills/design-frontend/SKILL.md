---
name: design-frontend
description: Plan a new SMS Engine panel, workspace layout or interaction convention in context, as part of contribute-editor. Skip for routine edits that follow an established reference.
---

Start with the [closest workspace](../../../docs/frontend-catalog.md#workspace-references). Follow its links to the manifest, layout, event handler and tests. Include a short plan in the change description or milestone.

- **Screen** — Identify the reference, regions that stay fixed and what reflows, scrolls or overflows at 848 × 620. Reuse existing controls, theme roles and hit bounds.
- **Operation** — Name the qualified command or view interaction, its inputs, owner and result. Trace the nearest [working example](../../../docs/milestones/110-editor-operations.md). Call out changes in ownership or dependency direction.
- **State** — Separate session state, draft and saved assets. Describe cancellation, rejection and the undo boundary. For a view-only change, say which data must stay identical.
- **Checks** — Name the relevant display-free check, workspace interaction and visual comparison. Omit checks that do not apply.

Show the proposed change in its workspace at 1160 × 820 and 848 × 620. Resolve the visual direction with the maintainer before full implementation. Use an already agreed design directly. Limit review to decisions still open.

Return to the [editor contribution steps](../contribute-editor/SKILL.md) for implementation. Compare the first running version with the agreed views and exercise focus and click targets. Record reusable decisions in the [guide](../../../docs/frontend-guide.md) and catalog. Explain intentional changes to reference images.
