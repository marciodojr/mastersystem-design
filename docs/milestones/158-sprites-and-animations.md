# 158. Keep the astronaut’s boots planted

[Roadmap](../roadmaps/v1.24.0.md#158-sprites-and-animations) · [Lesson 4](../guides/red-suns/04-sprites-and-animations.md) · [Maps prerequisite](157-maps.md) · [Sprite checkpoint](../../romkit/examples/redsuns/checkpoints/04-sprites-and-animations.json)

**Complete.** Starting from the three saved maps, the lesson builds eight poses and three loops from Crew. The [alignment diagram](../guides/red-suns/images/04-sprites-and-animations/crew.svg) shows how all four strides share the same contact cell. The checkpoint adds only `actorLibrary` to the parsed Maps project. The three rooms have no placed actors yet. [Entities](../roadmaps/v1.24.0.md#159-entities) will connect the artwork to the game rules.

## Editor walkthrough

Used SMS Engine at `4f39be95` with Go 1.27.4 on Linux, Xvfb, Mesa software rendering, `EGL_PLATFORM=x11` and a private library. Recorded the editor at 1160 × 820 and checked the reopened left walk at 848 × 620.

- Opened a copy of the Maps checkpoint with the starter’s `cmd/`. Created the poses in the listed group order. Checked Suit in game slot 1, transparent ink 0, black ink 1 and the cyan visor on both sides.
- With Snap off at 8× zoom, dragged each four-part stride 32 screen pixels left. In reading order each stride has offsets (−4,−8), (4,−8), (−4,0) and (4,0). The two alien poses, Ration and Cylinder each use one part at (0,0).
- Selected each pair in order with Shift. Played, paused and scrubbed Walk from tick 7 to 8. With the previous pose visible, Shift+Right moved frame two to (1,0). Reset restored (0,0). In Patrol, typing 16 after the existing 8 produced 816. Clearing the field with Backspace first changed both selected holds to 16.
- Saved the project, closed the editor and opened a copy of just `cmd/` and `smsengine.json` with an empty library. Rechecked all three pairs and their timing. In the copy, changing the second left stride to 12 ticks made a 20-tick walk. The original stayed at 16. Undo and Save restored the copy to the same project as the checkpoint.
- Compared every part’s pixels and location with the playable Cinder project. The prototype used different pattern numbers. The packaged game now shares Crew slots 17–36 with the course. The [regression test](../../romkit/examples/redsuns/game_test.go) also checks the Maps prerequisite, frame references, holds, origin alignment, scanline peaks and inspector warnings.

| Loop | Poses in order | Ticks | Patterns | Parts per frame | Peak per line |
|---|---|---:|---:|---:|---:|
| Walk | Stride A, Stride B | 8 + 8 | 8 | 4 | 2 |
| Patrol | Alien A, Alien B | 16 + 16 | 2 | 1 | 1 |
| Walk left | Stride left A, Stride left B | 8 + 8 | 8 | 4 | 2 |

All three loops use Origin with zero frame offsets and no warnings. With one alien and both supplies alongside the astronaut, the upper bound is seven parts in the scene and five on a line. The parked rocket belongs to the map.

## Recording review

Decoded the loops and checked the editor frames against the recorded actions, key labels and delays. The controller close-up uses the emulator with slower playback. Checked the lesson’s tile and timing tables against the saved data and rendered the Markdown to verify image and navigation links.

| Recording | Frames | Visible result |
|---|---:|---|
| [Crew](../guides/red-suns/images/04-sprites-and-animations/crew.gif) | 12 | Groups and the bottom plus create the four-part Stride A. |
| [Boots](../guides/red-suns/images/04-sprites-and-animations/boots.gif) | 12 | The selected parts move together and the lower-left offset reads (−4,0). |
| [Walk](../guides/red-suns/images/04-sprites-and-animations/walk.gif) | 18 | Shift selects two poses in order and Enter confirms the name. |
| [Preview](../guides/red-suns/images/04-sprites-and-animations/preview.gif) | 28 | Space plays and pauses. Dragging across tick 8 changes the stride. |
| [Drift](../guides/red-suns/images/04-sprites-and-animations/drift.gif) | 10 | Onion reveals a one-pixel shift and Reset realigns the helmet. |
| [Hold](../guides/red-suns/images/04-sprites-and-animations/hold.gif) | 18 | Backspace, 1, 6 and Enter give Patrol two 16-tick frames. |
| [Reopen](../guides/red-suns/images/04-sprites-and-animations/reopen.gif) | 16 | Each saved loop advances to its second pose. |
| [Inspect](../guides/red-suns/images/04-sprites-and-animations/inspect.gif) | 11 | Parts and the SMS inspector show both left strides. |
| [Turn](../guides/red-suns/images/04-sprites-and-animations/turn.gif) | 24 | The visor stays left at rest and moving down, then switches to the right. |

## Reproduce the checks

For the original single-planet captures below, use the original `cinder` directory at `01e7e2a9`. The [current project](../../romkit/examples/redsuns/complete-game/) contains all three planets. The [current turn recording](161-course-replay.md#play-before-lesson-1) starts after the wormhole. From the repository root, with the [ROM validation tools](../../.agents/skills/validate-rom/SKILL.md) available, build both projects in temporary directories.

```sh
work=$(mktemp -d)
examples=romkit/examples/redsuns
mkdir "$work/poses" "$work/cinder"
cp -R "$examples/starter/cmd" "$work/poses/"
cp "$examples/checkpoints/04-sprites-and-animations.json" "$work/poses/smsengine.json"
cp -R "$examples/cinder/cmd" "$examples/cinder/smsengine.json" "$work/cinder/"
go build -o "$work/cli" ./cmd/smsengine-cli
"$work/cli" rom build -o "$work/poses.sms" "$work/poses/smsengine.json"
"$work/cli" rom build -o "$work/cinder.sms" "$work/cinder/smsengine.json"
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/poses.sms" --out "$work/gx-lesson"
cmp "$work/gx-lesson/100.ppm" "$work/gx-lesson/200.ppm"
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/cinder.sms" --out "$work/gx-walk" \
  --route 'wait:100 1:1 left:16 wait:12 down:8 wait:8 right:16 wait:10' --capture 100 107 116 128 134 142 151 171
```

The checkpoint SHA-256 is `25afebc3b5e734eea016314419b25ae02eedb73578da4746619c2e08cb09b682`. Both cartridges are 32,768 bytes. Genesis Plus GX v1.7.4 20221128 ran in Master System II mode, NTSC, BIOS and overscan disabled. Both captures were silent.

- **Lesson project** — checksum `877c`, SHA-256 `be89199f8a38deecfbf36bd971ebe60483196677d1f6daec758cf6d6b9131f8e`. The recovered checkpoint, the shared copy and Build & Play produced identical cartridges. The starter displays the same color strips before and after reset at frames 100 and 200. Preview edits in Animations.
- **Cinder controls** — checksum `1dff`, SHA-256 `dd9446756c04c5f73b42e5c90f6fb8df4c76b87839d527b58f4bd91bd020bea9`. The separate game starts facing right at frame 100. Frames 107 and 116 show both left strides. The astronaut faces left at rest at 128, during the downward step at 134 and after it at 142. Frames 151 and 171 show the return to the right.

The following checks passed. Physical hardware and an unaided reader walkthrough remain untested.

```sh
go test -count=1 -v ./romkit/examples/redsuns ./romkit/examples -run '^(TestRedSuns|TestExampleAssetDeclarationsAreCurrent)'
go test -count=1 ./internal/romkit ./internal/romkit/actor ./internal/smsengine/gui/editor/project
go vet ./internal/romkit/rombuild
go test -count=1 ./romkit/examples/redsuns/maps
go test -tags smsrom ./romkit/examples/redsuns/...
env EGL_PLATFORM=x11 LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a -s '-screen 0 1280x960x24' go test -short ./...
```
