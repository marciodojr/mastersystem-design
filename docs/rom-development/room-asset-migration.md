# Migrate combined room assets

Starting with v1.16.0 the kit rejects the `roomdata` asset type and removes `sms.RoomData`, `sms.RoomSpawn` and `sms.RoomFlags`. This change affects project source and exports. Existing compiled cartridges still contain their own reader.

## Update the project

1. In a copy of the project, keep the visual `tilemap` asset. Replace the combined entry in the manifest's `assets` array with the two entries below. Use unique names and paths. For [named rooms](14-kit-tooling-and-asset-contracts.md#named-rooms), include the same `room` ID on all three entries.
2. Before opening the project, [migrate its map layers, tile references and actor definitions](project-format-migration.md). Check the map's `environment` grid for collision and its `placements` list for a player spawn and pickups. In Map, use **Environment** and **Entities** to edit them. The editor builds the separate exports from this source data.
3. Update the Go source using the table below. Regenerate [asset declarations](../guides/smsengine-workspace.md#resolve-manifest-assets-in-your-editor) and rebuild. Test the starting cell, blocked movement, pickup collection and reset. [Pickup Room](../../romkit/examples/gopickuproom/cmd/main.go) demonstrates all four.

```json
[
  {"name":"Terrain","type":"environment","path":"build/assets/terrain.bin"},
  {"name":"Objects","type":"entities","path":"build/assets/objects.bin"}
]
```

## Update the Go source

A **cell** is a position on the map, calculated as `row * 32 + column`. An **entry** is an index into the placement list. Iterate entries from zero up to, but excluding, `sms.EntityCount(Objects)`.

| Former operation | Replacement |
|---|---|
| Declare a `sms.RoomData` handle | Use the generated `Terrain` and `Objects` constants of types `sms.Environment` and `sms.Entities`. |
| Read `sms.RoomSpawn(Room)` | Find the entry with `sms.EntityType(Objects, entry) == 1`. Its `sms.EntityPosition(Objects, entry)` is the starting cell. |
| Test the Solid bit in `sms.RoomFlags(Room, cell)` | Use `sms.EnvironmentFlags(Terrain, cell) & 1 != 0`. Keep the result of the flags call as a 16-bit value. |
| Test for a pickup at a cell | Find entries of type 2 and compare their positions with the cell. Track collected entries in game state. Bit 1 of the environment now means One-way. |
| Set a pickup's front flag | Set background priority on the relevant artwork and check sprite occlusion in play. |

## Projects that supply binary exports

If the only source is the former 770-byte export, read the first two bytes as the little-endian spawn cell and the next 768 bytes as row-major flags. For each cell, copy only bit 0 to its 16-bit environment word. Add a spawn placement at the decoded position and a pickup placement for each cell with bit 1 set. Review any old bit 2 artwork hints separately.

Write 768 little-endian words for the environment. Write a little-endian 16-bit placement count followed by four bytes per entry for entities. Each record contains a little-endian 16-bit cell, the type byte and the actor definition index (zero without an actor library). See the [Go ROM contract](20-go-rom-contract.md#sms-operations-and-assets). Renaming the combined binary cannot produce these layouts.
