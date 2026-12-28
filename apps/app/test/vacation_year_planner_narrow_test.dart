import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';

import 'support/year_planner_world.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  final today = DateTime(2026, 12, 10);
  final screen = const Size(320, 1400);

  final planner = find.byKey(const Key('year-planner'));
  final page = find
      .ancestor(of: planner, matching: find.byType(SingleChildScrollView))
      .last;
  double left(WidgetTester tester, Finder finder) =>
      tester.getTopLeft(finder).dx;

  setUp(() {
    setUpPlannerWorld(role: 'teamleitung');
    signInAs('teamleitung', team: 'Nord');
    appState.absences.add(
      absence(
        'a1',
        petra,
        'approved',
        DateTime(2026, 12, 28),
        DateTime(2026, 12, 31),
      ),
    );
  });

  // Story: urlaub-jahresplaner: Jahresplaner auf dem Handy
  testWidgets('the planner at 320 px keeps the names and shows this month', (
    tester,
  ) async {
    await openVacation(
      tester,
      '/vacation?view=jahr',
      width: screen.width,
      today: today,
    );

    // Only the planner scrolls sideways, never the page.
    expect(
      tester.widget<SingleChildScrollView>(page).scrollDirection,
      Axis.vertical,
    );
    expect(
      tester.widget<SingleChildScrollView>(planner).scrollDirection,
      Axis.horizontal,
    );
    expect(tester.takeException(), isNull);

    // The current month is in view: it starts inside the screen, while the
    // January of the year lies before it.
    final december = find.text('Dezember');
    expect(left(tester, december), inInclusiveRange(0, screen.width));
    expect(
      left(tester, find.byKey(const ValueKey('planner-day-2026-12-01'))),
      inInclusiveRange(0, screen.width),
    );
    expect(
      left(tester, find.byKey(const ValueKey('planner-day-2026-01-01'))),
      lessThan(0),
    );

    // The names stand at the left edge, before and after scrolling the days.
    final name = find.byKey(ValueKey('planner-name-${petra.id}'));
    final nameBefore = left(tester, name);
    await tester.drag(planner, const Offset(-200, 0));
    await tester.pumpAndSettle();
    expect(left(tester, name), nameBefore);
    expect(nameBefore, lessThan(60));
    expect(tester.takeException(), isNull);
  });

  testWidgets('another year starts at January', (tester) async {
    await openVacation(
      tester,
      '/vacation?view=jahr&year=2027',
      width: screen.width,
      today: today,
    );

    final january = find.byKey(const ValueKey('planner-day-2027-01-01'));
    expect(left(tester, january), inInclusiveRange(0, screen.width));
    expect(
      left(tester, find.byKey(const ValueKey('planner-day-2027-12-10'))),
      greaterThan(screen.width),
    );
  });
}
