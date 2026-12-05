import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/demo_data.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/field.dart';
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
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<void> openWeekTab(WidgetTester tester, Size size) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(theme: buildNahbarTheme(), home: const FieldShell()),
    );
    await tester.tap(find.text('Woche'));
    await tester.pumpAndSettle();
  }

  final monday = AppState.currentMonday();
  DateTime day(int offset) => monday.add(Duration(days: offset));

  group('Woche tab', () {
    tearDown(() => appState.openDemo());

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

    testWidgets('says so when nothing is published for the week', (
      tester,
    ) async {
      appState.openDemo();
      appState.visits.clear();

      await openWeekTab(tester, const Size(320, 900));

      expect(find.textContaining('keine Einsätze'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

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
  });
}
