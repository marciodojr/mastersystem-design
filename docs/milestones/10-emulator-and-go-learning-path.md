# Milestone 10: Emulator and Go Learning Path

**Status:** Complete, as recorded by the [v1.1.0 roadmap](../roadmaps/v1.1.0.md#10-emulator-and-go-learning-path).
**Record type:** Retrospective. This document was created after the milestone work; it was not an implementation plan written before that work.
**Process and verification:** [M10 process record](../process/milestones/10-emulator-and-go-learning-path.md).

## Purpose and Scope

Provide a navigable beginner learning path from Go and Master System concepts to this emulator's implementation and tests. The milestone documents existing behavior and limitations; it does not add hardware features, claim full compatibility, or acquire ROMs.

## Dependencies

- M9 provides the [contribution guide](../../CONTRIBUTING.md) and agent guidance; see its [milestone record](09-contributor-onboarding-and-agent-guidance.md).
- Existing [architecture](../architecture.md), concept pages, source, tests, and hardware decisions provide the learning material and evidence boundaries.

## Work and Deliverables

1. Inventory the existing concept pages and identify missing links between hardware, implementation, and contributor experience.
2. Create the [learning-path index](../concepts/README.md) and focused guides for [video and VDP](../concepts/08-video-and-vdp.md), [PSG and audio](../concepts/09-psg-and-audio.md), and [machine timing and interrupts](../concepts/10-machine-timing-and-interrupts.md).
3. Add [Go fundamentals](../concepts/11-go-for-contributors.md) and [Ebitengine frontend](../concepts/12-ebitengine-frontend.md) guides, linking to source, tests, and official documentation.
4. Link the learning path from contributor guidance and correct outdated VDP wording in the architecture overview.
5. Run the documented ROM-free examples and check links, Markdown diagnostics, and evidence boundaries.

## Verification and Limits

The five focused VDP, PSG, emulator, cartridge, and frontend test commands recorded in the [process record](../process/milestones/10-emulator-and-go-learning-path.md) passed on the current Ubuntu host. Markdown diagnostics, local links, and the cited official Go and Ebitengine documentation were checked. No Windows, physical-chip, audio-device, desktop-runtime, or ROM compatibility test was performed for M10.

## Decisions and Risks

The learning path distinguishes hardware references, current implementation, and synthetic-test results. The [known accuracy limits](../compatibility/known-issues.md) remain in force; passing an example does not prove complete emulation or arbitrary-ROM compatibility.

## Completion Criteria

The [roadmap exit criteria](../roadmaps/v1.1.0.md#10-emulator-and-go-learning-path) require a linked path from basic concepts to implementation, at least one reproducible ROM-free example, and claims checked against code and decisions. The roadmap records M10 Complete based on the linked deliverables and verification above.