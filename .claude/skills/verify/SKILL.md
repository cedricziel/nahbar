---
name: verify
description: Spin up a throwaway Matthias instance (private Postgres 16, migrated and demo-seeded, API on a free port, optionally the Flutter web build) outside the working tree and verify a change end to end with readyz, a login smoke, the security suite and the e2e suite. Use before opening a PR that touches apps/api or apps/app, or whenever you need a running API to check behavior. Not for the live site or the shared local database on port 55432.
---

# Verify

Run the script from anywhere in the repo:

```sh
.claude/skills/verify/scripts/verify.sh            # API: readyz, login, security, e2e
.claude/skills/verify/scripts/verify.sh --web      # also build and serve the Flutter web app
.claude/skills/verify/scripts/verify.sh --unit     # also run `go test ./...` against the throwaway DB
.claude/skills/verify/scripts/verify.sh --stories  # also run the Flutter UI stories in headless Chrome
.claude/skills/verify/scripts/verify.sh --keep     # keep it running for manual checks until Enter
```

The script exits 0 and prints `verify: all checks passed` when everything passed. On failure
it prints the last 50 lines of the API log.

The service takes its time zone from `TZ`, as in production. The script exports `TZ`
(default `Europe/Berlin`) to every process it starts, so
`TZ=UTC .claude/skills/verify/scripts/verify.sh --unit` runs the whole suite in UTC.

## What it does

1. Creates a temp directory with `mktemp -d` under `$TMPDIR`. Everything lives there:
   the Postgres data dir, logs, uploads, the API binary and the web build.
2. Runs `initdb -U matthias --auth=trust`, then starts Postgres on a free port, bound to
   127.0.0.1 with no Unix socket, and runs `createdb matthias`.
3. Runs `go run ./cmd/migrate` as owner `matthias`, with `APP_DB_PASSWORD=matthias_app_dev`.
   It then runs `go run ./cmd/seed` with `SEED_DEMO=true`, which creates the demo tenants with
   password `demo1234`.
4. Builds `./cmd/server` and starts it on a free port. The API connects as `matthias_app`.
5. Checks `/readyz` (`commit` is `dev` for this local build; after a Hive deploy it must equal the main SHA), then logs in as `demo@matthias.de`, then runs
   `go test -tags security ./internal/securitytest/` and
   `go test -tags e2e ./internal/e2etest/` against that API. The API runs with
   `WEBHOOK_ALLOW_PRIVATE_TARGETS=true` and a 1 s poll interval, so the e2e suite can send a
   signed webhook test event to a local receiver and check that the worker delivers it.
   The e2e walk also ends with a change-log step: it reads the history of the client it
   created, the tenant-wide change log and the role checks, so a broken history trigger
   fails this step. A following access-log step polls `GET /api/v1/access` for the
   history reads of that step (success and refusal, with person, route pattern and
   address), checks `viewedBy` in the history and that field staff are refused, so a
   broken access capture or writer fails the run.
6. With `--web`, builds the app with `--dart-define=API_URL=<api>/api/v1` into the temp
   directory. It serves the build with `python3 -m http.server` on a free port and checks
   that the API's CORS preflight allows that origin.
7. With `--stories`, calls `scripts/ui-stories.sh`, the same runner the CI job uses.
   The runner starts chromedriver on a free port and runs each
   `apps/app/integration_test/*_test.dart` with `flutter drive -d web-server --headless`
   against that API. It logs the duration of each file, gives Flutter 150 seconds per file,
   and stops at the first failure. The API allows CORS from the story port. These include the command palette
   stories in `befehlspalette_test.dart`: shortcuts, keyboard opening, commands per role,
   recents, "morgen" and "überfällig".
8. A trap on exit, error, `INT` and `TERM` stops chromedriver, the web server, the API and Postgres, then
   deletes the temp directory. Nothing is left behind, even on failure.

Isolation: the script uses random ports and its own data directory. It never touches the
shared database on port 55432, `apps/api/data/uploads`, or the live deployment. The only
writes inside the repo are Go and Flutter build caches, such as `apps/app/.dart_tool`, and
git ignores them.

Requirements: PostgreSQL 16 client and server binaries on `PATH` (`initdb`, `pg_ctl`,
`createdb`), plus Go, `curl`, `python3`, and `flutter` for `--web` and `--stories`. `--stories` also needs GNU
Coreutils for `timeout` or `gtimeout`, and a
chromedriver that matches the local Chrome, on `PATH` or in `CHROMEDRIVER`; for example
`npx @puppeteer/browsers install chromedriver@<chrome major>`.

## Known noise

- Both suites register OAuth clients, and registration is limited to 10 per minute per address
  (`OAUTH_REGISTER_RATE_LIMIT_PER_MINUTE`). The suites register a handful and reuse them; a new
  test that registers more must reuse a client (`oauthtest.Client.ConnectAs`) or the next run of
  both suites in the same minute may get 429.

- `TestSetRolePasswordAcceptsAnyCharacters` (`apps/api/internal/db`) fails under trust
  auth, because every password is accepted. `--unit` skips it. CI runs it against a
  password-auth Postgres.
- `--unit` takes about 90 s, mostly `internal/api`. `--web` adds about a minute for the
  release build.

## Updating

When you add an API flow worth smoke-testing, put it in the e2e suite
(`apps/api/internal/e2etest/`), not in this script. UI stories go in
`apps/app/integration_test/`; see `docs/user-stories.md`. The script stays a harness. Keep the
env vars in step with `apps/api/internal/config/config.go` and the backend job in
`.github/workflows/ci.yml`.
