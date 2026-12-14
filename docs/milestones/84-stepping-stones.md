# 84. Reveal a path with Light

[Roadmap](../roadmaps/v1.14.0.md#84-reveal-a-path-with-light) · [Enter the ruins](83-forest-ruins.md) · [Player controls](../../romkit/examples/grimoires/README.md#cross-the-broken-floor)

![Genesis Plus GX frames showing the broken floor, four blue stepping stones, the far bank and a return visit](../images/grimoires-stones.png)

Cast on the star at (12, 16) or one step away in a cardinal direction. The game checks the traveler’s position when the cast starts. When Light blooms eight updates later, the game draws one new pattern four times and opens the same four cells on row 16, columns 14–17. The authored map stays unchanged. Re-entering redraws the stones from session state.

## Replay

Run the cartridge tests from the repository root.

```sh
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires(Village|DungeonBudget|RuinsLayout)$'
```

- The [game replay](../../internal/romkit/rombuild/grimoires_test.go) returns through the doorway before solving the puzzle. A cast at (10, 16) leaves the gap closed. A cast at (13, 16) opens it. Casting again keeps it open. On each stone, Up and Down leave the traveler in place. The replay crosses both ways, leaves, re-enters and crosses both ways again. The village inscription and forest trail still work.
- The [sound test](../../internal/romkit/rombuild/tracks_test.go) casts on the star and presses again during the 24-frame animation. Holding the second press past cooldown produces no extra cue. The PSG trace matches the continuing score with one Light cue.
- In Genesis Plus GX, the four path cells matched the open artwork after casts at (12, 16), (11, 16), (13, 16), (12, 15) and (12, 17). They matched the broken floor after casts at (11, 15), (13, 17) and (10, 16).
- The workspace on MARCIO-DIAS under Xvfb with `EGL_PLATFORM=x11` and Genesis Plus GX both showed the closed gap, open path, far bank and restored path on re-entry. After a Genesis Plus GX reset, replaying through the out-of-range cast produced a pixel-identical closed gap. Physical hardware remains untested.

## Cartridge budget

The [integrated build](../../internal/romkit/rombuild/room_transition_test.go) replaces the temporary one-cell probe. The puzzle adds 560 bytes of code and one 32-byte pattern. The ROM uses 14,446 bytes of code, 16,386 bytes of assets and a 16-byte header, leaving **1,920 bytes**. Static RAM uses 621 bytes, the stack budget is 92 bytes and 182 of 448 patterns are in use.

ROM SHA-256 `76dfdc60115f741789fd6cb9227040a05cbb2fe1fbb8cb4677d1c80564ca8b39`.
