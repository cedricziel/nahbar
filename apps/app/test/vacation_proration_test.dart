import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/vacation.dart';
import 'package:nahbar/theme.dart';

/// An employee who entered on 1 July: 30 contractual days, 15 for the year.
Employee _joinedInJuly() => employeeFromJson(
  Json.from({
    'id': 'emp-1',
    'firstName': 'Sabine',
    'lastName': 'Vogt',
    'team': 'Team A',
    'employmentType': 'part_time',
    'weeklyHours': 20,
    'vacationDays': 30,
    'vacationEntitlement': 15,
    'vacationCarryover': 0,
    'vacationUsed': 0,
  }),
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  // Story: mitarbeiterverwaltung: Unterjähriger Eintritt
  test('the remaining days follow the prorated entitlement', () {
    final employee = _joinedInJuly();

    expect(employee.vacationDays, 30);
    expect(employee.vacationEntitlement, 15);
    expect(employee.vacationRemaining, 15);
  });

  // Story: mitarbeiterverwaltung: Unterjähriger Eintritt
  test('a balance from the API keeps the contractual days for editing', () {
    final employee = _joinedInJuly();

    employee.applyBalance(
      const VacationBalance(
        entitlement: 15,
        carryover: 0,
        approved: 5,
        pending: 0,
      ),
    );

    expect(employee.vacationDays, 30);
    expect(employee.vacationRemaining, 10);
  });

  // Story: mitarbeiterverwaltung: Unterjähriger Eintritt
  testWidgets('the vacation account counts against the prorated entitlement', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1280, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    appState.openDemo();
    appState.employees
      ..clear()
      ..add(_joinedInJuly()..vacationUsed = 5);

    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: const Scaffold(body: VacationPage()),
      ),
    );
    await tester.scrollUntilVisible(
      find.text('5 von 15 Tagen'),
      300,
      scrollable: find.byType(Scrollable).first,
    );

    expect(find.text('5 von 15 Tagen'), findsOneWidget);
    expect(find.textContaining('10 Tage übrig'), findsOneWidget);
  });
}
