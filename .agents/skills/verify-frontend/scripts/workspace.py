"""Check the real Palettes, Tiles and Import views on a private Linux Xvfb display."""

import argparse
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import time


ROOT = Path(__file__).resolve().parents[4]
REFERENCES = ROOT / "docs/images/frontend"
MAGICK = ["magick"] if shutil.which("magick") else []


def command(*args, **kwargs):
    return subprocess.run(args, cwd=ROOT, check=True, timeout=120, **kwargs)


def click(window, x, y):
    command("xdotool", "mousemove", "--window", window, str(x), str(y),
            "sleep", ".25", "mousedown", "1", "sleep", ".4", "mouseup", "1",
            "mousemove", "--window", window, "1", "1")


def capture(window, path):
    command(*MAGICK, "import", "-window", window, "-strip", path)


def compare(window, folder, view, width, height):
    name = f"{view}-{width}.png"
    actual = folder / name
    diff = folder / f"diff-{name}"
    # Exclude timed status messages. Ignore small antialiasing differences
    # and allow one blinking 2 x 17 caret on screens with a text field.
    deadline = time.monotonic() + 8
    while True:
        time.sleep(.25)
        capture(window, actual)
        result = subprocess.run([*MAGICK, "compare", "-metric", "AE", "-fuzz", "5%",
                                 "-crop", f"{width}x{height - 30}+0+0",
                                 REFERENCES / name, actual, diff],
                                capture_output=True, text=True, timeout=15)
        if result.returncode not in (0, 1):
            raise RuntimeError(result.stderr)
        changed = int(float(result.stderr.split()[0]))
        if changed <= (34 if view in ("import", "disabled") else 0):
            print(f"{name}: {changed} changed pixels")
            return
        if time.monotonic() >= deadline:
            raise RuntimeError(f"{name}: {changed} changed pixels, inspect {diff}")


def check_focus(window, target, x, y):
    # Use the focus stroke from the approved name field. The 2 px focus
    # stroke lies outside each button's bounds.
    def pixel(path, left, top):
        tool = MAGICK or ["convert"]
        return command(*tool, path, "-crop", f"1x1+{left}+{top}", "-depth", "8",
                       "rgb:-", stdout=subprocess.PIPE).stdout

    focus = pixel(REFERENCES / "import-848.png", 552, 252)
    deadline = time.monotonic() + 5
    while True:
        time.sleep(.2)
        capture(window, target)
        if pixel(target, x, y) == focus:
            return
        if time.monotonic() >= deadline:
            raise RuntimeError(f"Missing focus at ({x}, {y}) in {target}")


def exercise(window, folder):
    command("xdotool", "windowfocus", "--sync", window, "mousemove", "--window", window, "1", "1")
    for width, height in ((1160, 820), (848, 620)):
        command("xdotool", "windowsize", window, str(width), str(height))
        # Allow the desktop to finish the resize before sending the first rail click.
        time.sleep(1.5)
        if width == 1160:
            command("xdotool", "keydown", "Escape", "sleep", ".25", "keyup", "Escape")  # Palettes help
        else:
            click(window, 48, 35)  # Return to Palettes after the first Import check.
        compare(window, folder, "palettes", width, height)
        click(window, 128, 35)  # Tiles
        if width == 1160:
            command("xdotool", "keydown", "Escape", "sleep", ".25", "keyup", "Escape")  # Tiles help
        compare(window, folder, "tiles", width, height)
        sprite_x = 712 if width == 1160 else 498
        click(window, sprite_x, 171)
        compare(window, folder, "tiles-sprite", width, height)
        command("xdotool", "key", "Delete")  # No selection, no edit
        click(window, sprite_x - 88, 171)
        compare(window, folder, "tiles", width, height)
        click(window, 49, 349)  # Import below the single toolbar row
        compare(window, folder, "import", width, height)
        click(window, 160, 171)  # Original
        compare(window, folder, "original", width, height)
        click(window, 244, 171)  # Indexed
        check_focus(window, folder / f"indexed-{width}.png", 244, 156)
        center = width // 2
        click(window, center + 100, 105)  # Crop
        check_focus(window, folder / f"crop-{width}.png", center + 40, 85)  # Use crop
        click(window, center, 105)  # Cancel crop
        check_focus(window, folder / f"back-{width}.png", center + 100, 85)
        if width == 1160:
            click(window, 958, 750)  # Cancel Import
        else:
            click(window, 600, 267)
            command("xdotool", "key", "--delay", "120", "End", "shift+x")
            compare(window, folder, "disabled", width, height)


def run(work, folder):
    example = ROOT / "romkit/examples/gopickuproom"
    project = work / "project"
    manifest = project / "smsengine.json"
    shutil.copytree(example / "cmd", project / "cmd")
    shutil.copyfile(example / manifest.name, manifest)
    command("go", "build", "-o", work / "smsengine", "./cmd/smsengine")
    command("go", "test", "-count=1", "./internal/romkit/rombuild", "-run", "^TestOrientationROM$",
            env=dict(os.environ, SMS_TILESET_FIXTURE=str(work / "scene")))
    picker = work / "zenity"
    picker.write_text('#!/bin/sh\nprintf "%s\\n" "$PICKER_PATH"\n')
    picker.chmod(0o700)
    env = dict(os.environ, XDG_CONFIG_HOME=str(work / "config"),
               PATH=f"{work}:{os.environ['PATH']}", PICKER_PATH=str(work / "scene/orientations.png"))
    with (folder / "workspace.log").open("w") as log, subprocess.Popen(
            [work / "smsengine", "project", "open", "--library-dir", work / "library", project],
            cwd=work, env=env, stdout=log, stderr=subprocess.STDOUT) as app:
        try:
            window = subprocess.check_output(
                ["xdotool", "search", "--sync", "--onlyvisible", "--pid", str(app.pid), "--name", "SMS Engine"],
                text=True, timeout=20).splitlines()[0]
            exercise(window, folder)
        finally:
            app.terminate()
    if manifest.read_bytes() != (example / manifest.name).read_bytes():
        raise RuntimeError("Import preview changed the project")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--out", type=Path, help="directory for actual frames, differences and log")
    output = parser.parse_args().out or Path(tempfile.mkdtemp(prefix="workspace-check-"))
    if output.resolve() == REFERENCES:
        parser.error("Choose a separate output directory to preserve the references")
    output.mkdir(parents=True, exist_ok=True)
    print(f"Visual evidence: {output}", flush=True)
    with tempfile.TemporaryDirectory() as temp:
        run(Path(temp), output.resolve())
