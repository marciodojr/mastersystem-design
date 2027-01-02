"""Build the SMS Engine website from the game guides and Tile Set records."""
from dataclasses import dataclass
import json
import os
import re
import shutil
import xml.etree.ElementTree as ET
from pathlib import Path
from urllib.parse import quote, unquote, urlsplit
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

from bs4 import BeautifulSoup
from downloads import RED_ARCHIVE, TIDE_ARCHIVE, VERSION, course_download, project_link, render_install
from markdown_it import MarkdownIt
import tilesets

SITE = Path(__file__).resolve().parent
ROOT = SITE.parents[1]
OUTPUT = ROOT / "romkit/build/website"
WEBSITE = "https://omg.xyz.br/"
REVISION = os.environ.get("SITE_REVISION", VERSION)
REPO = f"https://github.com/marciodojr/mastersystem-design/blob/{REVISION}/"
MARKDOWN = MarkdownIt("commonmark", {"html": False}).enable(["table", "strikethrough"])


@dataclass(frozen=True)
class Course:
    title: str
    guide: Path
    project: Path
    archive: str
    folder: str
    download_source: str
    home: str
    description: str
    prefix: str = ""
    # The Tidewatch finale reuses the starter's sources with two saved lesson files.
    overrides: tuple[tuple[str, Path], ...] = ()

    def source(self, name):
        return dict(self.overrides).get(name, self.project / name)

    def page(self, source):
        if source == "README.md":
            return self.home
        return self.prefix + Path(source).with_suffix(".html").name

    def media(self, path):
        return f"{self.guide.name}/{path}" if self.prefix else str(path)

    @property
    def download(self):
        return project_link(self.archive)


RED = Course("Escape the Red Suns", ROOT / "docs/guides/red-suns",
             ROOT / "romkit/examples/redsuns/complete-game", RED_ARCHIVE, "complete-game",
             WEBSITE + "install.html#play-first", "tutorials.html",
             "Build Escape the Red Suns in SMS Engine, from your first palette to a playable Master System game.")
TIDE_CHECKPOINTS = ROOT / "romkit/examples/tidewatch/checkpoints"
TIDE = Course("Tidewatch", ROOT / "docs/guides/tidewatch",
              ROOT / "romkit/examples/tidewatch/starter", TIDE_ARCHIVE, "Tidewatch-complete",
              "../../../romkit/examples/tidewatch/README.md", "tidewatch.html",
              "Defend three shores through 30 waves with six towers, 24 upgrades and 18 items.", "tidewatch-",
              (("smsengine.json", TIDE_CHECKPOINTS / "06-fleet.json"),
               ("cmd/opening.go", TIDE_CHECKPOINTS / "07-opening.go.txt")))
COURSES = (RED, TIDE)


def package_game(game):
    # Only the editable workspace and its license belong in the play-first download.
    manifest = json.loads(game.source("smsengine.json").read_text(encoding="utf-8"))
    files = ["smsengine.json", "cmd/manifest_assets.go", *manifest["sources"]]
    with ZipFile(OUTPUT / game.archive, "w") as archive:
        for name in sorted(files):
            path = game.project / name
            if name != "smsengine.json" and (path.parent != game.project / "cmd" or path.suffix != ".go"):
                raise ValueError(f"Unexpected game source: {name}")
            archive.writestr(ZipInfo(f"{game.folder}/{name}"), game.source(name).read_bytes(), ZIP_DEFLATED)
        archive.writestr(ZipInfo(f"{game.folder}/LICENSE"), (ROOT / "LICENSE").read_bytes(), ZIP_DEFLATED)


def read_markdown(source):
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
    return doc


def read_guide(game, source):
    doc = read_markdown(source)
    for a in doc.select("a[href]"):
        # Keep the repository guide's public links usable in an offline preview.
        if a["href"] == WEBSITE + "install.html":
            a["href"] = "install.html"
            continue
        if a["href"] == game.download_source:
            a["href"] = game.download
            a["download"] = game.archive
            continue
        url = urlsplit(a["href"])
        if url.scheme or not url.path:
            continue
        target = (game.guide / unquote(url.path)).resolve()
        if not target.is_file():
            raise ValueError(f"{source.name}: missing {a['href']}")
        if target.parent == game.guide and target.suffix == ".md":
            destination = game.page(target.name)
        elif target.is_relative_to(game.guide):
            destination = game.media(target.relative_to(game.guide))
        else:
            destination = REPO + quote(target.relative_to(ROOT).as_posix())
        a["href"] = url._replace(path=destination).geturl()
    return doc


def format_lesson(game, doc):
    for table in doc.select("table"):
        table.wrap(doc.new_tag("div", attrs={"class": "table-scroll", "tabindex": 0}))
    for img in doc.select("img"):
        path = (game.guide / img["src"]).resolve()
        if not path.is_relative_to(game.guide / "images") or not path.is_file():
            raise ValueError(f"Missing course image: {img['src']}")
        img["src"] = game.media(img["src"])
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


def add_lesson(doc, lesson, name, course, game):
    def link(label, href):
        a = doc.new_tag("a", href=href)
        a.string = label
        return a

    doc.select_one(".syllabus > summary").string = game.title
    if game == TIDE:
        doc.select_one(".source-note").string = "Seven lessons and a 30-wave campaign. Choose Tidewatch on Welcome to set up your own Practice project."
    for other in COURSES:
        if other != game:
            doc.select_one("aside").insert(0, link("Switch to " + other.title + " →", other.home))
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
        right = link("Course home →", game.home)
    doc.select_one("#step").string = step
    right["class"] = "button"
    doc.select_one("#paging").extend([left, right])
    format_lesson(game, lesson)
    doc.select_one("#lesson").append(lesson)


def page_url(name):
    return WEBSITE if name == "index.html" else WEBSITE + quote(name)


def add_metadata(doc, name, description):
    canonical = page_url(name)
    heading = doc.h1.get_text()
    title = heading if "SMS Engine" in heading else heading + " · SMS Engine"
    if name == "index.html":
        title = "SMS Engine · " + heading.rstrip(".")
    elif name == "tilesets.html":
        title = "Master System Tile Sets · SMS Engine"
    elif name.startswith("tileset-"):
        title = heading + " Tile Set · SMS Engine"
    doc.title.string = title
    doc.head.append(doc.new_tag("link", rel="canonical", href=canonical))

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


def write_pages(pages):
    # Retire old generated pages when a lesson is renamed in a local preview.
    for path in OUTPUT.rglob("*.html"):
        name = path.relative_to(OUTPUT).as_posix()
        if name not in pages:
            old = BeautifulSoup(path.read_text(encoding="utf-8"), "html.parser")
            if (old.find("link", rel="canonical", href=page_url(name))
                    and old.select_one('meta[property="og:site_name"][content="SMS Engine"]')):
                path.unlink()

    sitemap = ET.Element("urlset", xmlns="http://www.sitemaps.org/schemas/sitemap/0.9")
    for name in sorted(pages, key=page_url):
        path = OUTPUT / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(str(pages[name]), encoding="utf-8")
        entry = ET.SubElement(sitemap, "url")
        ET.SubElement(entry, "loc").text = page_url(name)
    ET.indent(sitemap)
    ET.ElementTree(sitemap).write(OUTPUT / "sitemap.xml", encoding="utf-8", xml_declaration=True)
    (OUTPUT / "robots.txt").write_text(
        f"User-agent: *\nAllow: /\n\nSitemap: {WEBSITE}sitemap.xml\n", encoding="utf-8", newline="\n")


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


def read_course(game):
    guides = {game.page(p.name): read_guide(game, p) for p in sorted(game.guide.glob("*.md"))}
    # Lesson order and labels come from the course table. Other files are references.
    course = {game.home: "Play first"}
    table = guides[game.home].select_one("#course + table")
    rows = table.select("tbody tr")
    for row in rows:
        course[row.td.a["href"]] = row.td.get_text().strip()
    if len(course) != len(rows) + 1 or not course.keys() <= guides.keys():
        raise ValueError("Every course row must link to a distinct lesson")

    return guides, course


def render_videos(doc, verified):
    source = ROOT / "docs/guides/workspace-help/the-last-hatchling.md"
    guide = read_markdown(source)
    doc.select_one("#guide")["href"] = REPO + source.relative_to(ROOT).as_posix()
    doc.select_one("#playlist")["href"] = guide.select_one('a[href*="youtube.com/playlist"]')["href"]
    videos = guide.select('a[href*="youtube.com/watch"]')
    rows = guide.select_one("#series-at-a-glance").find_next("table").select("tbody tr")
    for row, video in zip(rows, videos, strict=True):
        episode, duration, workspace, _ = [cell.get_text() for cell in row.select("td")]
        number, title = episode.split(" · ")
        item = doc.new_tag("li", id="episode-" + number)
        link = doc.new_tag("a", href=video["href"])
        link["aria-label"] = f"{episode}, {workspace}, {duration} on YouTube"
        for role, text in (("number", number), ("topic", workspace), ("name", title), ("length", duration)):
            span = doc.new_tag("span", attrs={"class": role})
            span.string = text
            link.append(span)
        item.append(link)
        doc.select_one(".episodes").append(item)
    course_download(doc, "#projects .links", verified)


def main():
    layout = (SITE / "layout.html").read_text(encoding="utf-8")
    pages = {f"{key}.html": template(layout, key) for key in ("index", "install", "videos")}
    OUTPUT.mkdir(parents=True, exist_ok=True)
    descriptions = {
        "index.html": "Draw, build and play Master System games in one desktop editor and emulator.",
        "videos.html": "Build The Last Hatchling with Pip in nine YouTube tutorials, from the first palette to a playable Master System game in Go.",
        "install.html": "Download SMS Engine for Windows, macOS or Linux and try the complete Escape the Red Suns game.",
        "import-tilesets.html": "Import a PNG or copy a Tile Set from the SMS Engine library. Check colors, place a named group in Map and reuse it in another project.",
    }
    guide = read_markdown(ROOT / "docs/tilesets/README.md")
    pages["import-tilesets.html"] = tilesets.import_guide(template(layout, "tilesets"), guide, OUTPUT)
    for name, doc, description in tilesets.pages(template(layout, "tilesets"), ROOT / "docs/tilesets", OUTPUT):
        pages[name] = doc
        descriptions[name] = description
    for game in COURSES:
        guides, course = read_course(game)
        if game == RED:
            pages["index.html"].select_one("#count").string = str(len(course) - 1)
        for name, lesson in guides.items():
            if name in pages:
                raise ValueError(f"Duplicate course URL: {name}")
            descriptions[name] = game.description
            pages[name] = template(layout, "tutorials")
            add_lesson(pages[name], lesson, name, course, game)
        for folder in ("images", "audio"):
            if (game.guide / folder).is_dir():
                shutil.copytree(game.guide / folder, OUTPUT / game.media(folder), dirs_exist_ok=True)
        package_game(game)
    verified = render_install(pages["install.html"], OUTPUT)
    render_videos(pages["videos.html"], verified)
    shutil.copyfile(SITE / "hatchling.webp", OUTPUT / "hatchling.webp")
    shutil.copyfile(SITE / "website.css", OUTPUT / "website.css")
    shutil.copyfile(SITE / "favicon.ico", OUTPUT / "favicon.ico")
    shutil.copytree(SITE / "icons", OUTPUT / "icons", dirs_exist_ok=True)
    shutil.copyfile(ROOT / "docs/images/frontend/map-1160.png", OUTPUT / "map-1160.png")
    check_links(pages)
    for name, doc in pages.items():
        add_metadata(doc, name, descriptions[name])
    write_pages(pages)
    print(f"Built and checked {len(pages)} pages. Open {OUTPUT / 'index.html'}")


if __name__ == "__main__":
    main()
