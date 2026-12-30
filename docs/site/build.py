"""Build the course website from the Red Suns guide."""
import json
import os
import re
import shutil
from pathlib import Path
from urllib.parse import quote, unquote, urlsplit
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

from bs4 import BeautifulSoup
from downloads import ARCHIVE, GAME_LINK, VERSION, render_install
from markdown_it import MarkdownIt

SITE = Path(__file__).resolve().parent
ROOT = SITE.parents[1]
GUIDE = ROOT / "docs/guides/red-suns"
OUTPUT = ROOT / "romkit/build/website"
WEBSITE = "https://omg.xyz.br/"
GAME = ROOT / "romkit/examples/redsuns/complete-game"
REVISION = os.environ.get("SITE_REVISION", VERSION)
REPO = f"https://github.com/marciodojr/mastersystem-design/blob/{REVISION}/"
MARKDOWN = MarkdownIt("commonmark", {"html": False}).enable(["table", "strikethrough"])


def package_game():
    # Only the editable workspace and its license belong in the play-first download.
    manifest = json.loads((GAME / "smsengine.json").read_text(encoding="utf-8"))
    files = ["smsengine.json", "cmd/manifest_assets.go", *manifest["sources"]]
    with ZipFile(OUTPUT / ARCHIVE, "w") as archive:
        for name in sorted(files):
            path = GAME / name
            if name != "smsengine.json" and (path.parent != GAME / "cmd" or path.suffix != ".go"):
                raise ValueError(f"Unexpected game source: {name}")
            archive.writestr(ZipInfo("complete-game/" + name), path.read_bytes(), ZIP_DEFLATED)
        archive.writestr(ZipInfo("complete-game/LICENSE"), (ROOT / "LICENSE").read_bytes(), ZIP_DEFLATED)


def page_name(source):
    return "tutorials.html" if source == "README.md" else Path(source).with_suffix(".html").name


def read_guide(source):
    doc = BeautifulSoup(MARKDOWN.render(source.read_text(encoding="utf-8")), "html.parser")
    # Match the heading fragments already used by the guide on GitHub.
    ids = set()
    for heading in doc.select("h1,h2,h3,h4,h5,h6"):
        slug = re.sub(r"[^\w -]", "", heading.get_text().lower()).replace(" ", "-")
        anchor = slug
        n = 0
        while anchor in ids:
            n += 1
            anchor = f"{slug}-{n}"
        heading["id"] = anchor
        ids.add(anchor)
    for a in doc.select("a[href]"):
        # Keep the repository guide's public links usable in an offline preview.
        if a["href"] == WEBSITE + "install.html":
            a["href"] = "install.html"
            continue
        if a["href"] == WEBSITE + "install.html#play-first":
            a["href"] = GAME_LINK
            a["download"] = ARCHIVE
            continue
        url = urlsplit(a["href"])
        if url.scheme or not url.path:
            continue
        target = (GUIDE / unquote(url.path)).resolve()
        if not target.is_file():
            raise ValueError(f"{source.name}: missing {a['href']}")
        if target.parent == GUIDE and target.suffix == ".md":
            destination = page_name(target.name)
        elif target.is_relative_to(GUIDE):
            continue  # Images and audio keep their subject folders.
        else:
            destination = REPO + quote(target.relative_to(ROOT).as_posix())
        a["href"] = url._replace(path=destination).geturl()
    return doc


def format_lesson(doc):
    for table in doc.select("table"):
        table.wrap(doc.new_tag("div", attrs={"class": "table-scroll", "tabindex": 0}))
    for img in doc.select("img"):
        path = (GUIDE / img["src"]).resolve()
        if not path.is_relative_to(GUIDE / "images") or not path.is_file():
            raise ValueError(f"Missing course image: {img['src']}")
        img["loading"] = "lazy"
        if not img.get("alt"):
            raise ValueError(f"Missing image description: {img['src']}")
        if img["src"].endswith(".gif"):
            # Reserve space so deep links stay put while recordings load.
            with path.open("rb") as f:
                header = f.read(10)
            img["width"] = int.from_bytes(header[6:8], "little")
            img["height"] = int.from_bytes(header[8:10], "little")
            clip = img.wrap(doc.new_tag("details", attrs={"class": "recording"}))
            summary = doc.new_tag("summary")
            summary.string = "recording"
            clip.insert(0, summary)
            if clip.parent.name == "p":
                clip.parent.unwrap()
    for link in doc.select('p a[href$=".wav"]'):
        player = doc.new_tag("audio", src=link["href"], controls="", preload="metadata")
        player["aria-label"] = link.get_text()
        link.find_parent("p").insert_after(player)


def template(layout, section):
    doc = BeautifulSoup(layout, "html.parser")
    for link in doc.select('a[href^="https://github.com/marciodojr/mastersystem-design/blob/main/"]'):
        link["href"] = REPO + link["href"].split("/blob/main/", 1)[1]
    for panel in doc.select("main > section"):
        if panel["id"] != section:
            panel.decompose()
    doc.select_one(f'header nav a[href="{section}.html"]')["aria-current"] = "page"
    return doc


def add_lesson(doc, lesson, name, course):
    def link(label, href):
        a = doc.new_tag("a", href=href)
        a.string = label
        return a

    for href, label in course.items():
        a = link(label, href)
        if href == name:
            a["aria-current"] = "page"
        doc.select_one("aside nav").append(a)
    for h in lesson.select("h2"):
        li = doc.new_tag("li")
        li.append(link(h.get_text(), "#" + h["id"]))
        doc.select_one(".sections ul").append(li)
    if name in course:
        order = list(course)
        i = order.index(name)
        step = "Play first" if i == 0 else f"Lesson {i} of {len(order)-1}"
        previous = order[i - 1] if i else "install.html"
        following = order[(i + 1) % len(order)]
        left = link("← " + course.get(previous, "Install SMS Engine"), previous)
        right = link((course[following] if i + 1 < len(order) else "Course home") + " →", following)
    else:
        step = "Reference"
        parent = next(a["href"] for a in lesson.select("a[href]") if a["href"] in course)
        left = link("← " + course[parent], parent)
        right = link("Course home →", "tutorials.html")
    doc.select_one("#step").string = step
    right["class"] = "button"
    doc.select_one("#paging").extend([left, right])
    format_lesson(lesson)
    doc.select_one("#lesson").append(lesson)


def add_metadata(doc, name):
    canonical = WEBSITE if name == "index.html" else WEBSITE + name
    heading = doc.h1.get_text()
    title = heading if "SMS Engine" in heading else heading + " · SMS Engine"
    if name == "index.html":
        title = "SMS Engine · " + heading.rstrip(".")
    doc.title.string = title
    doc.head.append(doc.new_tag("link", rel="canonical", href=canonical))
    description = {
        "index.html": "Draw, build and play Master System games in one desktop editor and emulator.",
        "install.html": "Download SMS Engine for Windows, macOS or Linux and try the complete Escape the Red Suns game.",
    }.get(name, "Build Escape the Red Suns in SMS Engine, from your first palette to a playable Master System game.")

    def meta(key, value):
        attr = "property" if key.startswith("og:") else "name"
        doc.head.append(doc.new_tag("meta", attrs={attr: key, "content": str(value)}))

    meta("description", description)
    meta("og:site_name", "SMS Engine")
    meta("og:type", "article" if doc.article else "website")
    meta("og:url", canonical)
    meta("og:title", title)
    meta("og:description", description)
    alt = "SMS Engine’s coral, gold and blue stripes above a pixel-art city at sunset."
    for image, width in [("sms-engine.png", 1200), ("sms-engine-square.png", 630)]:
        meta("og:image", WEBSITE + "icons/" + image)
        meta("og:image:type", "image/png")
        meta("og:image:width", width)
        meta("og:image:height", 630)
        meta("og:image:alt", alt)
    meta("twitter:card", "summary_large_image")
    meta("twitter:title", title)
    meta("twitter:description", description)
    meta("twitter:image", WEBSITE + "icons/sms-engine-wide.png")
    meta("twitter:image:alt", alt)


def check_links(pages):
    ids = {name: {tag["id"] for tag in doc.select("[id]")} for name, doc in pages.items()}
    for name, doc in pages.items():
        for tag in doc.select("[src], [href]"):
            href = tag.get("href") or tag["src"]
            url = urlsplit(href)
            if url.scheme:
                continue
            target = unquote(url.path) or name
            if target in pages:
                if not url.fragment or unquote(url.fragment) in ids[target]:
                    continue
            elif not target.endswith(".html") and (OUTPUT / target).is_file():
                continue
            raise ValueError(f"{name}: broken link to {href}")


def main():
    guides = {page_name(p.name): read_guide(p) for p in sorted(GUIDE.glob("*.md"))}
    # Lesson order and labels come from the course table. Other files are references.
    course = {"tutorials.html": "Play first"}
    table = guides["tutorials.html"].select_one("#course + table")
    rows = table.select("tbody tr")
    for row in rows:
        course[row.td.a["href"]] = row.td.get_text().strip()
    if len(course) != len(rows) + 1 or not course.keys() <= guides.keys():
        raise ValueError("Every course row must link to a distinct lesson")

    layout = (SITE / "layout.html").read_text(encoding="utf-8")
    pages = {f"{key}.html": template(layout, key) for key in ("index", "install")}
    pages["index.html"].select_one("#count").string = str(len(course) - 1)
    for name, lesson in guides.items():
        pages[name] = template(layout, "tutorials")
        add_lesson(pages[name], lesson, name, course)

    OUTPUT.mkdir(parents=True, exist_ok=True)
    package_game()
    render_install(pages["install.html"], OUTPUT / ARCHIVE)
    shutil.copyfile(SITE / "website.css", OUTPUT / "website.css")
    shutil.copyfile(SITE / "favicon.ico", OUTPUT / "favicon.ico")
    shutil.copytree(SITE / "icons", OUTPUT / "icons", dirs_exist_ok=True)
    shutil.copyfile(ROOT / "docs/images/frontend/map-1160.png", OUTPUT / "map-1160.png")
    for folder in ("images", "audio"):
        shutil.copytree(GUIDE / folder, OUTPUT / folder, dirs_exist_ok=True)
    check_links(pages)
    for name, doc in pages.items():
        add_metadata(doc, name)
        (OUTPUT / name).write_text(str(doc), encoding="utf-8")
    print(f"Built and checked {len(pages)} pages. Open {OUTPUT / 'index.html'}")


if __name__ == "__main__":
    main()
