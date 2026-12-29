"""Check the generated course against the original Markdown and media."""
from filecmp import cmp

from bs4 import BeautifulSoup

from build import GUIDE, MARKDOWN, OUTPUT, page_name


def check_lesson(source):
    path = OUTPUT / page_name(source.name)
    lesson = BeautifulSoup(path.read_text(encoding="utf-8"), "html.parser").select_one("#lesson")
    original = BeautifulSoup(MARKDOWN.render(source.read_text(encoding="utf-8")), "html.parser")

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
    for source in GUIDE.glob("*.md"):
        check_lesson(source)
    for folder in ("images", "audio"):
        for source in (GUIDE / folder).rglob("*"):
            if source.is_file() and not cmp(source, OUTPUT / source.relative_to(GUIDE), shallow=False):
                raise ValueError(f"Media changed during build: {source}")
    print("Course content and media match the Markdown guide.")
