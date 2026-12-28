import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';

import 'support/year_planner_world.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  final planner = find.byKey(const Key('year-planner'));
  Finder mark(String who, String date) =>
      find.byKey(ValueKey('planner-mark-$who-$date'));
  Finder markedDays(String who) => find.byWidgetPredicate(
    (w) =>
        w.key is ValueKey<String> &&
        (w.key! as ValueKey<String>).value.startsWith('planner-mark-$who-'),
  );
  Finder shade(String date) => find.byKey(ValueKey('planner-shade-$date'));
  Future<void> tapKey(WidgetTester tester, String key) async {
    await tester.tap(find.byKey(ValueKey(key)));
    await tester.pumpAndSettle();
  }

  late DateTime today;
  setUp(() {
    today = DateTime(2026, 12, 10);
    setUpPlannerWorld();
  });

  for (final width in [320.0, 1280.0]) {
    group('year planner at ${width.toInt()} px', () {
      // Story: urlaub-jahresplaner: Jahresplaner öffnen
      testWidgets('the year view of the vacation page opens', (tester) async {
        final router = await openVacation(
          tester,
          '/vacation',
          width: width,
          today: today,
        );
        expect(planner, findsNothing);

        await tester.tap(
          find.descendant(
            of: find.byKey(const Key('vacation-view')),
            matching: find.text('Jahr'),
          ),
        );
        await tester.pumpAndSettle();

        expect(router.state.uri.toString(), '/vacation?view=jahr&year=2026');
        expect(planner, findsOne);
        expect(find.text('2026'), findsWidgets);
        expect(tester.takeException(), isNull);
      });

      // Story: urlaub-jahresplaner: Jahr wechseln
      testWidgets('the year moves forward and back to this year', (
        tester,
      ) async {
        appState.absences.add(
          absence(
            'a1',
            petra,
            'approved',
            DateTime(2027, 8, 2),
            DateTime(2027, 8, 13),
          ),
        );
        final router = await openVacation(
          tester,
          '/vacation?view=jahr&year=2026',
          width: width,
          today: today,
        );
        expect(markedDays(petra.id), findsNothing);

        await tapKey(tester, 'year-next');
        expect(router.state.uri.toString(), '/vacation?view=jahr&year=2027');
        expect(markedDays(petra.id), findsNWidgets(12));
        expect(shade('2027-03-26'), findsOne);

        await tapKey(tester, 'year-today');
        expect(router.state.uri.toString(), '/vacation?view=jahr&year=2026');
        expect(markedDays(petra.id), findsNothing);
        expect(shade('2026-12-25'), findsOne);
      });

      // Story: urlaub-jahresplaner: Genehmigter und beantragter Urlaub
      testWidgets('approved vacation is filled and an open request outlined', (
        tester,
      ) async {
        appState.absences.addAll([
          absence(
            'a1',
            petra,
            'approved',
            DateTime(2027, 8, 2),
            DateTime(2027, 8, 13),
          ),
          absence(
            'a2',
            sandra,
            'requested',
            DateTime(2027, 8, 9),
            DateTime(2027, 8, 20),
          ),
        ]);
        await openVacation(
          tester,
          '/vacation?view=jahr&year=2027',
          width: width,
          today: today,
        );

        for (var day = 2; day <= 13; day++) {
          final date = '2027-08-${day.toString().padLeft(2, '0')}';
          final cell = mark(petra.id, date);
          expect(cell, findsOne, reason: date);
          expect(find.descendant(of: cell, matching: find.text('U')), findsOne);
          expect(
            find.ancestor(
              of: cell,
              matching: find.byWidgetPredicate(
                (w) => w is Tooltip && w.message == 'Urlaub',
              ),
            ),
            findsOne,
          );
          expect(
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
                .color,
            isNot(Colors.transparent),
            reason: 'filled $date',
          );
        }
        expect(mark(petra.id, '2027-08-01'), findsNothing);
        expect(mark(petra.id, '2027-08-14'), findsNothing);

        expect(markedDays(sandra.id), findsNWidgets(12));
        final outlined = mark(sandra.id, '2027-08-09');
        expect(
          find.descendant(of: outlined, matching: find.text('U')),
          findsOne,
        );
        expect(
          find.ancestor(
            of: outlined,
            matching: find.byWidgetPredicate(
              (w) => w is Tooltip && w.message == 'Beantragt',
            ),
          ),
          findsOne,
        );
        final box =
            tester
                    .widget<DecoratedBox>(
                      find
                          .descendant(
                            of: outlined,
                            matching: find.byType(DecoratedBox),
                          )
                          .first,
                    )
                    .decoration
                as BoxDecoration;
        expect(box.color, anyOf(isNull, Colors.transparent));
        expect(box.border, isNotNull);
      });

      // Story: urlaub-jahresplaner: Feiertage und Wochenenden
      testWidgets('holidays and weekends are shaded', (tester) async {
        await openVacation(
          tester,
          '/vacation?view=jahr&year=2027',
          width: width,
          today: today,
        );

        for (final holiday in {
          '2027-03-26': 'Karfreitag',
          '2027-03-29': 'Ostermontag',
        }.entries) {
          expect(shade(holiday.key), findsOne, reason: holiday.key);
          expect(
            find.byWidgetPredicate(
              (w) => w is Tooltip && w.message == holiday.value,
            ),
            findsOne,
          );
        }
        // Saturdays and Sundays of 2027: 52 each, the year starts on a Friday.
        var weekends = 0;
        for (
          var d = DateTime(2027);
          d.year == 2027;
          d = DateTime(2027, d.month, d.day + 1)
        ) {
          final off = d.weekday >= DateTime.saturday;
          if (off) weekends++;
          expect(
            shade(
              '2027-${d.month.toString().padLeft(2, '0')}-${d.day.toString().padLeft(2, '0')}',
            ),
            off || d.month == 3 && (d.day == 26 || d.day == 29)
                ? findsOne
                : findsNothing,
            reason: '$d',
          );
        }
        expect(weekends, 104);
        expect(shade('2027-03-24'), findsNothing);
      });

      // Story: urlaub-jahresplaner: Abgelehnter Antrag fehlt
      testWidgets('a rejected request and a cancelled absence do not show', (
        tester,
      ) async {
        appState.absences.addAll([
          absence(
            'a2',
            sandra,
            'rejected',
            DateTime(2027, 8, 9),
            DateTime(2027, 8, 20),
          ),
          absence(
            'a3',
            petra,
            'cancelled',
            DateTime(2027, 5, 3),
            DateTime(2027, 5, 7),
          ),
        ]);
        await openVacation(
          tester,
          '/vacation?view=jahr&year=2027',
          width: width,
          today: today,
        );

        expect(markedDays(sandra.id), findsNothing);
        expect(markedDays(petra.id), findsNothing);
        expect(find.byKey(ValueKey('planner-row-${sandra.id}')), findsOne);
      });

      // Story: urlaub-jahresplaner: Urlaub über den Jahreswechsel
      testWidgets('vacation over the turn of the year shows in both years', (
        tester,
      ) async {
        appState.absences.add(
          absence(
            'a1',
            petra,
            'approved',
            DateTime(2026, 12, 28),
            DateTime(2027, 1, 8),
          ),
        );
        final router = await openVacation(
          tester,
          '/vacation?view=jahr&year=2026',
          width: width,
          today: today,
        );
        expect(markedDays(petra.id), findsNWidgets(4));
        for (final day in [28, 29, 30, 31]) {
          expect(mark(petra.id, '2026-12-$day'), findsOne);
        }

        await tapKey(tester, 'year-next');
        expect(router.state.uri.toString(), '/vacation?view=jahr&year=2027');
        expect(markedDays(petra.id), findsNWidgets(8));
        for (var day = 1; day <= 8; day++) {
          expect(mark(petra.id, '2027-01-0$day'), findsOne);
        }
      });

      // Story: urlaub-jahresplaner: Mitarbeiterin ohne Abwesenheit
      testWidgets('an employee without absence still has a row', (
        tester,
      ) async {
        appState.absences.add(
          absence(
            'a1',
            petra,
            'approved',
            DateTime(2027, 8, 2),
            DateTime(2027, 8, 13),
          ),
        );
        await openVacation(
          tester,
          '/vacation?view=jahr&year=2027',
          width: width,
          today: today,
        );

        expect(find.byKey(ValueKey('planner-row-${sandra.id}')), findsOne);
        expect(
          find.descendant(
            of: find.byKey(ValueKey('planner-row-${sandra.id}')),
            matching: find.text('U'),
          ),
          findsNothing,
        );
        expect(find.text('Zweitkraft, Sandra'), findsOne);
      });
    });
  }
}
