# 170 · Draw the pier and change the route

[Roadmap](../roadmaps/v1.27.0.md#170-draw-a-route-and-defend-it) · [Dependency 169](169-two-courses.md) · [Lesson 1](../guides/tidewatch/01-pier.md) · [Finished checkpoint](../../romkit/examples/tidewatch/checkpoints/01-pier.json)

**Complete locally.** The game now reads the path saved in Map. The old [prototype measurements](168-lantern-pier.md) describe the cartridge at 2489e912. This page records the lesson version.

## From the editor to a moving Skitter

Map's Environment brush paints **Solid**. The [cartridge](../../romkit/examples/tidewatch/starter/cmd/route.go) interprets a marked cell as a plank, expands the path once with the display blank and uses the same positions for movement, range and shots. Walkers start at (2,14). They move right or up to (25,8). Each step needs one forward neighbor. A dead end suggests a cell to paint. A fork suggests a cell to erase. The arrow and X/Y readout appear in the game. The program leaves the saved map untouched. The pad positions and door stay fixed for this exercise.

Under Linux Xvfb with EGL on X11, opened a disposable copy of the starter in the desktop, changed Coast ink 3 to $35, drew the corner arrow, flower and window on Pier details, then saved. Erasing (25,14) produced **PAINT CELL X25 Y14**. Painted (24,13), saved, closed, reopened and rebuilt. The saved project differs in one palette entry, 13 pixels across three tiles and two Environment cells. The checkpoint comes from that save.

The [six recordings](../guides/tidewatch/images/01-pier/) cover palette selection, zoom and drawing, the gap, the alternate repair and the reopened project through launch. Checked the pointer, button labels, holds, final images and release states against the actions. The two native game captures show the changed turn and result. The [course test](../../romkit/examples/tidewatch/course_test.go) loads the bundled checkpoint, exercises publication, import and independent copies with the private library, and checks that setup and recovery reject existing destinations.

## Verification

Ran the following checks on the local changes to bc8f21b1. The website builder rendered 15 pages. Both media and archive checks and all five download tests passed. The extracted preview reproduced the starter cartridge. The Red Suns ZIP still reproduced its previous hash.

```sh
go test -count=1 -v ./romkit/examples/tidewatch ./internal/romkit/rombuild -run '^Test(PierCheckpoint|Tidewatch|MaintainedWorkspacesBuildFromCopy|ExampleAssetDeclarationsAreCurrent)'
env EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor -run '^Test(Course|Welcome)'
go test -count=1 ./internal/romkit
go vet ./internal/romkit/rombuild ./romkit/examples/tidewatch
```

Each image below was built twice, compared byte for byte and checked as a fixed 32 KiB cartridge. Replayed with the [same core, options and input timing as 168](168-lantern-pier.md#replays). To build a checkpoint, copy the starter and replace its `smsengine.json` with `checkpoints/01-pier.json`. To reproduce the gap, additionally erase (24,13).

| Map | Kit checksum | SHA-256 |
|---|---|---|
| Starter | b81d | `20f61c5c011a4ad76af3642012fb830cc224cab756cdb9e03953c31c397dce8d` |
| Gap | b620 | `4aed15b58adf76a7488ff569892255ac8f734541e9d710241ef391079e53ea64` |
| Lesson 1 | b621 | `aeffd3225a11ca1400d5e21aceff5da022db4598bfba7d00a921d827d393f96a` |

- Repeated all five starter routes. All 65 selected Genesis Plus GX frames matched SMS Engine one frame later at SMS color precision. The [machine tests](../../internal/romkit/rombuild/tidewatch_test.go) also cover a fork, the two repair coordinates and a win after a loss on the moved route.
- In both emulators the gap stopped the game at frame 100. On the checkpoint, **Right, Right, 1** let the front Skitter climb at X=192 before the original turn at X=200. **Right, 1, 1, 1** won with four coins and two hearts. Checked GX frames 100 and 900 at the same numbers, plus 506, 510, 512, 514 and 525 against the next SMS Engine frame on all three runs. Desktop **Build & Play** after reopening matched the checkpoint hash.
- The starter uses 7,258 bytes of code and 11,909 bytes of assets, leaving 13,585 fixed bytes. It uses 1,376 bytes of static RAM, a 76-byte checked stack budget and 299 patterns. Peak storm work reached 31,780 T-states. The last video write was at 10,986 with up to 24 video data bytes per update. The eight-part row and both 11-hit traces still pass. These are emulator and instrumented CPU results.
