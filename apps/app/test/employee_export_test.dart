import 'package:material_ui/material_ui.dart';

import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/screens/employees.dart';

import 'support/csv_capture.dart';
import 'support/search_select.dart';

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

  testWidgets('"Export" saves the staff list as mitarbeitende-<date>.csv', (
    tester,
  ) async {
    await pumpDesktopPage(tester, const EmployeesPage());

    await tester.tap(find.text('Export'));
    await tester.pumpAndSettle();

    final file = saved.single;
    expect(
      file.name,
      matches(RegExp(r'^mitarbeitende-\d{4}-\d{2}-\d{2}\.csv$')),
    );
    final lines = csvLines(file);
    expect(
      lines.first,
      'Name;Team;Beschäftigung;Wochenstunden;Befristet bis;Soll (h);Ist (h);Auslastung (%);'
      'Urlaub übrig (Tage);Qualifikationen',
    );
    expect(lines, hasLength(appState.employees.length + 1));
    final sorted = appState.employees.toList()
      ..sort((a, b) => a.name.toLowerCase().compareTo(b.name.toLowerCase()));
    final first = sorted.first;
    expect(lines[1], startsWith('${first.name};${first.team};'));
  });

  testWidgets('the export follows the team filter', (tester) async {
    await pumpDesktopPage(tester, const EmployeesPage());
    final team = appState.employees.last.team;
    final inTeam = appState.employees.where((e) => e.team == team).toList();
    expect(inTeam.length, lessThan(appState.employees.length));

    await searchAndSelect(
      tester,
      find.widgetWithText(TextField, 'Team'),
      'Team $team',
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Export'));
    await tester.pumpAndSettle();

    final lines = csvLines(saved.single);
    expect(lines, hasLength(inTeam.length + 1));
    expect(lines.skip(1).every((l) => l.contains(';$team;')), isTrue);
  });
}
