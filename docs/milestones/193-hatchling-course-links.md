# 193. Publish the updated Palettes lesson links

[Roadmap](../roadmaps/v1.30.0.md#193-publish-the-updated-palettes-lesson-links) · [Palette previews](192-palette-previews.md) · [Course guide](../guides/workspace-help/the-last-hatchling.md)

## Link audit

On January 2, 2027, only the [Videos page](https://omg.xyz.br/videos.html) among 60 live pages linked directly to the original Palettes episode. The illustrated guide linked from that page and two files in the v1.29.0 course ZIP also used the old video ID. The original upload remains unlisted and still opens, so check the video ID even when the link works.

The [site builder](../site/build.py) reads the episode links from the course guide. A local build passed the site checks and matched all nine playlist entries. The [editor episode list](../../internal/smsengine/gui/editor/help_series.go) also points to the new episode.

## Course verification

After [milestone 192](192-palette-previews.md), the reviewed v1.29.0 ZIP supplied the original projects and media. Rebuilt the index from the public playlist order and the illustrated lesson from the [updated guide](../guides/workspace-help/the-last-hatchling.md). Only those two HTML documents changed. Both contain the same nine watch links in playlist order, beginning with `It--_iXR8ho`. The archive has 99 HTML pages and 1,231 local references, including fragments. All resolved. There are no ROMs or videos.

The v1.30.0 CLI built 16 of the 17 extracted projects. The Logs starter reported the intended missing `cmd/comet.go`. The finished Go cartridge matched the course reference byte for byte. The [pinned archive](../site/downloads.py) has SHA-256 `e64b6d841dc22fed5693ba8d63110a1147e09c6382c1c6262311fda11fbbf81e`.

## Release checks

Prepare the new course ZIP before finalizing the v1.30.0 checksums. Keep the v1.29.0 release unchanged.

1. Rebuild `index.html` and `guide/the-last-hatchling.html` in the course ZIP. Check that the illustrated instructions show the sample hatchling and explain why the two gems look alike when ink 9 changes.
2. Verify the 17 editable projects, including the intentional missing source in the Logs starter. Keep ROMs and videos out of the ZIP. Update [the pinned digest](../site/downloads.py) and include the new archive in `SHA256SUMS`.
3. Follow the [release and Pages procedure](../../CONTRIBUTING.md#separate-release-and-pages-publication). Verify the live **Read the illustrated course** link points to the release revision and **Download Hatchling projects** serves the new ZIP. Compare its SHA-256 with the website and release checksums.
4. Check episode 1 on the live page, in the linked guide and in both extracted HTML files. Each link must use `v=It--_iXR8ho` and `list=PLKouJZgrvwW4`. Compare the other eight destinations with the playlist in order.
