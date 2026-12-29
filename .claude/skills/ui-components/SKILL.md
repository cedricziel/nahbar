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
   this skill in the same PR, together with its use cases in the component
   catalog (see below).
4. **Never copy a component into a screen.** If a screen needs something the
   shared widget cannot express, change the shared widget.

A second implementation is justified only when the _interaction model_ differs
(e.g. `SearchSelect` for long lists vs. a native dropdown for five fixed
values). Name it, document why, and list it here.

When changing a local component's appearance or behavior, check the inventory
and consolidate any copy into the shared implementation.

## Inventory

| Component                                          | Home                 | What it is for                                               |
| -------------------------------------------------- | -------------------- | ------------------------------------------------------------ |
| `PageHeader`                                       | `widgets.dart`       | Page title, subtitle, actions row; every page starts with it. `PageHeader.detail(back:, avatar:, title:, meta:, chips:, actions:, compactActions:)` is the header of a detail page (client, employee, invoice): the actions wrap below the title when they do not fit beside it, meta lines ellipsize with a tooltip, and below `detailHeaderWideWidth` the `compactActions` menu replaces the actions. `PageHeader.record(recordAvatar:, titleNote:, compactMeta:, …)` is the tinted band of a person's record (the client page): large round avatar, chips above the actions, and a compact form where `PageHeader.recordIsWide` is false (narrow or low window); show what the compact form drops at the top of the page. The top bar never repeats the title |
| `RecordTabs`                                       | `record_tabs.dart`   | The tabs of a record's detail page; `selected` and `onSelected` tie the open tab to the route, the tabs share the width evenly and scroll once they would get narrower than `recordTabMinWidth`, the open one is filled, a single tab shows no bar. `HistoryTabs` and `historyTab` (`screens/history.dart`) build the „Verlauf“ tab on it |
| `SectionCard`                                      | `widgets.dart`       | Titled card with optional action; groups content. The action sits beside the heading and wraps below it only under 480 px; `inlineAction` keeps a short one beside the title |
| `ResponsiveTable`                                  | `widgets.dart`       | Horizontal scroll below a minimum width                      |
| `NahbarTable` / `NahbarTableColumn`                 | `nahbar_table.dart`  | Sortable tables with filters, paging and CSV; the summary closes the card (bottom border and corners, pinned while rows scroll under it, below the last row of a short list; with a `footer` it ends the card in the scrolling content and the footer follows below the card); a `NahbarTableColumn.summary` puts a total under its column on wide layouts; set `group` on neighbouring columns for a heading band over them (narrow layouts prefix the label with it). Cells sit a fixed `AppTable.columnGap` apart and read one default text style: `emphasis` marks the one primary column, `numeric` right-aligns heading, cells and summary with tabular figures, `shortLabel` stands in for a heading that does not fit, and `NahbarTableColumn.actions` is the header-less column of row actions. `filterMatch` gives a column a free-text filter |
| `EllipsisText`                                     | `widgets.dart`       | One line of text that ends in an ellipsis and shows the full text in a tooltip when it does not fit; the text of table cells and the label of `StatusChip` |
| `Cell`                                            | `widgets.dart`       | Flexible cell used by legacy layouts                         |
| `MobileCard`                                       | `widgets.dart`       | List row for narrow layouts                                  |
| `KpiCard` / `KpiDelta` / `KpiLayout` / `KpiDirection` | `kpi.dart`          | One statistic. `icon` and `color` are optional (no icon, no tile); `KpiLayout.stacked` puts the tile above the value, `KpiLayout.compact` beside it with a smaller number (the grid picks it below the wide width); `info` adds an info icon with a tooltip behind the label; `delta` is a typed `KpiDelta` (text, `KpiDirection` up/down/flat, `goodWhenUp`, optional `comparison` as tooltip; green when good, rose when bad, muted when flat); `footnote`, `warning` tints it as a warning and `onTap` makes it a link |
| `KpiGrid`                                          | `kpi.dart`           | Statistics in rows of equal height: four columns when each card keeps `KpiGrid.fourColumnCardWidth`, three from `compactWidth`, else two (fewer when a card would get narrower than `KpiGrid.minCardWidth`); compact cards below `wideWidth`; a short last row keeps the column width |
| `StatusChip`, `CareLevelChip`, `InvoiceStatusChip` | `widgets.dart`       | Status chips; `StatusChip.filter` for selectable filters, `StatusChip.fortnightly` for „alle 14 Tage“, `StatusChip.doubleStaffed(partnerName)` for „2 Kräfte · <Vorname>“, `StatusChip.partnerMissing` for „2. Kraft fehlt“, `StatusChip.unplanned` for „Ungeplant – Feiertag“, `StatusChip.proof(status)` for the state of a service proof (open, signed, released); the client view uses it |
| `QuickPickChips` / `QuickPick`                    | `widgets.dart`       | Tappable suggestions under a text field; a tap hands the pick to `onPick`, `QuickPick.appendTo(current)` adds its text behind a comma. The field of the carer's Besonderheit uses it |
| `VisitBesonderheiten`                              | `screens/visit_besonderheiten.dart` | Read-only block with the office's and the carer's Besonderheit of a visit, each with author and time; the schedule's visit dialog uses it |
| `DashedBox`                                        | `widgets.dart`       | Dashed outline around a child while `dashed`; marks a visit that is not binding yet (unplanned) |
| `SoftProgress`                                     | `widgets.dart`       | Percentage or indeterminate `SoftProgress.loading`. Set `height: 2` for compact refresh indicators |
| `AppearanceSwitch`                                 | `widgets.dart`       | System, Hell or Dunkel for the signed-in person; applies at once and is kept on this device only. Hidden until `darkThemeReleased`. Lives in the account menu, the field profile and the menu of the client view |
| `Avatar`, `InfoRow`, `EntryCard`                   | `widgets.dart`       | Small repeated blocks; `InfoRow.trailing` holds a row action and is centred on the row; the label sits beside the value (`infoLabelWidth`) and stacks above it below `infoStackWidth` (`stacked` overrides); `Avatar.photo` takes the picture's bytes (`AppState.clientPhoto` caches one future per photo version) and keeps the initials while it loads, when it fails and when there is none; `Avatar.round` is the circle for the tinted record header |
| `LoadingState`                                     | `widgets.dart`       | A page or section that is loading: centred spinner, optional `label`, announced to screen readers. `LoadingState.inline` is the small spinner for a thumbnail or row. Never a bare `CircularProgressIndicator`; a busy button uses `AppButton` |
| `EmptyState`, `LoadError`, `WarningNotice`         | `widgets.dart`       | The three non-happy states; `WarningNotice` is the tinted hint box: `tone` (`NoticeTone.warning`, `danger`, `info`, `success`) sets the colours, `title`, `child` (extra content) and `action`/`actions` (under the text) are its variants. Schedule banners and other tinted boxes use it |
| `PullToRefresh`, `SwipeSwitcher`                   | `widgets.dart`       | Gesture wrappers                                             |
| `ExportButton`                                     | `widgets.dart`       | File export built on tap. Supply `save` when the caller provides the file saver; `ExportButton.fetch` takes a file the server builds (PDF, CSV) and `saveExport` does the same from a menu entry |
| `AppButton` / `AppIconButton` / `ButtonSize` / `ButtonTone` | `buttons.dart` | Every button: `AppButton.primary` (filled), `.secondary` (outlined), `.tertiary` (text) with `label`, `onPressed`, optional `icon`, `size`, `tone`, `busy` (spinner, disabled) and `expand` (full width); `AppIconButton` (`.filled`, `.toggle` for a small on/off icon in a heading) with a required `tooltip`. See *Buttons* below |
| `FormDialog`, `textField`, `dropdownField`         | `form_dialog.dart`   | Frame of the master-data dialogs: scrolls, stacks its `children`, keeps the buttons reachable at 320 px, blocks dismissal while `saving`, shows `error` above the buttons; with `history` and the right role a Daten/Verlauf switch shows the record's change log. `textField` and `dropdownField` are the plain fields inside it (`errorText` marks a field); `SaveFlow` holds validation and save state, `tryApi` turns an `ApiError` into a value, `parseDecimal`, `parseCents` and `decimalText` read and write German amounts |
| `showSignatureDialog`, `SignatureDialog`           | `signature_dialog.dart` | Signature pad in a dialog; answers a PNG data URL or null; `choice` puts what the person decides with the signature above the pad. The pad stays light with dark ink in both themes because the signature goes into light proof documents |
| `AssignmentChoice`                                 | `assignment_choice.dart` | The two Abtretungen (§ 45b, Verhinderungspflege) as checkboxes, preselected by `initial`; a null `onChanged` makes them read-only. The month signature of the client and the office's „Abtretung voreinstellen“ use it |
| `confirmAction`, `runApiAction`                    | `widgets.dart`       | Confirmation and async action with error handling            |
| `showNotice`                                       | `widgets.dart`       | Success, error or info feedback, with optional undo, custom action or warnings |
| `SearchSelect<T>`                                  | `search_select.dart` | Searchable select for more than five or data-driven options; up to five fixed options in a form use the `dropdownField` helper of `form_dialog.dart` (null `onChanged` makes it read-only), a filter `FilterDropdown`. A raw `DropdownButton` is counted by the lint |
| `MultiSearchSelect`                               | `search_select.dart` | Several values from a long list: a `SearchSelect` adds, chips remove; a chosen value the list no longer offers stays chosen; `fixed` chips are always part of the choice and have no remove button. The client dialog uses it for tasks, health notes and preferred or excluded carers |
| `DateField`                                        | `date_time_fields.dart` | Bounded date selection with calendar and keyboard entry. Set `clearable` for an optional value; `DateField.typed` takes the date as typed text (`12011936`, `3.7.1941`) with the calendar one tap away, for dates far in the past such as a birth date |
| `TimeField`                                        | `date_time_fields.dart` | 24-hour time selection with dial and keyboard entry. Set `clearable` for an optional value |
| `CareSlotList` / `CareSlotDraft`                    | `care_slot_list.dart`, `screens/care_demand_dialog.dart` | Einsätze (1–4) of a client's care demand: one plain row for a single Einsatz without label, time and carer, else one row each with a menu to edit or remove and „Einsatz hinzufügen“; the draft holds label, demand, start or window (`TimeField`) and the regular carer (`SearchSelect<Employee>`) |
| `EditableList` / `EditableListItem`                | `editable_list.dart` | Settings list of named entries to sort, rename, deactivate and remove: one compact row per entry (drag handle, inline field, switch, ⋮ menu with „Nach oben“, „Nach unten“, „Entfernen“), an add row, remove with „Rückgängig“ instead of a confirm, and a save footer that waits for a change (`saved` vs `items`, `onSave`, `onDiscard`); `errors` stand under their row, `editable: false` is a plain list. Check a list with `EditableList.problems` before sending it. The customer lists in the settings use it |
| `SeriesRhythmFields`                               | `series_rhythm_fields.dart` | Rhythm of a series: weekly or 14-day with a Monday start week |
| `DayTimeline` / `TimelineRow` / `TimelineBar`      | `day_timeline.dart`  | Soll and Ist of one day per carer on a shared hour axis (working day, planned visits, visits as they happened); bars carry marks (open, called off, deviating, reviewed, Besonderheit with its texts as tooltip) and a tap callback; a bar with `onChangeTimes` can be dragged as a whole or by its edges in steps of 5 minutes (mouse directly, touch after a long press) |
| `SollIstTable` / `SollIstRow`                      | `day_review_table.dart` | The visits of a day as plan against actual on `NahbarTable`: carer filter, deviation highlighted past 30 minutes, Besonderheit column, summary of Soll, Ist, km, deviation and visits with Besonderheit, CSV export of the filtered rows |
| `MonthStepper`                                    | `filter_bar.dart`    | Month navigation: chevrons around the month's name (`showLabel: false` where the page shows it already), optional `min`/`max`, `showToday` for „Heute“, `enabled`; the list pages, travel, the invoice dialog and the vacation calendar use it. Steps of years stay with the vacation planner |
| `WeekStepper`                                     | `filter_bar.dart`    | Week navigation (Mondays) with „Heute“ and an optional label; the schedule and the open demand use it |
| `DayStepper`                                      | `filter_bar.dart`    | Day navigation with „Heute“, the date as its label; the day review uses it. `WeekStepper`, `WeekPairStepper` and `DayStepper` share one private button bar |
| `SuggestionDetails`                               | `widgets.dart`       | One ranked carer with reasons and soft warnings; the substitute dialog and the care demand planning use it as `SearchSelect.optionBuilder` |
| `WeekPairStepper`                                 | `filter_bar.dart`    | Navigation by pairs of an odd and the following calendar week with „Heute“; the two-week utilization uses it |
| `ViewSwitch<T>` / `ViewSegment`                    | `filter_bar.dart`    | Segmented switch between views of one page (`ViewSegment(value, label, icon:)`; scales down instead of overflowing at 320 px, 40 px high from `AppControlHeight`); the change log, vacation and day review use it. A `SegmentedButton` that is a form input (a choice inside a dialog or form) stays one and is counted by the lint |
| `UtilizationViewSwitch`                           | `filter_bar.dart`    | `ViewSwitch` „Monat \| Zwei Wochen \| Planungstafel“ at the top of the three utilization views |
| `PlanningBoard` / `PlanningBoardList` / `DemandCard` / `DropBar` / `MoveBar` / `SuggestionPanel` / `SuggestionBadge` / `PlusMinusCell` | `planning_board.dart` | The planning board: one row per carer with Soll, Ist and the plus and minus hours as a traffic light (`plusMinusColor`; the API decides the level), the tour of every day of week A and B, blocked days named; `PlanningBoardList` is its list mode below 1280 px, one card per carer and week; `DemandCard` shows an open Einsatz and offers „Einplanen“ unless it can be dragged (drag, tap or Enter picks it up, a cell takes it); `DropBar` confirms a drop with rhythm, start (`TimeField`), first day and the warnings or conflicts of the probe, and refuses a conflict; `SuggestionPanel` lists the best five cells of a picked card (numbered like the `SuggestionBadge` on the board, reasons through `SuggestionDetails`) and offers „Einplanen“ on the card in list mode; `MoveBar` asks „Ab wann?“ before an entry of a series moves to another cell (a single visit opens the schedule instead) |
| `Legend` / `LegendEntry`                          | `legend.dart`        | Wrap of small marks with a muted label under or beside a chart or calendar; the entry's constructor names the mark: `dot` (category), `bar` and `outline` (calendar day, outline for an open request), `swatch` (shaded background, `large` for a planner cell) and `badge` (lettered planner cell, `outlined` for a request). The week schedule, the vacation calendar and `YearPlanner` use it |
| `FilterPanel`                                      | `filter_bar.dart`    | Collapsible „Filter“ card with „N aktiv“ and „Zurücksetzen“ around its filter controls, open while one is set; the week schedule uses it |
| `FilterDropdown`                                   | `filter_bar.dart`    | Filter with a few fixed values, `AppControlHeight.filter` tall; `width` overrides the default 168 px |
| `FilterSearchField`                                | `filter_bar.dart`    | Free-text filter in a filter row: same height, text style, floating label and end icon as the selects; `hint` names what it searches, `width` overrides the default 168 px. „/“ and ⌘F/Ctrl+F focus it on the page on top; ⌘K/Ctrl+K stay with the palette. A free-text search over a table is always this field, so the shortcuts work everywhere. `FilterSearchField.column` is the text filter of one table column, without the shortcuts; `NahbarTable` builds it from `filterMatch` |
| `ColumnFilterButton`                               | `filter_bar.dart`    | Filter icon in a column heading that opens the filter of the column: free text without `options`, a list with „Alle“ otherwise, with a search field above five options; teal while a filter is set. `NahbarTable` places it |
| `FilterSearchSelect`                               | `filter_bar.dart`    | Filter with a long or data-driven list; `width` overrides the default 168 px |
| `UtilizationChart`                                | `utilization_chart.dart` | Utilization per carer as bars, the most noteworthy first (by distance from Soll, in percent from the 70–100 % corridor). `mode: UtilizationMode.hours` (default) pairs a Soll bar (`colors.tealMuted`, ≥ 3:1 on the surface in both themes) with an Ist bar; `UtilizationMode.percent` draws Ist ÷ Soll as one bar with a 100 % line and the shaded corridor and puts the hours into the tooltip. Ist is amber below and rose above Soll. The axis ends at a round step above the highest bar, ticks carry their unit, the chart is clipped, a `Legend` names the colours and the widget sizes itself (`height` is the plot). `limit` keeps the first carers and adds „8 von N“, with `onShowAll` also „Alle anzeigen“; no rows shows a short note. The dashboard (percent) and the monthly utilization (hours) use it |
| `YearPlanner`                                     | `year_planner.dart`  | One row per employee, one column per day of a year under month headings; weekends and holidays shaded, absences marked U/K/S (open requests only outlined), names pinned while the days scroll, legend included; `absenceKindColor` is the colour of a kind |
| `ChatRoomList` / `ChatRoomEntry`                  | `chat_rooms.dart`    | The rooms of the chat in the order given; they never reorder by activity. `style: ChatRoomListStyle.compact` (one line, for the office column, `selectedId` marks the open room) or `roomy` (card with last message and time, for the phone). An entry shows a number for mentions and replies, else a dot when something is new, and marks muted and archived; `.loading` and `.failed` are its other states. `ChatRoomView.notJoined` is a room the person manages but is not in: name, `ChatMembership` and member count, and it does not open. Does not scroll by itself. View model `ChatRoomView` in `chat_models.dart` |
| `ChatNewMark`                                     | `chat_rooms.dart`    | Something new at the end of a line, in the room list and on a message's reply line: the number of mentions and replies (`ChatNewMark.mentionLabel`), else a dot, grey when `muted`; `unreadLabel` names what the dot stands for |
| `ChatVisitCard`                                   | `chat_visit.dart`    | A visit linked in a chat message: day, time and service for everyone, client and address only when the data holds them, else „Kunde nur für Zuständige sichtbar“. `onOpen` makes it a link (only with a client), `onRemove` is the variant at the composer |
| `ChatEmojiPicker`                                 | `chat_emoji.dart`    | The offered emoji (`chatReactions`) in a grid, to react and to write with. Each is a button named by `chatEmojiName`. A new emoji also needs a name and its glyph in the bundled `NotoColorEmoji` subset (`test/font_coverage_test.dart`) |
| `ChatMessage`                                     | `chat_message.dart`  | One chat message, compact and without a bubble. `continued` leaves out name and avatar; mentions are marked, the reader's own also tints the row; reactions, linked visit, reply count with a mark for unread replies and mentions; states waiting, rejected with a reason (its text can be copied), deleted (who and when) and pseudonymised author. `ChatActions` holds what the person may do: a null action is not offered, delete and discard are confirmed inside. Actions sit behind a button on hover or focus and behind a long press. View models in `chat_models.dart` |
| `ChatTimeline`                                    | `chat_timeline.dart` | The history of a room, oldest entry first: day dividers, „Neu“ before `firstUnreadId` (where it opens, else at the newest), messages of one author within five minutes grouped, room notes; `onLoadOlder` asks for the next page once, `olderFailed` offers a retry. A reader at the newest follows what arrives, one further up is not moved; `showNewest()` of its `ChatTimelineController` brings them down. `.thread` shows a message with its replies from the top, older ones behind a button; `.loading`, `.failed` and the empty room are its other states. Give it a key per room |
| `ChatDivider` / `ChatRoomNote`                    | `chat_timeline.dart` | The lines the timeline draws itself: `.day`, `.unread`, `.replies`, and a system note with its time (`ChatRoomNoteView`) |
| `ChatComposer`                                    | `chat_composer.dart` | Where a chat message is written: mention list after „@“, linked visit, emoji, send; `archived` disables it. `onSend` takes a `ChatDraft`, its `ChatMention`s placed in the text, and the field empties. A name several members have mentions nobody until picked, and a line says so. Give it a key per room and thread; `onChanged` and `initialDraft` keep a draft while it is away |
| `ChatConversationView` | `chat_conversation_view.dart` | A room, or with `threadId` a message with its replies, wired to the `ChatStore`: `ChatTimeline` with its loading, failed and not-available states, and the `ChatComposer` with drafts, mentions and the permitted actions. Without a connection it says „Keine Verbindung · Stand …“ above the loaded history. Fills the height it gets and has no header; office and field pages add their own. Key it per room and thread |
| `showChatVisitPicker`                             | `chat_visit.dart`    | Dialog to choose the visit a message links, with loading, error and empty state. `ChatComposer` opens it; `load` returns published visits the person may open |
| `ChatMemberList` / `showChatMembers` | `chat_members.dart` | Who is in a room; people who cannot take part are marked „Inaktiv“ and, with `onRemove`, can be removed. The function shows the list in a dialog with loading and error |
| `ChatRoomActions` / `openNewRoom` | `chat_room_actions.dart` | The header of an open room: member count with the member list, and a menu to mute, change and archive by right. `openNewRoom` loads who may be chosen and opens „Neuer Raum“ |
| `NewRoomDialog` / `showNewRoomDialog`             | `chat_new_room.dart` | „Neuer Raum“: name, purpose, then all staff, certain roles or certain people (the creator fixed); says how many will be in. No team option. `onCreate` takes a `ChatRoomDraft`. With `initial` it changes a room („Raum ändern“): it asks before opening a room to everyone and marks inactive people; `general` keeps name and membership |
| `ChatUnsentList` | `chat_unsent.dart` | Refused chat messages with room, time, text or linked visit, reason, „Text kopieren“ and „Verwerfen“ (asks first), for where their room may be out of reach (above the field and the office room list). Takes no room when there is none. View model `ChatUnsent` in `chat_store.dart` |
| `ChatNotSentMark` | `chat_unsent.dart` | Mark on the way to the chat while a refused message waits; stands beside `ChatNewMark`, never replaces it |

Brand marks (`NahbarMark`, `NahbarGlyph`) and colours/text styles live in
`theme.dart`. Colours are **roles**, not constants: read them with
`context.colors.rose` (`NahbarPalette` in `theme.dart`, one instance per light
and dark theme), never `NahbarColors.rose`, `Colors.white` or `Color(0x…)` in a
screen. The lint counts all three forms and the budgets only shrink. Need a
colour no role covers (for example a new chart series)? Add a role to both
palettes and keep `test/theme_contrast_test.dart` green. Documents and the
signature pad stay light in both themes (`SignaturePalette`). `filter_bar.dart` is the home of filter controls; screens use the shared
filter widgets. Never hand-roll a colour, font size, breakpoint or date format:
`apps/app/test/design_system_lint_test.dart` counts those and its budgets may
only shrink. When a new hand-rolled pattern appears more than once, add a lint
rule there instead of relying on review.

## Component catalog

`apps/widgetbook` shows every component of the inventory with its variants and
states. A new or changed inventory component needs **a use case per variant
(and per empty, error and loading state) in the same PR**.

- Start it: `cd apps/widgetbook && flutter run -d chrome`.
- Use cases live in `apps/widgetbook/lib/use_cases/<home file>/<component>.dart`
  and are registered in `lib/catalog.dart`. The component's name is the
  identifier from the first column of the inventory table, use case names are
  German (`Standard`, `mit Delta`, `leer`, `Fehler`, `lädt`).
- Data comes from `demo_data.dart` or `fixtures.dart`: invented people only, no
  API call. The catalog is public on GitHub Pages.
- CI job `widgetbook` fails when the inventory and the catalog disagree (a new
  component without a use case, a catalog entry without an inventory row), when
  a use case throws or overflows at 320, 800 or 1280 px, and when the web build
  breaks. A companion type that has no picture of its own (`NahbarTableColumn`,
  `TimelineRow`, `TimelineBar`, `SollIstRow`, `QuickPick`, `CareSlotDraft`, `ViewSegment`, `LegendEntry`) is
  listed in `shownBy` in `apps/widgetbook/test/support/inventory.dart` with the
  component that shows it.

## Layout tokens

Use the scales in `theme.dart` for padding and gaps (`AppSpacing`), uniform
corner radii (`AppRadius`), and explicit icon sizes (`AppIconSize`). Let icons
inherit their size where the theme already sets it. When touching a widget,
replace its matching literals with tokens of the same value. Keep existing
off-scale values until a visual change calls for adjusting them.

**Page gutter.** Every office page insets its content by `context.pagePadding`
(`PageInsets` in `theme.dart`): 24 px, 16 px below `compactWidth` (600). Hand it
to the page's outer `SingleChildScrollView`/`ListView`, never write `24`, `16` or
`AppSpacing.xl` there. `NahbarTable` reads the same `context.pageGutter`, so a
table page lines up with every other page. The lint rule „hand-set page
gutters“ fails on the literal form.

**One title.** `PageHeader` is the only place a page's title appears. The top bar
(`AdminShell`) carries global controls and a muted breadcrumb
(`NavEntry.breadcrumb`, „Abrechnung › Rechnungen“); do not add the page title,
a subtitle or a page-local heading row to it. A page that has no `PageHeader`
(the assistant, detail pages) brings its own heading.

**Button text.** A button's `textStyle` replaces the default instead of merging
into it, so derive it from the theme (`textTheme.labelLarge?.copyWith(…)`), never
a bare `TextStyle(…)`; it would render in the platform font. The lint rule „bare
button text styles“ has a budget of zero.

The design-system lint counts numeric literals in `EdgeInsets.all`,
`BorderRadius.circular`, and the `size` argument of `Icon` across `lib/`.
Lower the corresponding budget when you remove a literal.

## Tables: the house standard

Use `NahbarTable<T>` in a bounded viewport. Define each column with
`NahbarTableColumn<T>`. The customer list shows how to plug in a page
filter and put the export button in a `PageHeader`. Extend `NahbarTable<T>`
when a migration needs a new variant. The lint budget for `DataTableShell(`
is zero outside `nahbar_table.dart`.

A table is done when it has the following features.

- **Cells that hold together.** Neighbouring cells sit `AppTable.columnGap`
  apart in the headings, the rows and the summary. Text goes through
  `EllipsisText` (one line, ellipsis, tooltip with the full text) instead of
  wrapping into the next cell. Cells take the default style (`AppText.cell`
  over the ink colour); do not restyle a cell where it only repeats that. One
  column per table is the primary one: `emphasis: true` (ink, semibold).
- **Numbers.** Amounts, kilometres, hours and counts are `numeric: true`:
  heading, cells and summary are right-aligned with tabular figures
  (`AppText.numeric`), so the digits line up. A colour that carries meaning
  (an amount in warning red) stays a `TextStyle(color: …)` over the cell style.
- **Row actions.** Put them in `NahbarTableColumn.actions(width: …)`: no
  heading, not sortable, a fixed width, the actions aligned at the start so
  they begin at the same x in every row. An action that is only an icon needs
  a tooltip (an `IconButton` brings its own `tooltip`).
- **One control height.** The controls above a table (`FilterDropdown`,
  `FilterSearchSelect`, `StatusChip.filter`, the medium `AppButton` of the
  export) are `AppControlHeight.filter` (40) tall; the filters share
  `AppText.filterControl` (`context.filterControlStyle`). A `SearchSelect` used
  as a filter is `dense`.
- **Date ranges.** One range, one format: `dateRangeDe(start, end)` gives
  „01.–30.11.2026“ (the year always appears). Do not build a range from two
  `DateFormat`s.
- **Headings on one line.** A heading ellipsizes with a tooltip. Where a long
  label does not fit its column, set `shortLabel`.
- **Sortable columns.** A sensible default (date descending, name ascending),
  a visible indicator, stable sort, and sorting applied to the filtered set.
  Action columns are not sortable.
- **A summary row at the bottom.** Counts and sums over the _currently filtered_
  rows, labelled (e.g. „Summe“, „Gesamt“). It is the closing row of the table
  card: same width and edges as the card, the cells' inset, the card's bottom
  border and corners. With endless scrolling it stays pinned at the bottom of
  the card instead of scrolling away. Give columns a `summary` to put each
  total under its column (the count under the name, the sum under the amount);
  the table-level `summary` list stays for narrow layouts. `footer` content goes below the card, never between rows and
  summary.
- **Endless scrolling or paging for long lists.** Load the next page near the
  bottom, keep filters and sort stable, and never render hundreds of rows at
  once. A page size around 50 is a good default. If the API supports it, page
  and sort on the server; otherwise page the loaded list.
- **Column filters where they help.** On a wide table the filter opens from an
  icon in the column heading (`ColumnFilterButton`, built by `NahbarTable`);
  the row above the table holds only `pageFilters`. A column with more than five
  possible values gets a searchable list. Set `filterValue` to derive options
  from the rows. Set `filterOptions` for fixed values. Active filters are visible as chips and can be reset.
  Set `filterMatch` instead for values a user types rather than picks (phone,
  reference number): `containsText`, or `containsPhone` for phone numbers in
  any notation, both in `text_match.dart`.
  The page-level filter widgets and the column filters must compose.
- **Filters on small screens.** `NahbarTable` does this, never the screen:
  `pageFilters` (search, period, team) always show; in the card layout, when
  the controls need more than one row, the column filters fold behind a „Filter“
  button with the number of active ones, and active filters stay as chips. Put
  a filter in `pageFilters` only when people need it at all times.
- **Export.** `ExportButton` in the `PageHeader`, exporting the current
  filtered and sorted rows — not the raw unfiltered list.
- **All four states.** Loading (`LoadingState`), empty (`EmptyState`),
  error (`LoadError`), and the data state. On narrow screens the table renders
  the same columns as `MobileCard` entries. The summary and export remain
  available.

## Statistics

Use `KpiCard` for every statistic and lay several out with `KpiGrid`, never in
a `Wrap` or a row of `SizedBox(width: …)`. The grid gives every card of a row
the height of the tallest, picks the column count from the width it gets and
renders compact cards below the wide width. A new need (trend, progress,
comparison) is a variant of `KpiCard` or a composition with `SoftProgress`, not
a new card class and not a local `Container`.

- Pass `delta` only with a real comparison from the API; set `goodWhenUp:
  false` where a falling number is good news (open invoices) and name the
  comparison („ggü. Vormonat“) in `comparison`.
- Put a definition in `info` (what „Auslastung“ counts), not something the
  reader needs to understand the number.
- A card that stands alone, such as a link above a schedule, may sit outside
  a grid; `design_system_lint_test.dart` budgets those.

## Selects

More than five possible options → `SearchSelect<T>`, with a label, a clear
entry where optional, keyboard support, and a 320 px layout. Five or fewer fixed
values (status, weekday, month, channel, scope) keep the existing dropdown or
specialised calendar control. Details are in `docs/oberflaeche.md`.

## Settings lists

A list of named entries that the office sorts, renames, deactivates and removes
(task lists, choices, catalogs of labels) is an `EditableList`, not a column of
text fields with arrow buttons. The screen holds `items` and `saved`, maps its
model to `EditableListItem` and back, and keeps its own API call and error
mapping. A remove is undone through the notice, never confirmed in a dialog.

## Buttons

Never write `FilledButton`, `OutlinedButton`, `TextButton`, `IconButton` or a
`styleFrom(...)` in a screen. Use `AppButton` or `AppIconButton` from
`buttons.dart`; the theme gives a raw button the look of `AppButton` in medium,
but the shared component is the one place that knows sizes and tones. A label
that is not plain text, or another shape, is a new variant of `AppButton`.

**Kind: how much weight an action has.**

- `AppButton.primary` (filled): the one main action of a view or dialog. At
  most one per view or dialog.
- `AppButton.secondary` (outlined): an alternative or a further action next to
  the primary.
- `AppButton.tertiary` (text): low emphasis, a dialog's cancel, an action inside
  a toolbar or a row.
- `AppIconButton`: an action without a label. The `tooltip` is required; it is
  also the label for screen readers. `.filled` is for the one main action beside
  a field, such as sending a message.

**Tone: what the action means.**

- `ButtonTone.destructive` for deleting, rejecting, withdrawing and cancelling a
  booking. A destructive action is confirmed with `confirmAction`, the button
  itself only opens that dialog or runs it with `runApiAction`.
- `ButtonTone.warning` for an action that ends something that is running, such
  as ending a visit.
- `ButtonTone.onDark` on a dark teal surface, such as the field app's header and
  the login panel.
- `ButtonTone.onAccent` on a teal fill, such as the update banner.
- `ButtonTone.normal` otherwise. Colours come from `context.colors`, never from a
  `styleFrom`.

**Size: where the button sits.**

- `ButtonSize.small` (min height 32): tables, toolbars, dense rows, next to
  chips. Every action inside a `NahbarTable` row or a `MobileCard` entry is
  small, so rows stay even. Use a small `AppIconButton` with a tooltip where a
  label is not needed, and an overflow menu when a row has more than two
  actions.
- `ButtonSize.medium` (min height 40, the default): pages and dialogs.
- `ButtonSize.large` (min height 48): the primary action of the field app and
  other touch-first flows, often with `expand: true`.
- On a phone every button keeps a touch target of at least 48 px; the Material
  tap target pads a smaller button, so do not shrink it with `visualDensity` or
  `tapTargetSize`.

Pass `busy: true` while the action runs instead of building a disabled button
with a hand-made spinner. The `key` of an `AppButton` goes to the Material
button underneath, so `find.byKey` and `find.widgetWithText(FilledButton, …)`
in tests keep working.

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

## Review checklist

- [ ] Did I extend an existing component instead of copying it?
- [ ] Is the new component in the inventory with its variants?
- [ ] Does `apps/widgetbook` have a use case per variant and state of it?
- [ ] Does the table sort, summarise, page, filter and export the filtered set?
- [ ] Did I use `KpiCard`/`SearchSelect` instead of local variants?
- [ ] Are loading, empty and error states covered?
- [ ] 320 px and 1280 px tests exist and pass?
- [ ] Did the design-system budgets stay the same or shrink?
- [ ] Does the page pad with `context.pagePadding` and show its title only in `PageHeader`?
