"""Build and exercise one native SMS Engine package in a disposable folder."""
import argparse
from hashlib import sha256
import os
from pathlib import Path
import plistlib
import shutil
import subprocess as sp
import tarfile
from tempfile import NamedTemporaryFile, TemporaryDirectory
from zipfile import ZIP_DEFLATED, ZipFile

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "romkit/build/release"
VERSION = "v1.26.0"
PLATFORMS = {("linux", "amd64"): "linux-amd64", ("windows", "amd64"): "windows-amd64",
             ("darwin", "arm64"): "macos-arm64", ("darwin", "amd64"): "macos-amd64"}


def notices():
    modules = sp.check_output(["go", "list", "-deps", "-f",
                               "{{with .Module}}{{.Path}} {{.Version}} {{.Dir}}{{end}}",
                               "./cmd/smsengine"], text=True)
    result = [(Path(sp.check_output(["go", "env", "GOROOT"], text=True).strip()) / "LICENSE").read_text()]
    for line in sorted(set(modules.splitlines())):
        if not line:
            continue
        module, version, directory = line.split(" ", 2)
        if not version:
            continue
        files = sorted(p for p in Path(directory).iterdir()
                       if p.is_file() and p.stem.upper() in ("LICENSE", "COPYING", "NOTICE"))
        if not files:
            raise ValueError(f"Check license for {module}")
        result.append(f"{module} {version}")
        result.extend(path.read_text(encoding="utf-8") for path in files)
    return "\n\n".join(result)


def digest(file):
    return sha256(file.read_bytes()).hexdigest()


def inventory(root):
    return {p.relative_to(root).as_posix(): digest(p) for p in root.rglob("*") if p.is_file()}


def exercise(binary, folder):
    # Exercise the archived executable with no checkout or Go on its search path.
    env = dict(os.environ, PATH=str(folder / "empty"))
    catalog = folder / "Bibliothèque locale"
    def run(*args):
        result = sp.run([binary, *args], cwd=folder, env=env, stdout=sp.PIPE, stderr=sp.STDOUT)
        print(result.stdout.decode("utf-8", errors="replace"))
        result.check_returncode()

    run("library", "install", catalog)
    source = ROOT / "romkit/library"
    expected = {"LICENSE": digest(source / "LICENSE")}
    for category in ("palettes", "tile-sets", "sound-effects"):
        expected.update({category + "/" + name: value for name, value in inventory(source / category).items()})
    if inventory(catalog) != expected:
        raise ValueError("Installed library differs from this revision")
    game = folder / "Red Suns"
    shutil.copytree(ROOT / "romkit/examples/redsuns/complete-game", game, ignore=shutil.ignore_patterns("build"))
    rom = folder / "game.sms"
    run("rom", "build", "-o", rom, game / "smsengine.json")
    if digest(rom) != "e8ae8806efbcf44b1d1dd73584c253d2ba69061e5f91969303f2d36f2b6f8285":
        raise ValueError("Packaged compiler did not reproduce Red Suns")
    tide = ROOT / "romkit/examples/tidewatch"
    game = folder / "Tidewatch"
    shutil.copytree(tide / "starter", game, ignore=shutil.ignore_patterns("build"))
    shutil.copyfile(tide / "checkpoints/06-fleet.json", game / "smsengine.json")
    shutil.copyfile(tide / "checkpoints/07-opening.go.txt", game / "cmd/opening.go")
    rom = folder / "tidewatch.sms"
    run("rom", "build", "-o", rom, game / "smsengine.json")
    if digest(rom) != "e61c2d0a5d67d54837de52cce3f5a18259824aaf9d47fc5c74f556392d83b6dd":
        raise ValueError("Packaged compiler did not reproduce Tidewatch")
    print(f"Verified {len(expected)} library files, Red Suns and Tidewatch")
    return "".join(f"{expected[name]}  {name}\n" for name in sorted(expected))


def build_desktop(system, arch, binary, docs, tmp):
    build = ["go", "build", "-trimpath", "-ldflags", "-s -w", "-o", binary, "./cmd/smsengine"]
    if system == "windows":
        # Go links resource objects from the command directory. Leave no build
        # artifacts there, even if the Windows build fails.
        resource = tmp / "icon.syso"
        sp.run(["go", "run", "github.com/akavel/rsrc@v0.10.2", "-arch", arch,
                "-ico", ROOT / "internal/brand/smsengine.ico", "-o", resource], check=True)
        with NamedTemporaryFile(dir=ROOT / "cmd/smsengine", prefix="icon_",
                                suffix=f"_windows_{arch}.syso", delete=False) as obj:
            obj.write(resource.read_bytes())
        try:
            sp.run(build, check=True)
        finally:
            Path(obj.name).unlink()
        return

    if system == "darwin":
        icons = tmp / "smsengine.iconset"
        sp.run(["go", "run", "./internal/brand/generate.go", "-iconset", icons], check=True)
        sp.run(["iconutil", "-c", "icns", icons, "-o", docs / "smsengine.icns"], check=True)
    else:
        shutil.copyfile(ROOT / "docs/site/icons/icon-512.png", docs / "smsengine.png")
    sp.run(build, check=True)


def package(tmp, scan=False):
    system, arch = sp.check_output(["go", "env", "GOOS", "GOARCH"], text=True).split()
    target = PLATFORMS[system, arch]
    if target != os.environ.get("PACKAGE_TARGET", target):
        raise ValueError("Runner architecture does not match the requested package")
    root = tmp / "SMS Engine"
    binary = root / "smsengine"
    if system == "windows":
        binary = root / "SMS Engine.exe"
        # Ebitengine hides a console it created. Preserve redirected CLI handles.
    if system == "darwin":
        root = root.with_suffix(".app")
        binary = root / "Contents/MacOS/smsengine"
    binary.parent.mkdir(parents=True)
    docs = root / "Contents/Resources" if system == "darwin" else root
    docs.mkdir(exist_ok=True)
    shutil.copyfile(ROOT / "LICENSE", docs / "LICENSE")
    shutil.copyfile(ROOT / "romkit/library/LICENSE", docs / "LIBRARY-LICENSE")
    (docs / "NOTICES.txt").write_text(notices(), encoding="utf-8")
    (docs / "VERSION.txt").write_text(VERSION + "\n" + os.environ.get("PACKAGE_REVISION", "local") + "\n")
    build_desktop(system, arch, binary, docs, tmp)
    if system == "darwin":
        info = dict(CFBundleExecutable="smsengine", CFBundleIdentifier="io.github.marciodojr.smsengine",
                    CFBundleIconFile="smsengine.icns",
                    CFBundleName="SMS Engine", CFBundlePackageType="APPL", CFBundleVersion=VERSION[1:],
                    CFBundleShortVersionString=VERSION[1:], NSHighResolutionCapable=True)
        (root / "Contents/Info.plist").write_bytes(plistlib.dumps(info))
        sp.run(["codesign", "--force", "--sign", "-", root], check=True)
        sp.run(["codesign", "--verify", "--strict", root], check=True)
    name = f"smsengine-{VERSION}-{target}"
    archive = tmp / (name + (".tar.gz" if system == "linux" else ".zip"))
    unpack = tmp / "clean install"
    unpack.mkdir()
    if system == "linux":
        with tarfile.open(archive, "w:gz") as tar:
            tar.add(root, arcname=root.name)
        with tarfile.open(archive) as tar:
            tar.extractall(unpack, filter="data")
    else:
        with ZipFile(archive, "w", ZIP_DEFLATED) as z:
            for f in sorted(root.rglob("*")):
                if f.is_file():
                    z.write(f, f.relative_to(tmp))
        if system == "darwin":
            sp.run(["ditto", "-x", "-k", archive, unpack], check=True)
        else:
            with ZipFile(archive) as z:
                z.extractall(unpack)
    if inventory(root) != inventory(unpack / root.name):
        raise ValueError("Packaged files changed")
    if scan and system in ("linux", "windows"):
        sp.run(["go", "run", "golang.org/x/vuln/cmd/govulncheck@v1.11.0", "-mode", "binary",
                unpack / binary.relative_to(tmp)], check=True)
    contents = exercise(unpack / binary.relative_to(tmp), tmp)
    OUT.mkdir(parents=True, exist_ok=True)
    (OUT / (name + ".library.txt")).write_text(contents, encoding="utf-8")
    checksum = f"{digest(archive)}  {archive.name}\n"
    (OUT / (archive.name + ".sha256")).write_text(checksum, encoding="ascii")
    shutil.copyfile(archive, OUT / archive.name)
    print(checksum)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--scan", action="store_true", help="Scan extracted Windows and Linux binaries")
    args = parser.parse_args()
    os.chdir(ROOT)
    with TemporaryDirectory() as tmp:
        package(Path(tmp), scan=args.scan)
