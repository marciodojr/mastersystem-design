from pathlib import Path
from tempfile import TemporaryDirectory
from unittest import TestCase
from unittest.mock import patch
import xml.etree.ElementTree as ET

from bs4 import BeautifulSoup

import build
import check


class TestSitemap(TestCase):
    def setUp(self):
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.site = Path(folder.name)
        self.sitemap = self.site / "sitemap.xml"
        for module in (build, check):
            output = patch.object(module, "OUTPUT", self.site)
            output.start()
            self.addCleanup(output.stop)

    def render(self, *names):
        pages = {}
        for name in names:
            doc = BeautifulSoup("<head><title></title></head><h1>Example</h1>", "html.parser")
            build.add_metadata(doc, name, build.RED.description)
            pages[name] = doc
        build.write_pages(pages)
        canonicals = {doc.select_one('link[rel="canonical"]')["href"] for doc in pages.values()}
        check.check_sitemap(canonicals)
        location = "{http://www.sitemaps.org/schemas/sitemap/0.9}loc"
        return [node.text for node in ET.parse(self.sitemap).iter(location)]

    def test_incremental_preview_tracks_current_pages(self):
        (self.site / "download.zip").touch()
        (self.site / "preview.png").touch()
        scratch = self.site / "notes.html"
        scratch.write_text("Local notes", encoding="utf-8")
        home = "https://omg.xyz.br/"
        self.assertEqual(self.render("index.html"), [home])
        self.assertEqual(self.render("tilesets.html", "index.html"), [home, home + "tilesets.html"])
        first = self.sitemap.read_bytes()
        self.render("index.html", "tilesets.html")
        self.assertEqual(self.sitemap.read_bytes(), first)
        self.assertEqual(self.render("index.html", "tiles/river bank.html"), [home, home + "tiles/river%20bank.html"])
        self.assertFalse((self.site / "tilesets.html").exists())
        self.assertEqual(self.render("index.html"), [home])
        self.assertFalse((self.site / "tiles/river bank.html").exists())
        self.assertEqual(scratch.read_text(encoding="utf-8"), "Local notes")

    def test_reject_duplicate_missing_and_extra_urls(self):
        self.render("index.html", "install.html")
        with self.assertRaisesRegex(ValueError, "extra .*install"):
            check.check_sitemap({build.WEBSITE})
        tree = ET.parse(self.sitemap)
        root = tree.getroot()
        root.remove(root[1])
        tree.write(self.sitemap)
        expected = {build.WEBSITE, build.WEBSITE + "install.html"}
        with self.assertRaisesRegex(ValueError, "Missing .*install"):
            check.check_sitemap(expected)
        root.append(root[0])
        tree.write(self.sitemap)
        with self.assertRaisesRegex(ValueError, "Duplicate sitemap URL"):
            check.check_sitemap(expected)

    def test_reject_blocked_crawlers_and_wrong_sitemap_host(self):
        self.render("index.html")
        robots = self.site / "robots.txt"
        text = robots.read_text(encoding="utf-8")
        for rule in [text.replace("Allow:", "Disallow:"), text.replace(build.WEBSITE, "https://example.org/")]:
            robots.write_text(rule, encoding="utf-8")
            with self.assertRaisesRegex(ValueError, "robots.txt"):
                check.check_sitemap({build.WEBSITE})
