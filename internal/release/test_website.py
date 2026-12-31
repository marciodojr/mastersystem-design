from pathlib import Path
from tempfile import TemporaryDirectory
from unittest import TestCase
from unittest.mock import patch

import website


class TestWebsite(TestCase):
    def test_pages_includes_generated_text_and_preserves_domain(self):
        # Generated files have no pre-existing Git blob on the release tag.
        files = {"sitemap.xml": "<urlset/>\n", "robots.txt": "Sitemap: https://omg.xyz.br/sitemap.xml\n"}
        with TemporaryDirectory() as folder, patch.object(website, "SITE", Path(folder)):
            for name, content in files.items():
                (website.SITE / name).write_bytes(content.encode("utf-8"))
            for archive in website.PROJECTS:
                (website.SITE / archive).touch()
            entries = {item["path"]: item for item in website.site_entries("omg.xyz.br")}
        for name, content in files.items():
            self.assertEqual(entries[name]["content"], content)
        self.assertEqual(entries["CNAME"]["content"], "omg.xyz.br\n")
        self.assertTrue(website.PROJECTS.isdisjoint(entries))
