import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';

import 'support/year_planner_world.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Finder mark(String who, String date) =>
      find.byKey(ValueKey('planner-mark-$who-$date'));
  const location = '/vacation?view=jahr&year=2027';
  final today = DateTime(2026, 12, 10);
  final dialog = find.byKey(const Key('planner-absence'));

  Future<void> tapMark(WidgetTester tester, Finder cell) async {
    await tester.ensureVisible(cell);
    await tester.pumpAndSettle();
    await tester.tap(cell);
    await tester.pumpAndSettle();
  }

  bool filled(WidgetTester tester, Finder cell) =>
      (tester
                  .widget<DecoratedBox>(
                    find
                        .descendant(
                          of: cell,
                          matching: find.byType(DecoratedBox),
                        )
                        .first,
                  )
                  .decoration
              as BoxDecoration)
          .color !=
      null;

  for (final width in [320.0, 1280.0]) {
    group('year planner actions at ${width.toInt()} px', () {
      // Story: urlaub-jahresplaner: Antrag aus dem Planer genehmigen
      testWidgets('an open request is approved from its mark', (tester) async {
        setUpPlannerWorld();
        appState.absences.add(
          absence(
            'a1',
            sandra,
            'requested',
            DateTime(2027, 8, 9),
            DateTime(2027, 8, 20),
          ),
        );
        await openVacation(tester, location, width: width, today: today);
        expect(filled(tester, mark(sandra.id, '2027-08-12')), isFalse);

        await tapMark(tester, mark(sandra.id, '2027-08-12'));

        expect(dialog, findsOne);
        for (final text in [
          'Sandra Zweitkraft',
          'Urlaub',
          '09.08.2027 – 20.08.2027',
          'Offen',
        ]) {
          expect(
            find.descendant(of: dialog, matching: find.text(text)),
            findsOne,
            reason: text,
          );
        }
        await tester.tap(find.byKey(const Key('planner-approve')));
        await tester.pumpAndSettle();

        expect(dialog, findsNothing);
        expect(appState.absences.single.status, 'approved');
        for (var day = 9; day <= 20; day++) {
          final date = '2027-08-${day.toString().padLeft(2, '0')}';
          expect(filled(tester, mark(sandra.id, date)), isTrue, reason: date);
        }
        expect(tester.takeException(), isNull);
      });

      // Story: urlaub-jahresplaner: Keine Freigabe ohne Recht
      testWidgets('a carer cannot decide the own open request', (tester) async {
        setUpPlannerWorld(role: 'betreuungskraft');
        signInAs('betreuungskraft', team: 'Nord', employeeId: petra.id);
        appState.absences.add(
          absence(
            'a1',
            petra,
            'requested',
            DateTime(2027, 8, 9),
            DateTime(2027, 8, 20),
          ),
        );
        await openVacation(tester, location, width: width, today: today);

        await tapMark(tester, mark(petra.id, '2027-08-12'));

        expect(dialog, findsOne);
        expect(find.text('Genehmigen'), findsNothing);
        expect(find.text('Ablehnen'), findsNothing);
        expect(find.byKey(const Key('planner-approve')), findsNothing);
        expect(find.byKey(const ValueKey('cancel-a1')), findsOne);
      });

      testWidgets('a sick note shows neither reason nor note', (tester) async {
        setUpPlannerWorld();
        appState.absences.add(
          absence(
            'a1',
            petra,
            'approved',
            DateTime(2027, 5, 3),
            DateTime(2027, 5, 7),
            type: 'sick',
            note: 'Grippe',
          ),
        );
        await openVacation(tester, location, width: width, today: today);

        await tapMark(tester, mark(petra.id, '2027-05-04'));

        expect(
          find.descendant(of: dialog, matching: find.text('Krankmeldung')),
          findsOne,
        );
        expect(find.textContaining('Grippe'), findsNothing);
      });
    });
  }
}
