import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/filter_bar.dart';
import 'package:nahbar/screens/clients.dart';

import 'support/csv_capture.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  late List<Download> saved;
  setUp(() {
    final session = demoSavingFiles();
    original = session.original;
    saved = session.saved;
  });
  tearDown(() => appState = original);

  Future<void> pumpClients(WidgetTester tester) =>
      pumpDesktopPage(tester, const ClientsPage());

  testWidgets('"Export" saves the client list as kunden-<date>.csv', (
    tester,
  ) async {
    await pumpClients(tester);

    await tester.tap(find.text('Export'));
    await tester.pumpAndSettle();

    final file = saved.single;
    expect(file.name, matches(RegExp(r'^kunden-\d{4}-\d{2}-\d{2}\.csv$')));
    final lines = csvLines(file);
    expect(
      lines.first,
      'Name;Kundennummer;Kennung;Ort;Geburtsdatum;Alter;Pflegegrad;Telefon;'
      'Versichertennummer;Kostenträger;Abrechnung;Status',
    );
    expect(lines, hasLength(appState.clients.length + 1));
    expect(
      lines[1],
      startsWith(
        '${appState.clients.first.name};10001;;Düsseldorf;12.03.1941;',
      ),
    );
    expect(
      lines[1],
      endsWith(
        ';3;${appState.clients.first.phone};B204813509;'
        'AOK Rheinland/Hamburg;Abtretung;Aktiv',
      ),
    );
  });

  // Story: bedienbare-oberflaeche: Gefilterte Kundenliste exportieren
  testWidgets('the export follows the search and the filters', (tester) async {
    await pumpClients(tester);
    final kept = appState.clients.first;

    await tester.enterText(
      find.widgetWithText(FilterSearchField, 'Suche'),
      kept.lastName,
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Export'));
    await tester.pumpAndSettle();

    final lines = csvLines(saved.single);
    expect(lines, hasLength(2));
    expect(lines[1], startsWith('${kept.name};'));
  });

  testWidgets('a list without clients cannot be exported', (tester) async {
    await pumpClients(tester);
    await tester.enterText(
      find.widgetWithText(FilterSearchField, 'Suche'),
      'gibt es nicht',
    );
    await tester.pumpAndSettle();

    final button = tester.widget<OutlinedButton>(
      find.ancestor(
        of: find.text('Export'),
        matching: find.byType(OutlinedButton),
      ),
    );
    expect(button.onPressed, isNull);
  });
}
