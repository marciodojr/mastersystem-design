# 178 · Generate the website sitemap

[Roadmap](../roadmaps/v1.28.0.md#178-generate-the-website-sitemap) · [Two-course baseline](169-two-courses.md) · [Preview and verification](../../CONTRIBUTING.md#check-the-sitemap)

**Complete.** The [builder](../site/build.py) writes `sitemap.xml` and `robots.txt` alongside the HTML. It uses the same page names and URL function for the sitemap and canonical links. The homepage appears once at `https://omg.xyz.br/`. A catalog or lesson page added to the build joins the sitemap automatically. Media, downloads, fragments and filter states have no page entries.

The XML contains sorted absolute URLs. Build time would give unchanged lessons a misleading modification date, so the builder omits the optional `lastmod` field. The crawler instructions allow access and point to the sitemap at the site root. See [Google’s sitemap guidance](https://developers.google.com/search/docs/crawling-indexing/sitemaps/build-sitemap).

## Verification

Run from the repository root with the [website dependencies](../../CONTRIBUTING.md#preview-the-course-website) installed.

```sh
romkit/build/site-env/bin/python docs/site/build.py
romkit/build/site-env/bin/python docs/site/check.py
romkit/build/site-env/bin/python -m unittest discover -s docs/site
python3 -m unittest discover -s internal/release
```

- The [site check](../site/check.py) matched 21 distinct URLs to 21 rendered pages. Both courses passed the lesson, media and project archive comparisons. Two fresh output directories produced identical HTML, XML and crawler instructions to the local preview.
- All 12 website tests passed. The [sitemap tests](../site/test_sitemap.py) added, reordered, renamed and removed pages in one preview. They checked an escaped filename, rejected missing, extra and repeated URLs, and caught a crawler block and an incorrect sitemap host.
- All 11 release tests passed. The [publication test](../../internal/release/test_website.py) checks that generated files travel as text, the custom domain survives and the two project ZIPs stay out of Pages. Running [`site_entries`](../../internal/release/website.py) on the full preview produced 188 entries. Both generated files matched the preview byte for byte, and every sitemap URL matched its HTML canonical link.

The [v1.28.0 publication checks](188-verify-collection.md#sitemap-publication-and-indexing) confirmed that [sitemap.xml](https://omg.xyz.br/sitemap.xml) and [robots.txt](https://omg.xyz.br/robots.txt) matched the approved build. The sitemap grew from 21 URLs in the first preview to 59 at launch.
