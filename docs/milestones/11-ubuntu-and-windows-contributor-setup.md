# Milestone 11: Ubuntu and Windows Contributor Setup

**Status:** Complete; see the [v1.1.0 roadmap](../roadmaps/v1.1.0.md#11-ubuntu-and-windows-contributor-setup).
**Dependency:** M9 contributor onboarding is complete. The [Ubuntu desktop decision](../platform-decisions/ubuntu-desktop.md) records the existing, narrowly scoped host acceptance evidence.

## Purpose and Scope

Help new contributors prepare Git, Go, and platform-specific build dependencies and run the project's ROM-free development checks on Ubuntu or Windows. This is setup documentation, not a new platform-support or compatibility decision.

## Ordered Work

1. Inspect the current host and the pinned Go/Ebitengine requirements; consult authoritative Ubuntu, Windows, Go, Git, and Ebitengine documentation. Record which guidance is verified locally and which is based on external documentation.
2. Write separate beginner-friendly Ubuntu and Windows instructions for installation prerequisites, clone and directory navigation, build/test/vet commands, shell-specific details, and troubleshooting. Link them from contributor guidance without copying its contribution workflow.
3. Keep the existing `EGL_PLATFORM=x11` workaround restricted to the documented Ubuntu host. Do not prescribe it for other hosts without evidence.
4. Run the documented ROM-free checks on available environments and record OS, toolchain, commands, results, and gaps. If Windows is unavailable, clearly label its instructions and runtime support unverified rather than inventing results.
5. Validate Markdown, links, and claims; record outcomes and assess the checklist and exit criteria.

## Decisions and Risks

- A project-specific Windows acceptance target or compatibility claim requires a separate decision and actual evidence; this milestone does not grant one.
- Tests can be headless but may require native development dependencies. GUI/audio acceptance and third-party ROM use are separate from setup verification.
- Do not install system packages, change host settings, or access ROM files as part of documentation validation without authorization.

## Completion Criteria

The [roadmap exit criteria](../roadmaps/v1.1.0.md#11-ubuntu-and-windows-contributor-setup) require clearly separated Ubuntu and Windows guidance, reproducible verified instructions where environments are available, and explicit unverified steps without unsupported platform claims.

## Outcome

The [contributor setup guide](../contributor-setup.md) documents both platforms separately and is linked from [CONTRIBUTING.md](../../CONTRIBUTING.md). Ubuntu's focused and full tests, vet, and build passed on the inspected host; a Windows/amd64 binary cross-compiled from Linux but was not run. Native Windows setup, tests, and runtime remain unverified. The [process record](../process/milestones/11-ubuntu-and-windows-contributor-setup.md) records commands, host, sources, and limits.