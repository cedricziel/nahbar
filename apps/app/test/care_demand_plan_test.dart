import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/care_demand_model.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/open_demand_model.dart';
import 'package:nahbar/screens/care_demand_plan.dart';
import 'package:nahbar/screens/open_demand.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

import 'support/search_select.dart';

class _State extends AppState {
  _State(
    this.open, {
    this.failure,
    this.warnings = const [],
    this.signedIn = false,
  });

  final bool signedIn;

  final OpenDemand? open;
  final ApiError? failure;
  final List<String> warnings;
  final asked = <CareSeriesChoice>[];
  final planned = <CareSeriesChoice>[];

  @override
  bool get connected => signedIn || super.connected;

  @override
  Future<List<OpenDemand>> openDemand(DateTime monday) async => [?open];

  @override
  Future<SubstituteSuggestions> careCandidates(
    Client client,
    CareSeriesChoice choice,
  ) async {
    asked.add(choice);
    return const SubstituteSuggestions(
      items: [
        SubstituteSuggestion(
          employeeId: 'e1',
          employeeName: 'Anna Bauer',
          reasons: ['bevorzugt'],
        ),
        SubstituteSuggestion(
          employeeId: 'e2',
          employeeName: 'Bernd Cremer',
          warnings: ['Wochenstunden überschritten'],
        ),
      ],
    );
  }

  @override
  Future<List<String>> planCareDemand(
    Client client,
    CareSeriesChoice choice,
  ) async {
    planned.add(choice);
    if (failure != null) throw failure!;
    return warnings;
  }
}

OpenDemand _open(CareDemand demand, {double planned = 0}) => OpenDemand(
  clientId: 'c1',
  clientName: 'Renate Lange',
  city: 'Essen',
  demand: demand,
  neededVisits: demand.visitsPerWeek ?? 0,
  plannedVisits: planned,
  neededMinutes: demand.minutes == null
      ? null
      : (demand.visitsPerWeek ?? 0) * demand.minutes!,
  plannedMinutes: 0,
);

Client _client() => Client(
  id: 'c1',
  firstName: 'Renate',
  lastName: 'Lange',
  birthDate: DateTime(1940),
  careLevel: 2,
  street: 'Weg 1',
  zip: '45127',
  city: 'Essen',
  phone: '',
  payer: '',
  payerId: '',
  billingMode: 'Selbstzahler',
  insuranceNumber: '',
  usedCents: 0,
  status: 'active',
  plannedHours: 0,
  actualHours: 0,
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<_State> pump(
    WidgetTester tester,
    double width,
    OpenDemand? open, {
    ApiError? failure,
    List<String> warnings = const [],
    bool inRouter = false,
    bool online = false,
    void Function(_State state)? prepare,
  }) async {
    tester.view.physicalSize = Size(width, 2400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final state = _State(
      open,
      failure: failure,
      warnings: warnings,
      signedIn: online,
    );
    prepare?.call(state);
    state.clients
      ..clear()
      ..add(_client());
    final page = CareDemandPlanPage(
      clientId: 'c1',
      initialWeek: DateTime(2099, 12, 9),
      state: state,
    );
    if (inRouter) {
      final router = GoRouter(
        initialLocation: '/plan',
        routes: [
          GoRoute(
            path: '/plan',
            builder: (_, _) => Scaffold(body: page),
          ),
          GoRoute(
            path: OpenDemandPage.path,
            builder: (_, _) => const Scaffold(body: Text('Liste')),
          ),
        ],
      );
      await tester.pumpWidget(
        MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
      );
    } else {
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(body: page),
        ),
      );
    }
    await tester.pumpAndSettle();
    return state;
  }

  Future<void> pickStart(WidgetTester tester) async {
    await tester.tap(find.text('Beginn wählen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('OK'));
    await tester.pumpAndSettle();
  }

  Future<void> pickDay(WidgetTester tester, int weekday) async {
    final chip = find.byKey(Key('weekday-$weekday'));
    await tester.ensureVisible(chip);
    await tester.tap(chip);
    await tester.pumpAndSettle();
  }

  const twice = CareDemand(visits: 2, intervalWeeks: 1, minutes: 90);

  const withType = CareDemand(
    visits: 2,
    intervalWeeks: 1,
    minutes: 90,
    serviceTypeId: 's4',
    serviceTypeName: 'Begleitung im Alltag',
  );

  Finder serviceText() => find.descendant(
    of: find.byKey(const Key('service')),
    matching: find.byType(TextField),
  );

  Future<void> chooseCarer(WidgetTester tester) async {
    await pickDay(tester, 1);
    await pickStart(tester);
    await searchAndSelect(
      tester,
      find.descendant(
        of: find.byKey(const Key('employee')),
        matching: find.byType(TextField),
      ),
      'Anna Bauer',
    );
  }

  bool planEnabled(WidgetTester tester) =>
      tester
          .widget<FilledButton>(find.byKey(const Key('plan-series')))
          .onPressed !=
      null;

  for (final width in [320.0, 1280.0]) {
    group('${width.toInt()} px service type', () {
      // Story: betreuungsbedarf: Serien übernehmen die Leistungsart
      testWidgets('is preselected from the demand and sent', (tester) async {
        final state = await pump(tester, width, _open(withType), online: true);

        expect(
          tester.widget<TextField>(serviceText()).controller!.text,
          'Begleitung im Alltag',
        );
        await chooseCarer(tester);
        await tester.tap(find.byKey(const Key('plan-series')));
        await tester.pumpAndSettle();

        expect(state.planned.single.serviceTypeId, 's4');
      });

      // Story: betreuungsbedarf: Abweichende Leistung beim Einplanen
      testWidgets('can differ from the demand for these series', (
        tester,
      ) async {
        final state = await pump(tester, width, _open(withType), online: true);

        await searchAndSelect(tester, serviceText(), 'Individuelle Hilfe');
        await chooseCarer(tester);
        await tester.tap(find.byKey(const Key('plan-series')));
        await tester.pumpAndSettle();

        expect(state.planned.single.serviceTypeId, 's6');
      });

      // Story: betreuungsbedarf: Einplanen ohne Leistungsart am Bedarf
      testWidgets('must be chosen when the demand has none', (tester) async {
        final state = await pump(tester, width, _open(twice), online: true);

        expect(tester.widget<TextField>(serviceText()).controller!.text, '');
        await chooseCarer(tester);
        expect(planEnabled(tester), isFalse);

        await searchAndSelect(tester, serviceText(), 'Individuelle Hilfe');
        expect(planEnabled(tester), isTrue);
        await tester.tap(find.byKey(const Key('plan-series')));
        await tester.pumpAndSettle();
        expect(state.planned.single.serviceTypeId, 's6');
      });

      // Story: betreuungsbedarf: Inaktive Leistungsart am Bedarf
      testWidgets('is not preselected once it is inactive', (tester) async {
        await pump(
          tester,
          width,
          _open(withType),
          online: true,
          prepare: (state) {
            final index = state.serviceTypes.indexWhere((s) => s.id == 's4');
            final old = state.serviceTypes[index];
            state.serviceTypes[index] = ServiceType(
              old.id,
              old.name,
              old.category,
              old.priceCents,
              active: false,
            );
          },
        );

        expect(tester.widget<TextField>(serviceText()).controller!.text, '');
        await chooseCarer(tester);
        expect(planEnabled(tester), isFalse);
      });
    });
  }

  for (final width in [320.0, 1280.0]) {
    group('${width.toInt()} px', () {
      testWidgets('shows the demand and asks nothing before a choice', (
        tester,
      ) async {
        final state = await pump(tester, width, _open(twice, planned: 1));

        expect(find.text('Renate Lange · ${twice.label}'), findsOneWidget);
        expect(find.text('Einplanen'), findsOneWidget);
        expect(
          tester
              .widget<FilledButton>(find.byKey(const Key('plan-series')))
              .onPressed,
          isNull,
        );
        expect(state.asked, isEmpty);
        expect(find.byKey(const Key('employee')), findsNothing);
      });

      testWidgets('computes the end from the duration and lists carers', (
        tester,
      ) async {
        final state = await pump(tester, width, _open(twice));

        await pickDay(tester, 2);
        await pickStart(tester);

        expect(find.textContaining('Ende: 10:30 Uhr'), findsOneWidget);
        expect(find.byKey(const Key('end-time')), findsOneWidget);
        expect(state.asked.last.weekdays, [2]);
        expect(state.asked.last.start, '09:00');
        expect(state.asked.last.end, isNull);
        expect(find.byKey(const Key('employee')), findsOneWidget);
        expect(
          tester
              .widget<FilledButton>(find.byKey(const Key('plan-series')))
              .onPressed,
          isNull,
          reason: 'nothing is picked automatically',
        );
      });

      testWidgets('limits the weekdays to the visits that miss', (
        tester,
      ) async {
        await pump(tester, width, _open(twice));

        await pickDay(tester, 1);
        await pickDay(tester, 3);
        await pickDay(tester, 5);

        expect(
          find.text('Es fehlen nur noch 2 Besuche je Woche.'),
          findsOneWidget,
        );
        expect(
          tester
              .widget<StatusChip>(find.byKey(const Key('weekday-5')))
              .selected,
          isFalse,
        );
      });

      testWidgets('one missing visit replaces the weekday', (tester) async {
        await pump(tester, width, _open(twice, planned: 1));

        await pickDay(tester, 1);
        await pickDay(tester, 3);

        expect(
          tester
              .widget<StatusChip>(find.byKey(const Key('weekday-1')))
              .selected,
          isFalse,
        );
        expect(
          tester
              .widget<StatusChip>(find.byKey(const Key('weekday-3')))
              .selected,
          isTrue,
        );
      });

      testWidgets('plans one series per weekday with the chosen carer', (
        tester,
      ) async {
        final state = await pump(tester, width, _open(twice));

        await pickDay(tester, 1);
        await pickDay(tester, 4);
        await pickStart(tester);
        await searchAndSelect(
          tester,
          find.descendant(
            of: find.byKey(const Key('employee')),
            matching: find.byType(TextField),
          ),
          'Anna Bauer',
        );
        await tester.tap(find.byKey(const Key('plan-series')));
        await tester.pumpAndSettle();

        final choice = state.planned.single;
        expect(choice.weekdays, [1, 4]);
        expect(choice.start, '09:00');
        expect(choice.employeeId, 'e1');
        expect(choice.validFrom, DateTime(2099, 12, 7));
      });

      testWidgets('shows the conflicts and keeps the choice', (tester) async {
        final state = await pump(
          tester,
          width,
          _open(twice),
          failure: const ApiError(
            'Die Serien konnten nicht angelegt werden.',
            status: 409,
            details: {
              'conflicts': ['Montag: Anna Bauer hat schon einen Einsatz.'],
            },
          ),
        );

        await pickDay(tester, 1);
        await pickStart(tester);
        await searchAndSelect(
          tester,
          find.descendant(
            of: find.byKey(const Key('employee')),
            matching: find.byType(TextField),
          ),
          'Anna Bauer',
        );
        await tester.tap(find.byKey(const Key('plan-series')));
        await tester.pumpAndSettle();

        expect(
          find.text('Montag: Anna Bauer hat schon einen Einsatz.'),
          findsOneWidget,
        );
        expect(state.planned, hasLength(1));
        expect(
          tester
              .widget<StatusChip>(find.byKey(const Key('weekday-1')))
              .selected,
          isTrue,
        );
        expect(
          tester
              .widget<FilledButton>(find.byKey(const Key('plan-series')))
              .onPressed,
          isNotNull,
        );
      });

      testWidgets('returns to the list after planning', (tester) async {
        await pump(tester, width, _open(twice), inRouter: true);

        await pickDay(tester, 1);
        await pickStart(tester);
        await searchAndSelect(
          tester,
          find.descendant(
            of: find.byKey(const Key('employee')),
            matching: find.byType(TextField),
          ),
          'Bernd Cremer',
        );
        await tester.tap(find.byKey(const Key('plan-series')));
        await tester.pumpAndSettle();

        expect(find.text('Liste'), findsOneWidget);
      });
    });
  }

  testWidgets('a demand without duration asks for the end', (tester) async {
    final state = await pump(
      tester,
      1280,
      _open(const CareDemand(visits: 1, intervalWeeks: 1)),
    );

    await pickDay(tester, 1);
    await pickStart(tester);

    expect(find.text('Ende wählen'), findsOneWidget);
    expect(state.asked, isEmpty, reason: 'the end is still missing');
  });

  testWidgets('a 14-day demand offers one weekday and a start week', (
    tester,
  ) async {
    final state = await pump(
      tester,
      1280,
      _open(const CareDemand(visits: 1, intervalWeeks: 2, minutes: 60)),
    );

    expect(find.byKey(const Key('anchor-week')), findsOneWidget);
    await pickDay(tester, 2);
    await pickDay(tester, 3);
    await pickStart(tester);

    expect(state.asked.last.weekdays, [3]);
    expect(state.asked.last.anchorWeek, isNotNull);
  });

  // Story: betreuungsbedarf: Wunschtage sind vorausgewählt
  testWidgets('preselects the wish days and plans only on confirmation', (
    tester,
  ) async {
    final state = await pump(
      tester,
      1280,
      _open(
        const CareDemand(
          visits: 2,
          intervalWeeks: 1,
          minutes: 90,
          weekdays: [1, 4],
        ),
      ),
    );

    bool selected(int day) =>
        tester.widget<StatusChip>(find.byKey(Key('weekday-$day'))).selected;
    expect(
      [for (var d = 1; d <= 7; d++) selected(d)],
      [true, false, false, true, false, false, false],
    );
    await pickStart(tester);
    expect(state.asked.last.weekdays, [1, 4]);
    expect(state.planned, isEmpty);

    await pickDay(tester, 4);
    await pickDay(tester, 5);
    expect(state.asked.last.weekdays, [1, 5]);
  });

  // Story: betreuungsbedarf: Täglichen Bedarf einplanen
  testWidgets('a daily demand asks for no weekdays and plans one series', (
    tester,
  ) async {
    final state = await pump(
      tester,
      1280,
      _open(
        const CareDemand(
          pattern: 'daily',
          dailyKind: 'workdays',
          skipHolidays: true,
          minutes: 30,
        ),
      ),
    );

    expect(find.byKey(const Key('weekday-1')), findsNothing);
    await pickStart(tester);
    expect(state.asked.last.weekdays, isEmpty);
    await searchAndSelect(
      tester,
      find.descendant(
        of: find.byKey(const Key('employee')),
        matching: find.byType(TextField),
      ),
      'Anna Bauer',
    );
    await tester.ensureVisible(find.byKey(const Key('plan-series')));
    await tester.tap(find.byKey(const Key('plan-series')));
    await tester.pumpAndSettle();

    expect(state.planned.single.weekdays, isEmpty);
    expect(state.planned.single.employeeId, 'e1');
  });

  testWidgets('a monthly demand asks for no weekdays either', (tester) async {
    await pump(
      tester,
      320,
      _open(
        const CareDemand(
          pattern: 'monthly',
          monthOrdinal: 1,
          weekday: 1,
          minutes: 120,
        ),
      ),
    );

    expect(find.byKey(const Key('weekday-1')), findsNothing);
    expect(find.byKey(const Key('anchor-week')), findsNothing);
  });

  testWidgets('every third week offers one weekday and a start week', (
    tester,
  ) async {
    final state = await pump(
      tester,
      1280,
      _open(const CareDemand(visits: 1, intervalWeeks: 3, minutes: 60)),
    );

    expect(find.byKey(const Key('anchor-week')), findsOneWidget);
    await pickDay(tester, 2);
    await pickStart(tester);

    expect(state.asked.last.weekdays, [2]);
    expect(state.asked.last.anchorWeek, isNotNull);
  });

  testWidgets('says so when the client has nothing left to plan', (
    tester,
  ) async {
    await pump(tester, 1280, null);

    expect(
      find.text('Für diesen Kunden ist nichts mehr einzuplanen.'),
      findsOneWidget,
    );
    expect(find.byKey(const Key('plan-series')), findsNothing);
  });
}
