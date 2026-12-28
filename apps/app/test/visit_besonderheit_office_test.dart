import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

/// An office login whose API knows visit `v1` with both Besonderheiten, or
/// refuses it for a team lead of another team.
AppState _live({required bool allowed}) {
  final dio = Dio();
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        final data = switch ('${request.method} ${request.path}') {
          'POST /auth/login' => {'token': 'token'},
          'GET /me' => {
            'id': 'user',
            'name': 'Nicole Neumann',
            'email': 'nicole@example.org',
            ...meAccess('office'),
            'tenantId': 'tenant',
            'tenantName': 'Testbetrieb',
            'team': 'Nord',
          },
          'GET /visits/v1' when allowed => {
            'id': 'v1',
            'clientName': 'Frau Meier',
            'employeeName': 'Petra Beispiel',
            'plannedStart': '2027-01-12T09:00:00',
            'plannedEnd': '2027-01-12T10:00:00',
            'status': 'completed',
            'notes': 'Arzttermin verschoben, nur Apotheke',
            'notesBy': 'Petra Beispiel',
            'notesAt': '2027-01-12T10:05:00',
            'teamHint': 'Arztfahrt',
            'teamHintBy': 'Nicole Neumann',
            'teamHintAt': '2027-01-11T16:30:00',
          },
          _ => {'items': []},
        };
        if (!allowed && request.path == '/visits/v1') {
          return handler.reject(
            DioException(
              requestOptions: request,
              response: Response(
                requestOptions: request,
                statusCode: 403,
                data: {'error': 'not allowed'},
              ),
              type: DioExceptionType.badResponse,
            ),
          );
        }
        handler.resolve(Response(requestOptions: request, data: data));
      },
    ),
  );
  return AppState(
    api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
  );
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  Future<void> openSlot(
    WidgetTester tester, {
    required double width,
    bool allowed = true,
  }) async {
    tester.view.physicalSize = Size(width, 1200);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    appState = _live(allowed: allowed);
    addTearDown(appState.dispose);
    await tester.runAsync(() => appState.connect('nicole@example.org', 'pw'));
    final slot = assignmentFromJson({
      'clientName': 'Frau Meier',
      'visitId': 'v1',
      'weekday': 1,
      'teamHint': 'Arztfahrt',
      'publishState': 'published',
    });
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: Builder(
            builder: (context) => TextButton(
              onPressed: () =>
                  showSlotActions(context, slot, DateTime(2027, 1, 11)),
              child: const Text('Aktionen'),
            ),
          ),
        ),
      ),
    );
    await tester.tap(find.text('Aktionen'));
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 100)),
    );
    await tester.pumpAndSettle();
  }

  for (final width in [320.0, 1280.0]) {
    // Story: einsatz-besonderheit: Nicole sieht beide Besonderheiten
    testWidgets('the visit detail of the office shows both Besonderheiten with '
        'author and time at ${width.toInt()} px', (tester) async {
      await openSlot(tester, width: width);

      expect(find.text('Besonderheit vom Büro'), findsOne);
      expect(find.text('Arztfahrt'), findsOne);
      expect(find.text('Nicole, 11.01.2027, 16:30'), findsOne);
      expect(find.text('Besonderheit von Petra'), findsOne);
      expect(find.text('Arzttermin verschoben, nur Apotheke'), findsOne);
      expect(find.text('Petra, 12.01.2027, 10:05'), findsOne);
      expect(
        find.widgetWithText(TextField, 'Besonderheit von Petra'),
        findsNothing,
        reason: 'the carer\'s text is read-only',
      );
      expect(find.text('Besonderheit bearbeiten'), findsOne);
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('a visit the API refuses shows the office text from the plan '
      'and no text of the carer', (tester) async {
    await openSlot(tester, width: 320, allowed: false);

    expect(find.text('Besonderheit vom Büro'), findsOne);
    expect(find.text('Arztfahrt'), findsOne);
    expect(find.textContaining('Besonderheit von'), findsNothing);
  });
}
