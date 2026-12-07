#!/usr/bin/env python3
"""Take one screenshot per user story for the handbook.

The manifest `docs/stories/screenshots.yaml` names, per story, the URL path,
the demo persona and optionally the texts to click before the shot. The app
serves demo data without login, so every shot is reproducible against a
throwaway or the live instance:

    SCREENSHOTS_BASE_URL=https://nahbar.58lab.org python3 scripts/screenshots.py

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
from datetime import date, timedelta
from pathlib import Path
from urllib.parse import quote

import yaml

ROOT = Path(__file__).resolve().parent.parent
MANIFEST = ROOT / "docs/stories/screenshots.yaml"
CATALOG = ROOT / "docs/stories/katalog.md"
OUT = ROOT / "docs/screens/stories"
VIEWPORTS = {"desktop": (1280, 800, 1), "mobile": (390, 844, 2)}


def load():
    return yaml.safe_load(MANIFEST.read_text(encoding="utf-8"))


def catalog_stories():
    keys = re.findall(r"^### (S\d+):", CATALOG.read_text(encoding="utf-8"), re.M)
    return list(dict.fromkeys(keys))


def image_path(key):
    return OUT / f"{key.lower()}.png"


def expand(value):
    """Fills {today}, {monday} and {current_month} from the capture clock.

    The demo data is generated around the current day, so a hard-coded date in
    the manifest would show an empty page on the next capture.
    """
    today = date.today()
    monday = today - timedelta(days=today.weekday())
    return value.format(
        today=today.isoformat(),
        monday=monday.isoformat(),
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
    for key in stories:
        entry = manifest.get(key) or {}
        if entry.get("none"):
            continue
        if not entry.get("path") or entry.get("demo") is None:
            problems.append(f"{key}: path und demo fehlen (oder none nennen)")
        elif not image_path(key).exists():
            without_image.append(key)
    if without_image:
        problems.append(f"Aufnahme fehlt (make screens): {', '.join(without_image)}")
    if problems:
        print("screenshots: " + "; ".join(problems), file=sys.stderr)
        return 1
    silent = sum(1 for key in stories if (manifest.get(key) or {}).get("none"))
    print(f"screenshots: {len(stories) - silent} Aufnahmen, {silent} ohne Oberfläche")
    return 0


def enable_semantics(page):
    page.evaluate("document.querySelector('flt-semantics-placeholder')?.click()")
    page.wait_for_timeout(800)


def sign_in(page, base_url):
    """Sign in with the seeded demo office account, for screens behind a session.

    Flutter web keeps its own text editing; typing into the input elements does
    not reach it reliably, so the fields are clicked by position in the
    1280x800 desktop layout that every `login` screenshot uses.
    """
    email = os.environ.get("SCREENSHOTS_EMAIL", "demo@matthias.de")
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
    from playwright.sync_api import sync_playwright

    manifest = load()
    unknown = sorted(set(only) - set(manifest))
    if unknown:
        sys.exit(f"unbekannte Story: {', '.join(unknown)}")
    OUT.mkdir(parents=True, exist_ok=True)
    failed = []
    with sync_playwright() as p:
        browser = p.chromium.launch()
        for key, entry in manifest.items():
            if only and key not in only:
                continue
            if entry.get("none"):
                print(f"{key}: keine Oberfläche")
                continue
            width, height, scale = VIEWPORTS.get(entry.get("viewport", "desktop"), VIEWPORTS["desktop"])
            context = browser.new_context(
                viewport={"width": width, "height": height},
                device_scale_factor=scale,
            )
            page = context.new_page()
            query = f"demo={quote(str(entry['demo']))}"
            if entry.get("query"):
                query += f"&{expand(str(entry['query']))}"
            path = f"{entry['path']}?{query}"
            url = f"{base_url.rstrip('/')}{path}"
            try:
                if entry.get("login"):
                    sign_in(page, base_url)
                    navigate(page, path)
                else:
                    page.goto(url, wait_until="networkidle", timeout=60_000)
                    page.wait_for_timeout(2_500)
                for text in entry.get("click") or []:
                    enable_semantics(page)
                    page.get_by_text(text, exact=True).first.click(timeout=8_000)
                    page.wait_for_timeout(1_200)
                for text in entry.get("optional_click") or []:
                    try:
                        enable_semantics(page)
                        page.get_by_text(text, exact=True).first.click(timeout=5_000)
                        page.wait_for_timeout(1_200)
                    except Exception:  # noqa: BLE001 - the base screen still counts
                        print(f"{key}: '{text}' not offered today", file=sys.stderr)
                page.screenshot(path=image_path(key), animations="disabled")
                print(f"{key}: {image_path(key).relative_to(ROOT)}")
            except Exception as failure:  # noqa: BLE001 - report every story, keep going
                failed.append(f"{key}: {failure}")
                print(f"{key}: FEHLER {failure}", file=sys.stderr)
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
