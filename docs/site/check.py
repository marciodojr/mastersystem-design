"""Check the generated course against the original Markdown and media."""
from filecmp import cmp
from pathlib import Path
from zipfile import ZipFile

from bs4 import BeautifulSoup

from build import ARCHIVE, GAME, GUIDE, MARKDOWN, OUTPUT, ROOT, WEBSITE, page_name
from downloads import BASE, GAME_LINK, PUBLIC, checksums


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
        expected_url = WEBSITE + ("" if page.name == "index.html" else page.name)
        if [link.get("href") for link in doc.select('head link[rel="canonical"]')] != [expected_url]:
            raise ValueError(f"{page.name}: expected one canonical URL at {expected_url}")
    install = BeautifulSoup((OUTPUT / "install.html").read_text(encoding="utf-8"), "html.parser")
    downloads = {a["href"] for a in install.select(".packages a, #play-first a[download]")}
    expected_links = {BASE + name for name in checksums(Path(PUBLIC))} if PUBLIC else {ARCHIVE}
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
