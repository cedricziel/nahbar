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

Employee _with(Employee base, Map<String, dynamic> extra) => employeeFromJson({
  ...employeeToJson(base),
  'id': base.id,
  'targetHours': base.targetHours,
  ...extra,
});

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = demoSavingFiles().original);
  tearDown(() => appState = original);

  Future<void> pumpList(WidgetTester tester, double width) async {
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
  }

  // Story: mitarbeiter-dokumente: Wiedervorlage in 45 Tagen
  // Story: mitarbeiter-dokumente: Überfällige Wiedervorlage
  // Story: mitarbeiter-dokumente: Schwerbehinderung ohne Nachweis
  for (final width in [320.0, 1400.0]) {
    testWidgets('${width.toInt()} px: the staff list shows due, overdue and '
        'missing proofs and filters by resubmission', (tester) async {
      final anna = appState.employees[0];
      final ben = appState.employees[1];
      final clara = appState.employees[2];
      appState.employees[0] = _with(anna, {
        'documentReminders': [
          {
            'kind': 'fuehrerschein',
            'dueOn': _inDays(45),
            'daysLeft': 45,
            'overdue': false,
          },
          {
            'kind': 'erste_hilfe',
            'dueOn': _inDays(-10),
            'daysLeft': -10,
            'overdue': true,
          },
        ],
      });
      appState.employees[1] = _with(ben, {
        'missingProofs': ['schwerbehindertennachweis'],
      });
      await pumpList(tester, width);

      expect(
        find.byKey(Key('reminder-${anna.id}-fuehrerschein')),
        findsOneWidget,
      );
      expect(
        find.textContaining('Führerschein: Wiedervorlage'),
        findsOneWidget,
      );
      final overdue = find.byKey(Key('reminder-${anna.id}-erste_hilfe'));
      expect(overdue, findsOneWidget);
      expect(
        find.descendant(
          of: overdue,
          matching: find.textContaining('überfällig'),
        ),
        findsOneWidget,
      );
      expect(
        find.text('Nachweis fehlt: Schwerbehindertennachweis'),
        findsOneWidget,
      );
      expect(find.text(clara.name), findsWidgets);

      // The filter keeps only employees with a resubmission due.
      await tester.tap(find.text('Wiedervorlage fällig'));
      await tester.pumpAndSettle();
      expect(find.text(anna.name), findsWidgets);
      expect(find.text(ben.name), findsNothing);
      expect(find.text(clara.name), findsNothing);
      expect(tester.takeException(), isNull);
    });
  }
}
