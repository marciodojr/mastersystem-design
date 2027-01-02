from hashlib import sha256
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest import TestCase
from unittest.mock import patch
from zipfile import ZipFile

from bs4 import BeautifulSoup
import build
import check
import downloads


class TestDownloads(TestCase):
    def setUp(self):
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = Path(folder.name)
        self.games = [self.root / name for name in sorted(downloads.PROJECTS)]
        self.site = self.root / "site"
        self.site.mkdir()
        self.package = self.root / sorted(downloads.PACKAGES)[0]
        self.bundle = self.root / (self.package.name + ".sigstore.json")
        self.bundle.write_bytes(b"fixture")
        for file in [*self.games, self.package]:
            file.write_bytes(file.name.encode())
        for game in self.games:
            (self.site / game.name).write_bytes(game.read_bytes())
        self.sums = self.root / "SHA256SUMS"
        self.sums.write_text("".join(f"{sha256(p.read_bytes()).hexdigest()}  {p.name}\n"
                                     for p in [*self.games, self.package]))

    def render(self):
        source = Path(__file__).with_name("layout.html").read_text(encoding="utf-8")
        doc = BeautifulSoup(source, "html.parser")
        with patch.object(downloads, "PUBLIC", self.root):
            downloads.render_install(doc, self.site)
        return doc

    def test_only_verified_packages_are_linked(self):
        doc = self.render()
        self.assertEqual([a["href"] for a in doc.select(".packages a")],
                         [downloads.BASE + self.package.name, downloads.BASE + self.bundle.name])
        self.assertEqual(doc.select_one(".packages").get_text().count("Unavailable"), 3)
        self.assertIn(sha256(self.package.read_bytes()).hexdigest(), doc.get_text())

    def test_both_editable_games_have_distinct_downloads(self):
        doc = self.render()
        links = {a["href"] for a in doc.select("#play-first a[download]")}
        self.assertEqual(links, {downloads.BASE + game.archive for game in build.COURSES})
        for game in self.games:
            self.assertIn(sha256(game.read_bytes()).hexdigest(), doc.get_text())

    def test_reject_different_tidewatch_project(self):
        (self.site / build.TIDE.archive).write_bytes(b"older lesson")
        with self.assertRaisesRegex(ValueError, "Published game does not match"):
            self.render()

    def test_reject_missing_course_checksum(self):
        self.sums.write_text("".join(line for line in self.sums.read_text().splitlines(True)
                                     if build.TIDE.archive not in line))
        with self.assertRaisesRegex(ValueError, "Need both games"):
            self.render()

    def test_tidewatch_includes_the_last_lesson(self):
        with patch.object(build, "OUTPUT", self.root):
            build.package_game(build.TIDE)
        with ZipFile(self.root / build.TIDE.archive) as archive:
            for file, checkpoint in (("smsengine.json", "06-fleet.json"),
                                     ("cmd/opening.go", "07-opening.go.txt")):
                with self.subTest(file=file):
                    self.assertEqual(archive.read(f"Tidewatch-complete/{file}"),
                                     (build.TIDE_CHECKPOINTS / checkpoint).read_bytes())
            self.assertFalse(any(name.endswith("_test.go") for name in archive.namelist()))

    def test_only_linux_has_a_signature_bundle(self):
        self.assertEqual(downloads.SIGNED, {f"smsengine-{downloads.VERSION}-linux-amd64.tar.gz"})
        for name in downloads.PACKAGES - downloads.SIGNED:
            (self.root / name).write_bytes(name.encode())
            with self.sums.open("a") as sums:
                sums.write(f"{sha256(name.encode()).hexdigest()}  {name}\n")
        doc = self.render()
        self.assertEqual([a["href"] for a in doc.select(".packages a") if a.text == "Signature bundle"],
                         [downloads.BASE + self.bundle.name])
        self.assertIn("Windows signing is coming soon", doc.get_text())
        self.assertIn("macOS signing and notarization are coming soon", doc.get_text())

    def test_reject_missing_bundle(self):
        self.bundle.unlink()
        with self.assertRaisesRegex(ValueError, "Missing signature bundle"):
            self.render()

    def test_course_pack_requires_reviewed_digest_even_when_sums_match(self):
        course = self.root / downloads.HATCHLING
        course.write_bytes(b"unreviewed")
        digest = sha256(course.read_bytes()).hexdigest()
        with self.sums.open("a") as sums:
            sums.write(f"{digest}  {course.name}\n")
        with self.assertRaisesRegex(ValueError, "reviewed projects"):
            self.render()
        with patch.object(downloads, "HATCHLING_SHA256", digest):
            doc = self.render()
            self.assertEqual(doc.select_one("#hatchling a[download]")["href"], downloads.BASE + course.name)

    def test_series_and_downloads(self):
        layout = (build.SITE / "layout.html").read_text(encoding="utf-8")
        for verified in ({}, {downloads.HATCHLING: downloads.HATCHLING_SHA256}):
            doc = build.template(layout, "videos")
            build.render_videos(doc, verified)
            check.check_videos(doc, verified)
            self.assertFalse(doc.select("iframe, video, source"))
            episodes = doc.select(".episodes a")
            episodes[1]["href"] = episodes[0]["href"]
            with self.assertRaisesRegex(ValueError, "episode 2"):
                check.check_videos(doc, verified)

    def test_reject_changed_download(self):
        self.package.write_bytes(b"different build")
        with self.assertRaisesRegex(ValueError, "Checksum mismatch"):
            self.render()

    def test_reject_unknown_filename(self):
        self.sums.write_text("abc  ../other.zip\n")
        with self.assertRaisesRegex(ValueError, "Unexpected release file"):
            self.render()
