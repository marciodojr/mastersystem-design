# 172 · Read the next wave

[Roadmap](../roadmaps/v1.27.0.md#172-read-the-next-wave) · [Dependency 171](171-choose-a-tower.md) · [Lesson 3](../guides/tidewatch/03-enemies.md) · [Finished checkpoint](../../romkit/examples/tidewatch/checkpoints/03-enemies.json)

**Complete locally.** The reader replaces the Skitter's walk, spots a bad assignment and compares two defenses against each of twelve enemies. Scouting starts on an empty pier. Leaving the preview restores the six-coin shop. Chisel, Ward, Salt Tip and Net are loans until the next lessons introduce purchases.

## Desktop and recovery

On Linux with Xvfb and X11 EGL, recovered Lesson 2, made Dart A and B from the two groups, built the Patter loop and assigned it to Skitter. Saved, closed and reopened the project. Assigning just Dart A produced **CHECK WALK** in **Build & Play**. Restoring Patter brought back the shop. The [walk reader](../../romkit/examples/tidewatch/starter/cmd/walk.go) takes the graphic from the single spawn at (1,14), one cell before the first Solid plank. Each frame has one part and its own duration. The [rendered frame test](../../internal/romkit/rombuild/tidewatch_scout_test.go) checks the two poses after changing the holds to three and eleven ticks, then checks the warning for a still sprite.

The [six recordings, two game frames and roster](../guides/tidewatch/images/03-enemies/) show the edited poses, assignment, repair and Broodpod encounter. The roster uses the checkpoint's Crew palette and preview tiles. Checked recovery at 1160 × 820 and 848 × 620. Opening **Practice 03** restored Patter and the saved manifest matched the checkpoint. [Course isolation](../../internal/smsengine/gui/editor/desktop_course_test.go) exercises all three recovery entries on fresh profiles and profiles with Red Suns bookmarks. The site built and checked 17 pages. Five site tests passed. Both extracted projects built, reproducing the starter below and the previous Red Suns hash.

## Replays

Built each 32 KiB cartridge twice from separate copies with the changes to 8ab098ce. The desktop build of the repaired walk matched Lesson 3. Use the [checkout commands](../../romkit/examples/tidewatch/README.md#check-from-a-checkout) and copy the desired checkpoint over the disposable project's manifest before building.

| Project | Kit checksum | SHA-256 |
|---|---|---|
| Starter | ad80 | `5ac1342d494a33731f5f26058450c90079e493e23b88ddc3a4e5143228dafb73` |
| Lesson 1 | ab84 | `69ff53ee18cd7eb37cc67cae1ce8dfa388df30a67261c64c85a22e382187326c` |
| Lesson 2 | adea | `22179615209c0235649d4f4da475635cfe4cb0515772ff9e1e92e41bdda734a8` |
| Lesson 3 | 96da | `6daeea8ffb8a9402859f3a816ec41ae04eef0e710372e308b485f4dcca32b271` |
| Lesson 3 with just Dart A | 96d7 | `03641513689a9406c884566b9ac592e36fc88995c2e364261e3215d77a63cc6c` |

Used the [Genesis Plus GX settings and SMS Engine comparison from 168](168-lantern-pier.md#replays). For Lesson 3 start from reset with 100 idle frames. Hold each key for eight frames and release for 12. L and R mean Left and Right. Repeat each run with an extra X (Button 2) to switch to the plain Bolt. Finish both with `wait:40 1:8 wait:806`. Every loan kept both hearts. The plain Bolt stands at the bend except against Skitter and Burrower, where it stands on the straight.

| Enemy | Keys | Defense on loan | Coins | Plain Bolt coins | Plain Bolt hearts |
|---|---|---|---:|---:|---:|
| Skitter | L | Bend Bolt | 7 | 6 | 1 |
| Barnacle | LR | Mortar | 8 | 7 | 1 |
| Shellback | LRR | Bolt with Chisel | 5 | 3 | 0 |
| Broodpod | LRRR | Coil | 9 | 8 | 1 |
| Ray | LRRRR | Flare | 5 | 3 | 0 |
| Inkling | LRRRRR | Flare | 5 | 3 | 0 |
| Mender | LRRRRRR | Bolt with Salt Tip | 5 | 3 | 0 |
| Courier | LLLLLL | Frost and Drum | 4 | 3 | 1 |
| Jammer | LLLLL | Bolt and Drum with Ward | 5 | 4 | 1 |
| Burrower | LLLL | Bend Bolt | 5 | 3 | 0 |
| Leech | LLL | Frost with Net | 5 | 3 | 1 |
| Conductor | LL | Frost | 5 | 3 | 0 |

After the plain Bolt lost to Conductor, appended `1:8 wait:16 up:8 wait:16 right:8 wait:12 1:8 wait:12 1:8 wait:12 1:8 wait:800`. The ordinary bend Bolt then won with four coins and two hearts. This catches a shield surviving the transition back to the ordinary shop.

Let F be 140 plus 20 frames per key including the optional X. Compared frame 100, F−6 and F plus 42, 50, 88, 200, 238, 266, 278, 300, 320, 342, 365, 400, 482, 640 and 800. Checked F plus 840, 870, 1200 and 1520 for the extended run. All 412 GX samples matched SMS Engine one frame later after rounding RGB565 to SMS levels. Checked the settled coin and heart counters in both.

All 65 starter samples from 168 also matched. On Lessons 1 and 2 replayed `wait:100 right:8 wait:12 1:8 wait:12 1:8 wait:12 1:8 wait:800` and compared frames 100, 140, 300, 510 and 900. The still Dart A replay used `wait:100 1:8 wait:100` and matched at 100 and 180. No physical console, native Windows or macOS run or independent reader session.

## Split, timing and cartridge space

The [enemy rules](../../romkit/examples/tidewatch/starter/cmd/enemies.go) reserve one of five slots for the split. The pod pays once. Its two hatchlings occupy slots zero and four at the same distance, alongside three fry. The first plain Bolt hits slot zero. A separate test delayed the next shot by setting cooldown to 240 after the real split. Both hatchlings arrived together, taking two hearts and leaving four coins and three fry. The emulator comparisons above used only controller input.

The starter uses 15,821 bytes of code and 13,199 of assets. **3,732 bytes remain before the header.** Check space before expanding the shop in 173. Static RAM is 2,420 bytes, checked stack 76 bytes and uploaded patterns 338 of 448. Sprite patterns span 40–76. With one ready vertical blank per update, Mortar against five Barnacles took up to 46,678 of 59,736 T-states. The latest video write reached 11,139 of 15,960 blanking T-states during the split. Peak video traffic was 29 data bytes per update. The [storm test](../../internal/romkit/rombuild/tidewatch_test.go) still shows all eight parts on one row and the same 11 hits with effects on and off.

```sh
go test -count=1 -v ./internal/romkit/rombuild ./romkit/examples/tidewatch -run '^Test(Tidewatch|PierCheckpoint|MaintainedWorkspacesBuildFromCopy|ExampleAssetDeclarationsAreCurrent)'
go test -count=1 ./internal/romkit
go vet ./internal/romkit/rombuild ./romkit/examples/tidewatch ./internal/smsengine/gui/editor/...
go run ./internal/uigen -all -check
env EGL_PLATFORM=x11 xvfb-run -a -s '-screen 0 1280x960x24' go test -count=1 ./internal/smsengine/... ./cmd/smsengine ./cmd/smsengine-cli
go build -o romkit/build/bin/ ./cmd/smsengine-cli ./cmd/smsengine
romkit/build/site-env/bin/python docs/site/build.py
romkit/build/site-env/bin/python docs/site/check.py
romkit/build/site-env/bin/python -m unittest discover -s docs/site
```
