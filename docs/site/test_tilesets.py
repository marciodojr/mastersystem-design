from copy import deepcopy
import json
from pathlib import Path
import shutil
from tempfile import TemporaryDirectory
from unittest import TestCase
from unittest.mock import patch

import build
import check
import tilesets


class TestTileSets(TestCase):
    def setUp(self):
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.source = Path(folder.name) / "source"
        self.site = Path(folder.name) / "site"
        self.site.mkdir()
        self.add_sheet("woodland-crossing")
        for module in (build, check):
            output = patch.object(module, "OUTPUT", self.site)
            output.start()
            self.addCleanup(output.stop)

    def add_sheet(self, name):
        shutil.copytree(build.ROOT / "docs/tilesets" / name, self.source / name)

    def render(self):
        layout = (build.SITE / "layout.html").read_text(encoding="utf-8")
        pages = {}
        for name, doc, description in tilesets.pages(build.template(layout, "tilesets"), self.source, self.site):
            build.add_metadata(doc, name, description)
            pages[name] = doc
        build.write_pages(pages)
        check.check_sitemap({build.page_url(name) for name in pages})
        check.check_catalog(self.source)
        return pages

    def test_new_record_adds_search_detail_partner_and_sitemap(self):
        first = "tileset-woodland-crossing.html"
        other = "tileset-woodland-pines.html"
        pages = self.render()
        self.assertEqual(set(pages), {"tilesets.html", first})
        self.assertFalse(pages[first].select(".pair"))
        self.assertIn("bridge", pages["tilesets.html"].select_one(".tile-card")["data-search"])
        self.add_sheet("woodland-pines")
        pages = self.render()
        self.assertEqual(set(pages), {"tilesets.html", first, other})
        self.assertEqual(pages[first].select_one(".pair a")["href"], other)
        self.assertEqual(pages[other].select_one(".pair a")["href"], first)
        catalog = pages["tilesets.html"]
        self.assertEqual([tag["value"] for tag in catalog.select("#theme option")], ["", "Woodland"])
        self.assertIn("Walking fox", catalog.select(".tile-card")[1]["data-search"])
        self.assertEqual(len(pages[other].select("tbody tr")), 8)
        self.assertEqual(len(pages[other].select(".swatches span")), 16)
        self.assertTrue(pages[other].select_one('a[href="#import"]'))
        self.assertTrue(pages[other].select_one('a[href="tilesets.html"].back'))
        self.assertTrue(catalog.select_one("#filters").has_attr("hidden"))
        for card in catalog.select(".tile-card"):
            self.assertFalse(card.has_attr("hidden"))
            self.assertTrue(card.select_one("a[download][href]"))
        shutil.rmtree(self.source / "woodland-pines")
        self.render()
        self.assertFalse((self.site / other).exists())

    def test_another_theme_and_escaped_metadata(self):
        self.add_sheet("woodland-pines")
        record = self.source / "woodland-pines/tileset.json"
        data = json.loads(record.read_text(encoding="utf-8"))
        data.update(theme="Snow village", name="Pines & <snow>", companion=None)
        record.write_text(json.dumps(data), encoding="utf-8")
        first = self.source / "woodland-crossing/tileset.json"
        data = json.loads(first.read_text(encoding="utf-8"))
        data.pop("companion")
        first.write_text(json.dumps(data), encoding="utf-8")
        pages = self.render()
        options = pages["tilesets.html"].select("#theme option")
        self.assertEqual([tag["value"] for tag in options], ["", "Snow village", "Woodland"])
        self.assertIn("Pines &amp; &lt;snow&gt;", str(pages["tilesets.html"]))

    def test_reject_invalid_art_or_paths(self):
        record = self.source / "woodland-crossing/tileset.json"
        data = json.loads(record.read_text(encoding="utf-8"))
        for change in ({"id": "../index"}, {"download": "../scene.png"}, {"download": "preview.png"},
                       {"columns": 17}, {"sheetAlt": ""}, {"tileSize": 16},
                       {"interior": "interior.png"}, {"interiorAlt": "Hall"},
                       {"interior": "scene.png", "interiorAlt": "Hall"},
                       {"interior": "preview.png", "interiorAlt": "Hall"}):
            with self.subTest(change=change), self.assertRaises(ValueError):
                record.write_text(json.dumps(data | change), encoding="utf-8")
                self.render()

    def test_reject_duplicate_id(self):
        shutil.copytree(self.source / "woodland-crossing", self.source / "woodland-crossing-copy")
        with self.assertRaisesRegex(ValueError, "duplicate Tile Set ID"):
            self.render()

    def test_require_download_and_credits(self):
        folder = self.source / "woodland-crossing"
        record = folder / "tileset.json"
        data = json.loads(record.read_text(encoding="utf-8"))
        for field in ("creator", "license", "download"):
            with self.subTest(field=field), self.assertRaisesRegex(ValueError, f"missing {field}"):
                incomplete = data.copy()
                del incomplete[field]
                record.write_text(json.dumps(incomplete), encoding="utf-8")
                self.render()
        record.write_text(json.dumps(data), encoding="utf-8")
        (folder / data["download"]).unlink()
        with self.assertRaisesRegex(ValueError, "missing or unreadable PNG"):
            self.render()

    def test_reject_unlisted_colors_in_sheet_and_scene(self):
        folder = self.source / "woodland-crossing"
        record = folder / "tileset.json"
        data = json.loads(record.read_text(encoding="utf-8"))
        original = record.read_bytes()
        data["palette"]["colors"] = list(range(16))
        record.write_text(json.dumps(data), encoding="utf-8")
        with self.assertRaisesRegex(ValueError, "woodland-crossing.png: pixel outside"):
            self.render()
        record.write_bytes(original)
        shutil.copyfile(build.ROOT / "docs/tilesets/station-airlock/scene.png", folder / "scene.png")
        with self.assertRaisesRegex(ValueError, "scene.png: pixel outside"):
            self.render()

    def test_art_and_record_alone_add_a_searchable_page(self):
        source = build.ROOT / "docs/tilesets/station-airlock"
        folder = self.source / source.name
        folder.mkdir()
        for name in ("tileset.json", "station-airlock.png", "scene.png"):
            shutil.copyfile(source / name, folder / name)
        self.add_sheet("snow-lane")
        pages = self.render()
        self.assertIn("tileset-station-airlock.html", pages)
        cards = pages["tilesets.html"].select(".tile-card")
        for query, themes in [("path", {"Woodland", "Snow village"}), ("airlock", {"Space station"})]:
            self.assertEqual({c["data-theme"] for c in cards if query in c["data-search"].lower()}, themes)

    def test_village_search_and_landmarks(self):
        villages = {
            "Snow village": ("snow-lane", "snow-cabins", "snowman"),
            "Medieval village": ("medieval-square", "medieval-mill", "waterwheel"),
            "Viking village": ("viking-fjord", "viking-longship", "longship"),
            "Greek village": ("greek-terraces", "greek-fountain", "fountain"),
            "Oriental village": ("lantern-canal", "lantern-garden", "moon gate"),
        }
        for terrain, objects, _ in villages.values():
            self.add_sheet(terrain)
            self.add_sheet(objects)
        pages = self.render()
        catalog = pages["tilesets.html"]
        cards = catalog.select(".tile-card")
        for theme, (terrain, objects, landmark) in villages.items():
            with self.subTest(theme=theme):
                self.assertIsNotNone(catalog.find("option", value=theme))
                pair = [c.select_one(".tile-link")["href"] for c in cards
                        if c["data-theme"] == theme and "village" in c["data-search"].lower()]
                self.assertCountEqual(pair, [f"tileset-{terrain}.html", f"tileset-{objects}.html"])
                hits = [c.select_one(".tile-link")["href"] for c in cards if landmark in c["data-search"].lower()]
                self.assertEqual(hits, [f"tileset-{objects}.html"])
                self.assertIn(landmark, pages[hits[0]].tbody.get_text().lower())

    def test_gate_search_reaches_each_entrance_and_its_companion(self):
        gates = {
            "Medieval village": ("medieval-square", "medieval-mill", "Town gate"),
            "Oriental village": ("lantern-garden", "lantern-canal", "Moon gate"),
            "Heaven": ("heaven-gates", "heaven-ascent", "Winged gates"),
            "Hell": ("furnace-gates", "furnace-descent", "Iron gates"),
            "Mansion": ("mansion-hall", "mansion-drive", "Gatepost"),
        }
        for entrance, companion, _ in gates.values():
            self.add_sheet(entrance)
            self.add_sheet(companion)
        pages = self.render()
        cards = pages["tilesets.html"].select(".tile-card")
        matches = [c for c in cards if "gate" in c["data-search"].lower()]
        self.assertCountEqual([c["data-theme"] for c in matches], list(gates))
        for card in matches:
            entrance, companion, group = gates[card["data-theme"]]
            with self.subTest(entrance=entrance):
                detail = f"tileset-{entrance}.html"
                other = f"tileset-{companion}.html"
                self.assertEqual(card.select_one(".tile-link")["href"], detail)
                self.assertIn(group, pages[detail].tbody.get_text())
                self.assertEqual(pages[detail].select_one(".pair a")["href"], other)
                self.assertEqual(pages[other].select_one(".pair a")["href"], detail)

    def test_building_search_and_both_views(self):
        buildings = {
            "Mansion": ("mansion-drive", "mansion-hall"),
            "Asylum": ("asylum-courtyard", "asylum-reception"),
            "Skyscraper": ("tower-plaza", "tower-lobby"),
        }
        for pair in buildings.values():
            for name in pair:
                self.add_sheet(name)
        pages = self.render()
        self.assertFalse(pages["tileset-woodland-crossing.html"].select(".interior-view"))
        catalog = pages["tilesets.html"]
        for theme, pair in buildings.items():
            self.assertIsNotNone(catalog.find("option", value=theme))
            for query in ("interior", "exterior"):
                hits = [c.select_one(".tile-link")["href"] for c in catalog.select(".tile-card")
                        if c["data-theme"] == theme and query in c["data-search"].lower()]
                self.assertCountEqual(hits, [f"tileset-{name}.html" for name in pair])
            for name, partner in (pair, pair[::-1]):
                page = pages[f"tileset-{name}.html"]
                self.assertEqual(page.select_one(".pair a")["href"], f"tileset-{partner}.html")
                self.assertEqual([c.get_text(strip=True) for c in page.select(".sheet-hero figcaption")],
                                 ["Exterior", "Interior"])
                self.assertEqual(page.select_one(".interior")["src"], f"tilesets/{name}/interior.png")
        (self.site / "tilesets/mansion-hall/interior.png").write_bytes(b"wrong PNG")
        with self.assertRaisesRegex(ValueError, "changed interior"):
            check.check_catalog(self.source)

    def test_public_build_links_native_file_without_inlining(self):
        with patch.object(tilesets, "PUBLIC", True), patch.object(check, "PUBLIC", True):
            pages = self.render()
            for page in pages.values():
                link = page.select_one("a[download]")
                self.assertNotIn("data-local", link.attrs)
                self.assertEqual(link["href"], "tilesets/woodland-crossing/woodland-crossing.png")

    def render_guide(self):
        layout = (build.SITE / "layout.html").read_text(encoding="utf-8")
        guide = build.read_markdown(build.ROOT / "docs/tilesets/README.md")
        doc = tilesets.import_guide(build.template(layout, "tilesets"), guide, self.site)
        (self.site / "import-tilesets.html").write_text(str(doc), encoding="utf-8")
        return doc

    def test_import_guide_links_both_routes_and_preserves_offline_images(self):
        self.add_sheet("woodland-pines")
        pages = self.render()
        doc = self.render_guide()
        check.check_import_guide()
        for anchor in ("from-a-png", "from-the-library", "reuse-a-sheet-in-another-project"):
            self.assertIsNotNone(doc.article.find(id=anchor))
            for page in pages.values():
                self.assertIsNotNone(page.find("a", href="import-tilesets.html#" + anchor))
        self.assertIn("Import set and open in Editor", doc.article.get_text())
        self.assertIsNotNone(doc.article.find("a", href="tileset-woodland-crossing.html"))
        self.assertIsNotNone(doc.article.find("a", href="tileset-woodland-pines.html"))
        for image in doc.article.select("img"):
            self.assertGreater(int(image["height"]), 0)
            self.assertGreater(int(image["width"]), 0)
        (self.site / "images/frontend/library-browse-848.png").write_bytes(b"wrong")
        with self.assertRaisesRegex(ValueError, "illustration changed"):
            check.check_import_guide()

    def test_reject_wrong_sheet_in_illustrated_guide(self):
        self.add_sheet("woodland-pines")
        self.render()
        doc = self.render_guide()
        doc.article.find("a", href="tileset-woodland-crossing.html")["href"] = "tileset-woodland-pines.html"
        (self.site / "import-tilesets.html").write_text(str(doc), encoding="utf-8")
        with self.assertRaisesRegex(ValueError, "import links differ"):
            check.check_import_guide()

    def test_reject_changed_download(self):
        self.render()
        (self.site / "tilesets/woodland-crossing/woodland-crossing.png").write_bytes(b"wrong PNG")
        with self.assertRaisesRegex(ValueError, "changed download"):
            check.check_catalog(self.source)

    def test_reject_misdirected_catalog_and_detail_links(self):
        self.add_sheet("woodland-pines")
        pages = self.render()
        for name, selector, attr, wrong, error in (
            ("tilesets.html", ".tile-card", "hidden", "", "hidden or mislabeled"),
            ("tilesets.html", ".tile-card img", "src", "tilesets/woodland-pines/scene.png", "catalog preview"),
            ("tilesets.html", ".tile-card a[download]", "href", "tilesets/woodland-crossing/scene.png", "native PNG"),
            ("tileset-woodland-pines.html", ".pair a", "href", "tileset-woodland-pines.html", "companion"),
            ("tileset-woodland-crossing.html", "#import .import-paths a", "href",
             "import-tilesets.html#from-the-library", "guide link"),
        ):
            with self.subTest(selector=selector):
                path = self.site / name
                original = path.read_bytes()
                page = deepcopy(pages[name])
                page.select_one(selector)[attr] = wrong
                path.write_text(str(page), encoding="utf-8")
                with self.assertRaisesRegex(ValueError, error):
                    check.check_catalog(self.source)
                path.write_bytes(original)
