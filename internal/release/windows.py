"""Replace only the candidate executable, then test the extracted signed ZIP."""
from pathlib import Path
import subprocess as sp
import sys
from tempfile import TemporaryDirectory
from zipfile import ZipFile

from package import exercise
from signing import archive_name

EXE = "SMS Engine/SMS Engine.exe"


def repack(candidate, signed, output):
    with ZipFile(candidate) as source, ZipFile(output, "x") as result:
        names = source.namelist()
        if EXE not in names or len(names) != len(set(names)):
            raise ValueError("Expected one SMS Engine executable and unique archive entries")
        for entry in source.infolist():
            data = signed.read_bytes() if entry.filename == EXE else source.read(entry)
            result.writestr(entry, data)


def check_windows(candidate_dir, signed, final_dir):
    filename = archive_name("windows-amd64")
    final_dir.mkdir()
    output = final_dir / filename
    repack(candidate_dir / filename, signed, output)
    with TemporaryDirectory() as tmp, ZipFile(output) as archive:
        binary = Path(archive.extract(EXE, tmp))
        sp.run(["pwsh", "-NoProfile", "-File", Path(__file__).with_name("authenticode.ps1"),
                "-Executable", binary], check=True)
        inventory = exercise(binary, Path(tmp))
        original = (candidate_dir / filename).with_suffix(".library.txt")
        if inventory != original.read_text(encoding="utf-8"):
            raise ValueError("Signed executable library differs from the native candidate")
        (output.with_suffix(".library.txt")).write_text(inventory, encoding="utf-8")


if __name__ == "__main__":
    check_windows(*(Path(arg) for arg in sys.argv[1:]))
