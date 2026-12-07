#!/usr/bin/env python3
"""Capture user story screenshots for the handbook.

The manifest `docs/stories/screenshots.yaml` names each story's starting URL
and the shots to capture in one page session. Authenticated stories need a
local app backed by a seeded throwaway API:

    SCREENSHOTS_BASE_URL=http://127.0.0.1:8088 python3 scripts/screenshots.py

`python3 scripts/screenshots.py --check` only checks that every story in the
catalog has either an image or a stated reason why it has no screen. CI runs
that check; it needs no browser.

The Playwright dependencies are in `scripts/requirements-screens.txt`; after
installing them, run `python3 -m playwright install chromium` once.
"""

import argparse
import os
import re
import sys
from datetime import datetime, timedelta
from pathlib import Path
from urllib.parse import quote, urlsplit
from zoneinfo import ZoneInfo

import yaml

ROOT = Path(__file__).resolve().parent.parent
MANIFEST = ROOT / "docs/stories/screenshots.yaml"
CATALOG = ROOT / "docs/stories/katalog.md"
OUT = ROOT / "docs/screens/stories"
VIEWPORTS = {"desktop": (1280, 800, 1), "mobile": (390, 844, 2)}
TIMEZONE = "Europe/Berlin"


def load():
    return yaml.safe_load(MANIFEST.read_text(encoding="utf-8"))


def catalog_stories():
    keys = re.findall(r"^### (S\d+):", CATALOG.read_text(encoding="utf-8"), re.M)
    return list(dict.fromkeys(keys))


def story_shots(key, entry):
    if not entry or entry.get("none"):
        return []
    stem = key.lower()
    if "shots" in entry:
        return [
            (OUT / f"{stem}-{index}.png", shot)
            for index, shot in enumerate(entry["shots"], 1)
        ]
    return [(OUT / f"{stem}.png", entry)]


def expand(value):
    """Fills the manifest's date placeholders from the capture clock.

    The demo data is generated around the current day, so a hard-coded date in
    the manifest would show an empty page on the next capture.
    """
    today = datetime.now(ZoneInfo(TIMEZONE)).date()
    monday = today - timedelta(days=today.weekday())
    last_workday = today - timedelta(days=1)
    while last_workday.weekday() >= 5:
        last_workday -= timedelta(days=1)
    return value.format(
        today=today.isoformat(),
        monday=monday.isoformat(),
        last_workday=last_workday.isoformat(),
        current_month=today.strftime("%Y-%m"),
    )


def check():
    stories = catalog_stories()
    manifest = load()
    problems = []
    missing = [key for key in stories if key not in manifest]
    extra = [key for key in manifest if key not in stories]
    if missing:
        problems.append(f"keine Aufnahme geplant: {', '.join(missing)}")
    if extra:
        problems.append(f"Story nicht im Katalog: {', '.join(extra)}")
    without_image = []
    count = 0
    for key in stories:
        entry = manifest.get(key) or {}
        if entry.get("none"):
            continue
        if not entry.get("path") or entry.get("demo") is None:
            problems.append(f"{key}: path und demo fehlen (oder none nennen)")
            continue
        shots = entry.get("shots", [entry])
        if not isinstance(shots, list) or not shots:
            problems.append(f"{key}: shots muss eine Liste mit mindestens einer Aufnahme sein")
            continue
        for path, shot in story_shots(key, entry):
            caption = shot.get("caption") if isinstance(shot, dict) else None
            if "shots" in entry and (not isinstance(caption, str) or not caption.strip()):
                problems.append(f"{path.name}: caption fehlt")
            if not path.is_file():
                without_image.append(path.name)
            count += 1
    if without_image:
        problems.append(f"Aufnahme fehlt (make screens): {', '.join(without_image)}")
    if problems:
        print("screenshots: " + "; ".join(problems), file=sys.stderr)
        return 1
    silent = sum(1 for key in stories if (manifest.get(key) or {}).get("none"))
    print(f"screenshots: {count} Aufnahmen für {len(stories) - silent} Stories, {silent} ohne Oberfläche")
    return 0


def enable_semantics(page):
    page.evaluate("document.querySelector('flt-semantics-placeholder')?.click()")
    page.wait_for_timeout(800)


def click_target(page, target):
    if isinstance(target, str):
        return page.get_by_text(target, exact=True).or_(
            page.get_by_role("button", name=target, exact=True)
        )
    return page.get_by_role(
        target["role"], name=target["name"], exact=target.get("exact", True)
    )


def sign_in(page, base_url, account):
    """Sign in with the seeded demo office account, for screens behind a session.

    Flutter web keeps its own text editing; typing into the input elements does
    not reach it reliably, so the fields are clicked by position in the
    1280x800 desktop layout used during sign-in.
    """
    email = (
        os.environ.get("SCREENSHOTS_EMAIL", "demo@matthias.de")
        if account is True else account
    )
    password = os.environ.get("SCREENSHOTS_PASSWORD", "demo1234")
    page.goto(f"{base_url.rstrip('/')}/login", wait_until="networkidle", timeout=60_000)
    page.wait_for_timeout(2_500)
    page.mouse.click(960, 305)
    page.keyboard.type(email, delay=40)
    page.mouse.click(960, 388)
    page.keyboard.type(password, delay=40)
    page.mouse.click(960, 450)
    try:
        page.wait_for_url(lambda url: "/login" not in url, timeout=15_000)
    except Exception as failure:  # noqa: BLE001 - report the login, not the timeout
        raise RuntimeError(
            f"login as {email} failed; is the API seeded and reachable from the web app?"
        ) from failure
    page.wait_for_timeout(2_000)


def navigate(page, path):
    """Route inside the running app without a reload, so the session survives."""
    page.evaluate(
        "([p]) => { history.pushState({}, '', p); dispatchEvent(new PopStateEvent('popstate')); }",
        [path],
    )
    page.wait_for_timeout(2_500)


def capture(base_url, only):
    from playwright.sync_api import TimeoutError, sync_playwright

    manifest = load()
    unknown = sorted(set(only) - set(manifest))
    if unknown:
        sys.exit(f"unbekannte Story: {', '.join(unknown)}")
    OUT.mkdir(parents=True, exist_ok=True)
    failed = []
    local = urlsplit(base_url).hostname in {"localhost", "127.0.0.1", "::1"}
    with sync_playwright() as p:
        browser = p.chromium.launch()
        for key, entry in manifest.items():
            if only and key not in only:
                continue
            if entry.get("none"):
                print(f"{key}: keine Oberfläche")
                continue
            if entry.get("local_only") and not local:
                failed.append(f"{key}: Aufnahme braucht eine lokale Wegwerf-Instanz")
                continue
            width, height, scale = VIEWPORTS.get(entry.get("viewport", "desktop"), VIEWPORTS["desktop"])
            viewport = {"width": width, "height": height}
            desktop = {"width": VIEWPORTS["desktop"][0], "height": VIEWPORTS["desktop"][1]}
            context = browser.new_context(
                viewport=desktop if entry.get("login") else viewport,
                device_scale_factor=scale,
                timezone_id=TIMEZONE,
            )
            page = context.new_page()
            query = f"demo={quote(str(entry['demo']))}"
            if entry.get("query"):
                query += f"&{expand(str(entry['query']))}"
            path = f"{entry['path']}?{query}"
            url = f"{base_url.rstrip('/')}{path}"
            location = key
            try:
                if entry.get("login"):
                    sign_in(page, base_url, entry["login"])
                    if viewport != desktop:
                        page.set_viewport_size(viewport)
                    navigate(page, path)
                else:
                    page.goto(url, wait_until="networkidle", timeout=60_000)
                    page.wait_for_timeout(2_500)
                captures = []
                for image, shot in story_shots(key, entry):
                    location = image.name
                    if shot.get("scroll"):
                        page.mouse.move(width // 2, height // 2)
                        page.mouse.wheel(0, shot["scroll"])
                        page.wait_for_timeout(500)
                    for field, timeout in (("click", 8_000), ("optional_click", 5_000)):
                        for target in shot.get(field) or []:
                            enable_semantics(page)
                            try:
                                click_target(page, target).first.click(timeout=timeout)
                            except TimeoutError:
                                if field == "click":
                                    raise
                                print(f"{image.name}: {target!r} not offered today", file=sys.stderr)
                            page.wait_for_timeout(1_200)
                    captures.append((image, page.screenshot(animations="disabled")))
                for image, png in captures:
                    location = image.name
                    image.write_bytes(png)
                    print(f"{key}: {image.relative_to(ROOT)}")
            except Exception as failure:
                failed.append(f"{location}: {failure}")
                print(f"{location}: FEHLER {failure}", file=sys.stderr)
            finally:
                context.close()
        browser.close()
    if failed:
        print("\n".join(failed), file=sys.stderr)
        return 1
    return 0


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument(
        "--base-url",
        default=os.environ.get("SCREENSHOTS_BASE_URL", "http://127.0.0.1:8088"),
        help="running web app (default: $SCREENSHOTS_BASE_URL or %(default)s)",
    )
    parser.add_argument("--only", nargs="*", default=[], help="only these stories, e.g. S1 S13")
    parser.add_argument("--check", action="store_true", help="check coverage, take no screens")
    args = parser.parse_args()
    if args.check:
        return check()
    return capture(args.base_url, args.only)


if __name__ == "__main__":
    sys.exit(main())
