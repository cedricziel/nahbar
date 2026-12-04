#!/usr/bin/env python3
"""Report which OpenSpec scenarios a story test covers.

A story test names its scenario in a comment line:

    // Story: kundenverwaltung: Kunden anlegen

The capability is the spec's directory name; the scenario is the title after
"#### Scenario:". Specs come from openspec/specs and from open changes.

Exits 1 when a tag names no known scenario.

Usage: story-coverage.py [--missing]
  --missing  list the scenarios no story test covers
"""

import re
import sys
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
TEST_DIRS = [ROOT / "apps/api/internal/e2etest", ROOT / "apps/app/integration_test"]
SCENARIO = re.compile(r"^#### Scenario:\s*(.+?)\s*$")
TAG = re.compile(r"^\s*//\s*Story:\s*([a-z0-9-]+):\s*(.+?)\s*$")


def spec_files():
    yield from (ROOT / "openspec/specs").glob("*/spec.md")
    for change in (ROOT / "openspec/changes").iterdir():
        if change.is_dir() and change.name != "archive":
            yield from change.glob("specs/*/spec.md")


def scenarios():
    found = defaultdict(set)
    for spec in spec_files():
        for line in spec.read_text(encoding="utf-8").splitlines():
            if m := SCENARIO.match(line):
                found[spec.parent.name].add(m.group(1))
    return found


def tags():
    for directory in TEST_DIRS:
        for path in sorted(directory.rglob("*")):
            if path.suffix not in (".go", ".dart"):
                continue
            for number, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
                if m := TAG.match(line):
                    yield path.relative_to(ROOT), number, m.group(1), m.group(2)


def main(args):
    known = scenarios()
    covered = defaultdict(set)
    unknown = []
    for path, number, capability, scenario in tags():
        if scenario in known.get(capability, ()):
            covered[capability].add(scenario)
        else:
            unknown.append(f"{path}:{number}: no scenario {capability!r}: {scenario!r}")

    total = sum(len(s) for s in known.values())
    done = sum(len(s) for s in covered.values())
    width = max(map(len, known))
    for capability in sorted(known):
        print(f"{capability:<{width}}  {len(covered[capability]):>3}/{len(known[capability]):<3}")
        if "--missing" in args:
            for scenario in sorted(known[capability] - covered[capability]):
                print(f"{'':<{width}}    - {scenario}")
    print(f"{'total':<{width}}  {done:>3}/{total:<3}")

    for line in unknown:
        print(line, file=sys.stderr)
    return 1 if unknown else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
