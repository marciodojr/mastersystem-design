"""Check the exact release asset set before upload and again before Pages."""
import argparse
from pathlib import Path
import sys

import signing

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "docs/site"))
from downloads import PACKAGES, PROJECTS, SIGNED, SIGNED_TARGETS, VERSION, checksums


def verify_release(folder, revision):
    signing.check_revision(revision)
    if VERSION != signing.VERSION:
        raise ValueError("Website and package versions differ")
    expected = PACKAGES | PROJECTS | {"SHA256SUMS"}
    if SIGNED != {signing.archive_name(t) for t in SIGNED_TARGETS} or not SIGNED <= PACKAGES:
        raise ValueError("Website and package signing targets differ")
    for name in SIGNED:
        expected.update(name + suffix for suffix in
                        (".sigstore.json", ".cdx.json", ".sha256", ".sha256.sigstore.json"))
    files = list(folder.iterdir())
    if any(f.is_symlink() or not f.is_file() for f in files):
        raise ValueError("Only regular files belong in the release directory")
    actual = {file.name for file in files}
    if actual != expected:
        raise ValueError(f"Release archives or signing files differ. Missing {sorted(expected - actual)}, "
                         f"extra {sorted(actual - expected)}")
    if set(checksums(folder)) != PACKAGES | PROJECTS:
        raise ValueError("Every download needs a checksum")
    for target in SIGNED_TARGETS:
        signing.verify(folder, target, revision)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folder", type=Path)
    parser.add_argument("revision", help="Reviewed release commit")
    args = parser.parse_args()
    verify_release(args.folder, args.revision)
    print("Verified desktop signatures, dependency inventories and all archive checksums.")
