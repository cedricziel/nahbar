import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/work_day_card.dart';
import 'package:nahbar/theme.dart';

import 'support/fake_api.dart';
import 'support/me.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  Map<String, dynamic> workDay(String startOrt, {String? endedAt}) => {
    'id': 'wd-1',
    'employeeId': 'emp-1',
    'startedAt': DateTime(2026, 12, 7, 7, 45).toUtc().toIso8601String(),
    'endedAt': endedAt,
    'startOrt': startOrt,
    'backfilled': false,
  };

  FakeApi carerApi() => FakeApi((request) {
    switch (request.uri.path) {
      case '/api/v1/work-days/start':
        return workDay((request.data as Map)['startOrt'] as String);
      case '/api/v1/work-days/wd-1/end':
        return workDay(
          'home',
          endedAt: DateTime(2026, 12, 7, 16).toUtc().toIso8601String(),
        );
    }
    return {'items': []};
  });

  AppState signedIn(FakeApi api) => api.state()
    ..currentUser = ApiUser.fromJson({
      'id': 'me',
      'name': 'Petra',
      'email': 'petra@example.invalid',
      ...meAccess('field'),
      'tenantId': 't',
      'tenantName': 'Test',
      'team': 'Team A',
      'employeeId': 'emp-1',
    });

  for (final width in [320.0, 1280.0]) {
    testWidgets('one tap starts and ends the work day at $width px', (
      tester,
    ) async {
      tester.view.physicalSize = Size(width, 800);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final api = carerApi();
      appState = signedIn(api);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: const Scaffold(body: WorkDayCard()),
        ),
      );

      expect(find.text('Von zu Hause starten'), findsOneWidget);
      expect(find.text('Vom Büro starten'), findsOneWidget);
      await tester.tap(find.text('Von zu Hause starten'));
      await tester.pumpAndSettle();

      expect(api.calls, ['POST /api/v1/work-days/start']);
      expect(
        find.text('Arbeitszeit läuft seit 07:45 Uhr (Zuhause)'),
        findsOneWidget,
      );
      expect(find.text('Von zu Hause starten'), findsNothing);

      await tester.tap(find.text('Arbeitstag beenden'));
      await tester.pumpAndSettle();

      expect(api.calls.last, 'POST /api/v1/work-days/wd-1/end');
      expect(find.text('Arbeitstag beendet um 16:00 Uhr'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  }
}
