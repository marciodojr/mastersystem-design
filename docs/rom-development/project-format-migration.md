# Migrate project assets for v1.16.0

Work on a copy. Keep a ROM built with the previous release for comparison. The project manifest is still version 3. Files that relied on automatic conversion need edits before they can open or build. If you have a version 2 manifest, also follow the [palette migration](14-kit-tooling-and-asset-contracts.md#convert-a-version-2-project).

## Tile catalogs and map cells

Keep the patterns in their original order. Add a `catalog` field beside the pattern array inside `tiles`. For a standalone tile file, put it beside the pattern array at the top level. This example describes two patterns.

```json
{
  "sets": [{"id": 1, "name": "Default Tile Set"}],
  "slots": [{"id": 1, "set": 1}, {"id": 2, "set": 1}],
  "nextTileId": 3
}
```

Assign each pattern its own positive ID, even when two patterns look identical. Set `nextTileId` above the largest ID. Preserve existing catalogs and IDs.

For every room, replace each slot-based cell in `tilemap` and each non-null cell in `scenery` with an object. Look up the old zero-based pattern number in `catalog.slots` and use that entry's `id`. With the catalog above, `0` becomes `{"tileId":1}` and `{"tile":1,"priority":true}` becomes `{"tileId":2,"priority":true}`. Preserve transforms, palette selection and priority. Keep sprite part indices and Go pattern numbers unchanged.

## Separate map layers

Apply these steps to the primary map and each additional room. Keep row and column coordinates zero-based.

- Move a true `solid` from the visual or environment cell into bit 0 of `environment[row][column].properties`. Combine it with existing flags using OR. Remove the old field even when false.
- Move an environment cell's `tile` overlay to the corresponding `scenery` cell and give it a stable tile ID. If both layers contain artwork there, choose the intended overlay before removing the old field.
- Move each `object` from artwork or the old `entities` grid into `placements`. Remove the grid and both `object` and `pickupFront` fields. Check occlusion using background priority. Keep the separate `entities` **asset binding**.
- For combined binary assets, follow the [room export migration](room-asset-migration.md).

## Actor definitions

Each placement needs a unique placement ID and a `definition` matching an entry in `actorLibrary.entities`. Use a player definition for a spawn and a pickup definition for a collectible. If the project has no definitions, author them in a separate starter project and copy the relevant library entries, including any referenced graphics, into the project copy. Verify sprite pattern numbers against the destination tiles. An `actorlib` export requires an explicit library.

For example, the [Grimoires manifest](../../romkit/examples/grimoires/smsengine.json) uses the player definition `traveler` at the village entrance.

```json
{"id":"arrival","type":"spawn","row":20,"column":15,"definition":"traveler"}
```

## Sound libraries

Move the old top-level `steps` array into one named effect inside a version 2 library. Keep every step and update in order. Use the library as the contents of the project's `sound` field or as the standalone library file. Set the project's `effects` bindings to the corresponding effect names.

```json
{
  "version": 2,
  "effects": [
    {"name":"Chime","steps":[{"frames":30,"updates":[{"channel":0,"value":254,"attenuation":4}]}]}
  ]
}
```

The runtime calls `sms.StartEffect` and `sms.StepEffect` still play individual effects. No change to those calls is needed.

## Verify the copy

Run `smsengine-cli rom build -o migrated.sms smsengine.json` in the project folder. Compare the ROM with the original. Open the copy with `smsengine project open .`, check artwork, collision and entity positions in each room, then preview the effects in Sound. Save, reopen and rebuild. If you renamed or reordered asset bindings, [regenerate the Go declarations](../guides/smsengine-workspace.md#resolve-manifest-assets-in-your-editor).
