# Platform Decisions

Platform specialists decide support baselines and host-specific validation workflows before platform implementation. Store one decision record per platform at `docs/platform-decisions/<platform>.md` (for example, `ubuntu-desktop.md`).

Each record should distinguish the intended support target from the environment actually inspected, name display/graphics/audio requirements, decide whether local or remote desktop validation is appropriate, provide repeatable validation and cleanup steps, and state limits. Security-sensitive setup such as enabling remote access or opening network ports requires explicit user authorization.

The orchestrator forwards an approved platform decision to the Go Implementation Specialist. The Go specialist writes an implementation plan before changing source, tests, or user instructions and reports results against the platform decision's criteria. Additional platforms use their own specialist and decision record.