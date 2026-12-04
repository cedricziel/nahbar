import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

import 'schedule_publish_test.dart' show makeState;

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  group('live mode', () {
    late AppState original;
    setUp(() => original = appState);
    tearDown(() => appState = original);

    Map<String, dynamic> employee(String id, String first, {String? exit}) => {
      'id': id,
      'firstName': first,
      'lastName': 'Vogt',
      'employmentType': 'part_time',
      'weeklyHours': 20,
      'active': true,
      'exitDate': exit,
    };

    Future<AppState> signIn(
      WidgetTester tester,
      Map<String, dynamic>? Function(RequestOptions) respond,
    ) async {
      final state = makeState(
        (request) =>
            respond(request) ??
            switch (request.path) {
              '/auth/login' => {'token': 'test-token'},
              '/me' => {
                'id': 'user',
                'name': 'Büro',
                'email': 'buero@example.de',
                'role': 'office',
                'tenantId': 'tenant',
                'tenantName': 'Testbetrieb',
                'team': '',
              },
              '/employees' => {
                'items': [employee('e1', 'Sabine'), employee('e2', 'Julia')],
              },
              _ => {'items': []},
            },
      );
      addTearDown(state.dispose);
      expect(
        await tester.runAsync(() => state.connect('buero@example.de', 'x')),
        isTrue,
      );
      return appState = state;
    }

    testWidgets('the week view lists visits that need a substitute', (
      tester,
    ) async {
      final state = await signIn(
        tester,
        (request) => request.path == '/schedule'
            ? {
                'weekStart': '2026-12-14',
                'employees': [],
                'assignments': [
                  {
                    'id': 'a1',
                    'clientName': 'Anna Müller',
                    'employeeId': 'e1',
                    'weekday': 3,
                    'startTime': '09:00',
                    'endTime': '10:00',
                    'serviceName': 'Einzelbetreuung',
                    'visitId': 'v1',
                    'publishState': 'published',
                    'needsSubstitute': true,
                  },
                ],
              }
            : null,
      );
      await tester.runAsync(() => state.loadSchedule(DateTime(2026, 12, 14)));
      tester.view.physicalSize = const Size(320, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: AnimatedBuilder(
              animation: appState,
              builder: (_, _) => const SchedulePage(),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(
        find.text('Vertretung nötig: 1 Einsatz nach einem Austritt'),
        findsOneWidget,
      );
      expect(
        find.textContaining('Mi 09:00 · Anna Müller · bisher Sabine Vogt'),
        findsOneWidget,
      );
      expect(tester.takeException(), isNull);
      await tester.tap(find.widgetWithText(TextButton, 'Vertretung zuweisen'));
      await tester.pumpAndSettle();
      expect(find.text('Bisher: Sabine Vogt'), findsOneWidget);
    });
  });
}
