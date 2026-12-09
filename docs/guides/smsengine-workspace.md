# Edit, build, and play in smsengine

Use the workspace to edit graphics and sound, build the cartridge, and play it in one window. Edit Go sources in your code editor. [Build the tools](../../CONTRIBUTING.md#build-and-test-shared-playback)

## Open a working copy of the pickup demo

From the kit checkout, copy the bundled original sample and editable projects into an ignored build directory.

```sh
mkdir -p romkit/build
demo=$(mktemp -d romkit/build/workspace-demo.XXXXXX)
cp romkit/examples/gopickup/* "$demo/"
cp romkit/examples/mode4/pickup-gem.json "$demo/tiles.json"
cp romkit/examples/psg/pickup-effects.json "$demo/sound.json"
romkit/build/bin/smsengine workspace "$demo/project.json"
```

To start a fresh project, run `smsengine workspace`, enter a directory in the **Project** tab, and choose **Create**. This adds a green-screen Go example and version 2 manifest. To publish assets in a new project, first add their names, types, and paths to `project.json`. [Manifest format](../../romkit/README.md#create-a-project)

## Edit and publish

1. On **Project**, choose **Load tiles** beside `tiles.json`. Edit the gem in the grid. Use **Save** to keep the editable project. Use **Publish pair** to write the tiles and palette to the selected manifest asset paths. Click the **Tiles** or **Palette** binding button in the toolbar to cycle through names of that type.
2. Return to **Project**, then choose **Load sound** beside `sound.json`. Select **Pickup** and edit a step. Use **Save** to keep the editable project. On the workspace toolbar, select **PSG: Chime** and choose **Publish effect**. The selected named effect is encoded into that manifest path.
3. Edit and save `main.go` in your code editor. For example, set `startColumn` to `13`. In the workspace, choose **Build & Play** and press **Z** to recolor the gem and trigger the edited chime.

The editors' **Export** controls still write snapshots. **Publish pair** and **Publish effect** write the build inputs named by the manifest. The workspace records editor bindings in `.smsengine-bindings.json`. If an effect already bound to a PSG asset has been renamed or you select a different effect, the workspace asks you to publish again before replacing the old export. Wait for publication to finish before invoking a separate build command.

## Build, restart, and recover

**Build** writes `build/game.sms` in the project and leaves the current play session in place. **Build & Play** boots the newly built ROM. **Restart** resets the image already loaded for playback. If a build fails, the workspace shows the error and keeps the last successful ROM and play session. Correct the source or asset error, then choose **Build & Play** again.

To play the same output in the standalone emulator, run:

```sh
romkit/build/bin/mastersystem "$demo/build/game.sms"
```
