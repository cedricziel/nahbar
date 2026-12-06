import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/palette/palette_index.dart';
import 'package:nahbar/palette/palette_item.dart';

/// Plays the system role behind a legacy role name such as `teamlead`.
void playRole(String role) => appState.openDemo(
  name: 'Test Person',
  demoRole: role,
  access: Access.systemRole(legacyRoleKeys[role]!),
);

List<String> titlesOf(List<PaletteGroup> groups) => [
  for (final g in groups)
    for (final h in g.hits) h.item.title,
];

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  tearDown(() => playRole('office'));

  test('finds clients, staff, invoices and visits', () {
    playRole('office');
    final client = appState.clients.first;
    final employee = appState.employees.first;
    final invoice = appState.invoices.first;
    final index = PaletteIndex(appState);

    expect(titlesOf(index.query(client.lastName)), contains(client.name));
    expect(titlesOf(index.query(employee.firstName)), contains(employee.name));
    expect(titlesOf(index.query(invoice.number)), contains(invoice.number));
    final visit = appState.visits.first;
    expect(
      index
          .query(visit.clientName)
          .expand((g) => g.hits)
          .map((h) => h.item.section),
      contains(PaletteSection.visits),
    );
  });

  test('leaves out what the role may not open', () {
    playRole('teamlead');
    final invoice = appState.invoices.first;
    final index = PaletteIndex(appState);

    expect(titlesOf(index.query(invoice.number)), isEmpty);
    expect(index.pages.map((p) => p.title), isNot(contains('Rechnungen')));
    expect(index.pages.map((p) => p.title), contains('Kunden'));
  });

  test('offers the monthly release only to those who release visits', () {
    playRole('teamlead');
    expect(
      PaletteIndex(appState).pages.map((p) => p.title),
      containsAll(['Tagesprüfung', 'Monatsfreigabe']),
    );

    playRole('field');
    expect(
      PaletteIndex(appState).pages.map((p) => p.title),
      isNot(contains('Monatsfreigabe')),
    );
  });

  test('lists the pages and then the actions for a blank query', () {
    playRole('office');
    final groups = PaletteIndex(appState).query('  ');

    expect(groups.map((g) => g.section), [
      PaletteSection.pages,
      PaletteSection.actions,
    ]);
    expect(groups.first.hits.first.item.title, 'Übersicht');
  });

  test('puts the group of the best match first and caps each group', () {
    playRole('office');
    final groups = PaletteIndex(appState).query('kunden');

    expect(groups.first.section, PaletteSection.pages);
    expect(groups.first.hits.first.item.title, 'Kunden');
    for (final group in groups) {
      expect(group.hits.length, lessThanOrEqualTo(5));
    }
  });

  test('reports the matched characters of a hit', () {
    playRole('office');
    final client = appState.clients.first;
    final hit = PaletteIndex(appState)
        .query(client.lastName)
        .expand((g) => g.hits)
        .firstWhere((h) => h.item.title == client.name);

    final marked = hit.titleSpans
        .map((s) => client.name.substring(s.start, s.end))
        .join();
    expect(marked.toLowerCase(), client.lastName.toLowerCase());
  });

  test('is rebuilt after the data changed, not on every read', () {
    playRole('office');
    final indexer = PaletteIndexer(appState);
    final first = indexer.index;

    expect(indexer.index, same(first));
    playRole('teamlead');
    expect(indexer.index, isNot(same(first)));
    expect(
      indexer.index.pages.map((p) => p.title),
      isNot(contains('Rechnungen')),
    );
  });
}
