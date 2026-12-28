import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/work_day_card.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/fake_api.dart';
import 'support/me.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    original = appState;
  });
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

    // Story: arbeitszeit: Start in der App nachtragen
    testWidgets('Petra adds the start she forgot at $width px', (tester) async {
      tester.view.physicalSize = Size(width, 800);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      Map<String, dynamic>? sent;
      final api = FakeApi((request) {
        if (request.uri.path != '/api/v1/work-days/start') {
          return {'items': []};
        }
        sent = Map<String, dynamic>.from(request.data as Map);
        return {
          ...workDay(sent!['startOrt'] as String),
          'startedAt': sent!['startedAt'],
          'backfilled': true,
        };
      });
      appState = signedIn(api);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: const Scaffold(body: WorkDayCard()),
        ),
      );

      await tester.tap(find.text('Start nachtragen'));
      await tester.pumpAndSettle();
      final save = find.widgetWithText(FilledButton, 'Speichern');
      expect(tester.widget<FilledButton>(save).onPressed, isNull);

      tester.widget<TimeField>(find.byType(TimeField)).onChanged!(
        const TimeOfDay(hour: 0, minute: 0),
      );
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('start-place')));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Zuhause').last);
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      await tester.tap(save);
      await tester.pumpAndSettle();

      final now = DateTime.now();
      expect(sent!['startOrt'], 'home');
      expect(
        DateTime.parse(sent!['startedAt'] as String).toLocal(),
        DateTime(now.year, now.month, now.day),
      );
      expect(
        find.text('Arbeitszeit läuft seit 00:00 Uhr (Zuhause)'),
        findsOneWidget,
      );
      expect(find.text('nachgetragen'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('a start in the future cannot be added', (tester) async {
    final now = DateTime.now();
    // The last minute of the day has no later time of the same day.
    if (now.hour == 23 && now.minute == 59) return;
    appState = signedIn(carerApi());
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: const Scaffold(body: WorkDayCard()),
      ),
    );
    await tester.tap(find.text('Start nachtragen'));
    await tester.pumpAndSettle();
    tester.widget<TimeField>(find.byType(TimeField)).onChanged!(
      const TimeOfDay(hour: 23, minute: 59),
    );
    await tester.pumpAndSettle();

    expect(
      find.text('Der Start darf nicht in der Zukunft liegen.'),
      findsOneWidget,
    );
  });
}
