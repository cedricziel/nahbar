import 'dart:convert';
import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/demo_data.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/nahbar_table.dart';
import 'package:nahbar/text_match.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

const _empty = EmptyState(
  icon: Icons.groups_outlined,
  title: 'Keine Klienten',
  message: 'Für diese Auswahl gibt es keine Klienten.',
);

List<String> _summary(List<Client> rows) => [
  '${rows.length} Klienten',
  'Soll ${hours(rows.fold(0.0, (sum, c) => sum + c.plannedHours))}',
  'Ist ${hours(rows.fold(0.0, (sum, c) => sum + c.actualHours))}',
];

String _hoursTotal(List<Client> rows, double Function(Client) pick) =>
    hours(rows.fold(0.0, (sum, c) => sum + pick(c)));

const _hint =
    'Wünscht Besuche vormittags, nur mit der Stammkraft und mit Rücksicht '
    'auf den Hund im Haus';

List<NahbarTableColumn<Client>> _columns({
  bool grouped = false,
  bool totals = false,
  bool actions = false,
  bool longTexts = false,
  bool phone = false,
}) => [
  NahbarTableColumn(
    id: 'name',
    label: 'Name',
    compare: (a, b) => a.lastName.compareTo(b.lastName),
    emphasis: true,
    cell: (_, client) => EllipsisText(client.name),
    summary: totals ? (rows) => '${rows.length} Klienten' : null,
    flex: 2,
  ),
  NahbarTableColumn(
    id: 'city',
    label: 'Ort',
    compare: (a, b) => a.city.compareTo(b.city),
    filterValue: (client) => client.city,
    cell: (_, client) => EllipsisText(client.city),
  ),
  if (phone)
    NahbarTableColumn(
      id: 'phone',
      label: 'Telefon',
      filterMatch: (client, query) => containsPhone(client.phone, query),
      cell: (_, client) => EllipsisText(client.phone),
    ),
  if (longTexts)
    NahbarTableColumn(
      id: 'hint',
      label: 'Hinweis zur Betreuung',
      shortLabel: 'Hinweis',
      width: 150,
      cell: (_, client) => const EllipsisText(_hint),
    ),
  NahbarTableColumn(
    id: 'level',
    label: 'Pflegegrad',
    compare: (a, b) => a.careLevel.compareTo(b.careLevel),
    filterValue: (client) => '${client.careLevel}',
    filterOptions: const {'1': 'PG 1', '2': 'PG 2', '3': 'PG 3', '4': 'PG 4'},
    cell: (_, client) => CareLevelChip(client.careLevel),
  ),
  NahbarTableColumn(
    id: 'planned',
    label: 'Soll',
    group: grouped ? 'Stunden' : null,
    numeric: true,
    compare: (a, b) => a.plannedHours.compareTo(b.plannedHours),
    summary: totals ? (rows) => _hoursTotal(rows, (c) => c.plannedHours) : null,
    cell: (_, client) => EllipsisText(hours(client.plannedHours)),
  ),
  NahbarTableColumn(
    id: 'actual',
    label: 'Ist',
    group: grouped ? 'Stunden' : null,
    numeric: true,
    compare: (a, b) => a.actualHours.compareTo(b.actualHours),
    summary: totals ? (rows) => _hoursTotal(rows, (c) => c.actualHours) : null,
    cell: (_, client) => EllipsisText(hours(client.actualHours)),
  ),
  if (actions)
    NahbarTableColumn.actions(
      width: 96,
      cell: (context, client) => Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          IconButton(
            tooltip: 'Bearbeiten',
            onPressed: tapped(context, 'Bearbeiten ${client.name}'),
            icon: const Icon(Icons.edit_outlined),
          ),
          if (client.careLevel >= 3)
            IconButton(
              tooltip: 'Dokumente',
              onPressed: tapped(context, 'Dokumente ${client.name}'),
              icon: const Icon(Icons.folder_outlined),
            ),
        ],
      ),
    ),
];

/// Enough rows to scroll: the summary row stays at the bottom of the card.
List<Client> _longList() {
  final clients = demoClients();
  return [for (var i = 0; i < 40; i++) clients[i % clients.length]];
}

Download _csv(List<Client> rows) => Download(
  name: 'klienten.csv',
  bytes: Uint8List.fromList(
    utf8.encode(
      ['Name;Ort', for (final c in rows) '${c.name};${c.city}'].join('\n'),
    ),
  ),
  mimeType: 'text/csv',
);

Widget _table(
  BuildContext context, {
  List<Client>? rows,
  bool grouped = false,
  bool totals = false,
  bool actions = false,
  bool longTexts = false,
  bool phone = false,
  bool loading = false,
  LoadError? error,
  Map<String, String> initialFilters = const {},
  String? initialSort,
  bool initialAscending = true,
}) => NahbarTable<Client>(
  title: 'Klienten',
  subtitle: 'Stand 07.12.2026',
  columns: _columns(
    grouped: grouped,
    totals: totals,
    actions: actions,
    longTexts: longTexts,
    phone: phone,
  ),
  rows: rows ?? demoClients(),
  summary: _summary,
  empty: _empty,
  loading: loading,
  error: error,
  initialFilters: initialFilters,
  initialSort: initialSort,
  initialAscending: initialAscending,
  export: _csv,
  exportSave: (file) async => showNotice(context, '${file.name} gespeichert'),
  onRowTap: (context, client) => tapped(context, client.name)(),
);

WidgetbookComponent nahbarTable() => component('NahbarTable', [
  useCase('Daten mit Summenzeile', (context) => _table(context), scroll: false),
  useCase(
    'absteigend sortiert',
    (context) =>
        _table(context, initialSort: 'planned', initialAscending: false),
    scroll: false,
  ),
  useCase(
    'Summen unter den Spalten',
    (context) => _table(context, totals: true),
    scroll: false,
  ),
  useCase(
    'lange Liste',
    (context) => _table(context, rows: _longList(), totals: true),
    scroll: false,
  ),
  useCase(
    'Zahlenspalten',
    (context) => _table(
      context,
      totals: true,
      initialSort: 'planned',
      initialAscending: false,
    ),
    scroll: false,
  ),
  useCase(
    'Aktionen',
    (context) => _table(context, actions: true),
    scroll: false,
  ),
  useCase(
    'lange Texte',
    (context) => _table(context, longTexts: true),
    scroll: false,
  ),
  useCase(
    'Spaltengruppen',
    (context) => _table(context, grouped: true),
    scroll: false,
  ),
  useCase(
    'Filter-Chips',
    (context) => _table(context, initialFilters: const {'level': '3'}),
    scroll: false,
  ),
  useCase(
    'Textfilter einer Spalte',
    (context) =>
        _table(context, phone: true, initialFilters: const {'phone': '02'}),
    scroll: false,
  ),
  useCase(
    'eingeklappte Filter',
    (context) => Align(
      alignment: Alignment.topCenter,
      child: SizedBox(
        width: 420,
        child: _table(context, initialFilters: const {'level': '3'}),
      ),
    ),
    scroll: false,
  ),
  useCase('leer', (context) => _table(context, rows: const []), scroll: false),
  useCase(
    'Fehler',
    (context) => _table(
      context,
      error: LoadError(
        title: 'Klienten konnten nicht geladen werden.',
        error: const ApiError('Für diese Auswertung fehlt die Berechtigung.'),
        onRetry: tapped(context, 'Erneut versucht'),
      ),
    ),
    scroll: false,
  ),
  useCase('lädt', (context) => _table(context, loading: true), scroll: false),
]);
