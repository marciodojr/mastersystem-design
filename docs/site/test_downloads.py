from hashlib import sha256
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest import TestCase
from unittest.mock import patch

from bs4 import BeautifulSoup
import downloads


class TestDownloads(TestCase):
    def setUp(self):
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = Path(folder.name)
        self.game = self.root / downloads.ARCHIVE
        self.package = self.root / sorted(downloads.PACKAGES)[0]
        self.bundle = self.root / (self.package.name + ".sigstore.json")
        self.bundle.write_bytes(b"fixture")
        for file in (self.game, self.package):
            file.write_bytes(file.name.encode())
        self.sums = self.root / "SHA256SUMS"
        self.sums.write_text("".join(f"{sha256(p.read_bytes()).hexdigest()}  {p.name}\n"
                                     for p in [self.game, self.package]))

    def render(self):
        source = Path(__file__).with_name("layout.html").read_text(encoding="utf-8")
        doc = BeautifulSoup(source, "html.parser")
        with patch.object(downloads, "PUBLIC", self.root):
            downloads.render_install(doc, self.game)
        return doc

    def test_only_verified_packages_are_linked(self):
        doc = self.render()
        self.assertEqual([a["href"] for a in doc.select(".packages a")],
                         [downloads.BASE + self.package.name, downloads.BASE + self.bundle.name])
        self.assertEqual(doc.select_one(".packages").get_text().count("Unavailable"), 3)
        self.assertIn(sha256(self.package.read_bytes()).hexdigest(), doc.get_text())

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

    def test_reject_changed_download(self):
        self.package.write_bytes(b"different build")
        with self.assertRaisesRegex(ValueError, "Checksum mismatch"):
            self.render()

    def test_reject_unknown_filename(self):
        self.sums.write_text("abc  ../other.zip\n")
        with self.assertRaisesRegex(ValueError, "Unexpected release file"):
            self.render()
