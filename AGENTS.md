# Repository guidance

- Keep emulated hardware independent of host frontend APIs. The machine owns emulated time. Preserve timing and subsystem boundaries documented in [Architecture](docs/architecture.md).
- Follow [ROM provenance](testdata/roms/README.md). When changing ROMs or their generated contents, use the [ROM validation skill](.agents/skills/validate-rom/SKILL.md). Keep ROM binaries out of Git and limit compatibility claims to recorded evidence.
- Use the [Grimoires drawing skill](.agents/skills/draw-grimoires-art/SKILL.md) for new or revised game artwork in Grimoires. Present the concept and get approval for that revision before implementing it.
- Preserve existing user changes and stay within the requested scope. Search for affected code, tests, and documentation first. Load relevant sections and reuse context already gathered. Read applicable nested `AGENTS.md` files when they weren't loaded automatically. Use the [README](README.md) for orientation, the [contribution guide](CONTRIBUTING.md) for commands, and the [roadmap](docs/roadmap.md) for milestone work.
- Run focused checks for changes and broader checks for integration risk. Update the contribution guide for contributor workflow changes and the [user manual](docs/user-manual.md) for user-facing procedures. Verify affected commands and links. Report observed results and gaps.
- Work directly by default. Consult only relevant [specialist guidance](.github/agents/) and use the [execution levels](CONTRIBUTING.md#optional-agent-assistance) to scale effort. Delegate only with authorization and a clear benefit. Give each delegate a scoped task, required inputs, and verification expectations. Apply the guidance directly if delegation is unavailable.
- Use the Markdown link format [label](/absolute/path/to/file.md:line) not Markdown heading fragments for local file references in chat responses.

