import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/employee_dialog.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

import 'master_data_test.dart' show pumpHost;

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => appState.openDemo());

  DateTime today() {
    final now = DateTime.now();
    return DateTime(now.year, now.month, now.day);
  }

  test('the exit date travels to and from the API as a day', () {
    final employee = employeeFromJson({
      'id': 'e1',
      'firstName': 'Sabine',
      'lastName': 'Vogt',
      'exitDate': '2027-02-12T00:00:00Z',
    });
    expect(employee.exitDate, DateTime(2027, 2, 12));
    expect(employeeToJson(employee)['exitDate'], '2027-02-12');

    final staying = employeeFromJson({'id': 'e2', 'exitDate': null});
    expect(staying.exitDate, isNull);
    expect(employeeToJson(staying).containsKey('exitDate'), isTrue);
    expect(employeeToJson(staying)['exitDate'], isNull);
  });

  test('an employee is employed up to and including the exit day', () {
    final employee = employeeFromJson({'id': 'e1', 'exitDate': '2027-02-12'});
    expect(employee.employedFrom(DateTime(2027, 2, 12, 18)), isTrue);
    expect(employee.employedFrom(DateTime(2027, 2, 13)), isFalse);
  });

  testWidgets('the dialog sets and clears the exit date at phone width', (
    tester,
  ) async {
    final id = appState.employees.first.id;
    Employee current() => appState.employees.firstWhere((e) => e.id == id);

    await pumpHost(
      tester,
      (context) => showEmployeeDialog(context, existing: current()),
      size: const Size(320, 800),
    );
    await tester.ensureVisible(find.text('Austrittsdatum festlegen'));
    await tester.tap(find.text('Austrittsdatum festlegen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('OK'));
    await tester.pumpAndSettle();
    expect(find.text('Austritt am ${dateDe(today())}'), findsOneWidget);
    expect(tester.takeException(), isNull);
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();
    expect(current().exitDate, today());

    await pumpHost(
      tester,
      (context) => showEmployeeDialog(context, existing: current()),
      size: const Size(320, 800),
    );
    await tester.ensureVisible(find.byTooltip('Austrittsdatum entfernen'));
    await tester.tap(find.byTooltip('Austrittsdatum entfernen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();
    expect(current().exitDate, isNull);
  });

  testWidgets('planning leaves out employees who left before the week', (
    tester,
  ) async {
    final leaver = appState.employees.first;
    await appState.saveEmployee(
      employeeFromJson({
        ...employeeToJson(leaver),
        'id': leaver.id,
        'exitDate': apiDate(today().subtract(const Duration(days: 8))),
      }),
    );
    final monday = today().subtract(Duration(days: today().weekday - 1));

    tester.view.physicalSize = const Size(1280, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Builder(
          builder: (context) => Scaffold(
            body: TextButton(
              onPressed: () => showAssignmentDialog(context, monday: monday),
              child: const Text('öffnen'),
            ),
          ),
        ),
      ),
    );
    await tester.tap(find.text('öffnen'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(TextField, 'Mitarbeiter:in'));
    await tester.pumpAndSettle();
    expect(find.widgetWithText(MenuItemButton, leaver.name), findsNothing);
    expect(
      find.widgetWithText(MenuItemButton, appState.employees[1].name),
      findsOneWidget,
    );
  });
}
