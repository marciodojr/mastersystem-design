"""Capture a sequence of real SMS Engine window states, then encode one GIF."""

import argparse
from pathlib import Path
import shutil
import subprocess
import tempfile


def run(*args):
    return subprocess.check_output(args, text=True, timeout=120)


def coordinates(*args):
    values = dict(line.split("=", 1) for line in run("xdotool", *args).splitlines())
    return int(values["X"]), int(values["Y"])


def frame(folder, window, pointer=False):
    """Sample a settled state. Only use the target window on an isolated display."""
    if not window.isdecimal() or int(window) <= 0:
        raise ValueError("Pass the decimal SMS Engine window ID from xdotool")
    if "SMS Engine" not in run("xdotool", "getwindowname", window):
        raise ValueError("Expected an SMS Engine window")
    folder.mkdir(parents=True, exist_ok=True)
    number = len(list(folder.glob("frame-*.png"))) + 1
    path = folder / f"frame-{number:04d}.png"
    if path.exists():
        raise FileExistsError(path)
    with tempfile.TemporaryDirectory() as tmp:
        raw = Path(tmp) / "capture.png"
        run("magick", "import", "-silent", "-window", window, "-strip", raw)
        if pointer:
            left, top = coordinates("getwindowgeometry", "--shell", window)
            x, y = coordinates("getmouselocation", "--shell")
            x, y = x - left, y - top
            circle = f"circle {x},{y} {x + 12},{y}"
            run("magick", raw, "-fill", "none", "-stroke", "black", "-strokewidth",
                "4", "-draw", circle, "-stroke", "#FFCC44", "-strokewidth", "2",
                "-draw", circle, path)
        else:
            shutil.copyfile(raw, path)
    return path


def encode(folder, target, delay=100):
    """Keep the first and last frames readable. Never overwrite earlier evidence."""
    frames = sorted(folder.glob("frame-*.png"))
    if len(frames) < 2 or delay < 1:
        raise ValueError("Need at least two frames and a positive delay")
    if target.suffix != ".gif" or target.exists():
        raise ValueError("Choose an unused .gif filename")
    sizes = run("magick", "identify", "-format", "%wx%h\n", *frames).splitlines()
    if len(set(sizes)) != 1:
        raise ValueError("Record each window size as a separate scenario")
    target.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        gif = Path(tmp) / "scenario.gif"
        run("magick", "-delay", str(delay), *frames[:-1], "-delay", str(2 * delay),
            frames[-1], "+dither", "-colors", "256", "-layers", "OptimizeFrame",
            "-loop", "0", gif)
        check_gif(gif)
        with gif.open("rb") as src, target.open("xb") as dst:
            shutil.copyfileobj(src, dst)
    return target


def check_gif(path):
    if path.read_bytes()[:6] not in (b"GIF87a", b"GIF89a"):
        raise ValueError(f"{path} is not a GIF")
    frames = run("magick", path, "-coalesce", "-format", "%#\n", "info:").splitlines()
    if len(set(frames)) < 2:
        raise ValueError(f"{path} needs at least two distinct visible frames")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    snap = commands.add_parser("frame", help="Capture one state on a private X11 display")
    snap.add_argument("folder", type=Path)
    snap.add_argument("window")
    snap.add_argument("--pointer", action="store_true", help="Circle the measured pointer location")
    gif = commands.add_parser("gif", help="Encode the ordered frames for one scenario")
    gif.add_argument("folder", type=Path)
    gif.add_argument("target", type=Path)
    gif.add_argument("--delay", type=int, default=100, help="Frame hold in hundredths of a second")
    args = parser.parse_args()
    if args.command == "frame":
        print(frame(args.folder, args.window, args.pointer))
    else:
        print(encode(args.folder, args.target, args.delay))
