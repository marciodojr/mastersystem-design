# Milestone 9: Contributor Onboarding and Agent Guidance

**Status:** Complete, as recorded by the [v1.1.0 roadmap](../roadmaps/v1.1.0.md#9-contributor-onboarding-and-agent-guidance).
**Record type:** Retrospective. This document was created after the milestone work; it was not an implementation plan written before that work.
**Process and verification:** [M9 process record](../process/milestones/09-contributor-onboarding-and-agent-guidance.md).

## Purpose and Scope

Help a new contributor make a first change without prior Go or Master System knowledge, and give coding agents concise links to existing project guidance. This milestone does not add emulator features, ROMs, or new platform-support claims.

## Dependencies

- M8 completed the existing emulator and release-readiness baseline; see the [v1.0.0 roadmap](../roadmaps/v1.0.0.md#8-compatibility-regression-and-release-readiness).
- The [README](../../README.md), [architecture](../architecture.md), existing cartridge tests, and workspace agent definitions provide the existing setup and boundary references.

## Work and Deliverables

1. Review the roadmap, existing project guidance, agent conventions, and synthetic cartridge test surface.
2. Create [CONTRIBUTING.md](../../CONTRIBUTING.md) with Git and Go prerequisites, repository navigation, a ROM-free first test change, formatting and verification, and the pull-request process.
3. Add a concise root [AGENTS.md](../../AGENTS.md) linking to existing guidance and specialist definitions without copying them. Make agent assistance optional.
4. Link the contribution guide from the [README](../../README.md), verify the documented example and local links, and record results.

## Verification and Limits

The recorded synthetic example test passed. The full Go tests, vet, and a CLI build to a temporary output path passed on the current Ubuntu host; Markdown diagnostics and local link checks passed. The [process record](../process/milestones/09-contributor-onboarding-and-agent-guidance.md) gives the commands and distinguishes those results from untested GitHub fork/push/pull-request and Windows workflows. No ROM or desktop runtime test was performed for M9.

## Decisions and Risks

No additional hardware or platform decision was made. Detailed Windows and Ubuntu setup remains in M11. Contributors must verify third-party permissions and keep ROM binaries and private data out of the repository; the guide does not claim that a ROM is required for ordinary tests.

## Completion Criteria

The [roadmap exit criteria](../roadmaps/v1.1.0.md#9-contributor-onboarding-and-agent-guidance) require a discoverable, ROM-free first-contribution walkthrough and non-duplicative `AGENTS.md` guidance. The roadmap records M9 Complete based on the linked deliverables and verification above; the untested workflows remain explicit limitations.