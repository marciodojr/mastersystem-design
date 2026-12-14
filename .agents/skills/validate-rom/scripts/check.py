#!/usr/bin/env python3
"""Inspect a raw SMS image and optionally replay it with a local Genesis Plus GX core."""

import argparse
import ctypes as C
import hashlib
import json
import os
from pathlib import Path
import sys
import sysconfig
import tempfile
import wave


def digest(data):
    return hashlib.sha256(data).hexdigest()


def inspect(data, kit, banked=False):
    if len(data) not in {n * 1024 for n in (8, 16, 32, 48, 64, 128, 256, 512, 1024)}:
        raise ValueError(f"unsupported SMS Engine raw size: {len(data)} bytes")
    report = {"bytes": len(data), "sha256": digest(data)}
    if kit or banked:
        sizes = (64, 128, 256, 512, 1024) if banked else (32,)
        if len(data) // 1024 not in sizes or data[0x7ff0:0x7ff8] != b"TMR SEGA" or data[0x7fff] != 0x4c:
            allowed = ", ".join(map(str, sizes))
            raise ValueError(f"expected a kit image ({allowed} KiB) with export SMS header at 0x7ff0")
        checksum = sum(data[:0x7ff0]) & 0xffff
        if int.from_bytes(data[0x7ffa:0x7ffc], "little") != checksum:
            raise ValueError("kit checksum mismatch")
        report["kit_checksum"] = f"{checksum:04x}"
    return report


# Minimal libretro ABI for the synchronous software video core.
# https://github.com/libretro/libretro-common/blob/master/include/libretro.h
class Game(C.Structure):
    _fields_ = [("path", C.c_char_p), ("data", C.c_void_p),
                ("size", C.c_size_t), ("meta", C.c_char_p)]


class Info(C.Structure):
    _fields_ = [("name", C.c_char_p), ("version", C.c_char_p),
                ("extensions", C.c_char_p), ("fullpath", C.c_bool), ("extract", C.c_bool)]


class AV(C.Structure):
    _fields_ = [("width", C.c_uint), ("height", C.c_uint), ("max_w", C.c_uint),
                ("max_h", C.c_uint), ("aspect", C.c_float),
                ("fps", C.c_double), ("rate", C.c_double)]


BUTTONS = {"wait": -1, "reset": -1, "1": 0, "2": 8, "up": 4, "down": 5, "left": 6, "right": 7}
OPTIONS = {b"genesis_plus_gx_system_hw": b"master system II",
           b"genesis_plus_gx_region_detect": b"ntsc-u",
           b"genesis_plus_gx_bios": b"disabled",
           b"genesis_plus_gx_overscan": b"disabled"}


def installed_core():
    # Only auto-load the system package for this interpreter's architecture.
    multiarch = sysconfig.get_config_var("MULTIARCH")
    if multiarch:
        path = Path("/usr/lib") / multiarch / "libretro/genesis_plus_gx_libretro.so"
        if path.is_file():
            return path
    raise ValueError("install libretro-genesisplusgx on Ubuntu or pass --core /path/to/genesis_plus_gx_libretro.so")


def replay(args, data, report, scratch):
    steps = []
    for token in args.route.split():
        key, _, count = token.partition(":")
        if key not in BUTTONS or not count.isdecimal() or int(count) < 1:
            raise ValueError(f"invalid controller step: {token}")
        steps.append((key, int(count)))
    frames = sum(count for _, count in steps)
    snapshots = set(args.capture or [frames])
    if not frames or min(snapshots) < 1 or max(snapshots) > frames:
        raise ValueError("capture frames must be within the route, starting at 1")
    if sys.byteorder != "little":
        raise ValueError("the replay helper requires a little-endian host")
    core_path = (args.core or installed_core()).resolve(strict=True)
    if not core_path.is_file():
        raise ValueError("expected a path to a shared library")
    core = C.CDLL(str(core_path))
    for name in ("init", "deinit", "get_system_info", "get_system_av_info", "unload_game",
                 "reset", "run", "set_environment", "set_video_refresh", "set_audio_sample",
                 "set_audio_sample_batch", "set_input_poll", "set_input_state"):
        getattr(core, "retro_" + name).restype = None
    info = Info()
    core.retro_get_system_info(C.byref(info))
    if b"Genesis Plus GX" not in info.name or core.retro_api_version() != 1:
        raise ValueError("expected a Genesis Plus GX libretro v1 core")
    args.out.mkdir()  # Never mix evidence from different runs.
    directory = os.fsencode(scratch)
    options = {}
    video = {}
    pcm = bytearray()
    frame = 0
    button = -1
    rgb565 = False

    @C.CFUNCTYPE(C.c_bool, C.c_uint, C.c_void_p)
    def environment(cmd, ptr):
        nonlocal rgb565
        if cmd in (9, 31):  # GET_SYSTEM_DIRECTORY, GET_SAVE_DIRECTORY
            C.cast(ptr, C.POINTER(C.c_char_p))[0] = directory
            return True
        if cmd == 10:  # SET_PIXEL_FORMAT
            rgb565 = C.cast(ptr, C.POINTER(C.c_int))[0] == 2
            return rgb565
        if cmd == 15:  # GET_VARIABLE
            variable = C.cast(ptr, C.POINTER(C.c_char_p))
            key = variable[0]
            if key in OPTIONS:
                variable[1] = OPTIONS[key]
                options[key.decode()] = OPTIONS[key].decode()
                return True
            variable[1] = None
        return False

    @C.CFUNCTYPE(None, C.c_void_p, C.c_uint, C.c_uint, C.c_size_t)
    def show(ptr, width, height, pitch):
        if frame in snapshots and ptr and rgb565 and 0 < width <= pitch // 2 and height > 0:
            pixels = b"".join(C.string_at(ptr + y * pitch, width * 2) for y in range(height))
            video[frame] = (width, height, pixels)

    @C.CFUNCTYPE(C.c_size_t, C.c_void_p, C.c_size_t)
    def batch(ptr, count):
        pcm.extend(C.string_at(ptr, 4 * count))
        return count

    @C.CFUNCTYPE(None, C.c_int16, C.c_int16)
    def sample(left, right):
        pcm.extend(bytes((C.c_int16 * 2)(left, right)))

    @C.CFUNCTYPE(None)
    def poll():
        pass

    @C.CFUNCTYPE(C.c_int16, C.c_uint, C.c_uint, C.c_uint, C.c_uint)
    def state(port, device, index, key):
        if port != 0 or device != 1 or index != 0 or button < 0:
            return 0
        return (1 << button) if key == 256 else int(key == button)

    core.retro_set_environment(environment)
    core.retro_set_video_refresh(show)
    core.retro_set_audio_sample_batch(batch)
    core.retro_set_audio_sample(sample)
    core.retro_set_input_poll(poll)
    core.retro_set_input_state(state)
    # Some versions open the file themselves. Give them exactly the inspected
    # bytes and a clean basename, isolated from saves and sidecar patches.
    path = Path(scratch) / "candidate.sms"
    image = C.create_string_buffer(data)
    if info.fullpath:
        path.write_bytes(data)
        game = Game(os.fsencode(path), None, 0, None)
    else:
        game = Game(os.fsencode(path), C.addressof(image), len(data), None)
    core.retro_load_game.restype = C.c_bool
    core.retro_init()
    loaded = False
    try:
        loaded = core.retro_load_game(C.byref(game))
        if not loaded or core.retro_get_region() != 0:
            raise ValueError("core did not load the image in NTSC mode")
        av = AV()
        core.retro_get_system_av_info(C.byref(av))
        for key, count in steps:
            button = BUTTONS[key]
            if key == "reset":
                core.retro_reset()
            for _ in range(count):
                frame += 1
                core.retro_run()
    finally:
        if loaded:
            core.retro_unload_game()
        core.retro_deinit()

    if snapshots != video.keys():
        raise ValueError(f"missing RGB565 frames: {sorted(snapshots - video.keys())}")
    for number, (width, height, pixels) in video.items():
        rgb = bytes(v for x in memoryview(pixels).cast("H")
                    for v in ((x >> 11) * 255 // 31, ((x >> 5) & 63) * 255 // 63, (x & 31) * 255 // 31))
        path = args.out / f"{number}.ppm"
        path.write_bytes(f"P6\n{width} {height}\n255\n".encode() + rgb)
    with wave.open(str(args.out / "audio.wav"), "wb") as audio:
        audio.setparams((2, 2, round(av.rate), 0, "NONE", ""))
        audio.writeframes(pcm)
    report.update(core=info.name.decode(), version=info.version.decode(),
                  core_sha256=digest(core_path.read_bytes()), options_served=options,
                  region="NTSC", fps=av.fps, route=args.route, frames=frames,
                  captures=sorted(video), sample_rate=av.rate, stereo_frames=len(pcm) // 4)
    (args.out / "report.json").write_text(json.dumps(report, indent=2) + "\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("rom", type=Path)
    profile = parser.add_mutually_exclusive_group()
    profile.add_argument("--banked", action="store_true", help="verify the experimental 64–1024 KiB banked kit image and fixed boot checksum")
    profile.add_argument("--kit", action="store_true", help="verify the fixed 32 KiB kit header and checksum")
    parser.add_argument("--expect-kib", type=int, help="reject images whose file length differs from this KiB target")
    parser.add_argument("--core", type=Path, help="override the system Genesis Plus GX core with a trusted library")
    parser.add_argument("--out", type=Path, help="replay into a new directory (default: capture startup and reset)")
    parser.add_argument("--route", help="override wait:100 reset:100 with space-separated button:frames steps")
    parser.add_argument("--capture", nargs="+", type=int, help="one-based frames (default: 100 and 200, or last for a custom route)")
    args = parser.parse_args()
    if not args.out and (args.core or args.route is not None or args.capture):
        parser.error("replay options require --out")
    if args.route is None:
        args.route = "wait:100 reset:100"
        args.capture = args.capture or [100, 200]
    try:
        with args.rom.open("rb") as rom:
            data = rom.read(1024 * 1024 + 1)
        report = inspect(data, args.kit, args.banked)
        if args.expect_kib is not None and len(data) != args.expect_kib * 1024:
            raise ValueError(f"expected {args.expect_kib} KiB, got {len(data)} bytes")
        if args.out:
            with tempfile.TemporaryDirectory() as scratch:
                replay(args, data, report, scratch)
        print(json.dumps(report, indent=2))
    except (OSError, ValueError, AttributeError) as error:
        parser.error(str(error))


if __name__ == "__main__":
    main()
