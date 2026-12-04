import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/global_search.dart';
import 'package:nahbar/theme.dart';

void playRole(String access) =>
    appState.openDemo(name: 'Test Person', demoRole: access, access: access);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  tearDown(() => playRole('office'));

  test('finds clients, staff and invoices by name or number', () {
    playRole('office');
    final client = appState.clients.first;
    final employee = appState.employees.first;
    final invoice = appState.invoices.first;

    expect(
      searchHits(appState, client.lastName.toLowerCase()).map((h) => h.path),
      contains('/clients/${client.id}'),
    );
    expect(
      searchHits(appState, employee.firstName).map((h) => h.path),
      contains('/employees/${employee.id}'),
    );
    expect(
      searchHits(appState, invoice.number).map((h) => h.path),
      contains('/invoices/${invoice.id}'),
    );
  });

  test('a team lead finds no invoices', () {
    playRole('teamlead');
    final invoice = appState.invoices.first;

    expect(searchHits(appState, invoice.number), isEmpty);
  });

  test('an empty query finds nothing', () {
    playRole('office');
    expect(searchHits(appState, '  '), isEmpty);
  });

  testWidgets('typing in the header search opens a hit', (tester) async {
    playRole('office');
    final client = appState.clients.first;
    String? opened;
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(body: GlobalSearch(onOpen: (path) => opened = path)),
      ),
    );

    await tester.tap(find.bySemanticsLabel('Suche'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField).last, client.lastName);
    await tester.pumpAndSettle();
    await tester.tap(find.text(client.name).last);
    await tester.pumpAndSettle();

    expect(opened, '/clients/${client.id}');
  });
}
