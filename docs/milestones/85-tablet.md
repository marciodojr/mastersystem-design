# 85. Bring the discovery home

[Roadmap](../roadmaps/v1.14.0.md#85-bring-the-discovery-home) · [Stepping stones](84-stepping-stones.md) · [Player controls](../../romkit/examples/grimoires/README.md#read-the-tablet)

The tablet ties the erased kingdom to the traveler’s childhood. Face north from (24, 10) and press **Z** to read it. Release and press again to close the inscription. The game restores the chamber tiles beneath the text. The stones stay open for the return trip.

![Genesis Plus GX showing the tablet, the keeper’s memory, the gate and the keeper’s explanation](../images/grimoires-tablet.png)

| Discovery order | Keeper’s response |
|---|---|
| Gate only | I ERASED VELIS TO HIDE YOU |
| Tablet only | I CARRIED YOU OUT OF VELIS, followed by CAST LIGHT AT THE EAST GATE |
| Both, in either order | I CARRIED YOU OUT OF VELIS, followed by I ERASED VELIS TO HIDE YOU |

The tablet reads **VELIS SENT ONE CHILD AWAY** on every visit. The gate still reveals **VELIS  THE FOURTH KINGDOM** if the player visits the tablet first. Restart clears both clues.

## Checks

Run the [controller replay](../../internal/romkit/rombuild/grimoires_test.go) and cartridge measurement from the repository root.

```sh
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires(Village|DungeonBudget)$'
```

The replay reads the gate first, reads the tablet twice, checks the room after each dismissal and returns to the keeper. After reset it checks the initial ceremony, visits the tablet first, follows the keeper’s hint to the gate and returns for the explanation.

Genesis Plus GX produced identical message rows for the tablet and final conversation in both orders. The SMS Engine workspace replay used the tablet-first route on MARCIO-DIAS under Xvfb with `EGL_PLATFORM=x11`. These were scripted checks. First-time player observations remain part of milestone 86. Physical hardware remains untested.

## Cartridge

The dialogue adds 586 bytes to the build with ruins ambience. Code uses 15,055 bytes, assets use 16,569 bytes and the header uses 16 bytes. **1,128 bytes remain** in the 32 KiB ROM. Static RAM uses 735 bytes, the stack budget is 92 bytes and 182 of 448 patterns are in use.

ROM SHA-256 `e50142af2c1d0f63085a1e21d387286877854e8139731234a4a18c9a93b2fd51`.
