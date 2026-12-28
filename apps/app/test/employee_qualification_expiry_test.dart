import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/employees.dart';
import 'package:nahbar/theme.dart';

import 'support/csv_capture.dart';

String _inDays(int days) {
  final now = DateTime.now();
  return apiDate(DateTime(now.year, now.month, now.day + days));
}

Employee _with(Employee base, Map<String, String> validUntil) =>
    employeeFromJson({
      ...employeeToJson(base),
      'id': base.id,
      'targetHours': base.targetHours,
      'qualifications': [
        for (final entry in validUntil.entries)
          {'name': entry.key, 'validUntil': entry.value},
      ],
    });

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = demoSavingFiles().original);
  tearDown(() => appState = original);

  test('a qualification warns from 60 days before it runs out', () {
    final today = DateTime(2027, 3, 1);
    List<String> warned(Map<String, String> validUntil) => employeeFromJson({
      'id': 'e',
      'qualifications': [
        for (final e in validUntil.entries)
          {'name': e.key, 'validUntil': e.value},
      ],
    }).expiringQualifications(today).map((q) => q.label).toList();

    expect(warned({'Erste Hilfe': '2027-04-15'}), [
      'Erste Hilfe läuft in 45 Tagen ab',
    ]);
    expect(warned({'Erste Hilfe': '2027-04-30'}), [
      'Erste Hilfe läuft in 60 Tagen ab',
    ]);
    expect(warned({'Erste Hilfe': '2027-05-01'}), isEmpty);
    expect(warned({'Erste Hilfe': '2027-02-28'}), ['Erste Hilfe abgelaufen']);
    expect(warned({'Erste Hilfe': '2027-03-01'}), [
      'Erste Hilfe läuft heute ab',
    ]);
    expect(warned({}), isEmpty);
    expect(warned({'Fachkraft': '2027-04-20', 'Erste Hilfe': '2027-03-20'}), [
      'Erste Hilfe läuft in 19 Tagen ab',
      'Fachkraft läuft in 50 Tagen ab',
    ]);
  });

  // Story: mitarbeiterverwaltung: Ablaufende Qualifikation
  for (final width in [320.0, 1400.0]) {
    testWidgets('${width.toInt()} px: the staff list warns about a '
        'qualification that runs out in 45 days', (tester) async {
      final anna = appState.employees[0];
      final ben = appState.employees[1];
      appState.employees[0] = _with(anna, {
        'Erste Hilfe': _inDays(45),
        'Fachkraft': _inDays(400),
      });
      appState.employees[1] = _with(ben, {'Erste Hilfe': _inDays(61)});
      tester.view.physicalSize = Size(width, 6000);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: const Scaffold(body: EmployeesPage()),
        ),
      );
      await tester.pumpAndSettle();
      tester.takeException();

      expect(
        find.byKey(Key('expiring-${anna.id}-Erste Hilfe')),
        findsOneWidget,
      );
      expect(find.text('Erste Hilfe läuft in 45 Tagen ab'), findsOneWidget);
      expect(find.byKey(Key('expiring-${anna.id}-Fachkraft')), findsNothing);
      expect(find.byKey(Key('expiring-${ben.id}-Erste Hilfe')), findsNothing);
    });
  }
}
