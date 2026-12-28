import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';

import 'support/search_select.dart';
import 'support/year_planner_world.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Finder row(String id) => find.byKey(ValueKey('planner-row-$id'));
  Finder mark(String who, String date) =>
      find.byKey(ValueKey('planner-mark-$who-$date'));
  const location = '/vacation?view=jahr&year=2027';
  final today = DateTime(2026, 12, 10);

  setUp(() {
    setUpPlannerWorld(role: 'teamleitung');
  });

  for (final width in [320.0, 1280.0]) {
    group('year planner scope at ${width.toInt()} px', () {
      // Story: urlaub-jahresplaner: Teamleitung öffnet den Jahresplaner
      testWidgets('a team lead starts on the own team and may widen it', (
        tester,
      ) async {
        signInAs('teamleitung', team: 'Nord');
        await openVacation(tester, location, width: width, today: today);

        expect(row(petra.id), findsOne);
        expect(row(sandra.id), findsOne);
        expect(row(claudia.id), findsNothing);
        final team = find.byKey(const Key('planner-team'));
        expect(
          find.descendant(of: team, matching: find.text('Nord')),
          findsWidgets,
        );

        await tester.tap(team);
        await tester.pumpAndSettle();
        await searchAndSelect(
          tester,
          find.descendant(of: team, matching: find.byType(TextField)),
          'Alle Teams',
        );

        expect(row(petra.id), findsOne);
        expect(row(sandra.id), findsOne);
        expect(row(claudia.id), findsOne);
        expect(tester.takeException(), isNull);
      });

      // Story: urlaub-jahresplaner: Betreuungskraft sieht nur sich
      testWidgets('a carer sees only the own row', (tester) async {
        setUpPlannerWorld(role: 'betreuungskraft');
        signInAs('betreuungskraft', team: 'Nord', employeeId: petra.id);
        appState.absences.add(
          absence(
            'a1',
            sandra,
            'approved',
            DateTime(2027, 8, 2),
            DateTime(2027, 8, 13),
          ),
        );
        await openVacation(tester, location, width: width, today: today);

        expect(row(petra.id), findsOne);
        expect(row(sandra.id), findsNothing);
        expect(row(claudia.id), findsNothing);
        expect(mark(sandra.id, '2027-08-02'), findsNothing);
        expect(find.byKey(const Key('planner-team')), findsNothing);
      });
    });
  }
}
