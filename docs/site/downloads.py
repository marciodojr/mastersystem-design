"""Install links are opt-in and require the files downloaded from a release."""
from hashlib import sha256
import os
from pathlib import Path

VERSION = "v1.29.0"
RED_ARCHIVE = "red-suns-complete-game.zip"
TIDE_ARCHIVE = "tidewatch-complete-game.zip"
PROJECTS = {RED_ARCHIVE, TIDE_ARCHIVE}
PLATFORMS = ("windows-amd64.zip", "macos-arm64.zip", "macos-amd64.zip", "linux-amd64.tar.gz")
PACKAGES = {f"smsengine-{VERSION}-{platform}" for platform in PLATFORMS}
# The external course pack is reviewed separately from the two projects built here.
HATCHLING = "the-last-hatchling-course.zip"
HATCHLING_SHA256 = "f14296ca4ef1bd989b6346028b7ba52238c6e80f9733cb4635e7f32e5b63a25f"
DOWNLOADS = PROJECTS | PACKAGES | {HATCHLING}
# Published signing requirements are independent of the workflows we can run.
SIGNED_TARGETS = {"linux-amd64": f"smsengine-{VERSION}-linux-amd64.tar.gz"}
SIGNED = set(SIGNED_TARGETS.values())
BASE = f"https://github.com/marciodojr/mastersystem-design/releases/download/{VERSION}/"
PUBLIC = os.environ.get("SITE_RELEASE_DIR")


def project_link(name):
    return BASE + name if PUBLIC else name


def checksums(folder):
    result = {}
    for line in (folder / "SHA256SUMS").read_text(encoding="ascii").splitlines():
        expected, name = line.split("  ")
        if name not in DOWNLOADS or name in result:
            raise ValueError(f"Unexpected release file {name}")
        if sha256((folder / name).read_bytes()).hexdigest() != expected:
            raise ValueError(f"Checksum mismatch for {name}")
        if name == HATCHLING and expected != HATCHLING_SHA256:
            raise ValueError("Course archive differs from the reviewed projects")
        result[name] = expected
    if not PROJECTS.issubset(result) or not PACKAGES.intersection(result):
        raise ValueError("Need both games and at least one verified desktop archive")
    return result


def course_download(doc, selector, verified):
    if HATCHLING not in verified:
        return
    links = doc.select_one(selector)
    link = doc.new_tag("a", href=BASE + HATCHLING, download="")
    link["class"] = "button"
    link.string = "Download Hatchling projects ↓"
    links.insert(0, link)
    label = doc.new_tag("code")
    label.string = "SHA-256  " + verified[HATCHLING]
    links.insert_after(label)


def render_install(doc, output):
    verified = {}
    if PUBLIC:
        verified = checksums(Path(PUBLIC))
        notice = doc.select_one(".notice")
        notice.string = f"SMS Engine {VERSION} · "
        link = doc.new_tag("a", href=BASE + "SHA256SUMS")
        link.string = "SHA-256 checksums for release files"
        notice.append(link)
        for name in sorted(PROJECTS):
            if sha256((output / name).read_bytes()).hexdigest() != verified[name]:
                raise ValueError(f"Published game does not match the guide: {name}")
            game = doc.select_one(f'#play-first a[download][href="{name}"]')
            game["href"] = project_link(name)
            label = doc.new_tag("code")
            label.string = "SHA-256  " + verified[name]
            game.parent.insert_after(label)
    course_download(doc, "#hatchling", verified)
    packages = doc.select(".packages code")
    if {node.text for node in packages} != PACKAGES:
        raise ValueError("Install page and release targets differ")
    for node in packages:
        name = node.text
        if name in verified:
            link = doc.new_tag("a", href=BASE + name)
            link.string = "Download " + name
            node.insert_before(link)
            if name in SIGNED:
                bundle = name + ".sigstore.json"
                if not (Path(PUBLIC) / bundle).is_file():
                    raise ValueError(f"Missing signature bundle for {name}")
                signature = doc.new_tag("a", href=BASE + bundle)
                signature.string = "Signature bundle"
                node.insert_before(signature)
            node.string = "SHA-256  " + verified[name]
        else:
            node.string = name + " · Unavailable"
    return verified
