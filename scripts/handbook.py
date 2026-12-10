#!/usr/bin/env python3
"""Write the Nahbar handbook as Markdown pages for MkDocs.

Personas, jobs, stories, acceptance criteria (AK), scenarios and their state
come from the same sources and the same code as `make score`
(scripts/story-coverage.py); the start page text from README.md, the
glossary from docs/glossar.md, the data sources from docs/datenquellen.md and the
component catalog page from docs/komponentenkatalog.md.
Nothing in the output is written by hand, so it cannot drift. The score as JSON goes to stand.json on the site. The demo logins in the catalog are left out.

    python3 scripts/handbook.py [--out DIR]

`make handbook` runs this and then builds the site.
"""

import argparse
import importlib.util
import json
import re
import shutil
import sys
from html import escape
from pathlib import Path

import yaml

from screenshots import story_shots

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent
DEFAULT_OUT = ROOT / ".handbook/docs"
REPO = "https://github.com/cedricziel/nahbar"
MARKER = ".handbook-generated"

_spec = importlib.util.spec_from_file_location("story_coverage", HERE / "story-coverage.py")
sc = importlib.util.module_from_spec(_spec)
sys.modules[_spec.name] = sc
_spec.loader.exec_module(sc)

LABEL = {"done": "erfüllt", "pending": "in Arbeit", "untested": "ungetestet", "unspecified": "unspezifiziert"}
MEANING = {
    "done": "Alle Szenarien des AK haben einen laufenden Story-Test.",
    "pending": "Ein Test ist vorbereitet, das Verhalten ist noch nicht gebaut.",
    "untested": "Das AK ist als Szenario beschrieben, ein Test fehlt.",
    "unspecified": "Noch kein Szenario beschreibt das AK.",
}
# A job's role in the catalog is not always the persona's role word.
ROLE_ALIAS = {"Mitarbeiter": "Betreuungskraft", "Kunde": "Kundin"}
SCREENS = {
    "Petra": ("field.png", "Die Feld-App: Tagesplan, Einsatz starten und beenden"),
    "Nicole": ("schedule.png", "Der Dienstplan der Woche"),
    "Matthias": ("dashboard.png", "Das Dashboard mit Kennzahlen und Budgetwarnungen"),
}
SUBPAGE = "../"


def badge(state):
    return f'<span class="badge badge-{state}">{LABEL[state]}</span>'


def progress(t):
    if not t["total"]:
        return "noch keine Akzeptanzkriterien"
    bar = f'<progress value="{t["done"]}" max="{t["total"]}"></progress>'
    return f'<span class="stand">{bar} {sc.frac(t)} AK ({sc.percent(t)})</span>'


def shorten(text, limit):
    if len(text) <= limit:
        return text
    return text[:limit].rsplit(" ", 1)[0].rstrip(",;:") + " …"


def slug(name):
    return name.lower().replace(" ", "-")


def split_job(text):
    role, _, statement = text.partition(": ")
    return role, statement


def table(header, rows):
    return ["| " + " | ".join(header) + " |", "|" + "---|" * len(header), *("| " + " | ".join(r) + " |" for r in rows)]


class Handbook:
    def __init__(self):
        errors = []
        scenarios, self.jobs, self.stories, self.by_ak, self.ak_state = sc.evaluate(errors)
        self.personas = sc.read_personas(errors)
        if errors:
            sys.exit("\n".join(errors))
        self.data = sc.summary(scenarios, self.jobs, self.stories, self.ak_state)
        self.involved = {key: self.involvement(story) for key, story in self.stories.items()}
        manifest = ROOT / "docs/stories/screenshots.yaml"
        self.screens = yaml.safe_load(manifest.read_text(encoding="utf-8")) if manifest.exists() else {}
        journeys = ROOT / "docs/stories/journeys.yaml"
        self.journeys = yaml.safe_load(journeys.read_text(encoding="utf-8")) if journeys.exists() else []
        self.validate_journeys()

    def validate_journeys(self):
        names = {name for name, _ in self.personas}
        for journey in self.journeys:
            where = f"docs/stories/journeys.yaml: {journey.get('key', '?')}"
            if journey.get("persona") not in names:
                sys.exit(f"{where}: unknown persona {journey.get('persona')!r}")
            for step in journey.get("steps") or []:
                story = step.get("story")
                if story not in self.stories:
                    sys.exit(f"{where}: unknown story {story!r}")
                if not self.screens.get(story):
                    sys.exit(f"{where}: {story} has no screenshot entry")
                ak = step.get("ak")
                if ak and ak not in self.stories[story].aks:
                    sys.exit(f"{where}: {story} has no {ak}")
            if not journey.get("steps"):
                sys.exit(f"{where}: no steps")

    def journey_refs(self, journey):
        refs = []
        for step in journey["steps"]:
            story = self.stories[step["story"]]
            if step.get("ak"):
                refs.append(f"{step['story']} {step['ak']}")
            else:
                refs.extend(story.refs())
        return list(dict.fromkeys(refs))

    def journey_status(self, journey):
        return sc.tally([self.ak_state[ref] for ref in self.journey_refs(journey)])

    def tally(self, keys):
        return sc.tally([self.ak_state[ref] for key in keys for ref in self.stories[key].refs()])

    def job_personas(self, job):
        """Personas whose role a job names; a job may name several roles, split by '/'."""
        found = []
        for word in split_job(self.jobs[job])[0].split("/"):
            word = ROLE_ALIAS.get(word, word)
            found += [name for name, role in self.personas if word in role and name not in found]
        return found

    def involvement(self, story):
        """Personas named in the title, the first as lead; else those of its jobs."""
        named = sorted(
            (m.start(), name)
            for name, _ in self.personas
            if (m := re.search(rf"\b{re.escape(name)}\b", story.title))
        )
        if named:
            return [(name, "Hauptperson" if i == 0 else "beteiligt") for i, (_, name) in enumerate(named)]
        derived = [name for job in story.jobs for name in self.job_personas(job)]
        return [(name, "über den Job") for name in dict.fromkeys(derived)]

    def persona_link(self, name):
        return f"[{name}]({SUBPAGE}personas/{slug(name)}.md)"

    def job_link(self, job):
        return f"[{job}]({SUBPAGE}jobs/{job.lower()}.md)"

    def story_link(self, key):
        return f"[{key}]({SUBPAGE}stories/{key.lower()}.md)"

    def story_rows(self, keys):
        return [
            (
                self.story_link(key),
                self.stories[key].title,
                ", ".join(self.persona_link(n) for n, _ in self.involved[key]) or "–",
                ", ".join(self.job_link(j) for j in self.stories[key].jobs),
                progress(self.data["stories"][key]),
            )
            for key in keys
        ]

    def index(self):
        readme = (ROOT / "README.md").read_text(encoding="utf-8")
        intro = re.search(r"^(Mandantenfähige Software .+)$", readme, re.M)
        features = re.search(r"^## Was drin ist\n\n((?:- .+\n)+)", readme, re.M)
        if not intro or not features:
            sys.exit("README.md: intro paragraph or '## Was drin ist' list not found")
        phases = [(f"Phase {p}", t) for p, t in self.data["phases"].items()]
        names = ", ".join(n for n, _ in self.personas[:-1]) + f" und {self.personas[-1][0]}"
        out = [
            "# Nahbar: Handbuch für Personas, Jobs und Stories",
            "",
            intro.group(1),
            "",
            "![Dashboard von Nahbar](assets/screens/dashboard.png)",
            "",
            "## Was Nahbar kann",
            "",
            features.group(1).rstrip(),
            "",
            "## So ist das Handbuch aufgebaut",
            "",
            f"- [Personas](personas/index.md) sind die erfundenen Menschen, für die Nahbar gebaut wird: {names}. Personen und Demodaten sind fiktiv.",
            "- [Jobs to be done](jobs/index.md) beschreiben, wofür jemand Nahbar braucht: Wenn etwas eintritt, will die Person ein Ergebnis erreichen.",
            "- [User Stories](stories/index.md) erzählen einen Ablauf aus Sicht einer Persona. Jede gehört zu einer Phase; Phase 1 kommt zuerst.",
            "- [Abläufe](journeys/index.md) verbinden mehrere Stories zu einem Tag, einer Woche oder einem Abschluss.",
            "- Jede Story hat Akzeptanzkriterien (AK). Ein AK sagt, woran sich zeigt, dass die Story funktioniert. Es ist durch OpenSpec-Szenarien beschrieben, mit Ausgangslage (GIVEN), Auslöser (WHEN) und Ergebnis (THEN).",
            "- Das [Glossar](glossar.md) legt die Begriffe der Oberfläche fest.",
            "- Die [Datenquellen](datenquellen.md) nennen fremde Daten im Produkt mit Lizenz und Stand.",
            "- Der [Komponentenkatalog](komponentenkatalog.md) zeigt jede gemeinsame Komponente der App mit ihren Varianten.",
            "",
            "## Stand",
            "",
            f"Von {self.data['board']['total']} Akzeptanzkriterien sind {self.data['board']['done']} erfüllt ({sc.percent(self.data['board'])}).",
            "",
            *table(
                ["Bereich", "Stand"],
                [("Alle Stories", progress(self.data["board"])), *((n, progress(t)) for n, t in phases)],
            ),
            "",
            "Ein AK zählt als erfüllt, wenn jedes seiner Szenarien einen laufenden Test hat. Jedes AK trägt einen Status:",
            "",
            *table(["Status", "Bedeutung"], [(badge(s), MEANING[s]) for s in LABEL]),
            "",
            "Das Handbuch wird bei jeder Änderung an Katalog, Specs oder Tests aus dem Repository neu erzeugt. "
            f"Die Quellen stehen im [Repository]({REPO}).",
        ]
        return "\n".join(out) + "\n"

    def persona_index(self):
        rows = [
            (self.persona_link(name), role, progress(self.tally(self.persona_stories(name))))
            for name, role in self.personas
        ]
        out = [
            "# Personas",
            "",
            "Die Personas stehen für die Rollen, die Nahbar im Alltag nutzen. Sie und ihre Demodaten sind erfunden.",
            "",
            *table(["Persona", "Rolle", "Stand ihrer Stories"], rows),
        ]
        return "\n".join(out) + "\n"

    def persona_stories(self, name):
        return [key for key in self.stories if any(n == name for n, _ in self.involved[key])]

    def persona_page(self, name, role):
        keys = self.persona_stories(name)
        jobs = [j for j in self.jobs if name in self.job_personas(j)]
        out = [f"# {name}", "", f"**Rolle:** {role}. {name} ist eine erfundene Demo-Persona.", ""]
        if name in SCREENS:
            file, caption = SCREENS[name]
            out += [f"![{caption}]({SUBPAGE}assets/screens/{file})", "", f"*{caption}*", ""]
        out += [f"Stand ihrer Stories: {progress(self.tally(keys))}", ""]
        out += ["## Jobs", ""]
        if jobs:
            out += table(
                ["Job", "Job to be done", "Stand"],
                [(self.job_link(j), split_job(self.jobs[j])[1], progress(self.data["jobs"][j])) for j in jobs],
            )
        else:
            out.append("Kein Job nennt diese Rolle.")
        out += ["", "## Stories", ""]
        rows = [
            (
                self.story_link(k),
                self.stories[k].title,
                dict(self.involved[k])[name],
                f"Phase {self.stories[k].phase}",
                progress(self.data["stories"][k]),
            )
            for k in keys
        ]
        out += table(["Story", "Titel", f"Rolle von {name}", "Phase", "Stand"], rows)
        return "\n".join(out) + "\n"

    def job_index(self):
        rows = [
            (self.job_link(j), role, statement, progress(self.data["jobs"][j]))
            for j in self.jobs
            for role, statement in [split_job(self.jobs[j])]
        ]
        out = [
            "# Jobs to be done",
            "",
            "Ein Job beschreibt, wofür jemand Nahbar einsetzt: in welcher Lage, mit welchem Ziel. Mehrere Stories können denselben Job bedienen, eine Story auch mehrere Jobs.",
            "",
            *table(["Job", "Rolle", "Job to be done", "Stand"], rows),
        ]
        return "\n".join(out) + "\n"

    def job_page(self, job):
        role, statement = split_job(self.jobs[job])
        keys = [k for k, s in self.stories.items() if job in s.jobs]
        personas = ", ".join(self.persona_link(n) for n in self.job_personas(job)) or "keine einzelne Persona"
        out = [
            f"# {job}: {shorten(statement, 70)}",
            "",
            f"> {statement}",
            "",
            f"**Rolle:** {role} · **Personas:** {personas}",
            "",
            f"Stand: {progress(self.data['jobs'][job])}",
            "",
            "## Stories für diesen Job",
            "",
        ]
        if keys:
            out += table(["Story", "Titel", "Persona", "Jobs", "Stand"], self.story_rows(keys))
        else:
            out.append("Noch keine Story bedient diesen Job.")
        return "\n".join(out) + "\n"

    def story_index(self):
        out = [
            "# User Stories",
            "",
            "Jede Story ist einer Phase zugeordnet. Phase 1 kommt zuerst. Die Seite einer Story zeigt ihre Akzeptanzkriterien mit Status und den zugehörigen Szenarien.",
            "",
            "Alle Bilder auf einmal zeigt die [Bildergalerie](galerie.md).",
        ]
        for phase, t in self.data["phases"].items():
            keys = [k for k, s in self.stories.items() if s.phase == phase]
            out += ["", f"## Phase {phase}", "", f"Stand: {progress(t)}", ""]
            out += table(["Story", "Titel", "Persona", "Jobs", "Stand"], self.story_rows(keys))
        return "\n".join(out) + "\n"

    def scenario(self, s):
        body = "\n".join(s.body).strip()
        indented = "\n".join(f"    {line}".rstrip() for line in body.splitlines())
        title = s.title.replace('"', "&quot;")
        return [
            f'!!! note "{title}"',
            f"    {badge(s.state)} · Capability `{s.capability}` · [Quelle]({REPO}/blob/main/{s.spec})",
            "",
            indented,
            "",
        ]

    def story_shots(self, key):
        return story_shots(key, self.screens.get(key))

    def journey_index(self):
        rows = []
        for journey in self.journeys:
            shots = self.story_shots(journey["steps"][0]["story"])
            thumb = (
                f'<img class="journey-thumb" src="{SUBPAGE}assets/screens/stories/{shots[0][0].name}" alt="">'
                if shots else "–"
            )
            rows.append((
                f"[{journey['title']}]({journey['key']}.md)",
                thumb,
                self.persona_link(journey["persona"]),
                str(len(journey["steps"])),
                progress(self.journey_status(journey)),
            ))
        return "\n".join([
            "# Abläufe",
            "",
            "Ein Ablauf verbindet die Stories einer Persona zu dem, was sie an einem Tag, in einer Woche "
            "oder bei einem Abschluss tatsächlich tut. Jeder Schritt nennt Story und Akzeptanzkriterium und "
            "zeigt den Bildschirm; der Stand kommt aus denselben Tests wie das Board.",
            "",
            *table(["Ablauf", "Bild", "Persona", "Schritte", "Stand"], rows),
            "",
        ]) + "\n"

    def journey_page(self, journey):
        out = [
            f"# {journey['title']}",
            "",
            f"**Persona:** {self.persona_link(journey['persona'])} · **Schritte:** {len(journey['steps'])}",
            "",
            f"Stand: {progress(self.journey_status(journey))}",
            "",
            f"> {journey['summary']}",
            "",
            "## Schritte",
            "",
        ]
        shown = set()
        for index, step in enumerate(journey["steps"], 1):
            story, ak = step["story"], step.get("ak")
            out += [f"### {index}. {step.get('title') or story}", "", step.get("text", ""), ""]
            if ak:
                out.append(
                    f"[**{story} {ak}**]({SUBPAGE}stories/{story.lower()}.md#{ak.lower()}) "
                    f"{badge(self.ak_state[f'{story} {ak}'])}"
                )
            else:
                out.append(
                    f"[**{story}**]({SUBPAGE}stories/{story.lower()}.md) "
                    f"{progress(self.data['stories'][story])}"
                )
            out += ["", f"*{self.stories[story].title}*", ""]
            shots = self.story_shots(story)
            if shots and story not in shown:
                shown.add(story)
                # The first shot is the story's entry screen; later shots show
                # an interaction, which reads as the wrong outcome in a journey step.
                image, shot = shots[0]
                out += self.captioned_shot(image.name, shot.get("caption", ""), "journey-shot")
            out += ["---", ""]
        return "\n".join(out) + "\n"

    @staticmethod
    def captioned_shot(image, caption, css_class):
        # Raw HTML is not rewritten by MkDocs; from /stories/<key>/ the shared
        # asset directory is two levels up.
        source = f"../../assets/screens/stories/{image}"
        caption = escape(caption)
        return [
            f'<img class="{css_class}" src="{source}" alt="{caption}">',
            "",
            f"*{caption}*",
            "",
        ]

    def story_sequence(self, key):
        entry = self.screens.get(key) or {}
        if entry.get("none"):
            return ['!!! info "Ohne Oberfläche"', f"    {entry['none']}", ""]
        out = []
        for image, shot in self.story_shots(key):
            out += self.captioned_shot(image.name, shot.get("caption", ""), "story-shot")
        return out

    def gallery(self):
        out = [
            "# Bilder zu den Stories",
            "",
            "Die Galerie zeigt das erste Bild jeder Story. Öffne eine Story, um alle ihre Aufnahmen zu sehen. "
            "Stories ohne Oberfläche nennen den Grund.",
            "",
            '<div class="story-grid">',
        ]
        for key, story in self.stories.items():
            shot = self.screens.get(key) or {}
            title = shorten(story.title, 80)
            if shot.get("none"):
                out.append(
                    f'<a class="story-card story-card-text" href="../{key.lower()}/">'
                    f"<strong>{key}</strong><span>{title}</span><em>{shot['none']}</em></a>"
                )
            elif (shots := self.story_shots(key)):
                image, first = shots[0]
                count = f"{len(shots)} Aufnahmen" if len(shots) > 1 else "1 Aufnahme"
                out.append(
                    f'<a class="story-card" href="../{key.lower()}/">'
                    f'<img src="../../assets/screens/stories/{image.name}" alt="{escape(first.get("caption", ""))}">'
                    f"<strong>{key}</strong><span>{title}</span><em>{count}</em></a>"
                )
        out += ["</div>", ""]
        return "\n".join(out) + "\n"

    def story_page(self, key):
        story = self.stories[key]
        personas = ", ".join(f"{self.persona_link(n)} ({kind})" for n, kind in self.involved[key])
        out = [
            f"# {key}: {story.title}",
            "",
            f"**Phase:** {story.phase} · **Persona:** {personas or 'keine einzelne Persona'}"
            f" · **Jobs:** {', '.join(self.job_link(j) for j in story.jobs)}",
            "",
            f"Stand: {progress(self.data['stories'][key])}",
            "",
            *self.story_sequence(key),
            "## Jobs",
            "",
            *(f"- {self.job_link(j)}: {split_job(self.jobs[j])[1]}" for j in story.jobs),
            "",
            "## Akzeptanzkriterien",
            "",
        ]
        if not story.aks:
            out.append("Für diese Story sind noch keine Akzeptanzkriterien beschrieben.")
        for ak, text in story.aks.items():
            ref = f"{key} {ak}"
            out += [f"### {ak} {{#{ak.lower()}}}", "", f"{badge(self.ak_state[ref])} {text}", ""]
            linked = sorted(self.by_ak[ref], key=lambda s: (s.capability, s.title))
            if not linked:
                out += ["Noch kein OpenSpec-Szenario beschreibt dieses AK.", ""]
            for s in linked:
                out += self.scenario(s)
        return "\n".join(out) + "\n"

    def nav(self):
        out = ["* [Start](index.md)", "* [Personas](personas/index.md)"]
        out += [f"    * [{n}](personas/{slug(n)}.md)" for n, _ in self.personas]
        out.append("* [Jobs to be done](jobs/index.md)")
        out += [f"    * [{j}: {shorten(split_job(t)[1], 50)}](jobs/{j.lower()}.md)" for j, t in self.jobs.items()]
        out.append("* [User Stories](stories/index.md)")
        out.append("    * [Bilder](stories/galerie.md)")
        out.append("    * [Abläufe](journeys/index.md)")
        out += [f"        * [{j['title']}](journeys/{j['key']}.md)" for j in self.journeys]
        out += [f"    * [{k}: {shorten(s.title, 50)}](stories/{k.lower()}.md)" for k, s in self.stories.items()]
        out.append("* [Glossar](glossar.md)")
        out.append("* [Datenquellen](datenquellen.md)")
        out.append("* [Komponentenkatalog](komponentenkatalog.md)")
        return "\n".join(out) + "\n"

    def pages(self):
        yield "index.md", self.index()
        yield "SUMMARY.md", self.nav()
        yield "glossar.md", (ROOT / "docs/glossar.md").read_text(encoding="utf-8")
        yield "datenquellen.md", (ROOT / "docs/datenquellen.md").read_text(encoding="utf-8")
        yield "komponentenkatalog.md", (ROOT / "docs/komponentenkatalog.md").read_text(encoding="utf-8")
        yield "personas/index.md", self.persona_index()
        for name, role in self.personas:
            yield f"personas/{slug(name)}.md", self.persona_page(name, role)
        yield "jobs/index.md", self.job_index()
        for job in self.jobs:
            yield f"jobs/{job.lower()}.md", self.job_page(job)
        yield "stories/index.md", self.story_index()
        yield "stories/galerie.md", self.gallery()
        yield "journeys/index.md", self.journey_index()
        for journey in self.journeys:
            yield f"journeys/{journey['key']}.md", self.journey_page(journey)
        for key in self.stories:
            yield f"stories/{key.lower()}.md", self.story_page(key)


def write(out):
    if out.exists() and any(out.iterdir()):
        if not (out / MARKER).exists():
            sys.exit(f"{out} is not empty and was not generated by this script; refusing to overwrite it")
        shutil.rmtree(out)
    out.mkdir(parents=True)
    (out / MARKER).touch()
    count = 0
    handbook = Handbook()
    for path, text in handbook.pages():
        target = out / path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(text, encoding="utf-8")
        count += 1
    # The score of main is published, not committed: parallel pull requests would conflict on it.
    (out / "stand.json").write_text(
        json.dumps(handbook.data, ensure_ascii=False, indent=2, sort_keys=True) + "\n", encoding="utf-8"
    )
    shutil.copytree(ROOT / "docs/screens", out / "assets/screens")
    (out / "stylesheets").mkdir()
    shutil.copy(ROOT / "docs/handbook/extra.css", out / "stylesheets/extra.css")
    return count


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--out", type=Path, default=DEFAULT_OUT, help="directory for the Markdown pages")
    args = parser.parse_args()
    print(f"{write(args.out.resolve())} pages in {args.out}")


if __name__ == "__main__":
    main()
