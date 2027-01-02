"""Check the generated website against the original guides, downloads and media."""
from base64 import b64decode
from filecmp import cmp
from pathlib import Path
from struct import unpack
import xml.etree.ElementTree as ET
from zipfile import ZipFile

from bs4 import BeautifulSoup

from build import COURSES, MARKDOWN, OUTPUT, ROOT, WEBSITE, page_url
from downloads import BASE, HATCHLING, PUBLIC, SIGNED, checksums
from tilesets import read_records, search_terms


def check_brand(doc, page):
    url = page_url(page.relative_to(OUTPUT).as_posix())
    if [link.get("href") for link in doc.select('head link[rel="canonical"]')] != [url]:
        raise ValueError(f"{page.name}: expected one canonical URL at {url}")
    if not doc.select_one('header .brand img[src="icons/icon-32.png"]'):
        raise ValueError(f"{page.name}: missing SMS Engine mark")
    if not doc.select_one('header nav a[href="tilesets.html"]'):
        raise ValueError(f"{page.name}: missing Tile Sets navigation")
    if not doc.select_one('header nav a[href="videos.html"]'):
        raise ValueError(f"{page.name}: missing Videos navigation")
    if not doc.select_one('footer a[href="install.html#code-signing-policy"]'):
        raise ValueError(f"{page.name}: missing code signing policy link")

    def contents(key):
        attr = "property" if key.startswith("og:") else "name"
        return [m["content"] for m in doc.head.select(f'meta[{attr}="{key}"]')]

    if contents("og:url") != [url] or contents("twitter:card") != ["summary_large_image"]:
        raise ValueError(f"{page.name}: wrong sharing URL or card type")
    for prefix in ("og", "twitter"):
        if contents(prefix + ":title") != [doc.title.string] or not contents(prefix + ":description"):
            raise ValueError(f"{page.name}: incomplete {prefix} metadata")
    for key, sizes in [("og:image", [(1200, 630), (630, 630)]), ("twitter:image", [(1200, 600)])]:
        images = contents(key)
        if len(images) != len(sizes) or len(contents(key + ":alt")) != len(sizes):
            raise ValueError(f"{page.name}: missing {key} or alt text")
        for image, size in zip(images, sizes):
            if not image.startswith(WEBSITE + "icons/"):
                raise ValueError(f"{page.name}: expected a public preview URL, got {image}")
            check_png(image.removeprefix(WEBSITE), size)
    for axis, expected in [("width", ["1200", "630"]), ("height", ["630", "630"])]:
        if contents("og:image:" + axis) != expected:
            raise ValueError(f"{page.name}: incorrect Open Graph {axis}")
    for size in (16, 32, 48, 180, 192, 512):
        rel = "apple-touch-icon" if size == 180 else "icon"
        link = doc.head.select_one(f'link[rel="{rel}"][sizes="{size}x{size}"]')
        if not link:
            raise ValueError(f"{page.name}: missing {size}px icon")
        check_png(link["href"], (size, size))
    if not doc.head.select_one('link[rel="icon"][href="favicon.ico"]'):
        raise ValueError(f"{page.name}: missing favicon")
    return url


def check_sitemap(urls):
    ns = "{http://www.sitemaps.org/schemas/sitemap/0.9}"
    root = ET.parse(OUTPUT / "sitemap.xml").getroot()
    if root.tag != ns + "urlset":
        raise ValueError("Expected a sitemap urlset")
    found = set()
    for entry in root:
        locations = entry.findall(ns + "loc")
        if entry.tag != ns + "url" or len(locations) != 1 or not locations[0].text:
            raise ValueError("Expected one loc per sitemap URL")
        url = locations[0].text
        if url in found:
            raise ValueError(f"Duplicate sitemap URL: {url}")
        found.add(url)
    if found != urls:
        raise ValueError(f"Sitemap mismatch. Missing {sorted(urls - found)}, extra {sorted(found - urls)}")
    robots = (OUTPUT / "robots.txt").read_text(encoding="utf-8").splitlines()
    if robots != ["User-agent: *", "Allow: /", "", f"Sitemap: {WEBSITE}sitemap.xml"]:
        raise ValueError("robots.txt must allow crawling and point to the public sitemap")


def check_signing_policy(doc):
    policy = doc.select_one("#install > #code-signing-policy")
    if not policy or not policy.find("h2", string="Code signing policy"):
        raise ValueError("The Install page needs a visible code signing policy")
    for name, url in (("SignPath.io", "https://about.signpath.io/"),
                      ("SignPath Foundation", "https://signpath.org/")):
        if not policy.find("a", href=url, string=name):
            raise ValueError(f"Missing {name} signing credit")


def check_png(name, size):
    with (OUTPUT / name).open("rb") as file:
        header = file.read(24)
    if header[:8] != b"\x89PNG\r\n\x1a\n" or unpack(">II", header[16:]) != size:
        raise ValueError(f"{name}: expected a {size} PNG")


def check_import_links(doc, name):
    # A link to another valid section passes the general broken-link check.
    routes = ("from-a-png", "from-the-library", "reuse-a-sheet-in-another-project")
    for anchor in routes:
        target = f"import-tilesets.html#{anchor}"
        if not doc.select_one(f'#import a[href="{target}"]'):
            raise ValueError(f"{name}: missing import guide link to {anchor}")


def check_catalog(source):
    records = read_records(source)
    catalog = BeautifulSoup((OUTPUT / "tilesets.html").read_text(encoding="utf-8"), "html.parser")
    cards = catalog.select(".tile-card")
    expected = {f"tileset-{key}.html" for key in records}
    links = [card.select_one("a.tile-link[href]") for card in cards]
    if len(cards) != len(records) or {a["href"] for a in links if a} != expected:
        raise ValueError("Catalog and Tile Set records differ")
    check_import_links(catalog, "tilesets.html")
    if not cmp(OUTPUT / "tilesets/LICENSE.txt", ROOT / "LICENSE", shallow=False):
        raise ValueError("Missing or incorrect Tile Set license")
    descriptions = {catalog.select_one('meta[name="description"]')["content"]}
    for card, detail_link in zip(cards, links, strict=True):
        name = detail_link["href"]
        key = name.removeprefix("tileset-").removesuffix(".html")
        record = records[key]
        doc = BeautifulSoup((OUTPUT / name).read_text(encoding="utf-8"), "html.parser")
        check_import_links(doc, name)
        if (card.has_attr("hidden") or not detail_link.find("h2", string=record["name"])
                or not doc.find("h1", string=record["name"])):
            raise ValueError(f"{key}: hidden or mislabeled Tile Set")
        companion = records.get(record.get("companion"))
        pair = doc.select_one(".pair a")
        if companion:
            if (companion.get("companion") != key or not pair or pair.string != companion["name"]
                    or pair.get("href") != f'tileset-{companion["id"]}.html'):
                raise ValueError(f"{key}: incorrect companion link")
        elif pair:
            raise ValueError(f"{key}: unexpected companion link")
        if card["data-theme"] != record["theme"] or card["data-search"] != search_terms(record):
            raise ValueError(f"{key}: stale search data")
        description = doc.select_one('meta[name="description"]')["content"]
        if description != record["description"] or description in descriptions:
            raise ValueError(f"{key}: expected a unique sheet description")
        descriptions.add(description)
        images = [(".native", "download", "sheetAlt"), (".scene", "scene", "sceneAlt")]
        if "interior" in record:
            images.append((".interior", "interior", "interiorAlt"))
        if len(doc.select(".sheet-hero figure")) != len(images) - 1:
            raise ValueError(f"{key}: unexpected sample map count")
        for tag, field, alt in images:
            img = doc.select_one(tag)
            if (not img or img.get("alt") != record[alt]
                    or not cmp(OUTPUT / img["src"], source / key / record[field], shallow=False)):
                raise ValueError(f"{key}: missing description or changed {field} image")
        cover = doc.select_one(".scene" if record["type"] == "Terrain" else ".native")
        if not card.img or any(card.img.get(attr) != cover[attr] for attr in ("src", "alt")):
            raise ValueError(f"{key}: incorrect catalog preview")
        for panel in (card, doc):
            link = panel.select_one("a[download]")
            if (not link or link.get("href") != doc.select_one(".native")["src"]
                    or link["download"] != record["download"]):
                raise ValueError(f"{key}: download must use the native PNG")
            if not PUBLIC and b64decode(link["data-local"], validate=True) != (OUTPUT / link["href"]).read_bytes():
                raise ValueError(f"{key}: incorrect offline download")
    return len(records)


def check_import_guide():
    source = ROOT / "docs/tilesets"
    original = BeautifulSoup(MARKDOWN.render((source / "README.md").read_text(encoding="utf-8")), "html.parser")
    page = BeautifulSoup((OUTPUT / "import-tilesets.html").read_text(encoding="utf-8"), "html.parser")
    if list(page.article.stripped_strings) != list(original.stripped_strings):
        raise ValueError("Tile Set import instructions differ from the guide")
    expected = []
    for link in original.select("a[href]"):
        href = link["href"]
        if href.endswith("/README.md"):
            href = f"tileset-{Path(href).parent.name}.html"
        expected.append(href)
    if [link["href"] for link in page.article.select("a[href]")] != expected:
        raise ValueError("Tile Set import links differ from the guide")
    for before, after in zip(original.select("img"), page.article.select("img"), strict=True):
        if (not after.get("alt") or before["alt"] != after["alt"]
                or not cmp(source / before["src"], OUTPUT / after["src"], shallow=False)):
            raise ValueError(f"Tile Set tutorial illustration changed: {before['src']}")


def check_lesson(game, source):
    path = OUTPUT / game.page(source.name)
    lesson = BeautifulSoup(path.read_text(encoding="utf-8"), "html.parser").select_one("#lesson")
    original = BeautifulSoup(MARKDOWN.render(source.read_text(encoding="utf-8")), "html.parser")

    if lesson.select("code.language-sh, code.language-bash, code.language-powershell"):
        raise ValueError(f"{source.name}: keep shell instructions in the contributor example")
    for a in lesson.select("a[href]"):
        if a["href"].endswith((".json", ".zip", ".go", ".sms")):
            if source.name != "README.md" or a["href"] != game.download:
                raise ValueError(f"{source.name}: unexpected course dependency {a['href']}")
    if source.name == "README.md" and not lesson.find("a", href=game.download):
        raise ValueError("Play first is missing the complete project download")

    # Ignore the website's playback controls when comparing the reader's text.
    for summary in lesson.select(".recording summary"):
        summary.decompose()
    if list(lesson.stripped_strings) != list(original.stripped_strings):
        raise ValueError(f"{source.name}: lesson text changed during rendering")
    for selector in ("pre", "table", "ol", "ul", "a"):
        if [t.text for t in lesson.select(selector)] != [t.text for t in original.select(selector)]:
            raise ValueError(f"{source.name}: {selector} content changed during rendering")
    if len(lesson.select(".recording img")) != len(original.select('img[src$=".gif"]')):
        raise ValueError(f"{source.name}: missing recording controls")
    for attr in ("src", "alt"):
        expected = [game.media(t[attr]) if attr == "src" else t[attr] for t in original.select("img")]
        if [t[attr] for t in lesson.select("img")] != expected:
            raise ValueError(f"{source.name}: image {attr} changed during rendering")


def check_videos(doc, names):
    from urllib.parse import parse_qs, urlsplit

    playlist = urlsplit(doc.select_one("#playlist")["href"])
    query = parse_qs(playlist.query)
    if (playlist.scheme, playlist.netloc, playlist.path) != ("https", "www.youtube.com", "/playlist") or "list" not in query:
        raise ValueError("Missing YouTube playlist")
    episodes = doc.select(".episodes a")
    topics = [a.select_one(".topic").text for a in episodes]
    if topics != ["Palettes", "Tiles", "Sprites", "Entities", "Maps", "Sounds", "Emulator", "Logs", "Go programming"]:
        raise ValueError("Episodes must follow workspace order through the Go finale")
    seen = set()
    for i, link in enumerate(episodes, 1):
        url = urlsplit(link["href"])
        fields = parse_qs(url.query)
        video = fields.get("v", [""])[0]
        if ((url.scheme, url.netloc, url.path) != ("https", "www.youtube.com", "/watch")
                or fields.get("list") != query["list"] or len(video) != 11 or video in seen
                or link.select_one(".number").text != f"{i:02d}"):
            raise ValueError(f"Invalid YouTube link for episode {i}")
        seen.add(video)
    expected = [BASE + HATCHLING] if HATCHLING in names else []
    if [a["href"] for a in doc.select("#projects a[download]")] != expected:
        raise ValueError("Missing or unverified Hatchling project download")


if __name__ == "__main__":
    urls = set()
    for page in OUTPUT.rglob("*.html"):
        doc = BeautifulSoup(page.read_text(encoding="utf-8"), "html.parser")
        urls.add(check_brand(doc, page))
    check_sitemap(urls)
    print(f"Sitemap and robots.txt match {len(urls)} canonical pages.")
    count = check_catalog(ROOT / "docs/tilesets")
    check_import_guide()
    print(f"Catalog, search data and {count} Tile Set downloads match the records.")
    install = BeautifulSoup((OUTPUT / "install.html").read_text(encoding="utf-8"), "html.parser")
    check_signing_policy(install)
    names = set()
    downloads = {a["href"] for a in install.select(".packages a, a[download]")}
    expected_links = {game.download for game in COURSES}
    if PUBLIC:
        names = set(checksums(Path(PUBLIC)))
        expected_links.update(BASE + name for name in names)
        expected_links.update(BASE + name + ".sigstore.json" for name in names & SIGNED)
    videos = BeautifulSoup((OUTPUT / "videos.html").read_text(encoding="utf-8"), "html.parser")
    check_videos(videos, names)
    if downloads != expected_links:
        raise ValueError("Missing or unverified Install downloads")
    for game in COURSES:
        expected = {f"{game.folder}/smsengine.json": game.project / "smsengine.json",
                    f"{game.folder}/LICENSE": ROOT / "LICENSE"}
        expected.update({f"{game.folder}/cmd/{p.name}": p for p in (game.project / "cmd").glob("*.go")})
        for name, path in game.overrides:
            expected[f"{game.folder}/{name}"] = path
        with ZipFile(OUTPUT / game.archive) as archive:
            if sorted(archive.namelist()) != sorted(expected):
                raise ValueError(f"Unexpected project files in {game.archive}")
            for name, path in expected.items():
                if archive.read(name) != path.read_bytes():
                    raise ValueError(f"Project file changed in archive: {name}")
        for source in game.guide.glob("*.md"):
            check_lesson(game, source)
        for folder in ("images", "audio"):
            for source in (game.guide / folder).rglob("*"):
                if source.is_file() and not cmp(source, OUTPUT / game.media(source.relative_to(game.guide)), shallow=False):
                    raise ValueError(f"Media changed during build: {source}")
        print(f"{game.title} content, project and media match the guide.")
