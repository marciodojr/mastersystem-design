# M33 — Consolidate ROM authoring tools

[Roadmap](../roadmaps/v1.5.0.md#33-consolidate-rom-authoring-tools) · [Artifact plan](../implementation-plans/31-smsengine-artifact-plan.md) · [Engine design](../rom-development/30-smsengine-design.md)

M32 established shared playback and the patched checkout build. M33 makes `smsengine` the entry point for ROM builds, IDE declarations, tile and sound editing, batch generation, and library installation. M34 will integrate project editing, publication, and playback in one workspace.

1. Capture output from the current tools for the maintained examples.
2. Move command dispatch into `smsengine`. Extract editor views and the headless batch API while preserving project formats, editor flags, and export semantics.
3. Migrate example commands, generated declarations, contributor instructions, and user guides. Remove the four old executable entry points.
4. Verify that the two-command install covers all workflows. Compare old and new outputs for unchanged inputs, test the installed engine's noninteractive commands without desktop services, and exercise the editor entry points with existing projects.

Completion requires exactly two installable project commands, unchanged ROM output for unchanged samples, and verified migrations for the agreed authoring workflows.
