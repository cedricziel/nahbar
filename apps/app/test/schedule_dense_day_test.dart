import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => appState.openDemo());

  // Story: dienstplanung: Wochenansicht filtern
  testWidgets('an absent carer with four visits on a day fits the week row', (
    tester,
  ) async {
    final carer = appState.employees.first;
    final monday = DateTime.now().subtract(
      Duration(days: DateTime.now().weekday - 1),
    );
    final day = DateTime(monday.year, monday.month, monday.day);
    appState.assignments.removeWhere((a) => a.employeeId == carer.id);
    for (var i = 0; i < 4; i++) {
      appState.assignments.add(
        Assignment(
          id: 'dense$i',
          clientId: appState.clients[i].id,
          clientName: appState.clients[i].name,
          employeeId: carer.id,
          weekday: 1,
          start: '${8 + i * 2}:00',
          end: '${9 + i * 2}:30',
          serviceName: 'Einzelbetreuung',
          color: 0,
          publishState: 'published',
        ),
      );
    }
    appState.absences.add(
      Absence(
        id: 'away',
        employeeId: carer.id,
        employeeName: carer.name,
        type: 'vacation',
        start: day,
        end: day.add(const Duration(days: 6)),
        days: 5,
        status: 'approved',
      ),
    );
    addTearDown(() => appState.absences.removeWhere((a) => a.id == 'away'));

    tester.view.physicalSize = const Size(1600, 1200);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: AnimatedBuilder(
            animation: appState,
            builder: (_, _) => const SchedulePage(query: {}),
          ),
        ),
      ),
    );
    await tester.pump();

    expect(find.text('+3'), findsWidgets);
    expect(tester.takeException(), isNull);
  });
}
