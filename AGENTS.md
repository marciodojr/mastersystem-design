# Repository Guidance

- Start with the [contribution guide](CONTRIBUTING.md) and [README](README.md) for setup and verification, the [architecture](docs/architecture.md) for subsystem boundaries, and the [roadmap index](docs/roadmap.md) for current scope and milestone status.
- Keep emulated hardware and timing independent of host frontend APIs; use the existing package tests and conventions when changing behavior.
- Update the [contribution guide](CONTRIBUTING.md) when contributor setup or workflows change. Update the [user manual](docs/user-manual.md) when user-facing commands or procedures change. Include additions, revisions, and removals in the same change, and check that affected instructions and links still work.
- Follow the [ROM provenance policy](testdata/roms/README.md); do not add ROM binaries or claim compatibility beyond recorded evidence.
- Workspace specialist definitions live in [.github/agents](.github/agents/). Consult the relevant definition when that specialist is available in your tool; the [orchestrator](.github/agents/mastersystem-orchestrator.agent.md) describes the milestone handoff. Agent assistance is optional, not a prerequisite for contributing.
