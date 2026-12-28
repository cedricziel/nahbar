import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/vacation.dart';
import 'package:nahbar/theme.dart';

import 'support/search_select.dart';

Absence _absence(
  String id,
  Employee employee,
  String type,
  String status,
  DateTime start,
  DateTime end,
) => Absence(
  id: id,
  employeeId: employee.id,
  employeeName: employee.name,
  type: type,
  start: start,
  end: end,
  days: 1,
  status: status,
);

Finder _day(int day) =>
    find.byKey(ValueKey('cal-day-2027-03-${day.toString().padLeft(2, '0')}'));
Finder _mark(String kind, int day) => find.descendant(
  of: _day(day),
  matching: find.byKey(ValueKey('cal-mark-$kind')),
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late Employee anna; // Team Düsseldorf
  late Employee guenther; // Team Essen

  setUp(() {
    appState.openDemo();
    anna = appState.employees.first;
    guenther = appState.employees.firstWhere((e) => e.team != anna.team);
    appState.absences
      ..clear()
      ..addAll([
        _absence(
          'a1',
          anna,
          'vacation',
          'approved',
          DateTime(2027, 3, 22),
          DateTime(2027, 3, 24),
        ),
        _absence(
          'a2',
          guenther,
          'vacation',
          'requested',
          DateTime(2027, 3, 24),
          DateTime(2027, 3, 25),
        ),
        _absence(
          'a3',
          guenther,
          'sick',
          'approved',
          DateTime(2027, 3, 30),
          DateTime(2027, 3, 30),
        ),
        _absence(
          'a4',
          anna,
          'vacation',
          'cancelled',
          DateTime(2027, 3, 8),
          DateTime(2027, 3, 9),
        ),
      ]);
    appState.putHolidays(2027, {
      '2027-03-26': 'Karfreitag',
      '2027-03-29': 'Ostermontag',
    });
  });

  Future<void> pump(WidgetTester tester, Size size) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: AnimatedBuilder(
            animation: appState,
            builder: (_, _) => VacationPage(month: DateTime(2027, 3)),
          ),
        ),
      ),
    );
    await tester.scrollUntilVisible(
      _day(15),
      300,
      scrollable: find.byType(Scrollable).first,
    );
  }

  Future<void> tapKey(WidgetTester tester, String key) async {
    final finder = find.byKey(ValueKey(key));
    await tester.ensureVisible(finder);
    await tester.tap(finder);
    await tester.pumpAndSettle();
  }

  for (final size in [const Size(320, 900), const Size(1280, 900)]) {
    group('absence calendar at ${size.width.toInt()}px', () {
      // Story: urlaubsplanung: Monate blättern
      testWidgets('the chevrons move between months', (tester) async {
        await pump(tester, size);
        expect(find.text(monthDe(DateTime(2027, 3))), findsOneWidget);

        await tapKey(tester, 'cal-next');
        expect(find.text(monthDe(DateTime(2027, 4))), findsOneWidget);
        expect(_day(15), findsNothing);

        await tapKey(tester, 'cal-prev');
        await tapKey(tester, 'cal-prev');
        expect(find.text(monthDe(DateTime(2027, 2))), findsOneWidget);

        // December rolls over into the next year.
        for (var i = 0; i < 10; i++) {
          await tapKey(tester, 'cal-next');
        }
        await tester.pumpAndSettle();
        expect(find.text(monthDe(DateTime(2027, 12))), findsOneWidget);
        await tapKey(tester, 'cal-next');
        expect(find.text(monthDe(DateTime(2028, 1))), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('vacation, pending and sick days are styled differently', (
        tester,
      ) async {
        await pump(tester, size);

        expect(_mark('vacation', 22), findsOneWidget);
        expect(_mark('vacation', 24), findsOneWidget);
        expect(_mark('pending', 24), findsOneWidget);
        expect(_mark('pending', 25), findsOneWidget);
        expect(_mark('sick', 30), findsOneWidget);
        // Cancelled and neighbouring days carry no marker.
        expect(_mark('vacation', 8), findsNothing);
        expect(_mark('vacation', 21), findsNothing);
        expect(_mark('vacation', 25), findsNothing);
        expect(tester.takeException(), isNull);
      });

      // Story: urlaubsplanung: Feiertage und Wochenenden
      testWidgets('weekends and holidays are marked', (tester) async {
        final semantics = tester.ensureSemantics();
        await pump(tester, size);

        expect(find.bySemanticsLabel(RegExp('Wochenende')), findsNWidgets(8));
        expect(find.bySemanticsLabel(RegExp('Karfreitag')), findsOneWidget);
        expect(find.bySemanticsLabel(RegExp('Ostermontag')), findsOneWidget);
        semantics.dispose();
      });

      // Story: urlaubsplanung: Abwesende eines Tages
      testWidgets('a day lists who is absent and the request status', (
        tester,
      ) async {
        await pump(tester, size);

        await tester.ensureVisible(_day(24));
        await tester.tap(_day(24));
        await tester.pumpAndSettle();

        final detail = find.byKey(const ValueKey('cal-detail'));
        expect(
          find.descendant(of: detail, matching: find.text(anna.name)),
          findsOneWidget,
        );
        expect(
          find.descendant(of: detail, matching: find.text(guenther.name)),
          findsOneWidget,
        );
        expect(
          find.descendant(of: detail, matching: find.textContaining('Offen')),
          findsOneWidget,
        );

        await tester.ensureVisible(_day(21));
        await tester.tap(_day(21));
        await tester.pumpAndSettle();
        expect(
          find.descendant(
            of: detail,
            matching: find.textContaining('Keine Abwesenheiten'),
          ),
          findsOneWidget,
        );
      });

      // Story: urlaubsplanung: Teamkalender öffnen
      testWidgets('the team filter narrows the calendar', (tester) async {
        await pump(tester, size);

        await searchAndSelect(
          tester,
          find.widgetWithText(TextField, 'Team'),
          guenther.team,
        );

        expect(_mark('vacation', 22), findsNothing);
        expect(_mark('pending', 24), findsOneWidget);
        expect(_mark('sick', 30), findsOneWidget);
      });
    });
  }

  testWidgets('a day with every absence kind fits a 320 px cell', (
    tester,
  ) async {
    appState.absences.addAll([
      _absence(
        'a5',
        anna,
        'sick',
        'approved',
        DateTime(2027, 3, 24),
        DateTime(2027, 3, 24),
      ),
      _absence(
        'a6',
        guenther,
        'other',
        'approved',
        DateTime(2027, 3, 24),
        DateTime(2027, 3, 24),
      ),
    ]);
    await pump(tester, const Size(320, 900));

    for (final kind in ['vacation', 'pending', 'sick', 'other']) {
      expect(_mark(kind, 24), findsOneWidget);
    }
    expect(tester.takeException(), isNull);
  });

  testWidgets(
    'the month survives a switch between the wide and narrow layout',
    (tester) async {
      await pump(tester, const Size(1280, 900));
      await tapKey(tester, 'cal-next');
      expect(find.text(monthDe(DateTime(2027, 4))), findsOneWidget);

      tester.view.physicalSize = const Size(800, 900);
      await tester.pumpAndSettle();

      expect(find.text(monthDe(DateTime(2027, 4))), findsOneWidget);
    },
  );

  testWidgets('a single marker keeps its full width', (tester) async {
    await pump(tester, const Size(1280, 900));

    final size = tester.getSize(
      find.descendant(
        of: _mark('vacation', 22),
        matching: find.byType(DecoratedBox),
      ),
    );

    expect(size.width, 7);
    expect(size.height, 5);
  });
}
