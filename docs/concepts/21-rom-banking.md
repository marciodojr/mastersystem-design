# How a Master System game can use 1 MiB of ROM

This example follows the traveler from the village into the forest in our game, [*Grimoires of the Fallen Kingdom*](../games/grimoires/game-design.md). You can [play through the crossing](../../romkit/examples/grimoires/README.md#play-the-three-room-journey) in the current 32 KiB game. Here we imagine how the same crossing would work on a 1 MiB cartridge.

As the traveler enters the forest, the game needs the new room's tiles while the music engine keeps playing the village theme. Which bytes can the Z80 read at the same time?

The Z80 has 65,536 memory addresses. The [Master System memory map](04-zilog-za80a-and-cartridge.md) gives the cartridge three 16 KiB windows, called **slots**. RAM and its mirror occupy the rest. A **bank** is a 16 KiB piece of the ROM. A **mapper** on the cartridge chooses which bank appears in each slot.

## Follow one tile into the forest

A 1 MiB cartridge has 64 banks numbered 0 through 63. In the [proposed kit layout](../hardware-decisions/88-banked-rom.md), the game keeps its program and song in the first two banks. It changes the bank visible in slot 2 to load art.

| Step | Slot 0 | Slot 1 | Slot 2 | What the game does |
|---|---|---|---|---|
| Start | 0 | 1 | 2 | Run the game and play the song. |
| Enter the forest | 0 | 1 | 63 | Write 63 to memory address `$FFFF`. |
| Load a tile | 0 | 1 | 63 | Read 32 bytes starting at `$8120` and upload them to video memory. |
| Resume | 0 | 1 | 2 | Restore the previous bank. The uploaded tile stays in video memory. |

The tile starts at file offset `63 × $4000 + $0120 = $FC120`. The Z80 reads it at `$8000 + $0120 = $8120`. After restoring bank 2, the same CPU address reads file offset `$08120`. A saved address alone cannot identify that tile later. Keep its bank number and offset together.

The last byte of bank 63 appears at `$BFFF`. Incrementing the address reaches work RAM at `$C000`. To continue a transfer across banks, software must select another bank and restart at `$8000`. The proposed first builder keeps each record inside one bank to avoid splitting transfers.

## What changes for a player?

A larger cartridge can store more rooms, pictures and music. The console still has the same work RAM, [video memory](16-tiles-palettes.md) and time per frame. Loading a room still takes time. A mapper that can select only 32 banks could show the wrong forest even if the title screen works.

## Try the emulator tests

From the repository root run

```sh
go test -count=1 -v ./internal/cartridge ./internal/bus
```

Look for `TestSegaMapperSelectsBanksAndPreservesFixedKilobyte` and `TestMapperWritesOverlapMirroredRAM`. The first switches a synthetic four-bank image and checks reset. The second shows what happens to RAM when software selects banks. The loader tests also accept a 1 MiB image.

The emulator already reads banked images. The current Go kit builds 32 KiB cartridges. The [implementation plan](../implementation-plans/88-cartridge-layout.md) explains how to add larger outputs and how to check that a real console reaches the last bank.
