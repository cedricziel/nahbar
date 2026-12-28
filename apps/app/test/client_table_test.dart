import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/nahbar_table.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/clients.dart';

import 'support/csv_capture.dart';
import 'support/table_filters.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = demoSavingFiles().original);
  tearDown(() => appState = original);

  // Story: kundenliste: Spalten der Kundenliste
  testWidgets('the table shows contact data instead of budgets', (
    tester,
  ) async {
    final client = appState.clients.first;
    appState.clients[0] = clientFromJson({
      ...clientToJson(client),
      'id': client.id,
      'identifier': 'Süd-17',
    });
    await pumpDesktopPage(tester, const ClientsPage());

    final table = tester.widget<NahbarTable<Client>>(
      find.byType(NahbarTable<Client>),
    );
    expect(table.columns.map((c) => c.label), [
      'Kunde',
      'Kennung',
      'Pflegegrad',
      'Telefon',
      'Versichertennummer',
      'Kostenträger',
      'Status',
      '',
    ]);
    expect(find.text('Süd-17'), findsOneWidget);
    expect(find.text(client.phone), findsOneWidget);
    expect(find.text(client.insuranceNumber), findsOneWidget);
  });

  Future<void> filterByPhone(WidgetTester tester, String number) async {
    final filter = await openColumnFilter(tester, 'Telefon');
    await tester.enterText(
      find.descendant(of: filter, matching: find.byType(TextField)),
      number,
    );
    await tester.pumpAndSettle();
  }

  // Story: kundenliste: Anrufer an der Nummer erkennen
  testWidgets('the phone filter finds a caller in any notation', (
    tester,
  ) async {
    final client = appState.clients.first;
    appState.clients[0] = clientFromJson({
      ...clientToJson(client),
      'id': client.id,
      'phone': '0170/123 45 67',
    });
    await pumpDesktopPage(tester, const ClientsPage());

    await filterByPhone(tester, '+49 170 1234567');

    expect(find.text(client.name), findsOneWidget);
    expect(find.text(appState.clients[1].name), findsNothing);
  });

  // Story: kundenliste: Unbekannte Nummer
  testWidgets('the phone filter reports an unknown caller', (tester) async {
    await pumpDesktopPage(tester, const ClientsPage());

    await filterByPhone(tester, '+49 999 0000000');

    expect(find.text('Keine Kunden gefunden.'), findsOneWidget);
  });
}
