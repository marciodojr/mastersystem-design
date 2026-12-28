# 155. Make and share Dusk and Suit

[Roadmap](../roadmaps/v1.24.0.md#155-palettes) · [Lesson 1](../guides/red-suns/01-palettes.md) · [Practice project and Cinder](154-cinder.md)

**Complete.** Starting from milestone 154, both editor-created palettes matched Cinder after reopening. Both survived a trip through a private library. Changing the imported Dusk left its source and the library copies intact. The [saved checkpoint](../../romkit/examples/redsuns/checkpoints/01-palettes.json) and the workspace produced identical cartridges.

## Workspace replay

Used Linux, Go 1.27.4, Xvfb, Mesa software rendering, `EGL_PLATFORM=x11` and a 1160 × 820 SMS Engine workspace. Opened two clean starter copies and Cinder with the same empty `--library-dir`. The installed catalog stayed untouched.

1. Checked the Tile and Sprite previews in Cinder. The prototype preview switched from a black tile to **Stride A** and **Stride B**. The [current preview](161-course-replay.md#play-before-lesson-1) starts with a helmet tile in the full game. The starter has no saved sprites. Its [program](../../romkit/examples/redsuns/starter/cmd/main.go) draws the color samples at runtime.
2. Created both blank cards in **practice** and clicked the master colors for each nonblack ink. Confirmed the two slot comparisons and saved. Reopened the project and checked the strips. Starting a second assignment of Dusk to slot 1 showed a warning that the slots would share a palette. **Cancel** kept Suit in slot 1.
3. Published both cards, then submitted the unchanged Dusk colors under another name. **Browse** still listed only Dusk and Suit. Neither publication changed.
4. Copied each publication to **imports**. The first copy left the sample slots assigned. After explicitly assigning both copies and saving, the practice and import manifests were identical. Changed Dusk A in **imports** from red to cyan, saved, reopened and ran **Build & Play**. Only the upper strip changed. Both library entries and their color files retained their original hashes. Dusk A in **practice** was still red.
5. Changed Suit 5 to yellow in **imports**. The sixth position of the first short row turned yellow. Restoring both inks and saving made the manifests identical again.

Compared all 32 RGB triples and master grid positions in the [table](../guides/red-suns/01-palettes.md#fill-in-both-palettes) with the [chart](../guides/red-suns/images/01-palettes/strips.svg), the Cinder and practice manifests, both publications and both exported palette files. All matched. The starter keeps its sample artwork palettes, so its two new game palette IDs differed from the prototype’s.

The [planet examples](../guides/red-suns/01-palettes.md#how-two-palettes-color-three-planets) use the same two game slots across all three checkpoints. Checked the Terrain pixels against the color table. Lava uses Dusk 8–D, Ochre uses Dusk C and Ice lip NW includes Dusk E and 7. Lagoon uses Suit 3–5 and Palms includes Suit B–D.

## Recording review

Reviewed the decoded frames against the numbered steps and the recorded mouse and keyboard events. All six GIFs loop at 1160 × 864 with a separate control strip. The pointer ring marks a mouse press. The yellow labels clear on release. The final state stays visible before the loop repeats.

| Clip | Frames | Starting state and visible result |
|---|---:|---|
| [Preview](../guides/red-suns/images/01-palettes/preview.gif) | 10 | Cinder, Editor. Selecting Suit and switching to Sprite reveals both poses. |
| [Create](../guides/red-suns/images/01-palettes/create.gif) | 17 | Clean practice. Shift+D, U, S, K and Enter create Dusk. Selecting ink A and the red master square changes one swatch. |
| [Assign](../guides/red-suns/images/01-palettes/assign.gif) | 19 | Two unassigned cards. Both Before and After comparisons precede confirmation. Ctrl+S saves slots 0 and 1. |
| [Publish](../guides/red-suns/images/01-palettes/publish.gif) | 17 | Empty library. Confirming the publication name with Enter makes Dusk available in Browse. |
| [Copy](../guides/red-suns/images/01-palettes/copy.gif) | 11 | Clean imports project. Copy to project and Enter create an unassigned Dusk. |
| [Change](../guides/red-suns/images/01-palettes/change.gif) | 14 | Imports with both slots assigned. Ctrl+S saves cyan locally. Browse shows the red original above it. |

## Checkpoint replay

Used the starter source from `0e5ff87f` and the new checkpoint with SHA-256 `3dc8cad50f6449260a01ff4deb9521be21feaf6a0e69f756579b136da4c5ad48`. Run from the checkout root.

```sh
work=$(mktemp -d)
for copy in first second; do
  mkdir "$work/$copy"
  cp -R romkit/examples/redsuns/starter/cmd "$work/$copy/"
  cp romkit/examples/redsuns/checkpoints/01-palettes.json "$work/$copy/smsengine.json"
  go run ./cmd/smsengine-cli rom build -o "$work/$copy.sms" "$work/$copy/smsengine.json"
done
cmp "$work/first.sms" "$work/second.sms"
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/first.sms" --out "$work/replay"
cmp "$work/replay/100.ppm" "$work/replay/200.ppm"
```

Both 32,768-byte builds matched **Build & Play** from the manually edited project and the recovered folder. The header passed with checksum `8e8d` and image SHA-256 `ab386bb9d7763c86938978ba429fbb839110da2662d13197b8f2e08cae1bd620`.

SMS Engine standalone playback and Genesis Plus GX v1.7.4 20221128 showed the same long strip above two short rows. The independent run used Master System II, NTSC, BIOS and overscan disabled. Frame 100 matched frame 200 after reset. Checked each 8 × 8 square against the expected RGB565 output. Ink 0 and the solid black ink 1 both blend into the black background on the sprite row. The audio capture was silent.

These are scripted editor and emulator checks. Physical hardware and an unaided first-time walkthrough remain untested. [Lesson 2](../roadmaps/v1.24.0.md#156-tiles) picks up with both game slots assigned.
