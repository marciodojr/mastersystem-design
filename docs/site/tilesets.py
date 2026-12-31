"""Render the static Tile Set catalog and its downloadable sheets."""
from base64 import b64encode
from copy import deepcopy
import json
from pathlib import Path
import re
import shutil
from struct import unpack

from bs4 import BeautifulSoup
from PIL import Image
from downloads import PUBLIC

SITE = Path(__file__).resolve().parent


def read_records(source):
    records = {}
    for path in sorted(source.glob("*/tileset.json")):
        sheet = json.loads(path.read_text(encoding="utf-8"))
        key = sheet.get("id")
        if not isinstance(key, str) or not re.fullmatch(r"[a-z0-9]+(?:-[a-z0-9]+)*", key):
            raise ValueError(f"{path}: expected a lowercase Tile Set ID")
        if key in records:
            raise ValueError(f"{path}: duplicate Tile Set ID {key}")
        if key != path.parent.name:
            raise ValueError(f"{path}: expected a unique lowercase ID matching the folder")
        fields = ["name", "theme", "description", "creator", "license", "download", "scene", "sceneAlt", "sheetAlt"]
        if "interior" in sheet or "interiorAlt" in sheet:
            fields.extend(["interior", "interiorAlt"])
        for field in fields:
            if not isinstance(sheet.get(field), str) or not sheet[field].strip():
                raise ValueError(f"{key}: missing {field}")
        if sheet.get("interior") in (sheet["scene"], sheet["download"]):
            raise ValueError(f"{key}: expected a separate interior PNG")
        if sheet["type"] not in ("Terrain", "Objects") or sheet["license"] != "MIT":
            raise ValueError(f"{key}: unexpected sheet type or license")
        if sheet["tileSize"] != 8 or any(type(sheet.get(k)) is not int or sheet[k] < 1 for k in ("rows", "columns")):
            raise ValueError(f"{key}: invalid tile grid")
        pal = sheet["palette"]
        if (not pal["name"] or pal["slot"] not in (0, 1) or len(pal["colors"]) != 16
                or not all(isinstance(v, int) and 0 <= v < 64 for v in pal["colors"])):
            raise ValueError(f"{key}: invalid SMS palette")
        for group in sheet.get("groups", []):
            if not (0 <= group["x"] < group["x"] + group["width"] <= sheet["columns"]
                    and 0 <= group["y"] < group["y"] + group["height"] <= sheet["rows"]):
                raise ValueError(f"{key}: group outside the sheet")
        records[key] = sheet
    if not records:
        raise ValueError("No Tile Set records found")
    return records


def swatch_rgb(value):
    return tuple((value >> shift & 3) * 85 for shift in (0, 2, 4))


def copy_art(folder, output, filename, size, palette):
    if not re.fullmatch(r"[a-z0-9-]+\.png", filename):
        raise ValueError(f"{folder}: expected a local PNG filename")
    path = folder / filename
    try:
        with Image.open(path, formats=["PNG"]) as image:
            if image.size != size or image.is_animated:
                raise ValueError(f"{path}: expected a single {size} PNG")
            colors = image.convert("RGBA").getcolors(maxcolors=len(palette))
    except OSError as exc:
        raise ValueError(f"{path}: missing or unreadable PNG") from exc
    if colors is None or any(color not in palette for _, color in colors):
        raise ValueError(f"{path}: pixel outside the advertised palette")
    target = Path("tilesets") / folder.name / filename
    (output / target).parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(path, output / target)
    return target.as_posix()


def search_terms(sheet):
    groups = [group["name"] for group in sheet.get("groups", [])]
    return " ".join([sheet["name"], sheet["theme"], sheet["type"], *sheet["tags"], *groups])


def render_sheet(card, detail, sheet, companion, folder, output):
    cols, rows = sheet["columns"], sheet["rows"]
    width, height = cols * 8, rows * 8
    palette = sheet["palette"]
    colors = {(*swatch_rgb(value), 255) for value in palette["colors"]}
    native = copy_art(folder, output, sheet["download"], (width, height), colors)
    if not PUBLIC:
        # File URLs can open a local PNG in the tab even with a download attribute.
        encoded = b64encode((output / native).read_bytes()).decode("ascii")
    scene = copy_art(folder, output, sheet["scene"], (256, 192), colors)
    card["data-theme"] = sheet["theme"]
    card["data-search"] = search_terms(sheet)
    card.select_one(".tile-link")["href"] = f'tileset-{sheet["id"]}.html'
    card.h2.string = detail.h1.string = sheet["name"]
    detail.select_one(".lead").string = sheet["description"]
    for panel in (card, detail):
        panel.select_one(".kicker").string = f'{sheet["theme"]} / {sheet["type"]}'
        panel.select_one(".dimensions").string = f"{cols} × {rows} tiles · {width} × {height} px"
        link = panel.select_one(".get-png")
        link["href"] = native
        link["download"] = sheet["download"]
        if not PUBLIC:
            link["data-local"] = encoded
        link["aria-label"] = f'Download PNG for {sheet["name"]}'
    detail.select_one(".scene").attrs.update(src=scene, alt=sheet["sceneAlt"])
    detail.select_one(".native").attrs.update(src=native, alt=sheet["sheetAlt"], width=width, height=height)
    # A terrain scene shows the joins. The object sheet shows every available pose.
    cover = detail.select_one(".scene" if sheet["type"] == "Terrain" else ".native")
    card.img.attrs.update(src=cover["src"], alt=cover["alt"], loading="lazy")
    detail.select_one(".credits span").string = sheet["creator"]
    detail.select_one(".credits a").string = sheet["license"] + " license"
    if companion:
        if (sheet["theme"] != companion["theme"] or sheet["type"] == companion["type"]
                or sheet["palette"] != companion["palette"]):
            raise ValueError(f'{sheet["id"]}: incompatible companion sheet')
        pair = detail.select_one(".pair a")
        pair["href"] = f'tileset-{companion["id"]}.html'
        pair.string = companion["name"]
    else:
        detail.select_one(".pair").decompose()

    if "interior" in sheet:
        interior = copy_art(folder, output, sheet["interior"], (256, 192), colors)
        detail.select_one(".sheet-hero")["class"].append("two-views")
        detail.select_one(".view-label").string = "Exterior"
        detail.select_one(".interior").attrs.update(src=interior, alt=sheet["interiorAlt"])
        if companion:
            detail.select_one(".credits").insert_before(detail.select_one(".pair").extract())
    else:
        detail.select_one(".interior-view").decompose()

    detail.select_one(".palette").string = f'{palette["name"]} palette · Slot {palette["slot"]}'
    for index, value in enumerate(palette["colors"]):
        rgb = swatch_rgb(value)
        label = f"Ink {index:X} · SMS {value:02X}"
        swatch = detail.new_tag("span", title=label, style=f"background:rgb{rgb}")
        swatch.string = label
        detail.select_one(".swatches").append(swatch)

    if not sheet.get("groups"):
        detail.select_one(".groups").decompose()
        return
    for group in sheet["groups"]:
        row = detail.new_tag("tr")
        values = [group["name"], f'{group["x"]}–{group["x"] + group["width"] - 1}',
                  f'{group["y"]}–{group["y"] + group["height"] - 1}']
        for value in values:
            cell = detail.new_tag("td")
            cell.string = value
            row.append(cell)
        detail.tbody.append(row)
    first = sheet["groups"][0]
    if first.get("places"):
        x, y = first["places"][0]
        where = "the sample map"
        if "interior" in sheet:
            where = "both maps" if [x, y] in first.get("interiorPlaces", []) else "the exterior map"
        detail.select_one(".placement").string = (
            f'To follow {where}, place the top left of {first["name"]} at column {x}, row {y}.')


def import_guide(doc, guide, output):
    # Use the same guide on GitHub and in the extracted website preview.
    for link in guide.select('a[href$="/README.md"]'):
        link["href"] = f'tileset-{Path(link["href"]).parent.name}.html'
    for image in guide.select("img"):
        src = image["src"]
        # Reserve space before scrolling to a route below the fold.
        with (SITE.parent / "tilesets" / src).open("rb") as f:
            image["width"], image["height"] = unpack(">II", f.read(24)[16:])
        if src.startswith("../images/frontend/"):
            name = Path(src).name
            dest = Path("images/frontend") / name
            (output / dest).parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(SITE.parent / "images/frontend" / name, output / dest)
            image["src"] = dest.as_posix()
        else:
            image["src"] = "tilesets/" + src
        image["loading"] = "lazy"

    panel = doc.select_one("#tilesets")
    panel["class"].append("import-guide")
    nav = doc.new_tag("nav", attrs={"aria-label": "Import guide"})
    back = doc.new_tag("a", href="tilesets.html")
    back.string = "← All Tile Sets"
    nav.append(back)
    for heading in guide.select("h2"):
        link = doc.new_tag("a", href="#" + heading["id"])
        link.string = heading.get_text()
        nav.append(link)
    article = doc.new_tag("article")
    article.append(guide)
    panel.extend([nav, article])
    return doc


def pages(shell, source, output):
    records = read_records(source)
    markup = BeautifulSoup((SITE / "tilesets.html").read_text(encoding="utf-8"), "html.parser")
    shell.head.append(shell.new_tag("script", src="tilesets.js", defer=""))
    shutil.copyfile(SITE / "tilesets.js", output / "tilesets.js")
    (output / "tilesets").mkdir(exist_ok=True)
    shutil.copyfile(SITE.parents[1] / "LICENSE", output / "tilesets/LICENSE.txt")

    def page(section):
        doc = deepcopy(shell)
        doc.select_one("#tilesets").extend([section, deepcopy(markup.select_one("#import"))])
        return doc

    catalog = page(markup.select_one("#catalog"))
    template = catalog.select_one(".tile-card").extract()
    for name in sorted({s["theme"] for s in records.values()}):
        option = catalog.new_tag("option", value=name)
        option.string = name
        catalog.select_one("#theme").append(option)
    count = len(records)
    catalog.select_one("#matches").string = f"{count} Tile Set" + ("s" if count != 1 else "")
    for sheet in sorted(records.values(), key=lambda s: (s["theme"], s["type"] != "Terrain", s["name"])):
        key = sheet["id"]
        card = deepcopy(template)
        detail = page(deepcopy(markup.select_one("#sheet")))
        render_sheet(card, detail, sheet, records.get(sheet.get("companion")), source / key, output)
        catalog.select_one(".tile-grid").append(card)
        yield f"tileset-{key}.html", detail, sheet["description"]
    yield "tilesets.html", catalog, "Browse and download free 8 × 8 terrain and object Tile Sets for SMS Engine. Search by theme or object and learn how to import a PNG."
