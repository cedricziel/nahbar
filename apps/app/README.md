# nahbar app

Flutter client for nahbar. The UI is in German; code and docs are in English.

The shared UI kit lives in six files, listed below. Look here before you write
a widget, a style, a colour or a formatter, and use what exists. A test
(`test/design_system_lint_test.dart`) fails when hand-rolled copies grow.

Run the tests from `apps/app` with `flutter test`.

## Catalog

### `lib/theme.dart`

- `NahbarPalette` (a `ThemeExtension`, read as `context.colors`): every colour, in a light and a dark instance. Brand and status hues (`teal`, `amber`,
  `rose`, `blue`, `green`, `violet`) with `*Soft` backgrounds, plus `sand`,
  `paper` (card and table header fill), `surface`, `ink`, `muted`, `border`.
- `AppText`: text styles `h1`, `h2`, `h3`, `body`, `small`, `label`, `mono`
  (tabular figures, for numbers). `small` and `label` carry size and weight only;
  read them as `context.smallText` and `context.labelText` for the colour.

### `lib/widgets.dart`

- `PageHeader`: title, subtitle and action buttons at the top of a page.
- `SectionCard`: titled card around a block of content or a table.
- `KpiCard`: one figure with label, icon, optional delta and footnote.
- `MobileCard`: card for a list row, tappable with `onTap` on narrow screens.
- `ResponsiveTable`: scrolls a wide table sideways below `minWidth`.
- `DataTableShell` and `Cell`: header row plus rows built from flex cells.
- `StatusChip`: small coloured label.
- `CareLevelChip`: `StatusChip` for a care level ("PG 3").
- `InvoiceStatusChip`: `StatusChip` for an invoice status string.
- `Avatar`: round initials badge.
- `SoftProgress`: thin progress bar.
- `InfoRow`: label and value pair, optional icon.
- `EmptyState`: icon, title and message for a list with no entries.
- `WarningNotice`: one-line amber hint above content.
- `PullToRefresh`: pull-down reload around a scroll view.
- `runApiAction`: runs an API call, shows the error in a snackbar, returns
  whether it succeeded.
- `confirmAction`: yes/no dialog, true only on confirm.
- `ExportButton`: saves the CSV of a list as the screen shows it.
- `NahbarMark`, `NahbarGlyph`: logo mark and the two-people heart glyph.

### `lib/form_dialog.dart`

- `FormDialog`: frame for edit dialogs (scrolls, stacks fields, save button).
- `SaveFlow`: mixin for the dialog state; holds local problems, the server
  error and `saving`, and resolves `fieldError(field)`.
- `tryApi`: runs a call and returns the `ApiError` instead of throwing, so a
  dialog can mark rejected fields. Use `runApiAction` when a snackbar is enough.
- `textField`, `dropdownField`: labelled inputs with `errorText`.
- `OptionalDateField`: pick or clear an optional date.
- `parseDecimal`, `parseCents`, `decimalText`: German decimal input and output;
  `parseCents` returns null for negative or out-of-range amounts.

### `lib/filter_bar.dart`

- `MonthStepper`: previous/next month buttons around the month name.
- `FilterDropdown`: labelled drop-down with an "Alle" entry.

### `lib/models.dart`

- `euro` (`precise: true` for two decimals), `dateDe` (`dd.MM.yyyy`),
  `dateShort` (`dd.MM.`), `monthDe`, `weekdayDe`, `weekdayShort`, `timeDe`
  (`HH:mm`), `hours`, `percent`, `einsaetze` ("1 Einsatz", "2 Einsätze").
- Also here: `initials` (for `Avatar`), `dunningLevelLabel`.

### `lib/api_mapping.dart`

- `apiDate` (`yyyy-MM-dd`) and `apiMonth` (`yyyy-MM`): dates sent to the API.
- The `*FromJson` and `*ToJson` functions map API rows to models.

## Adding to the kit

- Extend an existing component with a parameter before you add a new one.
- Share a new component only when a second screen needs it.
- Put it in the file for its kind above. Do not create a new kit file.
- Keep widgets used by one screen private (leading underscore) in that
  screen's file.
- Add it to the catalog above in the same change.

## Guardrail

`test/design_system_lint_test.dart` counts hand-rolled patterns in `lib/`
outside the file that owns the shared version: confirm dialogs, hand-padded
clock times, ad-hoc `DateFormat`, colour literals, inline `fontSize`, and
breakpoint literals. Each rule has a budget of known leftovers. The count may
not exceed the budget. When a cleanup lowers the count, the test also fails
until you lower the budget to match, so the debt only shrinks.

`test/controls_lint_test.dart` fails on empty handlers (`onPressed: () {}`
and similar) and on any `IconButton` without a `tooltip`.

