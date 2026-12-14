# 101. Reuse flipped and rotated patterns

[Roadmap](../roadmaps/v1.17.0.md#101-reuse-flipped-and-rotated-patterns) · [Reference sheet](99-pillar-fragment.md#independent-reference-sheet) · [Converter](100-artwork-conversion.md)

The 12-cell reference sheet uses **128 bytes instead of 320** for patterns. All 768 indices matched both the reconstructed artwork and the decoded Mode 4 export. The approved pillar fragment contains no equivalent tiles. It costs the same with optimization enabled.

| Input | Cells | Exact patterns | Editable | Generated | Stored slots | Pattern bytes before → after | Saved |
|---|---:|---:|---:|---:|---:|---:|---:|
| Eight orientations of A | 8 | 8 | 1 | 1 | 2 | 256 → 64 | 75% |
| Full reference sheet | 12 | 10 | 3 | 1 | 4 | 320 → 128 | 60% |
| [Pillar reduction](../games/grimoires/art/objects/pillar-fragment/import.json) | 4 | 4 | 4 | 0 | 4 | 128 → 128 | 0% |

These numbers assume a complete sheet placed in isolation. The baseline already reuses identical patterns. Map words still occupy two bytes per cell. Cartridge sizes stay fixed.

## Decisions

- Set `Recipe.Optimize` to true for [orientation matching](../../internal/romkit/artwork/optimize.go). The first occurrence in row order becomes the editable pattern. For symmetry ties prefer identity, horizontal flip, vertical flip, 180°, 90°, 270°, main diagonal and then opposite diagonal. Compare every index, including zero. Two equal colors with different indices stay distinct.
- The [exporter](../../internal/romkit/tilemap/tilemap.go) uses the horizontal and vertical bits together for 180°. For the other four axis-swapping orientations it checks all four hardware flip combinations before allocating a pattern. The search includes earlier rooms and generated scenery. The additional lookup applies only to references into opted-in sets.
- `Result.Usage` compares the sheet with exact matching. A set saved without placement needs only its editable representatives. For a project, [Manifest.BackgroundUsage](../../internal/romkit/rombuild/rooms.go) runs the shared room encoder and counts actual allocations. Unchanged Grimoires uses 309 editable and nine generated patterns, leaving 130 of 448 slots.
- The [capacity test](../../internal/romkit/tilemap/tilemap_test.go) filled all 448 slots and supplied the required quarter-turn in each hardware orientation. Each reused slot 447 with palette and priority intact. Removing that pattern failed at capacity. The same horizontal match stayed unavailable with optimization off, preserving legacy behavior.

## ROM check

The [original test program](../../internal/romkit/rombuild/orientation_integration_test.go) repeats the reference grid across the screen. Two builds on base `b479b3b` with the M101 changes produced identical 32 KiB images. Boot checksum `a19b`, SHA-256 `27b4756027428f2fb1f0d6ba6a5d6f2be2b8e233eb606f6b7a0cf4111aa7508b`.

SMS Engine matched all 49,152 pixels at frame 6. Genesis Plus GX v1.7.4 20221128 matched all pixels at frames 100 and 200 across reset, with silent audio. The core used Master System II, NTSC-U, BIOS disabled and overscan disabled. These observations cover the synthetic scene. Physical hardware remains untested.

Reproduce from the repository root with the [independent core installed](../contributor-setup.md#install-genesis-plus-gx-for-rom-validation). Keep the ROM and captures in the temporary directory.

```sh
work=$(mktemp -d)
go test -count=1 ./internal/romkit ./internal/romkit/artwork ./internal/romkit/tile ./internal/romkit/tilemap
SMS_ORIENTATION_PROBE="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestOrientationROM$'
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/orientations.sms" --out "$work/gx"
python3 - "$work/gx" <<'PY'
from pathlib import Path
import sys
import wave

out = Path(sys.argv[1])
rows = Path("internal/romkit/tilemap/testdata/orientations.txt").read_text().splitlines()
colors = [bytes.fromhex(c) for c in ("000000", "ff0000", "00ff00", "0000ff")]
expected = b"".join(colors[int(i)] for row in rows * 8 for i in row * 8)
for n in (100, 200):
    capture = (out / f"{n}.ppm").read_bytes()
    assert capture == b"P6\n256 192\n255\n" + expected
with wave.open(str(out / "audio.wav")) as audio:
    assert set(audio.readframes(audio.getnframes())) == {0}
PY
```

Repeating the [fixed and banked baseline builds](99-pillar-fragment.md#clean-builds) reproduced both original hashes. No Grimoires artwork, room or gameplay changed.
