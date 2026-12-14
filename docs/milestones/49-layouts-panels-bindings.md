# Milestone 49 — Compose layouts, panels, and state bindings

[v1.9.0 roadmap and exit criteria](../roadmaps/v1.9.0.md#49-compose-layouts-panels-and-state-bindings) · [Component catalog](../frontend-catalog.md)

## Layout and composition

Shared layout primitives calculate regions from generated theme dimensions. Map and Actors consume generated rail, asset-list, inspector, and panel-gap tokens. Gallery uses the shared optional-region helper and demonstrates two independently collapsible and resizable shared panel instances in its bottom workspace region. Reusable fixed/flexible stacks, split panes, and row-major grids have constrained-size geometry checks. Typed Map workspace YAML declares its shell toolbar, editor toolbar, rail, required canvas, inspector, optional bottom panel, and status bar. Map uses its optional rail and inspector switches. Toolbar YAML supports ordered buttons, separators, flexible spacers, inline groups, and reusable local references. Generation flattens these to ordered Go records and rejects missing or cyclic references.

## Typed controls and bindings

The Map Visibility panel definition uses a `checkbox_group` labeled “Visibility” to own its ordered overlay checkboxes. Its title uses a YAML-selected `heading` font token and a 6-pixel bottom margin. The panel also uses token-based width and padding, spacing, background/border variants, visibility, and typed editable boolean bindings. Read-only Map bindings expose the selected tile and transform, plus a tile-availability predicate. An integer collection exposes tile options to the editable tile selection. Clicking a tile in the picker updates the brush through the typed selection adapter. Panel children validate predicate references for visibility, enabled, and selected state. Label bindings require read-only scalar values. Binding paths remain field names validated without expression parsing.

## Independent panel state

The shared panel API supplies per-instance visibility/collapse/width/scroll state, constrained layout, pointer and wheel handling, scrollbar capture, and common surface drawing. The workspace adapter creates independent state by panel instance ID and derives interaction options from each generated panel definition. Map inspector input now derives hit bounds from the ordered checkbox children, matching the draw pass. The Map inspector consumes generated visibility, collapse, resize, width, and surface settings. Collapsing preserves the title row, and dragging the resize handle updates the workspace viewport.

## Verification

Focused tests cover inspector collapse and resize integration. On `MARCIO-DIAS`, isolated Xvfb with `EGL_PLATFORM=x11` rendered Map at 1160×820 and 848×620. Clicking a tile in the picker updated the brush preview selection. These captures do not validate physical display hardware or input devices.

[Map body layout](../../internal/smsengine/gui/editor/maps/ui/layouts/map-body.yaml) · [Inspector bindings](../../internal/smsengine/gui/editor/maps/ui/panels/map-inspector.yaml) · [Panel tests](../../internal/frontend/ui/panels_test.go) · [Toolbar tests](../../internal/frontend/ui/toolbar_test.go)
