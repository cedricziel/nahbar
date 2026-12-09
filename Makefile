.PHONY: help dev api web test lint build deploy seed db retention hooks analyze

help:
	@echo "make dev     – API und Web-App gemeinsam starten"
	@echo "make api     – Go-API lokal starten (Port 8080)"
	@echo "make web     – Flutter-App im Chrome starten"
	@echo "make test    – Go- und Flutter-Tests"
	@echo "make lint    – go vet + flutter analyze"
	@echo "make hooks   – Pre-commit-Hook aktivieren (dart_pre_commit: Format und Analyzer)"
	@echo "make perf    – Antwortzeiten der Listen-Endpunkte gegen 100 ms prüfen (Seed- und Großmandant)"
	@echo "make security – Mandanten-, Rollen- und Objektzugriffe gegen eine laufende API prüfen (SECURITY_BASE_URL)"
	@echo "make e2e     – Kernabläufe als Rauchtest gegen eine laufende API durchspielen (E2E_BASE_URL)"
	@echo "make stories – API- und UI-Stories gegen eine Wegwerf-Instanz prüfen (braucht chromedriver und GNU Coreutils)"
	@echo "make stories-coverage – zeigen, welche OpenSpec-Szenarien ein Story-Test abdeckt"
	@echo "make score   – Stand der Board-Stories berechnen und die nächsten offenen AK zeigen (nichts wird geschrieben)"
	@echo "make score-ratchet – prüfen, dass der Stand gegenüber BASE (origin/main) nicht sinkt, wie die CI"
	@echo "make handbook – Handbuch aus Katalog, Specs und Tests nach .handbook/site bauen (pip install -r docs/handbook/requirements.txt)"
	@echo "make screens – Story-Bilder für das Handbuch aufnehmen (SCREENSHOTS_BASE_URL, playwright)"
	@echo "make screens-check – geplante Story-Bilder und Abdeckung des Katalogs prüfen"
	@echo "make build   – API und Flutter-Web bauen"
	@echo "make deploy  – Hinweis: Deploy läuft über die TrueNAS-App matthias2"
	@echo "make seed    – Demo-Daten in die lokale DB schreiben"
	@echo "make retention – Standortdaten-Löschjob einmalig ausführen"

dev:
	$(MAKE) -j2 api web

api:
	cd apps/api && go run ./cmd/server

web:
	cd apps/app && flutter run -d chrome --web-port 8081 --dart-define=DEMO=true

test:
	cd apps/api && go test ./...
	cd apps/app && flutter test
	cd tools/nahbar_lints && dart test

# Needs a migrated and seeded database; PERF_SCALE adds a tenant with ~80k visits.
.PHONY: perf
perf: TEST_DATABASE_URL ?= postgres://matthias@localhost:55432/matthias?sslmode=disable
perf:
	cd apps/api && TEST_DATABASE_URL=$(TEST_DATABASE_URL) PERF_SCALE=1 bash -c "set -o pipefail; go test -count=1 -run TestEndpointLatency -v ./internal/api/ 2>&1 | grep -E 'PERF|took|^(---|ok|FAIL)'"

# Black-box suite against a running local API whose database was seeded with SEED_DEMO=true.
.PHONY: security
security: SECURITY_BASE_URL ?= http://localhost:8080
security:
	cd apps/api && SECURITY_BASE_URL=$(SECURITY_BASE_URL) go test -tags security -count=1 -v ./internal/securitytest/

# Walks the main business flows against a running local API seeded with SEED_DEMO=true.
# Creates "E2E …" records in the demo tenant, so it refuses non-loopback URLs.
.PHONY: e2e
e2e: E2E_BASE_URL ?= http://localhost:8080
e2e:
	cd apps/api && E2E_BASE_URL=$(E2E_BASE_URL) go test -tags e2e -count=1 -v ./internal/e2etest/

# Runs the API and UI stories against a throwaway, seeded instance.
.PHONY: stories
stories:
	.claude/skills/verify/scripts/verify.sh --stories

# Lists covered scenarios per capability; fails when a "Story:" tag names no scenario.
.PHONY: stories-coverage
stories-coverage:
	python3 scripts/story-coverage.py --missing

# Scores the board stories (docs/stories/katalog.md) and lists the next open AK.
# Nothing is written: CI computes the score, the handbook publishes it as stand.json.
.PHONY: score
score:
	python3 scripts/story-coverage.py --next 10

# Runs the CI ratchet locally: fails when this checkout scores below BASE (default origin/main).
.PHONY: score-ratchet
score-ratchet: BASE ?= origin/main
score-ratchet:
	-git worktree remove --force .tmp/score-base 2>/dev/null
	git worktree add --detach .tmp/score-base $(BASE)
	python3 scripts/story-coverage.py --root .tmp/score-base --json .tmp/score-base.json > /dev/null; \
	status=$$?; git worktree remove --force .tmp/score-base; [ $$status -eq 0 ] || exit $$status
	python3 scripts/story-coverage.py --ratchet .tmp/score-base.json > /dev/null

# Builds the handbook (personas, jobs, stories) from the same sources as `make score`.
.PHONY: handbook
handbook:
	python3 scripts/handbook.py
	NO_MKDOCS_2_WARNING=1 python3 -m mkdocs build --strict -f docs/handbook/mkdocs.yml

# Captures story screenshots against a running, seeded web app.
.PHONY: screens
screens: SCREENSHOTS_BASE_URL ?= http://127.0.0.1:8088
screens:
	python3 scripts/screenshots.py --base-url $(SCREENSHOTS_BASE_URL)

# Checks all planned images and story coverage without a browser.
.PHONY: screens-check
screens-check:
	python3 scripts/screenshots.py --check

lint: analyze
	cd apps/api && go vet ./...

analyze:
	cd apps/app && flutter analyze --no-fatal-infos

hooks:
	git config core.hooksPath .githooks
	cd apps/app && flutter pub get

build:
	cd apps/api && go build ./...
	cd apps/app && flutter build web --release --no-web-resources-cdn

seed:
	cd apps/api && SEED_DEMO=true go run ./cmd/seed

retention:
	cd apps/api && go run ./cmd/retention

deploy:
	@echo "Hive wird als TrueNAS Custom App verwaltet."
	@echo "Apps → matthias2 → Images ziehen, dann Redeploy; eine Operation zur Zeit."

db:
	@echo "Lokale DB: postgres://matthias@localhost:55432/matthias?sslmode=disable"
	@echo "App-Rolle: matthias_app / matthias_app_dev (lokaler Standard, per APP_DB_PASSWORD beim Migrieren änderbar)"
