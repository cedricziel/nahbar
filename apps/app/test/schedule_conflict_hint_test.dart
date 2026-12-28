import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => appState.openDemo());
  tearDown(() => appState.openDemo());

  /// Pumps the schedule of the current week; `/vacation` renders its path.
  Future<void> pumpSchedule(WidgetTester tester) async {
    tester.view.physicalSize = const Size(1400, 1400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    tester.platformDispatcher.textScaleFactorTestValue = 0.6;
    addTearDown(tester.platformDispatcher.clearAllTestValues);
    final router = GoRouter(
      initialLocation: '/schedule',
      routes: [
        GoRoute(
          path: '/schedule',
          builder: (_, _) => Scaffold(
            body: AnimatedBuilder(
              animation: appState,
              builder: (_, _) => SchedulePage(),
            ),
          ),
        ),
        GoRoute(
          path: '/vacation',
          builder: (_, _) => const Scaffold(body: Text('ZIEL /vacation')),
        ),
      ],
    );
    addTearDown(router.dispose);
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();
  }

  /// The only visit of its employee, so an absence over it leaves one conflict
  /// with one affected visit.
  Assignment soleSlot() {
    final slot = appState.assignments.first;
    appState.assignments.removeWhere(
      (a) => a.employeeId == slot.employeeId && a != slot,
    );
    return slot;
  }

  /// Plans an absence of [slot]'s employee on the day of [slot] this week.
  Absence absenceOver(Assignment slot, {String type = 'sick', String? status}) {
    final employee = appState.employees.firstWhere(
      (e) => e.id == slot.employeeId,
    );
    final day = AppState.currentMonday().add(Duration(days: slot.weekday - 1));
    final absence = Absence(
      id: 'conflict',
      employeeId: employee.id,
      employeeName: employee.name,
      type: type,
      start: day,
      end: day,
      days: 1,
      status: status ?? (type == 'sick' ? 'approved' : 'requested'),
    );
    appState.absences
      ..clear()
      ..add(absence);
    return absence;
  }

  // Story: bedienbare-oberflaeche: Keine betroffenen Einsätze
  testWidgets('no conflict card without absences over planned visits', (
    tester,
  ) async {
    appState.absences.clear();
    await pumpSchedule(tester);

    expect(find.text('Konflikte ansehen'), findsNothing);
    expect(find.textContaining('Konflikt'), findsNothing);
  });

  // Story: bedienbare-oberflaeche: Krankmeldung über geplanten Einsätzen
  testWidgets('names the absent staff and offers a substitute for the visits', (
    tester,
  ) async {
    final slot = soleSlot();
    absenceOver(slot);
    final name = appState.employees
        .firstWhere((e) => e.id == slot.employeeId)
        .name;
    await pumpSchedule(tester);

    expect(find.textContaining('1 Konflikt in dieser Woche'), findsOneWidget);
    expect(find.textContaining('$name ist krankgemeldet'), findsWidgets);
    expect(find.textContaining('Julia Sommer ist krankgemeldet'), findsNothing);

    await tester.tap(find.text('Konflikte ansehen'));
    await tester.pumpAndSettle();
    expect(find.text('Antrag prüfen'), findsNothing);
    await tester.tap(find.text('Vertretung vorschlagen'));
    await tester.pumpAndSettle();

    expect(find.text('Vertretung zuweisen'), findsWidgets);
    expect(find.textContaining(slot.clientName), findsWidgets);
  });

  testWidgets('a requested vacation leads to the vacation page', (
    tester,
  ) async {
    absenceOver(soleSlot(), type: 'vacation');
    await pumpSchedule(tester);

    await tester.tap(find.text('Konflikte ansehen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Antrag prüfen'));
    await tester.pumpAndSettle();

    expect(find.text('ZIEL /vacation'), findsOneWidget);
  });

  // Story: bedienbare-oberflaeche: Vertretung gefunden
  testWidgets('a handed-over visit resolves the conflict', (tester) async {
    final slot = soleSlot();
    absenceOver(slot);
    await pumpSchedule(tester);
    final substitute = appState.employees.firstWhere(
      (e) => e.id != slot.employeeId,
    );

    await tester.runAsync(() => appState.substituteVisit(slot, substitute));
    await tester.pumpAndSettle();

    expect(find.text('Konflikte ansehen'), findsNothing);
  });
}
