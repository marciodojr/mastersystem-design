# Milestone 76 — Build distinct rooms from one project

[Roadmap](../roadmaps/v1.13.0.md#76-build-distinct-rooms-from-one-project) · [Room format](../rom-development/14-kit-tooling-and-asset-contracts.md#named-rooms) · [Previous experiment](75-second-room.md)

A version 3 workspace can now bind each room’s background, environment and placements by ID. The game still decides which exit leads where. The bundled Grimoires game still plays in the village. Map selection and editing for additional rooms belong to milestone 77.

## Reproduce the checks

From the repository root with Go 1.24 or later, run the following.

```sh
go test -count=1 -v ./internal/romkit/rombuild -run '^Test(GrimoiresRoomTransition|RoomExports|RoomBindings|SharedRoomPatterns)$'
```

- The [room fixture](../../internal/romkit/rombuild/room_transition_test.go) binds the village and a small forest using shared graphics. The [test cartridge](../../internal/romkit/rombuild/testdata/transition/main.go) crosses both ways, stops at a tree, restores the original village frame and crosses again.
- The [export tests](../../internal/romkit/rombuild/rooms_test.go) build two clean project copies. The cartridges and exported assets match byte for byte. Clearing the tree’s Solid property at column 3, row 16 changes only the forest environment export and ROM. An invalid tile and a link overflow both leave the previous files intact.
- Duplicate IDs, unknown or incomplete bindings, a misplaced spawn, invalid tile references and excess asset data fail validation. Both rooms reuse one scenery composite. A distinct composite takes the next slot. Authored cells cannot refer to a generated slot, and a second composite that would exceed 448 patterns fails with the forest ID.
- Two fresh copies of all ten examples from the v1.12.0 tag were built with the release CLI and the new CLI on linux/amd64. The corresponding ROMs and asset directories were byte-identical.

## Cartridge budget

The full village program plus the second room data leaves 10,166 bytes free. The two grids and palette marker cost 3,073 bytes as measured in milestone 75. A two-byte count and one four-byte spawn add six bytes. This measurement excludes future forest gameplay code. The crossing replay uses a separate, smaller controller program.
