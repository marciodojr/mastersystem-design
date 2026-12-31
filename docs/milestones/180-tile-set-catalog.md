# 180 · Search and browse Tile Sets

[Roadmap](../roadmaps/v1.28.0.md#180-search-and-browse-tile-sets) · [Sitemap](178-website-sitemap.md) · [Woodland Crossing](179-woodland-crossing.md) · [Woodland Pines](182-outdoor-themes.md) · [Preview instructions](../../CONTRIBUTING.md#preview-the-course-website)

**Complete on the version branch.** Open `tilesets.html` in the extracted preview or choose **Tile Sets** in the header. The catalog has [Woodland Crossing](../tilesets/woodland-crossing/README.md) and [Woodland Pines](../tilesets/woodland-pines/README.md). The illustrated walkthrough follows in milestone 181.

## Build and navigation

The [generator](../site/tilesets.py) reads one `tileset.json` per sheet. It builds the catalog, theme options, search terms, companion links and a `tileset-<id>.html` page for each record. The site adds these pages to the [sitemap](../site/build.py) with the same canonical URLs used by their HTML. Both downloads and the MIT license are local files.

Each sheet page shows an example map, the original PNG, size, grid, palette, ordered swatches, group coordinates and import instructions. The [filter script](../site/tilesets.js) narrows existing HTML links and stores the query and theme in the URL fragment. This keeps filtered views out of the sitemap. JavaScript adds one-click saving in the extracted preview for browsers that otherwise open local PNGs in a tab. Without it, visitors can still browse all sheets and save the linked images.

## Checks

Run the [site checks](../../CONTRIBUTING.md#check-the-tile-set-catalog) from the repository root. All 17 website tests and 11 release tests passed. The preview contained 24 canonical pages. Both course guides, archives and media matched their sources. A local publication rehearsal with a test release folder found the license, script and all four PNG files in the Git object store. The release build omitted the extra offline copies of the downloads.

- [Record tests](../site/test_tilesets.py) added and removed a companion, checked the sitemap and search terms, and rejected the wrong dimensions, changed bytes and invalid asset paths. The [Woodland test](../tilesets/woodland_test.go) used the same bridge coordinates as the site. All three ROM digests matched the earlier Woodland checks.
- In Chrome, from both an extracted ZIP and a local HTTP server, the keyboard reached search, selected Woodland with “bRiDge”, followed the single match and downloaded its native PNG. Returning from a detail page or its companion restored the filters. An empty search showed zero matches. **Clear filters** restored both cards and focused the search box. “FoX WALK” found the object sheet.
- Both downloads matched the source bytes with JavaScript on and off. With scripting disabled in the local ZIP, Chrome opened the native image for saving. Both pages and the catalog fit the tested widths from 320 to 1600 pixels. A temporary third record in a second theme verified that switching themes narrows two matching bridges to one. That fixture stays outside the preview.

No Pages deployment or live indexing check was performed.
