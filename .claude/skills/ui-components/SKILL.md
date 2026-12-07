---
name: ui-components
description: Use this skill whenever you add or change a Flutter screen, table, list, statistic, filter, select, dialog, or any other visual element in apps/app. It keeps the UI consistent over time by insisting on one shared implementation per component with variants instead of per-screen copies, and it defines the house standard for tables (sortable columns, summary row, endless scrolling, column filters, export), KPI cards, searchable selects, and empty/error states.
---

# UI components

Consistency does not come from reviewing every screen harder. It comes from
having one home for each component and extending it there. A second copy is how
a product ends up with fifteen tables that behave differently.

## The reuse ladder

Before writing UI code, in this order:

1. **Search the inventory below.** The component probably exists.
2. **Extend the existing widget** with a parameter, enum, or named variant. A
   visual difference is a variant, not a fork.
3. **Only then add a component** — in `apps/app/lib/widgets.dart` (general) or a
   focused file such as `search_select.dart` — and add it to the inventory in
   this skill in the same PR.
4. **Never copy a component into a screen.** If a screen needs something the
   shared widget cannot express, change the shared widget.

A second implementation is justified only when the _interaction model_ differs
(e.g. `SearchSelect` for long lists vs. a native dropdown for five fixed
values). Name it, document why, and list it here.

## Inventory

| Component                                          | Home                 | What it is for                                               |
| -------------------------------------------------- | -------------------- | ------------------------------------------------------------ |
| `PageHeader`                                       | `widgets.dart`       | Page title, subtitle, actions row; every page starts with it |
| `SectionCard`                                      | `widgets.dart`       | Titled card with optional action; groups content             |
| `ResponsiveTable`                                  | `widgets.dart`       | Horizontal scroll below a minimum width                      |
| `DataTableShell` / `Cell`                          | `widgets.dart`       | Shared table header and flexible cells                       |
| `MobileCard`                                       | `widgets.dart`       | List row for narrow layouts                                  |
| `KpiCard`                                          | `widgets.dart`       | One statistic; `delta`/`footnote` are its variants           |
| `StatusChip`, `CareLevelChip`, `InvoiceStatusChip` | `widgets.dart`       | Status/level/state chips                                     |
| `SoftProgress`, `Avatar`, `InfoRow`, `EntryCard`   | `widgets.dart`       | Small repeated blocks                                        |
| `EmptyState`, `LoadError`, `WarningNotice`         | `widgets.dart`       | The three non-happy states                                   |
| `PullToRefresh`, `SwipeSwitcher`                   | `widgets.dart`       | Gesture wrappers                                             |
| `ExportButton`                                     | `widgets.dart`       | CSV/download action in a `PageHeader`                        |
| `confirmAction`, `runApiAction`                    | `widgets.dart`       | Confirmation and async action with error handling            |
| `SearchSelect<T>`                                  | `search_select.dart` | Searchable select for more than five options                 |
| `MonthStepper`                                    | `filter_bar.dart`    | Month navigation for list pages                              |
| `FilterDropdown`                                   | `filter_bar.dart`    | Filter with a few fixed values                               |
| `FilterSearchSelect`                               | `filter_bar.dart`    | Filter with a long or data-driven list                       |

Brand marks (`NahbarMark`, `NahbarGlyph`) and colours/text styles live in
`theme.dart`. `filter_bar.dart` is the home of filter controls. The local
`_FilterBar` in `schedule.dart` is a known leftover; new screens use the shared
filter widgets. Never hand-roll a colour, font size, breakpoint or date format:
`apps/app/test/design_system_lint_test.dart` counts those and its budgets may
only shrink. When a new hand-rolled pattern appears more than once, add a lint
rule there instead of relying on review.

## Tables: the house standard

Every table uses the shared table widget. When a table grows beyond the basic
`DataTableShell`, extend that widget — do not build a local table. A table is
done when it has:

- **Sortable columns.** A sensible default (date descending, name ascending),
  a visible indicator, stable sort, and sorting applied to the filtered set.
  Action columns are not sortable.
- **A summary row at the bottom.** Counts and sums over the _currently filtered_
  rows, labelled (e.g. „Summe“, „Gesamt“). With endless scrolling it stays
  visible as a footer instead of scrolling away.
- **Endless scrolling or paging for long lists.** Load the next page near the
  bottom, keep filters and sort stable, and never render hundreds of rows at
  once. A page size around 50 is a good default. If the API supports it, page
  and sort on the server; otherwise page the loaded list.
- **Column filters where they help.** A column with more than five possible
  values gets a filter with `SearchSelect` (or a text filter). Small fixed enums
  use a compact dropdown. Active filters are visible as chips and can be reset.
  The page-level filter widgets and the column filters must compose.
- **Export.** `ExportButton` in the `PageHeader`, exporting the current
  filtered and sorted rows — not the raw unfiltered list.
- **All four states.** Loading (skeleton or spinner), empty (`EmptyState`),
  error (`LoadError`), and the data state. At 320 px the table becomes
  `ResponsiveTable`/`MobileCard`; the summary and the export stay available.

## Statistics

Use `KpiCard` for every statistic. A new need (trend, progress, comparison) is a
variant of `KpiCard` or a composition with `SoftProgress`, not a new card class
and not a local `Container`. Keep grid gaps and card padding from the shared
layout tokens so dashboards stay aligned.

## Selects

More than five possible options → `SearchSelect<T>`, with a label, a clear
entry where optional, keyboard support, and a 320 px layout. Five or fewer fixed
values (status, weekday, month, channel, scope) keep the existing dropdown or
specialised calendar control. Details are in `docs/oberflaeche.md`.

## Dialogs and actions

- Yes/no → `confirmAction`; it already handles cancellation and labels.
- Long-running destructive or API actions → `runApiAction`.
- Dialog form content uses the shared form widgets and `SearchSelect`; don't
  build a bespoke picker inside a dialog.
- A dialog stays a dialog for a short, focused decision. If it is a separate
  workflow with its own URL-worthy state, add a route instead (see
  `docs/oberflaeche.md`).

## Tests

- Widget tests at **320 px** and **1280 px** for every table, statistic and form
  change.
- For a shared table: sort order, summary over the filtered rows, filter
  composition, export contents, and the empty/error states.
- Run `flutter analyze --no-fatal-infos` and the relevant `flutter test` files;
  run `flutter test test/design_system_lint_test.dart` before touching shared
  widgets.

## Consolidation on touch

A pull request that changes a page also consolidates **one** local duplicate on
that page into the shared component, and lowers the matching lint budget in the
same PR. That is how the budgets go down instead of merely staying flat.

- Look at the page you are editing: a raw table, a local `*Card`/`*Chip`/`*Stat`
  class, a local filter, a hand-rolled snackbar or progress bar.
- Replace one of them with the shared component. If the shared component cannot
  express the case, extend it with a variant first.
- Lower the budget in `apps/app/test/design_system_lint_test.dart` by exactly
  the number you removed; the test fails if the budget is higher than the
  remaining count.
- If the page has none of these, do nothing — do not manufacture busywork.

New shared components follow the same rule: introduce the component and migrate
one screen in the same PR, then add the ratchet rule. A component without a
migrated user is just another layer.

## Review checklist

- [ ] Did I extend an existing component instead of copying it?
- [ ] Is the new component in the inventory with its variants?
- [ ] Does the table sort, summarise, page, filter and export the filtered set?
- [ ] Did I use `KpiCard`/`SearchSelect` instead of local variants?
- [ ] Are loading, empty and error states covered?
- [ ] 320 px and 1280 px tests exist and pass?
- [ ] Did I consolidate one local duplicate on the page I touched?
- [ ] Did the design-system budgets stay the same or shrink?
