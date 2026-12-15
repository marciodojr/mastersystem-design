# 111. Plan the screen and the operation

[Roadmap](../roadmaps/v1.18.0.md#111-teach-agents-to-plan-both-the-screen-and-the-operation) · [Contributor workflow](../../CONTRIBUTING.md#generate-and-check-the-ui)

The [catalog](109-workspace-catalog.md) and [operation examples](110-editor-operations.md) now meet in [contribute-editor](../../.agents/skills/contribute-editor/SKILL.md). The [shared frontend](../../internal/frontend/AGENTS.md) and [workspace](../../internal/smsengine/gui/editor/AGENTS.md) guides point to the same workflow. The two exercises below test when to involve the maintainer.

## Routine label change

Change the hover text of **Uncrop** to **Restore image** in a disposable copy. Follow the [compact Import toolbar](../images/frontend/import-848.png). Keep the icon, bounds, `uncrop` ID and draft behavior. The label belongs in [Tiles controls](../../internal/smsengine/gui/editor/tiles/ui/controls.yaml). No project operation, history or new visual decision is involved.

Regeneration and check mode passed. The new string appeared only in the controls YAML and [generated controls](../../internal/smsengine/gui/editor/tiles/controls_gen.go). For a shipping change, hover the button at both sizes and run [TestImportCropSource](../../internal/smsengine/gui/editor/import_tools_test.go). This exercise left the original label in place.

## New inspector section

Suppose Import needs a collapsible summary of tile usage. Start with [Import at 1160](../images/frontend/import-1160.png) and [848](../images/frontend/import-848.png). Add a collapsed header after Destination inside the scrolling body. Keep the rail, toolbar, viewport and fixed footer unchanged. Show both sizes with the section open and agree on the placement before implementing it.

The [layout](../../internal/smsengine/gui/editor/import_layout.go) would share header bounds with the click handler. A toggle changes session state only. Read the existing review's budget when valid, show its absence on rejection and clear it with the draft. No new capacity calculation, save or undo entry is needed. Keep [review tests](../../internal/smsengine/gui/editor/project/import_test.go), extend the [section checks](../../internal/smsengine/gui/editor/import_tools_test.go) for collapse and scrolling, and verify focus and clipping against the approved views. This exercise proposed no production section or new dependency.
