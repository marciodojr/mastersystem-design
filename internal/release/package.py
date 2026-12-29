"""Build and exercise one native SMS Engine package in a disposable folder."""
from hashlib import sha256
import os
from pathlib import Path
import plistlib
import shutil
import subprocess as sp
import tarfile
from tempfile import TemporaryDirectory
from zipfile import ZIP_DEFLATED, ZipFile

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "romkit/build/release"
VERSION = "v1.25.0"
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
    print(f"Verified {len(expected)} library files and Red Suns")
    return "".join(f"{expected[name]}  {name}\n" for name in sorted(expected))


def package(tmp):
    system, arch = sp.check_output(["go", "env", "GOOS", "GOARCH"], text=True).split()
    target = PLATFORMS[system, arch]
    if target != os.environ.get("PACKAGE_TARGET", target):
        raise ValueError("Runner architecture does not match the requested package")
    root = tmp / "SMS Engine"
    flags = "-s -w"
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
    sp.run(["go", "build", "-trimpath", "-ldflags", flags, "-o", binary, "./cmd/smsengine"], check=True)
    if system == "darwin":
        info = dict(CFBundleExecutable="smsengine", CFBundleIdentifier="io.github.marciodojr.smsengine",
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
    contents = exercise(unpack / binary.relative_to(tmp), tmp)
    OUT.mkdir(parents=True, exist_ok=True)
    (OUT / (name + ".library.txt")).write_text(contents, encoding="utf-8")
    checksum = f"{digest(archive)}  {archive.name}\n"
    (OUT / (archive.name + ".sha256")).write_text(checksum, encoding="ascii")
    shutil.copyfile(archive, OUT / archive.name)
    print(checksum)


if __name__ == "__main__":
    os.chdir(ROOT)
    with TemporaryDirectory() as tmp:
        package(Path(tmp))
