import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/global_search.dart';
import 'package:nahbar/theme.dart';

void playRole(String role) => appState.openDemo(
  name: 'Test Person',
  demoRole: role,
  access: Access.systemRole(role),
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  tearDown(() => playRole('buero'));

  test('finds clients, staff and invoices by name or number', () {
    playRole('buero');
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
    playRole('teamleitung');
    final invoice = appState.invoices.first;

    expect(searchHits(appState, invoice.number), isEmpty);
  });

  test('an empty query finds nothing', () {
    playRole('buero');
    expect(searchHits(appState, '  '), isEmpty);
  });

  testWidgets('typing in the header search opens a hit', (tester) async {
    playRole('buero');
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
