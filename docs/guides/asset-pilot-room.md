# Build the asset pilot review room

1. Follow the [M26 pilot brief](../milestones/26-asset-library-pilot.md#timed-manual-run) to draw and export five tiles in the required order and to author and export four named cues. Use the exported paths printed by the editors.
2. From the repository root, replace both snapshot paths below. Copy the ROM source and those exports into a staging directory.

   ```sh
   tiles=romkit/build/m26/tiles-REPLACE
   sounds=romkit/build/m26/effects-REPLACE
   room=$(mktemp -d romkit/build/asset-pilot.XXXXXX)
   cp romkit/examples/goassetpilot/main.go romkit/examples/goassetpilot/project.json "$room/"
   cp "$tiles/tiles.bin" "$tiles/palette.bin" "$room/"
   cp "$sounds/"*.psg "$room/"
   ```

3. Build and run the staged project.

   ```sh
   ./scripts/go-desktop run ./cmd/smsengine build -o "$room/review.sms" "$room/project.json"
   ./scripts/go-desktop run ./cmd/smsengine play "$room/review.sms"
   ```

4. Inspect the floor and wall joins and check that you can spot the pickup. Press **Up**, **Right**, **Down**, and **Left** to hear Pickup, Confirm, Error, and Damage. Hold and release a direction to check one-shot behavior.

   ![The pilot review room with its floor, walls, and pickup assembled from the manual exports](../images/asset-pilot-room.png)
