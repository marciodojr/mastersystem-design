import os
from pathlib import Path
import subprocess as sp
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch
from zipfile import ZipFile

import signing
import windows
import verify


class TestSigning(unittest.TestCase):
    def setUp(self):
        temp = TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.sha = "1" * 64
        self.target = "linux-amd64"
        self.archive = self.root / signing.archive_name(self.target)
        self.sbom = self.root / (self.archive.name + ".cdx.json")
        self.manifest = self.root / (self.archive.name + ".sha256")
        self.archive.write_bytes(b"archive")
        self.sbom.write_bytes(b"dependencies")
        self.manifest.write_bytes(signing.checksum_text(self.archive, self.sbom).encode())

    @patch("signing.sp.run")
    def test_signing_restricted_to_main_dispatch(self, run):
        good = {"GITHUB_WORKFLOW_REF": signing.WORKFLOW.removeprefix("https://github.com/"),
                "GITHUB_EVENT_NAME": "workflow_dispatch", "GITHUB_SHA": self.sha}
        for key, value in (("GITHUB_EVENT_NAME", "pull_request"),
                           ("GITHUB_WORKFLOW_REF", good["GITHUB_WORKFLOW_REF"].replace("main", "dev")),
                           ("GITHUB_SHA", "2" * 64)):
            with self.subTest(key=key), patch.dict(os.environ, {**good, key: value}):
                with self.assertRaisesRegex(ValueError, "dispatch"):
                    signing.seal(self.root, self.target, self.sha)
        with self.assertRaisesRegex(ValueError, "commit"):
            signing.verify(self.root, self.target, "main")
        run.assert_not_called()

    @patch("signing.sp.run")
    def test_pin_both_signatures_to_the_approved_commit(self, run):
        signing.verify(self.root, self.target, self.sha)
        self.assertEqual(len(run.call_args_list), 2)
        for call, f in zip(run.call_args_list, (self.archive, self.manifest)):
            args = call.args[0]
            self.assertEqual(args[:4], ["cosign", "verify-blob", "--bundle", signing.bundle(f)])
            self.assertEqual(args[-1], f)
            self.assertTrue(call.kwargs["check"])
            for key, value in (("--certificate-identity", signing.WORKFLOW),
                               ("--certificate-oidc-issuer", signing.ISSUER),
                               ("--certificate-github-workflow-sha", self.sha),
                               ("--certificate-github-workflow-trigger", "workflow_dispatch")):
                self.assertEqual(args[args.index(key) + 1], value)

    def test_signature_failure_stops_verification(self):
        with patch("signing.sp.run", side_effect=sp.CalledProcessError(1, "cosign")):
            with self.assertRaises(sp.CalledProcessError):
                signing.verify(self.root, self.target, self.sha)

    @patch("signing.sp.run")
    def test_reject_mismatched_inventory_even_with_valid_signatures(self, run):
        for file in (self.archive, self.sbom, self.manifest):
            original = file.read_bytes()
            file.write_bytes(original + b"changed")
            with self.subTest(file=file), self.assertRaisesRegex(ValueError, "inventory"):
                signing.verify(self.root, self.target, self.sha)
            file.write_bytes(original)

    def test_windows_repack_preserves_companions(self):
        original = self.root / signing.archive_name("windows-amd64")
        output = self.root / "final.zip"
        with ZipFile(original, "w") as z:
            z.writestr(windows.EXE, b"unsigned")
            z.writestr("SMS Engine/LICENSE", b"license")
            z.writestr("SMS Engine/VERSION.txt", f"{signing.VERSION}\r\n{self.sha}\r\n")
        replacement = self.root / "replacement"
        replacement.write_bytes(b"signed")
        windows.repack(original, replacement, output)
        with ZipFile(output) as z:
            self.assertEqual(z.read(windows.EXE), b"signed")
            self.assertEqual(z.read("SMS Engine/LICENSE"), b"license")
        with self.assertRaisesRegex(ValueError, "revision"):
            signing.make_inventory(output, self.sbom, "2" * 64)
        with patch("signing.sp.run", side_effect=sp.CalledProcessError(1, "pwsh")):
            with patch("windows.exercise") as exercise, self.assertRaises(sp.CalledProcessError):
                windows.check_windows(self.root, replacement, self.root / "final")
            exercise.assert_not_called()

    def test_windows_repack_requires_correct_input(self):
        with ZipFile(self.root / "bad.zip", "w") as z:
            z.writestr("other.exe", b"other")
        with self.assertRaisesRegex(ValueError, "executable"):
            windows.repack(self.root / "bad.zip", self.archive, self.root / "missing.zip")


class TestPublication(unittest.TestCase):
    def setUp(self):
        temp = TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.folder = Path(temp.name)
        self.revision = "a" * 64
        hashes = []
        for name in sorted(verify.DOWNLOADS):
            f = self.folder / name
            f.write_bytes(name.encode())
            hashes.append(f"{signing.digest(f)}  {name}\n")
        (self.folder / "SHA256SUMS").write_bytes("".join(hashes).encode())
        import downloads
        self.enterContext(patch.object(downloads, "HATCHLING_SHA256",
                                       signing.digest(self.folder / downloads.HATCHLING)))
        name = signing.archive_name("linux-amd64")
        for suffix in (".sha256", ".cdx.json", ".sigstore.json", ".sha256.sigstore.json"):
            (self.folder / (name + suffix)).write_bytes(b"fixture")

    @patch("signing.verify")
    def test_require_linux_signature_for_this_release(self, check):
        verify.verify_release(self.folder, self.revision)
        check.assert_called_once_with(self.folder, "linux-amd64", self.revision)

    def test_reject_missing_bundle(self):
        (self.folder / (signing.archive_name("linux-amd64") + ".sigstore.json")).unlink()
        with self.assertRaisesRegex(ValueError, "signing files"):
            verify.verify_release(self.folder, self.revision)

    def test_reject_missing_course(self):
        (self.folder / "the-last-hatchling-course.zip").unlink()
        with self.assertRaisesRegex(ValueError, "Missing .*hatchling"):
            verify.verify_release(self.folder, self.revision)

    def test_reject_tampered_archive(self):
        for name in verify.DOWNLOADS:
            file = self.folder / name
            file.write_bytes(b"changed")
            with self.subTest(name=name), self.assertRaisesRegex(ValueError, "Checksum mismatch"):
                verify.verify_release(self.folder, self.revision)
            file.write_bytes(name.encode())

    def test_reject_failed_signature_despite_matching_checksums(self):
        with patch("signing.verify", side_effect=sp.CalledProcessError(1, "cosign")):
            with self.assertRaises(sp.CalledProcessError):
                verify.verify_release(self.folder, self.revision)
