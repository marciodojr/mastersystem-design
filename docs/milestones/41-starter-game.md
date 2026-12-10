# M41 — Ship and verify the starter game

[Owning roadmap](../roadmaps/v1.7.0.md#41-ship-and-verify-the-starter-game) · [Play and edit Pickup Room](../guides/smsengine-workspace.md#play-and-edit-pickup-room)

## Scope and deliverables

Extend the original one-room Pickup Room sample from M39 and use the M40 build controls and diagnostics to verify it. Keep the existing score, coin counter, collision, priority, and pickup chime. Count the authored pickup placements at startup. The last collection shows **ROOM CLEAR** using shared tile patterns, stops movement, and lets the pickup effect finish. Restart clears the collection state.

The guide walks through copying the sample, relocating the spinning coin, saving, building and playing, and launching the same output in the standalone emulator. Generated ROMs stay local.

## Verification

- TestPickupRoomUsesAuthoredGameplay built cartridges from a clean copy, moved the spinning coin to column 14 in a test variant, and used scripted controller input to collect the seven pickups. It verified the final chime in emulator PCM, the score and coin counters, every tile of the **ROOM CLEAR** banner, stopped movement after winning, and the absence of the banner on reset. The existing cases verified blocked movement and priority compositing.
- The full test suite, vet, both command builds, and the sample's smsrom type check passed.
- Two untouched sample copies built through the CLI produced identical cartridges with SHA-256 4db02cd2181550a59e48ae5a8f84d38d85ab408d0c26049d19c903247e4b1845. This evidence is for the local M41 working tree based on cec3bd4, including its uncommitted sample changes.
- On the local Linux host, the workspace ran under isolated X11. Scripted mouse input opened Map, moved the spinning coin from (10, 13) to (10, 14), saved, and selected Build & Play. Scripted keyboard input reached the solid tree, confirmed it blocked movement, and then cleared the edited room. Framebuffer checks verified the player position and **ROOM CLEAR**. The test playback stream alone was routed to a temporary PipeWire sink. Its captured pickup PCM peaked at 983 on the signed 16-bit scale. The test did not use physical SMS hardware.
- The same edited cartridge cleared in the standalone emulator under X11 using scripted keyboard input. Its SHA-256 was 93baec8dee3ea99f8c1952d28e89a962743df57a3056649ea88654e6ae9224ee. Both command builds and all verification ROMs stayed outside the repository.
