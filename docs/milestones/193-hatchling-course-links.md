# 193. Publish the updated Palettes lesson links

[Roadmap](../roadmaps/v1.30.0.md#193-publish-the-updated-palettes-lesson-links) · [Palette previews](192-palette-previews.md) · [Course guide](../guides/workspace-help/the-last-hatchling.md)

## Link audit

On January 2, 2027, before publication, only the [Videos page](https://omg.xyz.br/videos.html) among 60 live pages linked directly to the original Palettes episode. The illustrated guide linked from that page and two files in the v1.29.0 course ZIP also used the old video ID. The original upload remains unlisted and still opens, so check the video ID even when the link works.

The [site builder](../site/build.py) reads the episode links from the course guide. A local build passed the site checks and matched all nine playlist entries. The [editor episode list](../../internal/smsengine/gui/editor/help_series.go) also points to the new episode.

## Course verification

After [milestone 192](192-palette-previews.md), the reviewed v1.29.0 ZIP supplied the original projects and media. The rebuilt index follows the public playlist order. The [updated guide](../guides/workspace-help/the-last-hatchling.md) explains how to preview the hatchling and why changing ink 9 leaves the two gems identical. Only those two HTML documents changed. Both contain the same nine watch links in playlist order, beginning with `It--_iXR8ho`. The archive has 99 HTML pages and 1,231 local references, including fragments. All resolved. There are no ROMs or videos.

The v1.30.0 CLI built 16 of the 17 extracted projects. The Logs starter reported the intended missing `cmd/comet.go`. The finished Go cartridge matched the course reference byte for byte. The [pinned archive](../site/downloads.py) has SHA-256 `e64b6d841dc22fed5693ba8d63110a1147e09c6382c1c6262311fda11fbbf81e`.

## Publication checks

[SMS Engine v1.30.0](https://github.com/marciodojr/mastersystem-design/releases/tag/v1.30.0) shipped on January 2, 2027 from [`09b1d54`](https://github.com/marciodojr/mastersystem-design/commit/09b1d54a05d5cc98cc22bc367fcbd0b39f67c4e1e50d6b41a45e09654b496cfb). The [four desktop builds](https://github.com/marciodojr/mastersystem-design/actions/runs/53317891017) and the [signed Linux build](https://github.com/marciodojr/mastersystem-design/actions/runs/53319957192) used the same revision. All five inventories matched across 215 library files. The signed Linux app opened under Xvfb and its **What’s new** dialog matched the 848 × 620 reference capture. Native Windows and Mac interaction and physical audio remain unverified.

The twelve files downloaded from GitHub matched the staged files byte for byte. Both Sigstore signatures verified against the release commit. All seven downloads passed [SHA256SUMS](https://github.com/marciodojr/mastersystem-design/releases/download/v1.30.0/SHA256SUMS), including the [course ZIP](https://github.com/marciodojr/mastersystem-design/releases/download/v1.30.0/the-last-hatchling-course.zip). Its digest matched the value on the live Videos page and the pinned digest above.

GitHub Pages deployed [`93e693d`](https://github.com/marciodojr/mastersystem-design/commit/93e693dd2dcc4eac38fbb79fb002fb17eb9548d3a1233bd4c2344377a4946e8b) to [omg.xyz.br](https://omg.xyz.br/). All 60 public HTML pages, `robots.txt` and `sitemap.xml` matched the clean release build. The [Videos page](https://omg.xyz.br/videos.html), its [illustrated guide](https://github.com/marciodojr/mastersystem-design/blob/09b1d54a05d5cc98cc22bc367fcbd0b39f67c4e1e50d6b41a45e09654b496cfb/docs/guides/workspace-help/the-last-hatchling.md), `index.html` and `guide/the-last-hatchling.html` in the downloaded ZIP contained the same nine video IDs in playlist order. Episode 1 used [`It--_iXR8ho`](https://www.youtube.com/watch?v=It--_iXR8ho&list=PLKouJZgrvwW4) in all four places. YouTube’s public previews returned the expected titles for the playlist and all nine episodes.

## Video follow-up

At release time, episode 2 still used `ky1RFz28GGk`. YouTube’s daily limit delayed its replacement and the first [SMS Engine Releases](https://www.youtube.com/playlist?list=PLW6bOdJIVZ50) overview. Both uploads were queued for January 3. When the Tiles replacement is public, compare its new ID with the editor, course guide and next project pack. Keep the published v1.30.0 downloads unchanged.
