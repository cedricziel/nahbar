import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/screens/termine.dart';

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

  testWidgets('"Export" saves the listed appointments as termine-<date>.csv', (
    tester,
  ) async {
    await pumpDesktopPage(tester, const TerminePage());

    await tester.tap(find.text('Export'));
    await tester.pumpAndSettle();

    final file = saved.single;
    expect(file.name, matches(RegExp(r'^termine-\d{4}-\d{2}-\d{2}\.csv$')));
    final lines = csvLines(file);
    expect(
      lines.first,
      'Datum;Beginn;Ende;Kunde;Leistung;Mitarbeiter:in;Adresse;Status',
    );
    expect(lines, hasLength(appState.visits.length + 1));
    expect(
      lines[1],
      endsWith(
        ';08:30;10:00;Anna Berger;Einzelbetreuung;Sabine Vogt;'
        'Aachener Straße 18, 40223 Düsseldorf;Abgeschlossen',
      ),
    );
  });

  testWidgets('another weekday exports its recurring appointments', (
    tester,
  ) async {
    await pumpDesktopPage(tester, const TerminePage());
    final today = DateTime.now().weekday;
    final other = appState.assignments
        .firstWhere((a) => a.weekday != today)
        .weekday;
    final slots = appState.assignments.where((a) => a.weekday == other);

    await tester.tap(
      find.text(['MO', 'DI', 'MI', 'DO', 'FR', 'SA', 'SO'][other - 1]).first,
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Export'));
    await tester.pumpAndSettle();

    final lines = csvLines(saved.single);
    expect(lines, hasLength(slots.length + 1));
    expect(lines[1], endsWith(';;Geplant'));
  });
}
