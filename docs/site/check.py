"""Check the generated course against the original Markdown and media."""
from filecmp import cmp
from pathlib import Path
from struct import unpack
from zipfile import ZipFile

from bs4 import BeautifulSoup

from build import ARCHIVE, GAME, GUIDE, MARKDOWN, OUTPUT, ROOT, WEBSITE, page_name
from downloads import BASE, GAME_LINK, PUBLIC, SIGNED, checksums


def check_brand(doc, page):
    url = WEBSITE + ("" if page.name == "index.html" else page.name)
    if [link.get("href") for link in doc.select('head link[rel="canonical"]')] != [url]:
        raise ValueError(f"{page.name}: expected one canonical URL at {url}")
    if not doc.select_one('header .brand img[src="icons/icon-32.png"]'):
        raise ValueError(f"{page.name}: missing SMS Engine mark")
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


def check_lesson(source):
    path = OUTPUT / page_name(source.name)
    lesson = BeautifulSoup(path.read_text(encoding="utf-8"), "html.parser").select_one("#lesson")
    original = BeautifulSoup(MARKDOWN.render(source.read_text(encoding="utf-8")), "html.parser")

    if lesson.select("code.language-sh, code.language-bash, code.language-powershell"):
        raise ValueError(f"{source.name}: keep shell instructions in the contributor example")
    for a in lesson.select("a[href]"):
        if a["href"].endswith((".json", ".zip", ".go", ".sms")):
            if source.name != "README.md" or a["href"] != GAME_LINK:
                raise ValueError(f"{source.name}: unexpected course dependency {a['href']}")
    if source.name == "README.md" and not lesson.find("a", href=GAME_LINK):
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
        if [t[attr] for t in lesson.select("img")] != [t[attr] for t in original.select("img")]:
            raise ValueError(f"{source.name}: image {attr} changed during rendering")


if __name__ == "__main__":
    for page in OUTPUT.glob("*.html"):
        doc = BeautifulSoup(page.read_text(encoding="utf-8"), "html.parser")
        check_brand(doc, page)
    install = BeautifulSoup((OUTPUT / "install.html").read_text(encoding="utf-8"), "html.parser")
    check_signing_policy(install)
    downloads = {a["href"] for a in install.select(".packages a, #play-first a[download]")}
    expected_links = {ARCHIVE}
    if PUBLIC:
        names = set(checksums(Path(PUBLIC)))
        expected_links = {BASE + name for name in names}
        expected_links.update(BASE + name + ".sigstore.json" for name in names & SIGNED)
    if downloads != expected_links:
        raise ValueError("Missing or unverified Install downloads")
    expected = {"complete-game/smsengine.json": GAME / "smsengine.json",
                "complete-game/LICENSE": ROOT / "LICENSE"}
    expected.update({f"complete-game/cmd/{p.name}": p for p in (GAME / "cmd").glob("*.go")})
    with ZipFile(OUTPUT / ARCHIVE) as archive:
        if sorted(archive.namelist()) != sorted(expected):
            raise ValueError("Play first must include exactly the complete game and license")
        for name, path in expected.items():
            if archive.read(name) != path.read_bytes():
                raise ValueError(f"Project file changed in archive: {name}")
    for source in GUIDE.glob("*.md"):
        check_lesson(source)
    for folder in ("images", "audio"):
        for source in (GUIDE / folder).rglob("*"):
            if source.is_file() and not cmp(source, OUTPUT / source.relative_to(GUIDE), shallow=False):
                raise ValueError(f"Media changed during build: {source}")
    print("Course content and media match the Markdown guide.")
