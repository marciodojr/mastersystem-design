# Desktop frontend

- Reuse the [shared playback surface](../../docs/frontend-decisions/32-shared-emulator-playback.md). Keep window lifecycle with the command. Audio callbacks consume samples without blocking on diagnostics or advancing emulated time.
- Check Ebitengine assumptions against [the pinned dependency](../../go.mod). For startup or import changes, verify [headless command startup](../../docs/frontend-decisions/31-smsengine-startup.md). For interaction changes, check relevant focus, input routing, rendering, audio, and shutdown on an interactive desktop. Record host details and verification limits using the applicable [platform record](../../docs/platform-decisions/README.md).
- Use the [frontend verification skill](.agents/skills/verify-frontend/SKILL.md) for checks that open an Ebitengine window.
- Use the shared frontend button typography and icon dimensions throughout smsengine. Use the shared secondary toolbar below application navigation for editor-specific actions, including the shared zoom slider, Grid toggle, Undo and Redo where applicable. Center controls horizontally in vertical rails and vertically in horizontal bars.
