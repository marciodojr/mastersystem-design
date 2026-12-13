# 83. Connect the forest and ruins

[Roadmap](../roadmaps/v1.14.0.md#83-connect-the-forest-and-ruins) · [Player controls](../../romkit/examples/grimoires/README.md#enter-the-ruins)

![Forest step, chamber landing, broken floor and return to the keeper in Genesis Plus GX](../images/grimoires-round-trip.png)

After clearing the roots, press Up at (28, 14) in the forest. The traveler arrives facing east at (0, 16) in the ruins. Release Up and press Left to return immediately, facing south. Holding the crossing direction keeps the traveler on the landing until release. The walls beside each opening and the gap beyond the star block movement.

## Replay

Run the cartridge checks from the repository root.

```sh
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires(Village|DungeonBudget)$'
```

The [controller replay](../../internal/romkit/rombuild/grimoires_test.go) compares the destination pixels, including the traveler and flames. It enters twice, casts Light at the broken floor and walks back to the keeper. The book, spell, inscription and open trail survive. Restart restores the roots. The [audio replay](../../internal/romkit/rombuild/tracks_test.go) compares PSG writes on every update against waiting at the forest step for the same duration. Two extra full map uploads distinguish the round trip from standing still.

The workspace and CLI produced the same 32 KiB ROM with SHA-256 `f57b8adfb7190e4dd3077f823cb3d259846e05b978f0c790918e51f75f563a79`. The workspace and Genesis Plus GX both reached the keeper again. All six crossings in Genesis Plus GX showed one blank frame each, matching the [third-room probe](81-playable-third-room.md). That probe was silent. The integrated game keeps the score running. Physical hardware remains untested.

## Cartridge budget

The crossing adds 898 bytes of code over [milestone 82](82-ruined-chamber.md). Code uses 13,886 bytes, assets use 16,354 and the header uses 16. **2,512 bytes remain** for the stepping stones and story. Static RAM uses 617 bytes, the stack budget is 92 bytes and the game uses 181 of 448 patterns. The separate test cartridge with an extra floor routine leaves 1,272 bytes.
