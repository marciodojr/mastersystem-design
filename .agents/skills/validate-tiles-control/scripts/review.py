"""Start and check a single Tiles control review. Existing reports are read-only."""

import argparse
import hashlib
import os
from pathlib import Path
import re
import subprocess

from capture import check_gif

SKILL = Path(__file__).resolve().parents[1]
ROOT = SKILL.parents[2]
CHECKLIST = ROOT / "docs/milestones/tiles-control-checklist.md"
TEMPLATE = SKILL / "assets/review.md"


def start(milestone, control, folder):
    lines = CHECKLIST.read_text().splitlines()
    active = False
    rows = []
    for line in lines:
        if line.startswith("## "):
            active = line == f"## {milestone}"
        if active and line.startswith("| ") and not line.startswith("| Control |"):
            label, task = (cell.strip() for cell in line.split("|")[1:3])
            if label == control:
                rows.append((label, task))
    if len(rows) != 1:
        raise ValueError("Use a milestone like M114 and the exact first cell of one checklist row")
    report = folder / "review.md"
    fields = {
        "milestone": milestone,
        "control": control,
        "task": rows[0][1],
        "checklist": os.path.relpath(CHECKLIST, folder) + "#" + milestone.lower(),
        "lifecycle": os.path.relpath(CHECKLIST.with_name("114-tiles-review.md"), folder)
                     + "#lifecycle-procedure",
        "revision": subprocess.check_output(
            ["git", "rev-parse", "--short", "HEAD"], cwd=ROOT, text=True).strip(),
    }
    content = TEMPLATE.read_text()
    for key, value in fields.items():
        content = content.replace("{{" + key + "}}", value)
    folder.mkdir(parents=True, exist_ok=False)
    report.write_text(content)
    return report


def check_suggestions(section, ready):
    rows = [line for line in section.splitlines() if line.strip()]
    if rows[:2] != ["| ID | Area | Suggestion | Owner | Status | Evidence or decision |",
                    "|---|---|---|---|---|---|"]:
        raise ValueError("Use the suggestion table from the review template")
    ids, areas, pending = set(), set(), []
    for line in rows[2:]:
        fields = [item.strip() for item in line.split("|")]
        if len(fields) != 8 or fields[0] or fields[-1] or not all(fields[1:-1]):
            raise ValueError("Each suggestion needs six nonempty cells")
        key, area, _, _, status, _ = fields[1:-1]
        if not re.fullmatch(r"R[0-9]{2,}", key) or key in ids:
            raise ValueError(f"Invalid or duplicate suggestion ID {key}")
        ids.add(key)
        areas.add(area)
        if status == "Open":
            pending.append(key)
        elif status not in ("Implemented", "Accepted for later", "Rejected"):
            raise ValueError(f"Invalid suggestion status for {key}")
    if areas != {"Code", "Workflow"}:
        raise ValueError("Include both Code and Workflow suggestions")
    if ready and pending:
        raise ValueError("Resolve before advancing: " + ", ".join(pending))
    return f"{len(ids)} suggestions checked. Open: {', '.join(pending) or 'none'}."


def check(report, ready=False):
    text, _, feedback = report.read_text().partition("\n## File review\n")
    if "**Reviewer notes**" not in feedback or "**Feedback log**" not in feedback:
        raise ValueError("Keep the reviewer notes and feedback log in File review")
    if re.search(r"\{\{[^{}\n]+\}\}", text):
        raise ValueError("Replace the remaining template instructions")
    template = TEMPLATE.read_text().split("\n## File review\n")[0]
    sections = {}
    for block in text.split("\n## ")[1:]:
        title, _, body = block.partition("\n")
        if title in sections or not body.strip():
            raise ValueError(f"Duplicate or empty section named {title}")
        sections[title] = body
    for title in re.findall(r"^## (.+)$", template, re.M):
        if title not in sections:
            raise ValueError(f"Missing section named {title}")
    suggestions = check_suggestions(sections["Suggestions"], ready)
    for label in re.findall(r"^\| (.+?) \| Unreviewed \|", template, re.M):
        row = rf"^\| {re.escape(label)} \| (Pass|Fail|Partial|Unreviewed) \| [^|\n]+ \|$"
        if len(re.findall(row, sections["Validation method"], re.M)) != 1:
            raise ValueError(f"Expected one result and evidence or gap for {label}")
    for kind in ("sequenceDiagram", "flowchart"):
        if not re.search(r"^```mermaid\s+" + kind + r"\b", sections["Code and packages"], re.M):
            raise ValueError(f"Missing Mermaid {kind}")
    blocks = re.split(r"^### ", sections["Scenarios"], flags=re.M)[1:]
    if not blocks:
        raise ValueError("No recorded scenarios")
    names = set()
    hashes = set()
    for number, block in enumerate(blocks, 1):
        match = re.match(r"(S[0-9]{2,})\s", block)
        if (not match or not re.search(r"^\*\*Steps\*\* \S", block, re.M)
                or not re.search(r"^\*\*Result\*\* (Pass|Fail|Partial)\b", block, re.M)):
            raise ValueError(f"Expected an ID, steps and result in scenario {number}")
        name = match[1] + ".gif"
        if name in names or re.findall(r"!\[[^\]]+\]\(([^)]+)\)", block) != [name]:
            raise ValueError(f"Expected one unique inline recording named {name}")
        path = report.parent / name
        check_gif(path)
        digest = hashlib.sha256(path.read_bytes()).digest()
        if digest in hashes:
            raise ValueError(f"Duplicate recording in {name}")
        hashes.add(digest)
        names.add(name)
    if names != {path.name for path in report.parent.glob("*.gif")}:
        raise ValueError("Some GIFs lack a matching scenario")
    return f"{len(names)} scenario recordings checked. {suggestions} Results and reviewer feedback require human review."


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    create = commands.add_parser("start")
    create.add_argument("milestone")
    create.add_argument("control")
    create.add_argument("folder", type=Path)
    verify = commands.add_parser("check")
    verify.add_argument("report", type=Path)
    verify.add_argument("--ready", action="store_true",
                        help="Require every suggestion to have a disposition before advancing")
    args = parser.parse_args()
    try:
        if args.command == "start":
            print(start(args.milestone, args.control, args.folder))
        else:
            print(check(args.report, args.ready))
    except (ValueError, OSError, subprocess.SubprocessError) as exc:
        parser.error(str(exc))
