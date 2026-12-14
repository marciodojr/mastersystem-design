"""Inspect editable Grimoires patterns and their manifest references without building."""

import argparse
import json
from pathlib import Path


PROJECT = Path(__file__).resolve().parents[4] / "romkit/examples/grimoires/smsengine.json"


def inspect(project, args):
    patterns = project["tiles"]["tiles"]
    ids = [entry["id"] for entry in project["tiles"]["catalog"]["slots"]]
    rooms = {project["roomId"]: project}
    rooms.update({r["id"]: r for r in project.get("rooms", [])})
    actors = project["actorLibrary"]
    sprites = {s["id"]: s for s in actors.get("sprites", [])}
    animations = {a["id"]: a for a in actors.get("animations", [])}
    selected = []
    if args.cell:
        room, x, y = args.cell
        x, y = int(x), int(y)
        if room not in rooms or not (0 <= x < 32 and 0 <= y < 24):
            raise ValueError("expected a room name and a cell within (0, 0)–(31, 23)")
        for layer in ("tilemap", "scenery"):
            cells = rooms[room].get(layer)
            if cells and (cell := cells[y][x]):
                selected.append(ids.index(cell["tileId"]))
                print(layer, cell)
    elif args.sprite is not None or args.animation is not None:
        poses = [args.sprite]
        if args.animation is not None:
            animation = animations[args.animation]
            poses = [f["sprite"] for f in animation["frames"]]
            print(args.animation, "loop", animation.get("loop", False), animation["frames"])
        for name in dict.fromkeys(poses):
            sprite = sprites[name]
            print(name, "origin", sprite.get("originX", 0), sprite.get("originY", 0),
                  "parts", sprite["parts"])
            selected.extend(p["tile"] for p in sprite["parts"])
    elif args.tile_id is not None:
        selected.append(ids.index(args.tile_id))
    else:
        selected.append(args.slot)

    palettes = project["palettes"]
    by_id = {p["id"]: p for p in palettes["assets"]}
    for index, identity in enumerate(palettes["slots"]):
        palette = by_id[identity]
        print("palette", index, palette["name"], palette["colors"])
    for slot in dict.fromkeys(selected):
        if not 0 <= slot < len(patterns):
            raise ValueError(f"slot outside 0–{len(patterns) - 1}")
        print(f"slot {slot}, tileId {ids[slot]}, indices in hex")
        pixels = "".join(format(i, "x") for i in patterns[slot])
        print(" ".join(pixels[i:i + 8] for i in range(0, 64, 8)))
        for name, room in rooms.items():
            for layer in ("tilemap", "scenery"):
                uses = [(x, y) for y, row in enumerate(room.get(layer, []))
                        for x, cell in enumerate(row) if cell and cell["tileId"] == ids[slot]]
                if uses:
                    print(name, layer, len(uses), "cells, first few", uses[:5])
        users = [name for name, sprite in sprites.items()
                 if any(part["tile"] == slot for part in sprite["parts"])]
        if users:
            print("sprites", *users)
            for name, anim in animations.items():
                if any(f["sprite"] in users for f in anim["frames"]):
                    print("animation", name)
    print("Manifest references only. Check cmd/main.go for runtime uses.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    lookup = parser.add_mutually_exclusive_group(required=True)
    lookup.add_argument("--cell", nargs=3, metavar=("ROOM", "COLUMN", "ROW"),
                        help="base and scenery at zero-based column and row")
    lookup.add_argument("--slot", type=int, help="zero-based pattern index")
    lookup.add_argument("--tile-id", type=int, help="persistent catalog ID")
    lookup.add_argument("--sprite", help="sprite ID in the actor library")
    lookup.add_argument("--animation", help="animation ID in the actor library")
    args = parser.parse_args()
    try:
        inspect(json.loads(PROJECT.read_text()), args)
    except (KeyError, ValueError, OSError) as error:
        parser.error(f"cannot resolve artwork in {PROJECT.name}: {error}")
