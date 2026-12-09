# M32 implementation plan — Shared playback

[Roadmap](../roadmaps/v1.5.0.md#32-share-emulator-and-playback-code) · [Hardware profile](../architecture.md#initial-hardware-profile) · [Startup decision](../frontend-decisions/31-smsengine-startup.md)

1. Move ROM loading into the frontend boundary, preserving read and machine construction diagnostics. Keep the existing emulator configuration and device code.
2. Extract the playback surface from the existing Ebitengine game. Expose update with input ownership, draw, and close. Keep a shared host runner for standalone playback and the initial engine Play entry point. Release controller input and stop and clear audio on close. Use the existing Ebitengine audio context when the shell has already created it, verifying the rate.
3. Add `smsengine play <rom-file>` and headless help through the isolated startup build path. Keep argument errors separate from startup errors. M33 owns the authoring subcommands and retirement of the old tools.
4. Exercise both command entry points with the same original ROM and compare emulated frames, controller state, and audio output across identical input traces. Verify the actual desktop commands using an installed engine in a directory without the standalone executable. Use the patched build to verify headless help and controlled errors for playback without a display. Run focused tests, the full Go suite, and vet.

M32 preserves the standalone command's documented interface and hardware behavior. The startup overlay is a build-time dependency and the engine must launch playback in-process. The platform record scopes desktop observations to the tested host. An audible or input check needs direct evidence if automated observations cover only machine output.
