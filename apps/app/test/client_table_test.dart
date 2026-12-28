import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/nahbar_table.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/clients.dart';

import 'support/csv_capture.dart';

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
}
