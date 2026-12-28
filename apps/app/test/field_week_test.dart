import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/demo_data.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/theme.dart';

import 'schedule_publish_test.dart' show makeState;
import 'support/me.dart';

Visit _visit(
  String id,
  String client,
  DateTime day, {
  int hour = 9,
  int hours = 1,
  String publishState = 'published',
  String status = 'planned',
  DateTime? publishedAt,
}) => Visit(
  id: id,
  clientName: client,
  address: 'Weg 1',
  serviceName: 'Einzelbetreuung',
  employeeName: 'Sabine Vogt',
  start: DateTime(day.year, day.month, day.day, hour),
  end: DateTime(day.year, day.month, day.day, hour + hours),
  publishState: publishState,
  status: status,
  publishedAt: publishedAt,
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<void> openWeekTab(WidgetTester tester, Size size) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = createRouter('/field');
    addTearDown(router.dispose);
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.tap(find.text('Woche'));
    await tester.pumpAndSettle();
  }

  final monday = AppState.currentMonday();
  DateTime day(int offset) => monday.add(Duration(days: offset));

  group('Woche tab', () {
    tearDown(() => appState.openDemo());

    // Story: feldapp: Geänderter Einsatz
    testWidgets('groups the visits of the current week by day', (tester) async {
      appState.openDemo();
      appState.visits
        ..clear()
        ..addAll([
          _visit('mon-1', 'Anna Montag', day(0), hours: 2),
          _visit('mon-2', 'Bernd Montag', day(0), hour: 13, hours: 1),
          _visit('wed', 'Clara Mittwoch', day(2), hour: 10, hours: 2),
          _visit('next', 'Dora Nächste', day(7)),
          _visit('draft', 'Emil Entwurf', day(1), publishState: 'draft'),
          _visit('moved', 'Frieda Geändert', day(4), publishState: 'changed'),
        ]);

      await openWeekTab(tester, const Size(320, 900));

      expect(find.text('Diese Woche'), findsOneWidget);
      expect(find.textContaining('4 Einsätze · 6,0 h'), findsOneWidget);
      expect(find.text('Montag'), findsOneWidget);
      expect(find.text('Mittwoch'), findsOneWidget);
      expect(find.text('Freitag'), findsOneWidget);
      expect(find.text('Dienstag'), findsNothing);
      expect(find.textContaining('2 Einsätze · 3,0 h'), findsOneWidget);
      expect(find.text('Anna Montag'), findsOneWidget);
      expect(find.text('Clara Mittwoch'), findsOneWidget);
      expect(find.text('Dora Nächste'), findsNothing);
      expect(find.text('Emil Entwurf'), findsNothing);
      expect(find.text('Frieda Geändert'), findsOneWidget);
      expect(find.text('Geändert'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    for (final size in const [Size(320, 900), Size(1280, 900)]) {
      // Story: feldapp: Woche öffnen
      testWidgets('lists the visits of this week per day with time, client '
          'and service at ${size.width} px', (tester) async {
        appState.openDemo();
        appState.visits
          ..clear()
          ..addAll([
            _visit('mon', 'Anna Montag', day(0), hours: 2),
            _visit('next', 'Dora Nächste', day(7)),
            _visit('draft', 'Emil Entwurf', day(1), publishState: 'draft'),
          ]);

        await openWeekTab(tester, size);

        expect(find.text('Diese Woche'), findsOneWidget);
        expect(find.text('Montag'), findsOneWidget);
        expect(find.text('Anna Montag'), findsOneWidget);
        expect(find.textContaining('09:00'), findsWidgets);
        expect(find.textContaining('11:00'), findsWidgets);
        expect(find.textContaining('Einzelbetreuung'), findsOneWidget);
        expect(find.text('Dora Nächste'), findsNothing);
        expect(find.text('Emil Entwurf'), findsNothing);
        expect(tester.takeException(), isNull);
      });

      testWidgets('says the plan is not published yet at ${size.width} px', (
        tester,
      ) async {
        appState.openDemo();
        appState.visits
          ..clear()
          ..add(_visit('draft', 'Emil Entwurf', day(1), publishState: 'draft'));

        await openWeekTab(tester, size);

        expect(find.text('Plan noch nicht veröffentlicht'), findsOneWidget);
        expect(find.textContaining('Verbindlicher Plan'), findsNothing);
        expect(tester.takeException(), isNull);
      });

      testWidgets('marks the next week as binding with its publication at '
          '${size.width} px', (tester) async {
        appState.openDemo();
        // Published on the Thursday before at 14:20.
        final published = DateTime(
          monday.year,
          monday.month,
          monday.day + 3,
          14,
          20,
        );
        appState.visits
          ..clear()
          ..add(
            _visit(
              'tue',
              'Frieda Meier',
              day(8),
              hour: 9,
              hours: 1,
              publishedAt: published,
            ),
          );

        await openWeekTab(tester, size);
        expect(find.text('Plan noch nicht veröffentlicht'), findsOneWidget);

        await tester.tap(find.byTooltip('Nächste Woche'));
        await tester.pumpAndSettle();

        expect(find.text('Nächste Woche'), findsOneWidget);
        expect(
          find.text(
            'Verbindlicher Plan, veröffentlicht am Donnerstag, 14:20 Uhr',
          ),
          findsOneWidget,
        );
        expect(find.text('Dienstag'), findsOneWidget);
        expect(find.text('09:00 – 10:00'), findsOneWidget);
        expect(find.text('60 Min.'), findsOneWidget);
        expect(find.text('Frieda Meier'), findsOneWidget);
        expect(find.text('Weg 1'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    }

    for (final size in const [Size(320, 900), Size(1280, 900)]) {
      testWidgets('steps weeks with the shared stepper and returns with '
          '"Heute" at ${size.width} px', (tester) async {
        appState.openDemo();
        appState.visits.clear();

        await openWeekTab(tester, size);
        expect(find.text('Diese Woche'), findsOneWidget);

        await tester.tap(find.byKey(const Key('week-next')));
        await tester.pumpAndSettle();
        expect(find.text('Nächste Woche'), findsOneWidget);

        await tester.tap(find.byKey(const Key('week-today')));
        await tester.pumpAndSettle();
        expect(find.text('Diese Woche'), findsOneWidget);

        await tester.tap(find.byKey(const Key('week-prev')));
        await tester.pumpAndSettle();
        expect(find.text('Letzte Woche'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('demo mode shows the demo visits instead of static text', (
      tester,
    ) async {
      appState.openDemo();
      appState.visits
        ..clear()
        ..addAll(demoVisits());

      await openWeekTab(tester, const Size(320, 900));

      expect(find.text('Diese Woche'), findsOneWidget);
      expect(find.text('28 Einsätze'), findsNothing);
      expect(find.text(appState.visits.first.clientName), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  });

  test('loadWeekVisits replaces the visits of that week only', () async {
    final requests = <Map<String, dynamic>>[];
    final state = makeState((request) {
      switch (request.path) {
        case '/auth/login':
          return {'token': 'test-token'};
        case '/me':
          return {
            'id': 'user',
            'name': 'Sabine Vogt',
            'email': 'feld@matthias.de',
            ...meAccess('field'),
            'tenantId': 'tenant',
            'tenantName': 'Testbetrieb',
            'team': '',
          };
        case '/visits':
          if (request.queryParameters.isEmpty) return {'items': []};
          requests.add(request.queryParameters);
          return {
            'items': [
              {
                'id': 'fresh',
                'clientName': 'Anna Frisch',
                'serviceName': 'Einzelbetreuung',
                'employeeName': 'Sabine Vogt',
                'plannedStart': '2026-12-01T09:00:00Z',
                'plannedEnd': '2026-12-01T10:00:00Z',
                'status': 'planned',
                'publishState': 'changed',
                'publishedAt': '2026-11-26T13:20:00Z',
              },
            ],
          };
        default:
          return {'items': []};
      }
    });
    addTearDown(state.dispose);
    expect(await state.connect('feld@matthias.de', 'demo1234'), isTrue);
    state.visits.addAll([
      _visit('stale', 'Weg Vertreten', DateTime(2026, 12, 2)),
      _visit('other-week', 'Andere Woche', DateTime(2026, 12, 9)),
    ]);

    await state.loadWeekVisits(DateTime(2026, 11, 30));

    expect(requests.single, {'from': '2026-11-30', 'to': '2026-12-06'});
    expect(state.visits.map((v) => v.id), ['fresh', 'other-week']);
    expect(state.visits.first.publishState, 'changed');
    expect(
      state.visits.first.publishedAt,
      DateTime.utc(2026, 11, 26, 13, 20).toLocal(),
    );
  });
}
