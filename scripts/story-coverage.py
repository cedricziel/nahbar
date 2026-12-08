#!/usr/bin/env python3
"""Score how far the board's user stories and the OpenSpec scenarios are done.

Three sources meet here:

- docs/stories/katalog.md lists jobs, stories and their acceptance criteria
  (AK), e.g. "S12 AK2".
- A spec scenario names the AK it describes in a line below its title:

      #### Scenario: Kurzfristige Absage
      - **Story:** S12 AK2

- A story test names its scenario in a comment line above the test:

      // Story: kundenverwaltung: Kunden anlegen

  A test that calls pending(...) exists but is not built yet.

A scenario is done when it has a story test and none of its tests is pending.
An AK is done when it has at least one scenario and all of them are done.
Scenarios that name no AK form the backlog, scored apart from the board.

Specs come from openspec/specs and from open changes; the archive does not
count. The ratchet fails when a done AK is no longer done, an AK disappears
from the catalog, or fewer scenarios are done than on the base branch. Exits 1 on a tag that names no scenario, a malformed or unknown trace
line, a malformed catalog, and with --check or --ratchet on their failures.
"""

import argparse
import json
import re
import sys
from collections import defaultdict
from dataclasses import dataclass, field
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
TEST_DIRS = [
    ROOT / "apps/api/internal/api",
    ROOT / "apps/api/internal/db",
    ROOT / "apps/api/internal/e2etest",
    ROOT / "apps/api/internal/pdf",
    ROOT / "apps/api/internal/retention",
    ROOT / "apps/app/integration_test",
    ROOT / "apps/app/test",
]
CATALOG = ROOT / "docs/stories/katalog.md"
STAND_MD = ROOT / "docs/stories/stand.md"
STAND_JSON = ROOT / "docs/stories/stand.json"

SCENARIO = re.compile(r"^#### Scenario:\s*(.+?)\s*$")
HEADING = re.compile(r"^#{1,4} ")
TRACE_HINT = re.compile(r"\bStory\b\W*:")
TRACE = re.compile(r"^- \*\*Story:\*\* ((?:S\d+ AK\d+)(?:, S\d+ AK\d+)*)$")
TAG = re.compile(r"^(\s*)//\s*Story:\s*([a-z0-9-]+):\s*(.+?)\s*$")
PENDING = re.compile(r"\bpending\(")
# Comments and string literals in Go and Dart, including block comments, raw
# and triple-quoted strings that span lines.
NOISE = re.compile(
    r"/\*.*?\*/|//[^\n]*|\"\"\".*?\"\"\"|'''.*?'''|`[^`]*`"
    r"|\"(?:\\.|[^\"\\\n])*\"|'(?:\\.|[^'\\\n])*'",
    re.DOTALL,
)
PERSONA_ROW = re.compile(r"^\|\s*([^\s|\-][^|]*?)\s*\|\s*([^|]+?)\s*\|")
JOB_ROW = re.compile(r"^\|\s*(J\d+)\s*\|\s*([^|]+?)\s*\|\s*([^|]+?)\s*\|")
STORY = re.compile(r"^### (S\d+):\s*(.+?)\s*$")
STORY_FIELD = re.compile(r"^- (Phase|Jobs):\s*(.+?)\s*$")
AK_LINE = re.compile(r"^- (AK\d+):\s*(.+?)\s*$")

# States from worst to best; an AK takes the worst state of its scenarios.
STATES = [
    ("unspecified", "❌", "noch nicht spezifiziert"),
    ("untested", "⚪", "spezifiziert, ohne Test"),
    ("pending", "⏸", "Test vorbereitet, Umsetzung offen"),
    ("done", "✅", "erfüllt"),
]
RANK = {name: i for i, (name, _, _) in enumerate(STATES)}
ICON = {name: icon for name, icon, _ in STATES}
DONE = "done"


@dataclass
class Scenario:
    capability: str
    title: str
    spec: Path
    aks: list = field(default_factory=list)
    tests: list = field(default_factory=list)  # pending flag per tagged test
    body: list = field(default_factory=list)  # lines below the title, without the trace line

    @property
    def state(self):
        if not self.tests:
            return "untested"
        return "pending" if any(self.tests) else DONE


@dataclass
class Story:
    key: str
    title: str
    phase: str = ""
    jobs: list = field(default_factory=list)
    aks: dict = field(default_factory=dict)  # "AK1" -> text

    def refs(self):
        return [f"{self.key} {ak}" for ak in self.aks]


def spec_files():
    yield from sorted((ROOT / "openspec/specs").glob("*/spec.md"))
    for change in sorted((ROOT / "openspec/changes").iterdir()):
        if change.is_dir() and change.name != "archive":
            yield from sorted(change.glob("specs/*/spec.md"))


def read_scenarios(errors):
    found = {}
    for spec in spec_files():
        current = None
        for number, line in enumerate(spec.read_text(encoding="utf-8").splitlines(), 1):
            if m := SCENARIO.match(line):
                key = (spec.parent.name, m.group(1))
                current = found.setdefault(key, Scenario(*key, spec.relative_to(ROOT)))
                body = [] if current.body else current.body  # first spec to name it supplies the text
            elif HEADING.match(line):
                current = None
            elif current and TRACE_HINT.search(line):
                if m := TRACE.match(line.strip()):
                    current.aks += m.group(1).split(", ")
                else:
                    errors.append(f"{spec.relative_to(ROOT)}:{number}: malformed trace line {line.strip()!r}")
            elif current:
                body.append(line)
    return found


def test_code(text):
    """Code of the test at the start of text, without comments and strings:
    up to where its brackets balance again, or one statement ending in ;."""
    code = NOISE.sub('""', text)
    depth, opened = 0, False
    for i, char in enumerate(code):
        if char in "({[":
            depth, opened = depth + 1, True
        elif char in ")}]":
            depth -= 1
            if opened and depth <= 0:
                return code[: i + 1]
        elif char == ";" and depth == 0:
            return code[: i + 1]
    return code


def read_tags():
    for directory in TEST_DIRS:
        for path in sorted(directory.rglob("*")):
            if path.suffix not in (".go", ".dart"):
                continue
            lines = path.read_text(encoding="utf-8").splitlines()
            tags = [(i, m) for i, line in enumerate(lines) if (m := TAG.match(line))]
            for n, (i, m) in enumerate(tags):
                end = tags[n + 1][0] if n + 1 < len(tags) else len(lines)
                pending = bool(PENDING.search(test_code("\n".join(lines[i + 1 : end]))))
                yield path.relative_to(ROOT), i + 1, m.group(2), m.group(3), pending


def read_catalog(errors):
    jobs, stories, story = {}, {}, None
    for line in CATALOG.read_text(encoding="utf-8").splitlines():
        if m := JOB_ROW.match(line):
            jobs[m.group(1)] = f"{m.group(2)}: {m.group(3)}"
        elif m := STORY.match(line):
            story = stories.setdefault(m.group(1), Story(m.group(1), m.group(2)))
        elif story and (m := STORY_FIELD.match(line)):
            if m.group(1) == "Phase":
                story.phase = m.group(2)
            else:
                story.jobs = [j.strip() for j in m.group(2).split(",")]
        elif story and (m := AK_LINE.match(line)):
            story.aks[m.group(1)] = m.group(2)
        elif line.startswith("#"):
            story = None
    if not stories:
        errors.append(f"{CATALOG.relative_to(ROOT)}: no stories found")
    for story in stories.values():
        if not story.phase or not story.jobs:
            errors.append(f"{CATALOG.relative_to(ROOT)}: {story.key} needs '- Phase:' and '- Jobs:'")
        for job in story.jobs:
            if job not in jobs:
                errors.append(f"{CATALOG.relative_to(ROOT)}: {story.key} names unknown job {job}")
    return jobs, stories


def read_personas(errors):
    """(name, role) from the table above the first section of the catalog."""
    personas = []
    for line in CATALOG.read_text(encoding="utf-8").splitlines():
        if line.startswith("## "):
            break
        if (m := PERSONA_ROW.match(line)) and m.group(1) != "Persona":
            personas.append((m.group(1), m.group(2)))
    if not personas:
        errors.append(f"{CATALOG.relative_to(ROOT)}: no personas found")
    return personas


def evaluate(errors):
    scenarios = read_scenarios(errors)
    for path, line, capability, title, pending in read_tags():
        if s := scenarios.get((capability, title)):
            s.tests.append(pending)
        else:
            errors.append(f"{path}:{line}: no scenario {capability!r}: {title!r}")

    jobs, stories = read_catalog(errors)
    by_ak = {ref: [] for story in stories.values() for ref in story.refs()}
    for s in scenarios.values():
        for ak in s.aks:
            if ak in by_ak:
                by_ak[ak].append(s)
            else:
                errors.append(f"{s.spec}: scenario {s.title!r} names unknown {ak!r}")
    ak_state = {
        ak: min((s.state for s in linked), key=RANK.get) if linked else "unspecified"
        for ak, linked in by_ak.items()
    }
    return scenarios, jobs, stories, by_ak, ak_state


def tally(states):
    return {"done": states.count(DONE), "total": len(states)}


def summary(scenarios, jobs, stories, ak_state):
    per_story = {key: [ak_state[ref] for ref in story.refs()] for key, story in stories.items()}
    phases, per_job = defaultdict(list), defaultdict(list)
    for key, story in stories.items():
        phases[story.phase] += per_story[key]
        for job in story.jobs:
            per_job[job] += per_story[key]
    return {
        "board": tally(list(ak_state.values())),
        "phases": {p: tally(v) for p, v in sorted(phases.items())},
        "jobs": {job: tally(per_job[job]) for job in jobs},
        "stories": {key: tally(states) for key, states in per_story.items()},
        "backlog": tally([s.state for s in scenarios.values() if not s.aks]),
        "scenarios": tally([s.state for s in scenarios.values()]),
        "aks": ak_state,
    }


def frac(t):
    return f"{t['done']}/{t['total']}"


def percent(t):
    return f"{100 * t['done'] // t['total']} %" if t["total"] else "–"


def render_md(data, jobs, stories, by_ak):
    out = [
        "# Stand der User Stories",
        "",
        "Erzeugt von `make score` aus [katalog.md](katalog.md), den OpenSpec-Szenarien und den Story-Tests. Nicht von Hand bearbeiten.",
        "",
        "Ein AK ist erfüllt, wenn jedes Szenario, das es beschreibt, einen Story-Test hat, der nicht mehr als `pending` markiert ist. Die CI führt alle API-Stories aus; UI-Stories laufen mit `make stories`.",
        "",
        "| Status | Bedeutung |",
        "|---|---|",
        *(f"| {icon} | {label} |" for _, icon, label in reversed(STATES)),
        "",
        "## Übersicht",
        "",
        "| Bereich | Erfüllt | Anteil |",
        "|---|---|---|",
        f"| Board, alle AK | {frac(data['board'])} | {percent(data['board'])} |",
        *(f"| Board, Phase {p} | {frac(t)} | {percent(t)} |" for p, t in data["phases"].items()),
        f"| Spec-Backlog (Szenarien ohne Story-Bezug) | {frac(data['backlog'])} | {percent(data['backlog'])} |",
        "",
        "## Jobs",
        "",
        "| Job | Erfüllt | Job to be done |",
        "|---|---|---|",
        *(f"| {j} | {frac(data['jobs'][j])} | {text} |" for j, text in jobs.items()),
        "",
        "## Stories",
    ]
    for key, story in stories.items():
        out += ["", f"### {key}: {story.title}", ""]
        out += [f"Phase {story.phase} · Jobs {', '.join(story.jobs)} · {frac(data['stories'][key])} AK erfüllt", ""]
        if not story.aks:
            out.append("Noch keine Akzeptanzkriterien.")
        for ak, text in story.aks.items():
            ref = f"{key} {ak}"
            out.append(f"- {ICON[data['aks'][ref]]} **{ak}** {text}")
            for s in sorted(by_ak[ref], key=lambda s: (s.capability, s.title)):
                out.append(f"  - {ICON[s.state]} [{s.capability}: {s.title}](../../{s.spec})")
    return "\n".join(out) + "\n"


def print_report(scenarios, data, missing):
    per_capability = defaultdict(list)
    for s in scenarios.values():
        per_capability[s.capability].append(s)
    width = max(map(len, per_capability))
    tagged_total = 0
    for capability in sorted(per_capability):
        items = per_capability[capability]
        tagged = sum(1 for s in items if s.tests)
        tagged_total += tagged
        print(f"{capability:<{width}}  {tagged:>3}/{len(items):<3}")
        if missing:
            for s in sorted(items, key=lambda s: s.title):
                if not s.tests:
                    print(f"{'':<{width}}    - {s.title}")
    print(f"{'total':<{width}}  {tagged_total:>3}/{len(scenarios):<3}")
    print()
    print(f"board AK done   {frac(data['board'])}")
    for phase, t in data["phases"].items():
        print(f"  phase {phase:<8} {frac(t)}")
    print(f"backlog done    {frac(data['backlog'])}")


def print_next(stories, by_ak, ak_state, limit):
    open_aks = [
        (story.phase, n, ref)
        for n, story in enumerate(stories.values())
        for ref in story.refs()
        if ak_state[ref] != DONE
    ]
    print("\nnext:")
    for _, _, ref in sorted(open_aks)[:limit]:
        key, ak = ref.split()
        print(f"  {ICON[ak_state[ref]]} {ref} ({ak_state[ref]}): {stories[key].aks[ak]}")
        for s in by_ak[ref]:
            print(f"      {s.state:<9} {s.capability}: {s.title}")


def ratchet(data, base):
    errors = []
    for ak, state in base["aks"].items():
        if ak not in data["aks"]:
            errors.append(f"{ak} is on the base branch and gone now")
        elif state == DONE and data["aks"][ak] != DONE:
            errors.append(f"{ak} was done on the base branch and is {data['aks'][ak]} now")
    for area, key in (("board", "total"), ("scenarios", "done")):
        if data[area][key] < base.get(area, {}).get(key, 0):
            errors.append(f"{area} {key}: {data[area][key]}, base branch had {base[area][key]}")
    return errors


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--missing", action="store_true", help="list the scenarios no story test covers")
    parser.add_argument("--next", type=int, metavar="N", help="list the first N open board AKs, Phase 1 first")
    parser.add_argument("--write", action="store_true", help="write docs/stories/stand.md and stand.json")
    parser.add_argument("--check", action="store_true", help="fail when stand.md or stand.json is out of date")
    parser.add_argument("--ratchet", type=Path, metavar="BASE", help="fail when the score drops below this stand.json")
    args = parser.parse_args()

    errors = []
    scenarios, jobs, stories, by_ak, ak_state = evaluate(errors)
    data = summary(scenarios, jobs, stories, ak_state)

    print_report(scenarios, data, args.missing)
    if args.next:
        print_next(stories, by_ak, ak_state, args.next)

    md = render_md(data, jobs, stories, by_ak)
    js = json.dumps(data, ensure_ascii=False, indent=2, sort_keys=True) + "\n"
    if args.write:
        STAND_MD.write_text(md, encoding="utf-8")
        STAND_JSON.write_text(js, encoding="utf-8")
    if args.check:
        for path, want in ((STAND_MD, md), (STAND_JSON, js)):
            if not path.exists() or path.read_text(encoding="utf-8") != want:
                errors.append(f"{path.relative_to(ROOT)} is out of date; run `make score`")
    if args.ratchet:
        errors += ratchet(data, json.loads(args.ratchet.read_text(encoding="utf-8")))

    for line in errors:
        print(line, file=sys.stderr)
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())
