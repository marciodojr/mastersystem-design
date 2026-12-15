"""Audit Ebitengine and shared UI dependencies, including test variants."""

import argparse
from collections import deque
from pathlib import Path
import subprocess
import sys


ROOT = Path(__file__).resolve().parents[4]
ENGINE = "github.com/hajimehoshi/ebiten"
EDITOR = "internal/smsengine/gui/editor"
UI = "internal/frontend/ui"
ADAPTERS = {"internal/frontend/ebiten", UI, "internal/frontend/tilepreview"}
LAUNCHERS = {"cmd/smsengine", "internal/smsengine", "internal/smsengine/gui"}


def within(path, root):
    return path == root or path.startswith(root + "/")


def import_path(graph, root, targets):
    """Find a shortest import chain. Preserve go list's distinct test nodes."""
    pending = deque([[root]])
    seen = {root}
    while pending:
        path = pending.popleft()
        for dep in graph.get(path[-1], ()):
            # A test variant is spelled "package [owner.test]" by go list.
            if any(within(dep.partition(" ")[0], target) for target in targets):
                return path + [dep]
            if dep not in seen:
                seen.add(dep)
                pending.append(path + [dep])
    return []


def audit(graph, owners, module):
    problems = set()
    direct, indirect, tests = set(), set(), set()
    application = tuple(module + "/" + p for p in ("internal/smsengine", "internal/romkit", "romkit"))
    for node, owner in owners.items():
        if not owner.startswith(module + "/") or owner.endswith(".test"):
            continue
        package = owner[len(module) + 1:]
        if within(package, UI):
            path = import_path(graph, node, application)
            if path:
                problems.add("shared UI depends on application code: " +
                             " -> ".join(path).replace(module + "/", ""))
        path = import_path(graph, node, (ENGINE,))
        if not path:
            continue
        editor = within(package, EDITOR) and not within(package, EDITOR + "/project")
        renderer = editor or package in ADAPTERS
        if not renderer and (package not in LAUNCHERS or len(path) == 2):
            problems.add(" -> ".join(path).replace(module + "/", ""))
        if editor and ENGINE + "/v2/inpututil" in graph[node]:
            problems.add(f"{package} imports inpututil directly. Use view.Input.Events.")
        if node != owner:
            tests.add(package)
        elif len(path) == 2:
            direct.add(package)
        else:
            indirect.add(package)
    return problems, {"direct": direct, "indirect": indirect, "test-only": tests - direct - indirect}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--list", action="store_true", help="name the packages in each group")
    args = parser.parse_args()
    # Select this module even when a contributor has a multi-module go.work.
    modules = subprocess.check_output(["go", "list", "-m", "-f", "{{.Dir}}\t{{.Path}}"],
                                      cwd=ROOT, text=True)
    paths = dict(line.split("\t", 1) for line in modules.splitlines())
    module = paths.get(str(ROOT))
    if not module:
        parser.error(f"no active Go module at {ROOT}")
    fields = '{{.ImportPath}}\t{{.ForTest}}{{range .Imports}}\t{{.}}{{end}}'
    rows = subprocess.check_output(["go", "list", "-deps", "-test", "-f", fields, "./..."],
                                   cwd=ROOT, text=True)
    graph, owners = {}, {}
    for line in rows.splitlines():
        node, test, *imports = line.split("\t")
        graph[node] = imports
        owners[node] = test or node

    problems, groups = audit(graph, owners, module)
    for issue in sorted(problems):
        print(f"FAIL {issue}", file=sys.stderr)
    if args.list:
        for name, packages in groups.items():
            for package in sorted(packages):
                print(f"{name:9} {package}")
    print("Ebitengine:", ", ".join(f"{len(packages)} {name}" for name, packages in groups.items()))
    return int(bool(problems))


if __name__ == "__main__":
    try:
        sys.exit(main())
    except subprocess.CalledProcessError as exc:
        sys.exit(exc.returncode)
