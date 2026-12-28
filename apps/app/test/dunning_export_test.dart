import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/screens/dunning.dart';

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

  testWidgets('"Mahnliste" saves the overdue invoices as CSV', (tester) async {
    await pumpDesktopPage(tester, const DunningPage());
    final overdue = appState.dunningItems;
    expect(overdue, isNotEmpty);

    await tester.tap(find.text('Mahnliste'));
    await tester.pumpAndSettle();

    final file = saved.single;
    expect(file.name, matches(RegExp(r'^mahnliste-\d{4}-\d{2}-\d{2}\.csv$')));
    final lines = csvLines(file);
    expect(
      lines.first,
      'Rechnung;Kunde;Kostenträger;Fällig;Tage überfällig;Betrag (€);'
      'Mahngebühren (€);Mahnstufe;Mahnsperre',
    );
    expect(lines, hasLength(overdue.length + 1));
    final first = overdue.first;
    expect(lines[1], startsWith('${first.number};${first.clientName};'));
    expect(lines[1], contains(';${first.daysOverdue};'));
  });

  testWidgets('without overdue invoices the list cannot be exported', (
    tester,
  ) async {
    appState.invoices.clear();
    await pumpDesktopPage(tester, const DunningPage());

    final button = tester.widget<OutlinedButton>(
      find.ancestor(
        of: find.text('Mahnliste'),
        matching: find.byType(OutlinedButton),
      ),
    );
    expect(button.onPressed, isNull);
  });
}
