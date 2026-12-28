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

const _version = {
  'seq': 101,
  'txId': '1',
  'at': '2027-01-11T16:30:00Z',
  'op': 'update',
  'entity': 'visit',
  'entityId': 'v1',
  'version': 1,
  'changedFields': ['team_hint', 'team_hint_by', 'team_hint_at'],
  'actorUserId': 'u1',
  'actorName': 'Nicole Neumann',
  'apiKeyId': null,
  'channel': 'app',
  'requestId': 'req',
};

/// An office login that records the hint it saves and answers the history of
/// the visit with that change.
class _Backend {
  final saved = <Object?>[];

  AppState state() {
    final dio = Dio();
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          final data = switch ('${request.method} ${request.path}') {
            'POST /auth/login' => {'token': 'token'},
            'GET /me' => {
              'id': 'u1',
              'name': 'Nicole Neumann',
              'email': 'nicole@example.org',
              ...meAccess('office'),
              'tenantId': 'tenant',
              'tenantName': 'Testbetrieb',
              'team': 'Nord',
            },
            'PUT /visits/v1/hint' => () {
              saved.add(request.data);
              return <String, dynamic>{};
            }(),
            'GET /visits/v1' => {
              'id': 'v1',
              'clientName': 'Frau Meier',
              'plannedStart': '2027-01-12T09:00:00',
              'plannedEnd': '2027-01-12T10:00:00',
              'status': 'planned',
            },
            'GET /history/visit/v1' => {
              'entity': 'visit',
              'entityId': 'v1',
              'since': '2027-01-01T08:00:00Z',
              'complete': true,
              'versions': [_version],
            },
            'GET /history/visit/v1/1' => {
              ..._version,
              'state': {'team_hint': 'Arztfahrt'},
              'previousState': {'team_hint': ''},
            },
            _ => {'items': []},
          };
          handler.resolve(Response(requestOptions: request, data: data));
        },
      ),
    );
    return AppState(
      api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
    );
  }
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  for (final width in [320.0, 1280.0]) {
    // Story: einsatz-besonderheit: Besonderheit im Dienstplan bearbeiten
    testWidgets('a Besonderheit edited in the schedule shows in the history of '
        'the visit with its author at ${width.toInt()} px', (tester) async {
      tester.view.physicalSize = Size(width, 1200);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final backend = _Backend();
      appState = backend.state();
      addTearDown(appState.dispose);
      await tester.runAsync(() => appState.connect('nicole@example.org', 'pw'));
      final slot = assignmentFromJson({
        'clientName': 'Frau Meier',
        'visitId': 'v1',
        'weekday': 1,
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
      await tester.pumpAndSettle();

      await tester.tap(find.text('Besonderheit bearbeiten'));
      await tester.pumpAndSettle();
      await tester.enterText(
        find.widgetWithText(TextField, 'Besonderheit vom Büro'),
        'Arztfahrt',
      );
      await tester.tap(find.text('Speichern'));
      for (var i = 0; i < 10; i++) {
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 20)),
        );
        await tester.pump();
      }
      await tester.pumpAndSettle();
      expect(backend.saved, [
        {'hint': 'Arztfahrt'},
      ]);

      await tester.tap(find.text('Aktionen'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Besonderheit bearbeiten'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Verlauf'));
      await tester.pumpAndSettle();

      expect(find.textContaining('Nicole Neumann'), findsOneWidget);
      expect(find.textContaining('Besonderheit vom Büro'), findsWidgets);
      await tester.tap(find.textContaining('Version 1'));
      await tester.pumpAndSettle();
      expect(find.text('Arztfahrt'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  }
}
