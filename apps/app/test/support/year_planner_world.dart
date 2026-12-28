/// Petra and Sandra with the absences of the year planner scenarios.
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/vacation.dart';
import 'package:nahbar/theme.dart';

import 'me.dart';

Employee employee(String id, String first, String last, String team) =>
    Employee(
      id: id,
      firstName: first,
      lastName: last,
      team: team,
      employmentType: 'full_time',
      weeklyHours: 40,
      targetHours: 0,
      plannedHours: 0,
      actualHours: 0,
      vacationDays: 30,
      vacationUsed: 0,
      qualifications: const [],
    );

Absence absence(
  String id,
  Employee who,
  String status,
  DateTime start,
  DateTime end, {
  String type = 'vacation',
  String note = '',
}) => Absence(
  id: id,
  employeeId: who.id,
  employeeName: who.name,
  type: type,
  start: start,
  end: end,
  days: 1,
  status: status,
  note: note,
);

late Employee petra;
late Employee sandra;
late Employee claudia;

/// A demo session as [role] with Petra and Sandra in team Nord and Claudia
/// in team Süd, and the holidays of 2027.
void setUpPlannerWorld({String role = 'buero', Access? access}) {
  appState.openDemo(demoRole: role, access: access);
  petra = employee('e-petra', 'Petra', 'Beispiel', 'Nord');
  sandra = employee('e-sandra', 'Sandra', 'Zweitkraft', 'Nord');
  claudia = employee('e-claudia', 'Claudia', 'Anders', 'Süd');
  appState.employees
    ..clear()
    ..addAll([sandra, petra, claudia]);
  appState.absences.clear();
  appState.putHolidays(2027, {
    '2027-03-26': 'Karfreitag',
    '2027-03-29': 'Ostermontag',
  });
  appState.putHolidays(2026, {'2026-12-25': '1. Weihnachtstag'});
}

/// Opens the vacation page at [location] through a router, so the path can
/// be read back; [today] is the day the page treats as today.
Future<GoRouter> openVacation(
  WidgetTester tester,
  String location, {
  double width = 1280,
  DateTime? today,
}) async {
  tester.view.physicalSize = Size(width, 1400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  tester.platformDispatcher.textScaleFactorTestValue = 0.6;
  addTearDown(tester.platformDispatcher.clearAllTestValues);
  final router = GoRouter(
    initialLocation: location,
    routes: [
      GoRoute(
        path: '/vacation',
        builder: (_, state) => Scaffold(
          body: AnimatedBuilder(
            animation: appState,
            builder: (_, _) => VacationPage(
              today: today,
              view: VacationView.parse(state.uri.queryParameters['view']),
              year: int.tryParse(state.uri.queryParameters['year'] ?? ''),
            ),
          ),
        ),
      ),
    ],
  );
  addTearDown(router.dispose);
  await tester.pumpWidget(
    MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
  );
  await tester.pumpAndSettle();
  return router;
}

/// Signs the session in as [role] without a server: the access of the role,
/// the own [team] and, for a carer, the own [employeeId].
void signInAs(String role, {String team = '', String? employeeId}) {
  appState.currentUser = ApiUser.fromJson({
    'id': 'user-$role',
    'name': 'Test Person',
    'email': '$role@matthias.de',
    ...meAccess(role),
    'tenantId': 'tenant',
    'tenantName': 'Testbetrieb',
    'team': team,
    'employeeId': employeeId,
  });
  addTearDown(() => appState.currentUser = null);
}
