# 156. Draw and publish World, Crew and Terrain

[Roadmap](../roadmaps/v1.24.0.md#156-tiles) · [Lesson 2](../guides/red-suns/02-tiles.md) · [Drawing grids](../guides/red-suns/02-tile-grids.md) · [Lesson 1 checks](155-palettes.md)

**Complete.** The lesson adds 272 World tiles, 20 Crew tiles and 128 Terrain tiles to the [palette checkpoint](../../romkit/examples/redsuns/checkpoints/01-palettes.json). Its [saved project](../../romkit/examples/redsuns/checkpoints/02-tiles.json) keeps the sample strip, the three new sheets and the allocated Crew patterns. The starter program still displays the color strips. The next lesson connects the rooms and travel scenes.

## Artwork and editor checks

Used Linux, Go 1.27.4, Xvfb, Mesa software rendering, `EGL_PLATFORM=x11` and 1160 × 820 SMS Engine workspaces. Started with two separate copies of the Lesson 1 checkpoint and its private library. No new external art or installed library entries were used.

- Created and resized World and Crew in Tiles. The new sets inherited Dusk and Suit. In World, filled (2,0) with ink 1 and changed pixel (1,3) to 3. The saved 64 indices matched Cinder. Assigned all 20 Crew cells to slot 1 and checked the confirmation and counts.
- Used Cinder’s existing 176 World cells and 20 Crew cells in display order, preserving both walk directions. Authored the other 96 World cells for Shoal, Shard, the opening, transitions and return. Built the complete sheets from indexed data. The ash and wave recordings show individual tiles painted in the editor.
- Reconstructed all 420 drawings from the Markdown grids. Checked the 122 group rectangles, both whole-pose mirrors and the [World and Crew illustration](../guides/red-suns/images/02-tiles/sheets.svg). Each position belongs to exactly one group.
- Transferred the 128 Terrain cells from the Maps checkpoint into sheet storage in the Tiles checkpoint. The 37 allocated positions for Ink samples and Crew stayed in place. Matched the [Terrain illustration](../guides/red-suns/images/02-tiles/terrain.svg) to the 8,192 pixel centers in the saved artwork using each tile’s slot.
- On copies of Terrain, drew the first wave with **Enter** and Pencil, switched the eight Lagoon cells from Dusk to Suit and created the 4 × 2 group at (0,2). Checked the saved pixels, assignment and rectangle. The finished sheet has 106 cells in Dusk and 22 in Suit.
- In a copy without the Rocket group, selected columns 0–2 and rows 6–8, named the rectangle and saved. In a separate checkpoint copy, created a map and stamped Rocket. The nine cells at columns 7–9 and rows 5–7 matched the reconstruction from the grids.
- Marked Stride A as **Pose only** and reopened the saved sheet. The Map brush offered Rocket. **Sprites → Groups** offered Stride A. Creating a sprite produced four parts using slots 17, 18, 22 and 23. The project pattern plan added Crew at positions 17–36 after the original 17 slots. All eight groups resolved with the actor library’s group placement check.

## Library round trip

Published Crew, World and Terrain separately. Saved the imports to a second project, closed it and reopened it. The editor published World and Terrain directly from sheet storage. Compared the publication layouts, imported sheets and original project by resolving each tile in its displayed orientation. The 420 grids, two artwork palettes, per-cell slots, group names, rectangles and pose flags matched. Changing the imported rocket’s nose from ink B to 1 left both publications unchanged. Undo and Save restored the original import manifest byte for byte. Repeated the independence check after importing Terrain by changing one pixel on the first wave. The original and the publication retained ink 3. Undo and Save restored the imported project byte for byte.

| Set | Dimensions | Groups | Patterns in publication | Cells using a flip |
|---|---:|---:|---:|---:|
| Crew | 5 × 4 | 8 | 10 | 8 |
| World | 8 × 34 | 53 | 200 | 3 |
| Terrain | 16 × 8 | 61 | 106 | 16 |

**Imported sprite limitation.** The compact import of Crew and World had 227 project slots. The same project with Terrain imported next had 333 slots, so the recovery exercise precedes the Terrain import. Six Crew groups resolved directly. The left-facing poses needed exact pixels in the sprite bank. Reproduced the missing pattern warning for Stride left A. Copied the displayed Crew pixels to a fresh 5 × 4 sheet and allocated it as described in [the recovery exercise](../guides/red-suns/02-tiles.md#if-a-copied-left-facing-pose-cannot-stamp). The resulting 247-slot project resolved all eight groups, and the same Stride left A thumbnail made a four-part left-facing astronaut. Use the original checkpoint for the next lesson.

## Recording review

Checked decoded frames against the recorded clicks, held keys, drags and releases. Each loop is 1160 × 864, with a separate label strip and a held result. Each starts at the corresponding step, after any setup or zoom described in the lesson.

| Recording | Frames | Observed result |
|---|---:|---|
| [Colors](../guides/red-suns/images/02-tiles/colors.gif) | 17 | The World dropdowns select Dusk and Suit. Sprite shows a checkerboard, then Background restores black. |
| [Draw](../guides/red-suns/images/02-tiles/draw.gif) | 17 | Shift+M, Enter, Esc and B prepare a single Pencil click. Ctrl+S saves the fleck. |
| [Slots](../guides/red-suns/images/02-tiles/slots.gif) | 17 | The drag covers 5 × 4, Apply assigns Suit, then the selection clears. |
| [Rocket](../guides/red-suns/images/02-tiles/rocket.gif) | 21 | The selection covers nine tiles. Each letter, Enter and Save appears in sequence. |
| [Pose](../guides/red-suns/images/02-tiles/pose.gif) | 12 | The Stride A action changes to Show in Map after Pose only. |
| [Publish](../guides/red-suns/images/02-tiles/publish.gif) | 18 | Review and Confirm are distinct clicks. Browse lists Crew. |
| [Import](../guides/red-suns/images/02-tiles/copy.gif) | 12 | The second project gains a Crew card and saves it. |
| [Reopen](../guides/red-suns/images/02-tiles/reopen.gif) | 13 | Groups and Zoom to reveal the restored left-facing pose. |
| [Wave](../guides/red-suns/images/02-tiles/wave.gif) | 31 | Ink 3 fills (0,2). Four Pencil strokes in inks 4 and 5 complete the crest. |
| [Lagoon colors](../guides/red-suns/images/02-tiles/lagoon-colors.gif) | 17 | Select tiles covers 4 × 2. Apply switches the eight tiles to Suit. |
| [Lagoon group](../guides/red-suns/images/02-tiles/terrain-group.gif) | 21 | Create group, Lagoon, Enter and Save produce a single stamp. |
| [Publish Terrain](../guides/red-suns/images/02-tiles/terrain-publish.gif) | 15 | Review and confirmation add the third library card. |
| [Import Terrain](../guides/red-suns/images/02-tiles/terrain-import.gif) | 12 | Browse, Terrain and Import set and open in Editor add a local copy. |

## Reproduce the checkpoint

Built from `d2f1586f` with the revised [manifest](../../romkit/examples/redsuns/checkpoints/02-tiles.json), SHA-256 `7bedb3b179fd7906df3a39326fcac511ca1d3305f0914e6fbd68eec39f3cf0e1`. Run from the checkout root.

```sh
work=$(mktemp -d)
for copy in first second; do
  mkdir "$work/$copy"
  cp -R romkit/examples/redsuns/starter/cmd "$work/$copy/"
  cp romkit/examples/redsuns/checkpoints/02-tiles.json "$work/$copy/smsengine.json"
  go run ./cmd/smsengine-cli rom build -o "$work/$copy.sms" "$work/$copy/smsengine.json"
done
cmp "$work/first.sms" "$work/second.sms"
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/first.sms" --out "$work/replay"
cmp "$work/replay/100.ppm" "$work/replay/200.ppm"
```

Both clean builds matched **Build & Play**. The 32,768-byte image had checksum `94bc` and SHA-256 `c3114888f9e1213e92258ab4a2f61ea611e8fa0ba029cdbbcecbd3bb7764485d`. The linker reported 1,146 bytes of code, 898 bytes of assets and 30,708 bytes free. The room artwork stays in the project until placed.

SMS Engine standalone playback displayed the three sample strips. The emulator pixel check matched the game palettes. Genesis Plus GX v1.7.4 20221128, Master System II, NTSC, BIOS and overscan disabled, produced identical frames before and after reset and the same image as Lesson 1. Captured PCM was silent. Physical hardware and an unaided reader walkthrough remain untested.
