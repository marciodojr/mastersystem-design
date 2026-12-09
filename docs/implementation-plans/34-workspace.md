# M34 implementation plan

[Milestone](../milestones/34-integrated-workspace.md) · [Interaction decision](../frontend-decisions/34-workspace.md)

1. Share strict manifest reading and existing tile/PSG encoders with the workspace. Add starter creation with exclusive paths, binding validation, and staged publication with rollback.
2. Route the active editor through the workspace coordinates and expose the edited data. Reuse playback for builds and restart from retained ROM bytes. Preserve existing standalone editor and playback entry points.
3. Verify project creation and refusal to overwrite, usable asset exports, and failure behavior. Run focused and full headless tests and exercise the project-to-play flow in an isolated X11 session. Keep temporary ROMs and project copies local.
