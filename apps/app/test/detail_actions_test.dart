import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/screens/employees.dart';
import 'package:nahbar/theme.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(
    () => appState.openDemo(
      name: 'Test Person',
      demoRole: 'office',
      access: Access.systemRole('buero'),
    ),
  );

  /// Pumps [start] wide enough for the inline actions and returns the
  /// schedule URL the page navigates to, if any.
  Future<ValueNotifier<Uri?>> pumpAt(WidgetTester tester, String start) async {
    tester.view.physicalSize = const Size(1400, 1000);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final schedule = ValueNotifier<Uri?>(null);
    final router = GoRouter(
      initialLocation: start,
      routes: [
        GoRoute(
          path: '/clients/:id',
          builder: (_, s) =>
              ClientDetailPage(clientId: s.pathParameters['id']!),
        ),
        GoRoute(
          path: '/employees/:id',
          builder: (_, s) =>
              EmployeeDetailPage(employeeId: s.pathParameters['id']!),
        ),
        GoRoute(
          path: '/schedule',
          builder: (_, s) {
            schedule.value = s.uri;
            return const SizedBox();
          },
        ),
      ],
    );
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();
    return schedule;
  }

  // Story: bedienbare-oberflaeche: Einsatz für einen Kunden planen
  testWidgets('"Einsatz planen" opens the schedule filtered to the client', (
    tester,
  ) async {
    final client = appState.clients.first;
    final schedule = await pumpAt(tester, '/clients/${client.id}');

    await tester.tap(find.text('Einsatz planen'));
    await tester.pumpAndSettle();

    expect(schedule.value?.queryParameters, {'client': client.id});
  });

  testWidgets('"Einsatz zuweisen" opens the schedule filtered to the person', (
    tester,
  ) async {
    final employee = appState.employees.first;
    final schedule = await pumpAt(tester, '/employees/${employee.id}');

    await tester.tap(find.text('Einsatz zuweisen'));
    await tester.pumpAndSettle();

    expect(schedule.value?.queryParameters, {'employee': employee.id});
  });

  // Story: bedienbare-oberflaeche: Urlaub für eine Person eintragen
  testWidgets('"Urlaub eintragen" preselects the person', (tester) async {
    final employee = appState.employees[1];
    await pumpAt(tester, '/employees/${employee.id}');

    await tester.tap(find.text('Urlaub eintragen'));
    await tester.pumpAndSettle();

    expect(find.text('Abwesenheit erfassen'), findsWidgets);
    expect(
      find.descendant(
        of: find.byType(AlertDialog),
        matching: find.text(employee.name),
      ),
      findsOneWidget,
    );
  });
}
