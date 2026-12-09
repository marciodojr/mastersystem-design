# M34 — Integrate the edit–build–play workflow

[Roadmap](../roadmaps/v1.5.0.md#34-integrate-and-verify-the-editbuildplay-workflow) · [M30 design](../rom-development/30-smsengine-design.md)

M34 requires the M33 consolidation commit `81253ee` to be present in [PR #3](https://github.com/marciodojr/mastersystem-design/pull/3). Integrate the existing editors, ROM builder, and playback surface in one Ebitengine workspace. Keep Go source editing in the developer's editor.

1. Record the workspace's controls, view ownership, and failure behavior.
2. Implement project open and creation, asset publication against manifest bindings, and build and playback actions.
3. Exercise an original project in the workspace, including source edits, asset publication, failed build and recovery, and standalone playback.
4. Update active user and contributor instructions, record verification, and commit the completed milestone before M35 begins.
