"""Sign final desktop archives and verify the exact workflow, source and contents."""
import argparse
import json
import os
from pathlib import Path
import re
import shutil
import subprocess as sp
import tarfile
from tempfile import TemporaryDirectory
from zipfile import ZipFile

from package import VERSION, digest

REPO = "marciodojr/mastersystem-design"
WORKFLOW = f"https://github.com/{REPO}/.github/workflows/sign.yml@refs/heads/main"
ISSUER = "https://token.actions.githubusercontent.com"
TARGETS = {"linux-amd64": ".tar.gz", "windows-amd64": ".zip"}


def archive_name(target):
    return f"smsengine-{VERSION}-{target}{TARGETS[target]}"


def check_revision(revision):
    if not re.fullmatch(r"[0-9a-f]{40}(?:[0-9a-f]{24})?", revision):
        raise ValueError("Expected a full source commit ID")


def make_inventory(archive, sbom, revision):
    # Scan the executable inside the distribution, never the runner's workspace.
    with TemporaryDirectory() as tmp:
        windows = archive.suffix == ".zip"
        binary = Path(tmp) / ("SMS Engine.exe" if windows else "smsengine")
        member = "SMS Engine/"
        if windows:
            with ZipFile(archive) as package:
                stamp = package.read(member + "VERSION.txt")
                binary.write_bytes(package.read(member + binary.name))
        else:
            with tarfile.open(archive, "r:gz") as package:
                with package.extractfile(member + "VERSION.txt") as version:
                    stamp = version.read()
                with package.extractfile(member + binary.name) as source, binary.open("wb") as output:
                    shutil.copyfileobj(source, output)
        if stamp.decode().splitlines() != [VERSION, revision]:
            raise ValueError("Package version or source revision differs")
        env = dict(os.environ, SYFT_CHECK_FOR_APP_UPDATE="false", SYFT_GOLANG_SEARCH_REMOTE_LICENSES="false")
        sp.run(["syft", "scan", "file:" + binary.name, "-o", "cyclonedx-json=" + str(sbom.resolve())],
               cwd=tmp, check=True, env=env)
    inventory = json.loads(sbom.read_text(encoding="utf-8"))
    if inventory.get("bomFormat") != "CycloneDX" or not inventory.get("components"):
        raise ValueError("Empty or invalid executable dependency inventory")


def checksum_text(archive, sbom):
    return "".join(f"{digest(f)}  {f.name}\n" for f in (archive, sbom))


def bundle(file):
    return file.with_name(file.name + ".sigstore.json")


def verify(folder, target, revision):
    check_revision(revision)
    archive = folder / archive_name(target)
    sbom = folder / (archive.name + ".cdx.json")
    checksums = folder / (archive.name + ".sha256")
    for file in (archive, checksums):
        sp.run(["cosign", "verify-blob", "--bundle", bundle(file),
                "--certificate-identity", WORKFLOW, "--certificate-oidc-issuer", ISSUER,
                "--certificate-github-workflow-sha", revision,
                "--certificate-github-workflow-trigger", "workflow_dispatch", file], check=True)
    if checksums.read_bytes() != checksum_text(archive, sbom).encode("ascii"):
        raise ValueError(f"Signed inventory differs for {target}")


def seal(folder, target, revision):
    check_revision(revision)
    if (os.environ.get("GITHUB_WORKFLOW_REF") != WORKFLOW.removeprefix("https://github.com/")
            or os.environ.get("GITHUB_EVENT_NAME") != "workflow_dispatch"
            or os.environ.get("GITHUB_SHA") != revision):
        raise ValueError("Signing requires an approved main workflow dispatch")
    archive = folder / archive_name(target)
    sbom = folder / (archive.name + ".cdx.json")
    checksums = folder / (archive.name + ".sha256")
    make_inventory(archive, sbom, revision)
    checksums.write_bytes(checksum_text(archive, sbom).encode("ascii"))
    for file in (archive, checksums):
        sp.run(["cosign", "sign-blob", "--yes", "--oidc-provider", "github-actions",
                "--bundle", bundle(file), file], check=True)
    verify(folder, target, revision)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("seal", "verify"))
    parser.add_argument("target", choices=TARGETS)
    parser.add_argument("folder", type=Path)
    parser.add_argument("revision")
    args = parser.parse_args()
    (seal if args.action == "seal" else verify)(args.folder, args.target, args.revision)
