#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

failed=0
check() { # <expected code/api/app> <path>...
  local want=$1 got
  shift
  got=$(if [ "$#" -gt 0 ]; then printf '%s\n' "$@"; fi | ./ci-scope.sh | cut -d= -f2 | paste -sd/ -)
  [ "$got" = "$want" ] || { echo "FAIL: [$*] gave $got, want $want" >&2; failed=1; }
}

check false/false/false openspec/specs/kunden/spec.md
check false/false/false docs/stories/katalog.md README.md AGENTS.md .claude/skills/verify/SKILL.md
check true/false/true openspec/specs/kunden/spec.md apps/app/lib/main.dart
check true/false/true .claude/skills/ui-components/SKILL.md
check true/false/true apps/widgetbook/lib/main.dart
check true/false/true tools/nahbar_lints/pubspec.yaml
check true/true/false apps/api/go.mod docs/glossar.md
check true/true/true apps/api/go.mod apps/app/pubspec.yaml
check true/true/true deploy/hive/nginx.conf
check true/true/true deploy/hive/README.md
check true/true/true .github/workflows/ci.yml
check true/true/true Makefile
check true/true/true
[ "$failed" = 0 ] && echo "ci-scope: ok"
