"""Create an editable copy of Grimoires with the companion animation library."""
import argparse
import json
import shutil
from pathlib import Path

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("destination", type=Path, help="new project directory")
args = parser.parse_args()
here = Path(__file__).resolve().parent
project = here.parent
manifest = json.loads((project / "smsengine.json").read_text())
assets = manifest["actorLibrary"]
examples = json.loads((here / "sequences.json").read_text())
if any(assets.get(key) for key in examples):
    parser.error("use the original sample project with no existing animations")
assets.update(examples)
manifest["name"] = "Animation studies"
args.destination.mkdir(parents=True, exist_ok=False)
shutil.copytree(project / "cmd", args.destination / "cmd")
(args.destination / "smsengine.json").write_text(json.dumps(manifest, indent=2) + "\n")
