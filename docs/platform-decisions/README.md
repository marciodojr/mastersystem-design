# Platform Decisions

Record support baselines and host-specific validation workflows before changing platform support. Store one decision record per platform at `docs/platform-decisions/<platform>.md` (for example, `ubuntu-desktop.md`).

Each record should distinguish the intended support target from the environment actually inspected, name display/graphics/audio requirements, decide whether local or remote desktop validation is appropriate, provide repeatable validation and cleanup steps, and state limits. Security-sensitive setup such as enabling remote access or opening network ports requires explicit user authorization.

Inspect the actual session, graphics renderer, audio services, and validation tools before choosing checks. Identify which results require an interactive desktop. Build success or audio-queue activity alone cannot establish visible output, audible playback, or responsive controls. Report the observed results against the platform decision's criteria.
