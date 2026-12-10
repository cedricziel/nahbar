# Agent guidance

Nahbar is a monorepo: Go API in `apps/api`, Flutter app in `apps/app`, specs in
`openspec/`, board stories in `docs/stories/`. Read `README.md` and
`openspec/config.yaml` before changing behavior.

## Skills

- **UI work in `apps/app`:** load `.claude/skills/ui-components/SKILL.md` before
  writing or changing a screen, table, statistic, filter, select or dialog. One
  shared implementation per component with variants; extend the inventory, don't
  copy a widget into a screen.
- **Board stories:** `.claude/skills/story-climb/SKILL.md` for spec/build PRs,
  scoring and deployment.
- **Verification:** `.claude/skills/verify/SKILL.md` for a throwaway instance
  with Postgres, API, web build and the security/e2e/story suites.

## UI conventions

- Tables: sortable columns, a summary row over the filtered rows, endless
  scrolling for long lists, column filters where a column has more than five
  values, and an export that reflects the current filter and sort. Extend the
  shared table, never build a screen-local one.
- Statistics: `KpiCard` and its variants; no local card copies.
- Selects with more than five options: `SearchSelect<T>`; small fixed enums stay
  dropdowns.
- Every seamless page needs a real route (see `docs/oberflaeche.md`); dialogs
  stay dialogs only for short, focused decisions.
- A new or changed inventory component gets a use case per variant in
  `apps/widgetbook` in the same PR; CI compares the inventory with the catalog.
- Colours, text styles, breakpoints and date formats come from `theme.dart`,
  `models.dart` and `api_mapping.dart`. The budgets in
  `apps/app/test/design_system_lint_test.dart` may only shrink; add a rule when
  a new hand-rolled pattern appears twice.

## Workflow

- Keep PRs semantic and reviewable; specs and build work can be separate.
- Run `make score` (read-only; never commit a score file, CI computes it and
  fails a PR that drops a done scenario), `openspec validate --all`, `flutter analyze --no-fatal-infos`
  and the relevant tests before opening a PR.
- Never deploy or merge from a worker branch; the orchestrator deploys.
