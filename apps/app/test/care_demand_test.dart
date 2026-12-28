import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/care_demand_model.dart';
import 'package:nahbar/search_select.dart';
import 'package:nahbar/series_pattern.dart';
import 'package:nahbar/screens/care_demand_dialog.dart';
import 'package:nahbar/screens/client_dialog.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/theme.dart';

import 'support/search_select.dart';

const _sizes = [Size(320, 2400), Size(1280, 1400)];

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  group('CareDemand.label', () {
    test('words rhythm and duration like the client page', () {
      expect(
        const CareDemand(visits: 2, intervalWeeks: 1, minutes: 90).label,
        'wöchentlich 2x, je 90 Minuten',
      );
      expect(
        const CareDemand(visits: 1, intervalWeeks: 2, minutes: 120).label,
        '14-tägig, je 120 Minuten',
      );
    });

    test('appends the service type, marked once it is inactive', () {
      const demand = CareDemand(
        visits: 2,
        intervalWeeks: 1,
        minutes: 90,
        serviceTypeId: 't1',
        serviceTypeName: 'Alltagsbegleitung',
      );
      expect(demand.label, 'wöchentlich 2x, je 90 Minuten, Alltagsbegleitung');
      expect(
        const CareDemand(
          visits: 2,
          intervalWeeks: 1,
          minutes: 90,
          serviceTypeId: 't1',
          serviceTypeName: 'Alltagsbegleitung',
          serviceTypeActive: false,
        ).label,
        'wöchentlich 2x, je 90 Minuten, Alltagsbegleitung (inaktiv)',
      );
    });

    test('marks the missing part', () {
      expect(
        const CareDemand(visits: 1, intervalWeeks: 2).label,
        '14-tägig, Dauer fehlt',
      );
      expect(
        const CareDemand(minutes: 90).label,
        'Rhythmus fehlt, je 90 Minuten',
      );
      expect(const CareDemand().label, 'Kein Betreuungsbedarf erfasst');
    });
  });

  group('CareDemand.label with patterns', () {
    // Story: betreuungsbedarf: Täglicher Bedarf mit Wunschtagen
    test('words a daily demand without holidays', () {
      const demand = CareDemand(
        pattern: 'daily',
        dailyKind: 'workdays',
        skipHolidays: true,
        minutes: 30,
      );
      expect(demand.label, 'werktags, ohne Feiertage, je 30 Minuten');
    });

    // Story: betreuungsbedarf: Täglicher Bedarf mit Wunschtagen
    test('words the wish days of a weekly demand', () {
      const demand = CareDemand(visits: 2, intervalWeeks: 1, weekdays: [4, 1]);
      expect(demand.label, 'wöchentlich 2x (Mo, Do), Dauer fehlt');
    });

    // Story: betreuungsbedarf: Betreuung nach Bedarf
    test('words an on-demand care', () {
      const demand = CareDemand(pattern: 'on_demand', minutes: 60);
      expect(demand.label, 'nach Bedarf, je 60 Minuten');
      expect(demand.isEmpty, isFalse);
    });

    test('words every N-th week, every N-th day and monthly', () {
      expect(
        const CareDemand(visits: 1, intervalWeeks: 3, minutes: 60).label,
        'jede 3. Woche 1x, je 60 Minuten',
      );
      expect(
        const CareDemand(
          pattern: 'daily',
          dailyKind: 'every_n',
          intervalDays: 3,
          minutes: 60,
        ).label,
        'jeden 3. Tag, je 60 Minuten',
      );
      expect(
        const CareDemand(
          pattern: 'monthly',
          monthOrdinal: 1,
          weekday: 1,
          minutes: 120,
        ).label,
        'monatlich am 1. Mo, je 120 Minuten',
      );
    });

    test('converts the rhythm to visits per week', () {
      double? rate(CareDemand d) => d.visitsPerWeek;
      expect(rate(const CareDemand(visits: 1, intervalWeeks: 2)), 0.5);
      expect(rate(const CareDemand(visits: 2, intervalWeeks: 1)), 2);
      expect(
        rate(const CareDemand(pattern: 'daily', dailyKind: 'workdays')),
        5,
      );
      expect(
        rate(
          const CareDemand(
            pattern: 'daily',
            dailyKind: 'every_n',
            intervalDays: 3,
          ),
        ),
        closeTo(2.33, 0.005),
      );
      expect(
        rate(const CareDemand(pattern: 'monthly', monthOrdinal: 1, weekday: 1)),
        closeTo(0.23, 0.005),
      );
      expect(rate(const CareDemand(pattern: 'on_demand')), isNull);
    });
  });

  group('the API shape with patterns', () {
    test('reads and sends the pattern fields', () {
      final demand = careDemandFromJson({
        'visits': null,
        'intervalWeeks': null,
        'minutes': 30,
        'pattern': 'daily',
        'dailyKind': 'workdays',
        'skipHolidays': true,
      });
      expect(
        demand,
        const CareDemand(
          pattern: 'daily',
          dailyKind: 'workdays',
          skipHolidays: true,
          minutes: 30,
        ),
      );
      expect(careDemandToJson(demand), containsPair('pattern', 'daily'));
      expect(careDemandToJson(demand), containsPair('dailyKind', 'workdays'));
      expect(careDemandToJson(demand), containsPair('skipHolidays', true));
    });

    test('reads the wish days of a weekly demand', () {
      final demand = careDemandFromJson({
        'visits': 2,
        'intervalWeeks': 1,
        'weekdays': [1, 4],
      });
      expect(demand?.weekdays, [1, 4]);
      expect(careDemandToJson(demand)['weekdays'], [1, 4]);
    });
  });

  group('the API shape', () {
    test('a client answer without demand maps to null', () {
      expect(careDemandFromJson(null), isNull);
      expect(
        careDemandFromJson({
          'visits': null,
          'intervalWeeks': null,
          'minutes': null,
        }),
        isNull,
      );
    });

    test('keeps the missing parts of a demand', () {
      final demand = careDemandFromJson({
        'visits': 1,
        'intervalWeeks': 2,
        'minutes': null,
      });
      expect(demand, const CareDemand(visits: 1, intervalWeeks: 2));
      expect(careDemandToJson(demand), {
        'visits': 1,
        'intervalWeeks': 2,
        'minutes': null,
        'staff': 1,
        'serviceTypeId': null,
      });
    });
  });

  group('the service type in the API shape', () {
    test('is read from an answer and sent as its id', () {
      final demand = careDemandFromJson({
        'visits': 2,
        'intervalWeeks': 1,
        'minutes': 90,
        'serviceTypeId': 't1',
        'serviceTypeName': 'Alltagsbegleitung',
        'serviceTypeActive': false,
      });
      expect(demand?.serviceTypeName, 'Alltagsbegleitung');
      expect(demand?.serviceTypeActive, isFalse);
      expect(careDemandToJson(demand)['serviceTypeId'], 't1');
    });

    test('a demand with only a service type is not empty', () {
      expect(careDemandFromJson({'serviceTypeId': 't1'}), isNotNull);
    });
  });

  group('CareDemandDraft', () {
    test('accepts the bounds of the duration and the visits', () {
      final draft = CareDemandDraft(
        const CareDemand(visits: 7, intervalWeeks: 1, minutes: 15),
      );
      expect(draft.problems, isEmpty);
      draft.minutes.text = '600';
      expect(draft.problems, isEmpty);
      draft.dispose();
    });

    test('refuses a duration outside 15 to 600 minutes', () {
      final draft = CareDemandDraft();
      for (final text in ['10', '601', '0', 'abc', '1,5']) {
        draft.minutes.text = text;
        expect(draft.problems['careDemand.minutes'], careMinutesMessage);
      }
      draft.minutes.text = '';
      expect(draft.problems, isEmpty);
      draft.dispose();
    });

    test('refuses visits outside 1 to 7 for a weekly rhythm only', () {
      final draft = CareDemandDraft(
        const CareDemand(visits: 2, intervalWeeks: 1),
      );
      for (final text in ['0', '8', '']) {
        draft.visits.text = text;
        expect(draft.problems['careDemand.visits'], careVisitsMessage);
      }
      draft.intervalWeeks = 2;
      draft.visits.text = '1';
      expect(draft.problems, isEmpty);
      expect(draft.demand, const CareDemand(visits: 1, intervalWeeks: 2));
      draft.dispose();
    });

    // Story: betreuungsbedarf: Wunschtage passen nicht zur Zahl der Besuche
    test('wish days must match the visits or be left out', () {
      final draft = CareDemandDraft(
        const CareDemand(visits: 2, intervalWeeks: 1),
      );
      draft.weekdays = [1, 2, 3];
      expect(
        draft.problems['careDemand.weekdays'],
        'Bitte genau 2 Wunschtage wählen oder keine',
      );
      draft.weekdays = [1, 4];
      expect(draft.problems, isEmpty);
      expect(draft.demand?.weekdays, [1, 4]);
      draft.weekdays = [];
      expect(draft.problems, isEmpty);
      draft.dispose();
    });

    test('daily, monthly and on demand carry only their own fields', () {
      final draft = CareDemandDraft(
        const CareDemand(visits: 2, intervalWeeks: 1, weekdays: [1, 4]),
      );
      draft.rhythm = CareRhythm.daily;
      draft.series = draft.series.copyWith(dailyKind: dailyWorkdays);
      expect(draft.problems, isEmpty);
      expect(draft.demand?.pattern, 'daily');
      expect(draft.demand?.visits, isNull);
      expect(draft.demand?.weekdays, isEmpty);
      draft.rhythm = CareRhythm.onDemand;
      expect(draft.demand?.pattern, 'on_demand');
      expect(draft.demand?.dailyKind, '');
      draft.dispose();
    });

    test('says nothing for an empty form', () {
      final draft = CareDemandDraft();
      expect(draft.demand, isNull);
      draft.dispose();
    });
  });

  for (final size in _sizes) {
    final width = size.width.toInt();

    group('at $width px', () {
      void openAs(WidgetTester tester, String role, {CareDemand? demand}) {
        appState.openDemo(
          name: 'Test Person',
          demoRole: role == 'buero' ? 'office' : 'field',
          access: Access.systemRole(role),
        );
        final client = appState.clients.first;
        appState.clients[0] = client.withCareDemand(demand);
        // The demo visit table is not what these tests are about and does not
        // fit 320 px.
        appState.visits.clear();
        tester.view.physicalSize = size;
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
      }

      Future<void> pumpPage(WidgetTester tester) async {
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: ListenableBuilder(
              listenable: appState,
              builder: (_, _) => ClientDetailPage(
                clientId: appState.clients.first.id,
                tab: 'stammdaten',
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();
      }

      final editButton = find.byTooltip('Betreuungsbedarf bearbeiten');

      testWidgets('the client page shows the demand', (tester) async {
        openAs(
          tester,
          'buero',
          demand: const CareDemand(visits: 2, intervalWeeks: 1, minutes: 90),
        );
        await pumpPage(tester);

        expect(find.text('Betreuungsbedarf'), findsOneWidget);
        expect(find.text('wöchentlich 2x, je 90 Minuten'), findsOneWidget);
      });

      testWidgets('the client page marks a client without demand', (
        tester,
      ) async {
        openAs(tester, 'buero');
        await pumpPage(tester);

        expect(find.text('Kein Betreuungsbedarf erfasst'), findsOneWidget);
      });

      testWidgets('field staff only read the demand', (tester) async {
        openAs(
          tester,
          'betreuungskraft',
          demand: const CareDemand(visits: 1, intervalWeeks: 2),
        );
        await pumpPage(tester);

        expect(find.text('14-tägig, Dauer fehlt'), findsOneWidget);
        expect(editButton, findsNothing);
      });

      testWidgets('editing validates the duration, then saves the demand', (
        tester,
      ) async {
        openAs(
          tester,
          'buero',
          demand: const CareDemand(visits: 2, intervalWeeks: 1, minutes: 90),
        );
        await pumpPage(tester);

        await tester.tap(editButton);
        await tester.pumpAndSettle();
        final minutes = find.widgetWithText(
          TextField,
          'Dauer je Besuch in Minuten (15–600)',
        );
        for (final text in ['10', '601']) {
          await tester.enterText(minutes, text);
          await tester.tap(find.text('Speichern'));
          await tester.pumpAndSettle();
          expect(find.text(careMinutesMessage), findsOneWidget);
        }
        expect(appState.clients.first.careDemand?.minutes, 90);

        await searchAndSelect(
          tester,
          find.descendant(
            of: find.widgetWithText(SearchSelect<int>, 'Rhythmus'),
            matching: find.byType(TextField),
          ),
          '14-tägig',
        );
        await tester.enterText(
          find.widgetWithText(TextField, 'Besuche je Intervall (1–7)'),
          '1',
        );
        await tester.enterText(minutes, '120');
        await tester.tap(find.text('Speichern'));
        await tester.pumpAndSettle();

        expect(find.text('14-tägig, je 120 Minuten'), findsOneWidget);

        await tester.tap(editButton);
        await tester.pumpAndSettle();
        await tester.enterText(minutes, '');
        await tester.tap(find.text('Speichern'));
        await tester.pumpAndSettle();

        expect(find.text('14-tägig, Dauer fehlt'), findsOneWidget);
      });

      Future<void> pickRhythm(WidgetTester tester, String label) async {
        await tester.tap(find.text('Wöchentlich'));
        await tester.pumpAndSettle();
        await tester.tap(find.text(label).last);
        await tester.pumpAndSettle();
      }

      // Story: betreuungsbedarf: Wunschtage passen nicht zur Zahl der Besuche
      testWidgets('wish days that do not match the visits are refused', (
        tester,
      ) async {
        openAs(
          tester,
          'buero',
          demand: const CareDemand(visits: 2, intervalWeeks: 1, minutes: 90),
        );
        await pumpPage(tester);

        await tester.tap(editButton);
        await tester.pumpAndSettle();
        for (final day in ['Mo', 'Di', 'Mi']) {
          await tester.tap(find.widgetWithText(FilterChip, day));
          await tester.pumpAndSettle();
        }
        await tester.tap(find.text('Speichern'));
        await tester.pumpAndSettle();

        expect(
          find.text('Bitte genau 2 Wunschtage wählen oder keine'),
          findsOneWidget,
        );
        expect(appState.clients.first.careDemand?.weekdays, isEmpty);

        await tester.tap(find.widgetWithText(FilterChip, 'Mi'));
        await tester.pumpAndSettle();
        await tester.tap(find.widgetWithText(FilterChip, 'Di'));
        await tester.pumpAndSettle();
        await tester.tap(find.widgetWithText(FilterChip, 'Do'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Speichern'));
        await tester.pumpAndSettle();

        expect(
          find.text('wöchentlich 2x (Mo, Do), je 90 Minuten'),
          findsOneWidget,
        );
      });

      // Story: betreuungsbedarf: Täglicher Bedarf mit Wunschtagen
      testWidgets('saves a daily demand without holidays', (tester) async {
        openAs(tester, 'buero');
        await pumpPage(tester);

        await tester.tap(editButton);
        await tester.pumpAndSettle();
        await tester.tap(find.text('Kein Rhythmus'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Täglich').last);
        await tester.pumpAndSettle();
        await tester.tap(find.text('In festem Abstand'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Jeden Werktag').last);
        await tester.pumpAndSettle();
        await tester.tap(find.byType(Switch));
        await tester.pumpAndSettle();
        await tester.enterText(
          find.widgetWithText(TextField, 'Dauer je Besuch in Minuten (15–600)'),
          '30',
        );
        await tester.tap(find.text('Speichern'));
        await tester.pumpAndSettle();

        expect(
          find.text('werktags, ohne Feiertage, je 30 Minuten'),
          findsOneWidget,
        );
      });

      // Story: betreuungsbedarf: Betreuung nach Bedarf
      testWidgets('saves a demand on demand', (tester) async {
        openAs(
          tester,
          'buero',
          demand: const CareDemand(visits: 2, intervalWeeks: 1, minutes: 90),
        );
        await pumpPage(tester);

        await tester.tap(editButton);
        await tester.pumpAndSettle();
        await pickRhythm(tester, 'Nach Bedarf');
        expect(find.text('Besuche je Intervall (1–7)'), findsNothing);
        await tester.enterText(
          find.widgetWithText(TextField, 'Dauer je Besuch in Minuten (15–600)'),
          '60',
        );
        await tester.tap(find.text('Speichern'));
        await tester.pumpAndSettle();

        expect(find.text('nach Bedarf, je 60 Minuten'), findsOneWidget);
      });

      testWidgets('the demand dialog saves and clears the service type', (
        tester,
      ) async {
        openAs(
          tester,
          'buero',
          demand: const CareDemand(visits: 2, intervalWeeks: 1, minutes: 90),
        );
        await pumpPage(tester);

        await tester.tap(editButton);
        await tester.pumpAndSettle();
        final select = find.descendant(
          of: find.byKey(const Key('care-service-type')),
          matching: find.byType(TextField),
        );
        expect(
          tester.widget<TextField>(select).controller!.text,
          'Nicht erfasst',
        );
        await searchAndSelect(tester, select, 'Begleitung im Alltag');
        await tester.tap(find.text('Speichern'));
        await tester.pumpAndSettle();

        expect(
          find.text('wöchentlich 2x, je 90 Minuten, Begleitung im Alltag'),
          findsOneWidget,
        );

        await tester.tap(editButton);
        await tester.pumpAndSettle();
        await searchAndSelect(tester, select, 'Nicht erfasst', query: 'Nicht');
        await tester.tap(find.text('Speichern'));
        await tester.pumpAndSettle();

        expect(find.text('wöchentlich 2x, je 90 Minuten'), findsOneWidget);
      });

      testWidgets('the client page marks an inactive service type', (
        tester,
      ) async {
        openAs(
          tester,
          'buero',
          demand: const CareDemand(
            visits: 2,
            intervalWeeks: 1,
            minutes: 90,
            serviceTypeId: 's4',
            serviceTypeName: 'Begleitung im Alltag',
            serviceTypeActive: false,
          ),
        );
        await pumpPage(tester);

        expect(
          find.text(
            'wöchentlich 2x, je 90 Minuten, Begleitung im Alltag (inaktiv)',
          ),
          findsOneWidget,
        );
      });

      testWidgets('a new client takes its demand with the master data', (
        tester,
      ) async {
        openAs(tester, 'buero');
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: const Scaffold(body: ClientDialog()),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.text('Besuchsrhythmus'), findsOneWidget);
        final minutes = find.widgetWithText(
          TextField,
          'Dauer je Besuch in Minuten (15–600)',
        );
        expect(minutes, findsOneWidget);

        await tester.enterText(minutes, '5');
        await tester.tap(find.text('Anlegen'));
        await tester.pumpAndSettle();
        expect(find.text(careMinutesMessage), findsOneWidget);
      });
    });
  }
}
