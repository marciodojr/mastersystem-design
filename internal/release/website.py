"""Verify released archives, then optionally publish the matching course on Pages.

All remote operations use gh. Run from the reviewed annotated release tag.
"""
import argparse
import json
import os
from pathlib import Path
import subprocess as sp
import sys
from tempfile import TemporaryDirectory

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "docs/site"))
from downloads import ARCHIVE, PACKAGES, VERSION, checksums

REPO = "marciodojr/mastersystem-design"
BRANCH = "gh-pages"
SITE = ROOT / "romkit/build/website"


def api(path, method="GET", body=None):
    args = ["gh", "api", f"repos/{REPO}/{path}", "-X", method]
    if body is not None:
        args.extend(["--input", "-"])
    return json.loads(sp.check_output(args, input=json.dumps(body).encode() if body else None))


def publish(initialize):
    # Never replace an unrelated Pages site or force an update.
    ref = f"heads/{BRANCH}"
    parent = None
    if initialize:
        if api("git/matching-refs/" + ref):
            raise ValueError("A Pages branch already exists")
    else:
        pages = api("pages")
        if pages["source"] != {"branch": BRANCH, "path": "/"}:
            raise ValueError("Expected Pages at the gh-pages branch root")
        parent = api("git/ref/" + ref)["object"]["sha"]
        tree = api("git/commits/" + parent)["tree"]["sha"]
        previous = api("git/trees/" + tree)["tree"]
        if not any(item["path"] == ".smsengine-site" for item in previous):
            raise ValueError("This branch already contains a different site")
    files = {".nojekyll": b"", ".smsengine-site": VERSION.encode()}
    for file in SITE.rglob("*"):
        if file.is_file() and file.name != ARCHIVE:
            files[file.relative_to(SITE).as_posix()] = file.read_bytes()
    # Publishing replaces the entire tree, including the domain file managed by Pages.
    if not initialize and pages["cname"]:
        files["CNAME"] = (pages["cname"] + "\n").encode("ascii")
    entries = []
    for path, data in sorted(files.items()):
        record = dict(path=path, mode="100644", type="blob")
        if path == "CNAME" or path.endswith((".html", ".css")) or path.startswith("."):
            record["content"] = data.decode("utf-8")
        else:
            # Media already exists in the release revision.
            record["sha"] = sp.check_output(["git", "hash-object", "--stdin"], input=data).decode().strip()
        entries.append(record)
    tree = api("git/trees", "POST", dict(tree=entries))["sha"]
    commit = api("git/commits", "POST", dict(message=f"Publish SMS Engine {VERSION}",
                                            tree=tree, parents=[parent] if parent else []))["sha"]
    if initialize:
        api("git/refs", "POST", dict(ref="refs/" + ref, sha=commit))
        api("pages", "POST", dict(source=dict(branch=BRANCH, path="/")))
    else:
        api("git/refs/" + ref, "PATCH", dict(sha=commit, force=False))
    if api("git/ref/" + ref)["object"]["sha"] != commit:
        raise ValueError("Pages branch changed during publication")
    print("Submitted Pages revision", commit)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--initialize", action="store_true", help="Create the first Pages branch and enable Pages")
    mode.add_argument("--publish", action="store_true", help="Update the dedicated Pages branch")
    args = parser.parse_args()
    os.chdir(ROOT)
    ref = api("git/ref/tags/" + VERSION)["object"]
    if ref["type"] != "tag":
        raise ValueError("Expected an annotated release tag")
    revision = api("git/tags/" + ref["sha"])["object"]["sha"]
    if sp.check_output(["git", "rev-parse", "HEAD"], text=True).strip() != revision or sp.check_output(["git", "status", "--porcelain"]):
        raise ValueError("Use a clean checkout of the published revision")
    with TemporaryDirectory() as tmp:
        release = Path(tmp)
        sp.run(["gh", "release", "download", VERSION, "--repo", REPO, "--dir", tmp], check=True)
        verified = checksums(release)
        if {p.name for p in release.iterdir()} & (PACKAGES | {ARCHIVE}) != set(verified):
            raise ValueError("Every download needs a checksum")
        if SITE.exists():
            raise ValueError("Use a fresh release checkout without a previous website build")
        env = dict(os.environ, SITE_RELEASE_DIR=tmp, SITE_REVISION=revision)
        for step in ["build.py", "check.py"]:
            sp.run([sys.executable, ROOT / "docs/site" / step], env=env, check=True)
        if args.publish or args.initialize:
            publish(args.initialize)


if __name__ == "__main__":
    main()
