import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/employee_dialog.dart';

import 'master_data_test.dart' show field, pumpHost;

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => appState.openDemo());

  test('the availability travels to and from the API', () {
    final employee = employeeFromJson({
      'id': 'e1',
      'unavailableWeekdays': [5, 2],
      'planningNote': 'ganzer Tag',
      'maxWeeklyHours': 12,
    });
    expect(employee.unavailableWeekdays, [5, 2]);
    expect(employee.planningNote, 'ganzer Tag');
    expect(employee.maxWeeklyHours, 12);

    final json = employeeToJson(employee);
    expect(json['unavailableWeekdays'], [2, 5]);
    expect(json['planningNote'], 'ganzer Tag');
    expect(json['maxWeeklyHours'], 12);

    final free = employeeFromJson({'id': 'e2'});
    expect(free.unavailableWeekdays, isEmpty);
    expect(free.planningNote, '');
    expect(free.maxWeeklyHours, isNull);
    expect(employeeToJson(free).containsKey('maxWeeklyHours'), isTrue);
    expect(employeeToJson(free)['maxWeeklyHours'], isNull);
  });

  // The demo data outlives a test, so each one takes an employee no test changed.
  Employee untouched() => appState.employees.firstWhere(
    (e) => e.maxWeeklyHours == null && e.unavailableWeekdays.isEmpty,
  );

  for (final width in [320.0, 1280.0]) {
    testWidgets('the dialog saves weekdays, note and maximum at $width px', (
      tester,
    ) async {
      final id = untouched().id;
      Employee current() => appState.employees.firstWhere((e) => e.id == id);

      await pumpHost(
        tester,
        (context) => showEmployeeDialog(context, existing: current()),
        size: Size(width, 900),
      );
      await tester.ensureVisible(find.text('Nicht verfügbar an'));
      await tester.tap(find.widgetWithText(FilterChip, 'Fr'));
      await tester.pump();
      await tester.enterText(field('Planungshinweis'), 'ganzer Tag');
      await tester.enterText(field('Höchststunden pro Woche (optional)'), '45');
      await tester.ensureVisible(find.text('Speichern'));
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
      expect(current().unavailableWeekdays, [5]);
      expect(current().planningNote, 'ganzer Tag');
      expect(current().maxWeeklyHours, 45);
    });
  }

  testWidgets(
    'maximum hours below the weekly hours are refused with the hint',
    (tester) async {
      final id = untouched().id;
      final weekly = untouched().weeklyHours;
      await pumpHost(
        tester,
        (context) => showEmployeeDialog(
          context,
          existing: appState.employees.firstWhere((e) => e.id == id),
        ),
        size: const Size(320, 900),
      );
      await tester.enterText(
        field('Höchststunden pro Woche (optional)'),
        '${(weekly - 1).round()}',
      );
      await tester.ensureVisible(find.text('Speichern'));
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();

      expect(find.text(maxBelowWeeklyHoursMessage), findsOneWidget);
      expect(
        appState.employees.firstWhere((e) => e.id == id).maxWeeklyHours,
        isNull,
      );
      expect(tester.takeException(), isNull);
    },
  );
}
