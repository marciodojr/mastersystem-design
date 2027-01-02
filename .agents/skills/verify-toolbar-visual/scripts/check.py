"""Run inside a private Xvfb display from the repository root."""

import argparse
import json
import os
from pathlib import Path
import re
import shutil
import socket
import subprocess
import tempfile
import time

SIZES = ((1160, 820), (848, 620))
VARIANTS = ("label", "icon", "variant", "order", "spacing", "vertical")
CONFIG = Path("internal/smsengine/gui/editor/emulator/ui/toolbar.yaml")
THEME = Path(__file__).resolve().parents[4] / "internal/frontend/ui/theme.yaml"
WORKSPACE = Path("internal/smsengine/gui/editor/workspace.go")
# Logical viewport geometry from the workspace and shared toolbar.
BUTTON_WIDTH = int(re.search(r"(?m)^  icon_only_button_size: (\d+)", THEME.read_text())[1])
HISTORY_COUNT = 2
BUTTON_COUNT = HISTORY_COUNT + 4
EDITOR_BAR_Y = 70
EDITOR_BAR_HEIGHT = 70
EMULATOR_TAB = (530, 35)
PLAY_DIAGNOSTIC = "build a ROM first"


def command(*args, timeout=20, **kwargs):
    return subprocess.run(args, check=True, capture_output=True, timeout=timeout, **kwargs)


def wait_for(description, probe, process):
    deadline = time.monotonic() + 15
    while time.monotonic() < deadline and process.poll() is None:
        result = probe()
        if result:
            return result
        time.sleep(0.15)
    raise RuntimeError(f"Timed out waiting for {description} (app exit: {process.poll()})")


def window_id(process):
    result = subprocess.run(
        ["xdotool", "search", "--onlyvisible", "--pid", str(process.pid),
         "--name", "SMS Engine"],
        capture_output=True, text=True, timeout=5,
    )
    return result.stdout.splitlines()[0] if result.returncode == 0 else None


def geometry(window):
    output = command("xdotool", "getwindowgeometry", "--shell", window, text=True).stdout
    values = dict(line.split("=", 1) for line in output.splitlines())
    return int(values["WIDTH"]), int(values["HEIGHT"])


def click(window, x, y):
    command("xdotool", "mousemove", "--window", window, str(x), str(y),
            "sleep", "0.15", "mousedown", "1", "sleep", "0.25", "mouseup", "1",
            "sleep", "0.15", "mousemove", "--window", window, "0", "0")


def hover(window, x, y):
    command("xdotool", "mousemove", "--window", window, str(x), str(y), "sleep", "0.35")


def capture(window, width, target, height=EDITOR_BAR_HEIGHT + 30):
    command("magick", "import", "-window", window, "-crop",
            f"{width}x{height}+0+{EDITOR_BAR_Y}", "+repage", str(target))


def slot_center(width, slot, spacing):
    return (width - BUTTON_COUNT * BUTTON_WIDTH - (BUTTON_COUNT - 1) * spacing) // 2 + slot * (
        BUTTON_WIDTH + spacing
    ) + BUTTON_WIDTH // 2


def pixel_bytes(path, crop):
    return command("magick", str(path), "-crop", crop, "+repage", "-depth", "8", "rgb:-").stdout


def check_hover(folder, width, vertical_height=None):
    # Sample solid fill near the top left, away from the icon and label.
    x = slot_center(width, HISTORY_COUNT + 1, 4) - BUTTON_WIDTH // 2 + 5
    crop = f"1x1+{x}+{(EDITOR_BAR_HEIGHT - BUTTON_WIDTH) // 2 + 4}"
    if vertical_height is not None:
        y = slot_center(vertical_height, HISTORY_COUNT + 1, 4) - BUTTON_WIDTH // 2 + 5
        crop = f"1x1+{(EDITOR_BAR_HEIGHT - BUTTON_WIDTH) // 2 + 4}+{y}"
    theme = THEME.read_text()
    for token, suffix in (("control", ""), ("hover", "-hover")):
        match = re.search(rf'^  {token}: "#([0-9A-Fa-f]{{6}})FF"$', theme, re.M)
        if not match:
            raise ValueError(f"Could not read {token} color from {THEME}")
        expected = bytes.fromhex(match[1])
        observed = pixel_bytes(folder / f"{width}{suffix}.png", crop)
        if observed != expected:
            raise RuntimeError(f"Play {token} pixel was #{observed.hex()}, expected #{expected.hex()}")


def variant_sources(source, selected):
    if "id: core_actions\n    type: group" not in source or "ref: core_actions" not in source:
        raise ValueError("Expected the generated reusable core_actions group")
    start = source.index("    items:\n", source.index("components:\n")) + len("    items:\n")
    end = source.index("items:\n  - id: actions\n", start)
    items = source[start:end]
    blocks = re.split(r"(?m)(?=^      - id: )", items)[1:]
    if len(blocks) != 4 or not blocks[1].startswith("      - id: play\n"):
        raise ValueError("Expected the Build, Play, Build & Play component fixture")
    play = blocks[1]
    prefix = source[:start]
    suffix = source[end:]
    variants = {}
    for name, before, after in (
        ("label", "        label: Play\n", "        label: Launch\n"),
        ("icon", "        icon: Play\n", "        icon: Build\n"),
        ("variant", "        variant: secondary\n", "        variant: primary\n"),
    ):
        if name not in selected:
            continue
        if before not in play:
            raise ValueError(f"Expected default Play {name} in the fixture")
        variants[name] = prefix + blocks[0] + play.replace(before, after, 1) + blocks[2] + blocks[3] + suffix
    if "order" in selected:
        variants["order"] = prefix + blocks[0] + blocks[2] + play + blocks[3] + suffix
    if "spacing" in selected:
        variants["spacing"] = source.replace("spacing: 4\n", "spacing: 16\n", 1)
    if "vertical" in selected:
        variants["vertical"] = source.replace("orientation: horizontal", "orientation: vertical", 1)
    for name in selected:
        if variants[name] == source:
            raise ValueError(f"Could not apply {name} to the toolbar fixture")
    return variants


def toolbar_overlay(folder, source):
    if source is None:
        return {}
    replacement = folder / CONFIG.name
    replacement.write_text(source)
    generated = folder / "ui_config_gen.go"
    subprocess.run(["go", "run", "./internal/uigen", "toolbar", str(replacement),
                    str(generated)], check=True, timeout=60)
    target = CONFIG.parents[2] / "shell" / generated.name
    return {str(target.resolve()): str(generated)}


def build(folder, toolbar, width, height):
    binary = folder / f"smsengine-{width}"
    replacements = toolbar.copy()
    if (width, height) != SIZES[0]:
        # Launch directly at the minimum. Some Xvfb/EGL combinations resize
        # the X11 window but leave its framebuffer at the old dimensions.
        workspace = WORKSPACE.read_text()
        for name, value in (("initialWidth", width), ("initialHeight", height)):
            workspace, count = re.subn(
                rf"(?m)^(\s*{name}\s*=\s*)\d+",
                lambda match: f"{match[1]}{value}",
                workspace,
            )
            if count != 1:
                raise ValueError(f"Could not set {name} for the minimum-size probe")
        minimum = folder / "minimum-workspace.go"
        minimum.write_text(workspace)
        replacements[str(WORKSPACE.resolve())] = str(minimum)
    args = ["go", "build"]
    if replacements:
        overlay = folder / f"overlay-{width}.json"
        overlay.write_text(json.dumps({"Replace": replacements}))
        args += ["-overlay", str(overlay)]
    log = folder / f"build-{width}.log"
    with log.open("wb") as output:
        result = subprocess.run(
            [*args, "-o", str(binary), "./cmd/smsengine"],
            stdout=output, stderr=subprocess.STDOUT, timeout=180,
        )
    if result.returncode:
        raise RuntimeError(f"Go build failed. See {log}")
    return binary


def run_case(binary, folder, name, width, height):
    log = folder / f"{width}.log"
    project = folder / f"project-{width}"
    env = os.environ.copy()
    env["XDG_CONFIG_HOME"] = str(folder / f"config-{width}")
    configured = subprocess.run(
        ["git", "config", "--local", "--get", "smsengine.eglX11Host"],
        capture_output=True, text=True, timeout=5,
    ).stdout.strip()
    if configured == socket.gethostname():
        env["EGL_PLATFORM"] = "x11"
    with log.open("wb") as output:
        process = subprocess.Popen(
            [str(binary), "project", "open", "--library-dir", str(folder / "library"), str(project)],
            env=env, stdout=output, stderr=subprocess.STDOUT,
        )
        try:
            window = wait_for("workspace window", lambda: window_id(process), process)
            command("xdotool", "windowfocus", "--sync", window)
            wait_for("requested window size", lambda: geometry(window) == (width, height), process)
            time.sleep(0.4)
            command("xdotool", "keydown", "Escape", "sleep", ".25", "keyup", "Escape")  # Palettes help
            click(window, *EMULATOR_TAB)
            time.sleep(0.35)
            command("xdotool", "keydown", "Escape", "sleep", ".25", "keyup", "Escape")  # Emulator help
            time.sleep(0.35)
            vertical = name == "vertical"
            length = height - EDITOR_BAR_Y - 30  # status bar
            crop_height = length if vertical else EDITOR_BAR_HEIGHT + 30
            capture(window, width, folder / f"{width}.png", crop_height)
            slot = HISTORY_COUNT + (2 if name == "order" else 1)
            spacing = 16 if name == "spacing" else 4
            button_x = slot_center(width, slot, spacing)
            button_y = EDITOR_BAR_Y + EDITOR_BAR_HEIGHT // 2
            if vertical:
                button_x = EDITOR_BAR_HEIGHT // 2
                button_y = EDITOR_BAR_Y + slot_center(length, slot, spacing)
            if name in ("baseline", "vertical"):
                for i, history in enumerate(("undo", "redo")):
                    center = slot_center(length if vertical else width, i, spacing)
                    x, y = (button_x, center) if vertical else (center, EDITOR_BAR_HEIGHT // 2)
                    hover(window, x, EDITOR_BAR_Y + y)
                    target = folder / f"{width}-{history}.png"
                    capture(window, width, target, crop_height)
                    hint = (f"36x24+{EDITOR_BAR_HEIGHT}+{center - 12}" if vertical
                            else f"36x24+{center - 18}+{EDITOR_BAR_HEIGHT}")
                    if pixel_bytes(target, hint) == pixel_bytes(folder / f"{width}.png", hint):
                        raise RuntimeError(f"missing {history} tooltip in centered group")
            if name in ("baseline", "label", "vertical"):
                hover(window, button_x, button_y)
                capture(window, width, folder / f"{width}-hover.png", crop_height)
            click(window, button_x, button_y)
            wait_for("Play diagnostic", lambda: PLAY_DIAGNOSTIC in log.read_text(errors="replace"), process)
        finally:
            if process.poll() is None:
                process.terminate()
                try:
                    process.wait(timeout=4)
                except subprocess.TimeoutExpired:
                    process.kill()
                    process.wait()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--artifacts", type=Path)
    selection = parser.add_mutually_exclusive_group()
    selection.add_argument("--hover-only", action="store_true", help="check Play hover and click without building YAML variants")
    selection.add_argument("--case", choices=VARIANTS, action="append",
                           help="run the baseline and only the named variant (repeatable)")
    args = parser.parse_args()
    for program in ("go", "xdotool", "magick"):
        if shutil.which(program) is None:
            parser.error(f"missing command: {program}")
    if not os.environ.get("DISPLAY"):
        parser.error("run with xvfb-run as described in SKILL.md")
    subprocess.run(["go", "run", "./internal/uigen", "-all", "-check"], check=True, timeout=60)
    artifacts = args.artifacts or Path(tempfile.mkdtemp(prefix="sms-toolbar-visual-"))
    if args.artifacts:
        artifacts.mkdir()
    artifacts = artifacts.resolve()
    print(f"Artifacts: {artifacts}", flush=True)
    failures = 0
    cases = {"baseline": None}
    if not args.hover_only:
        cases.update(variant_sources(CONFIG.read_text(), args.case or VARIANTS))
    for name, source in cases.items():
        folder = artifacts / name
        folder.mkdir()
        overlay = toolbar_overlay(folder, source)
        for width, height in SIZES:
            binary = build(folder, overlay, width, height)
            try:
                run_case(binary, folder, name, width, height)
                if name == "baseline":
                    check_hover(folder, width)
                elif name == "vertical":
                    check_hover(folder, width, height - EDITOR_BAR_Y - 30)
                    hint = f"40x24+{EDITOR_BAR_HEIGHT}+{slot_center(height - EDITOR_BAR_Y - 30, HISTORY_COUNT + 1, 4) - 12}"
                    if pixel_bytes(folder / f"{width}.png", hint) == pixel_bytes(folder / f"{width}-hover.png", hint):
                        raise RuntimeError("missing Play hint beside the vertical toolbar")
                else:
                    play_x = slot_center(width, HISTORY_COUNT + 1, 4)
                    x = play_x - BUTTON_WIDTH // 2
                    crop = {
                        "icon": f"32x24+{play_x - 16}+23",
                        "label": f"120x30+{play_x - 60}+70",
                        "spacing": f"{width}x70+0+0",
                    }.get(name, f"{BUTTON_WIDTH}x70+{x}+0")
                    filename = f"{width}-hover.png" if name == "label" else f"{width}.png"
                    expected = pixel_bytes(artifacts / "baseline" / filename, crop)
                    observed = pixel_bytes(folder / filename, crop)
                    if expected == observed:
                        raise RuntimeError("expected region has identical pixels")
            except (RuntimeError, subprocess.SubprocessError) as error:
                failures += 1
                print(f"FAIL {name} {width}x{height}: {error}", flush=True)
                if name == "baseline":
                    return 1
            else:
                print(f"PASS {name} {width}x{height}", flush=True)
            finally:
                binary.unlink()
    return int(failures > 0)


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except (OSError, ValueError, RuntimeError, subprocess.SubprocessError) as exc:
        raise SystemExit(str(exc)) from None
