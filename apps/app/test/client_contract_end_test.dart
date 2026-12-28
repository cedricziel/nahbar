import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/client_dialog.dart';

import 'master_data_test.dart' show pumpHost;
import 'schedule_publish_test.dart' show makeState;
import 'support/me.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  AffectedVisit visit(String id, String employee) => AffectedVisit(
    id: id,
    clientName: 'Anna Müller',
    serviceName: 'Einzelbetreuung',
    start: DateTime(2026, 12, 16, 9),
    end: DateTime(2026, 12, 16, 10),
    employeeName: employee,
  );

  test('the contract end summary names series and removed visits', () {
    String message(int series, int removed) => ContractEnd(
      endDate: DateTime(2026, 12, 14),
      seriesEnded: series,
      removedVisits: [for (var i = 0; i < removed; i++) visit('v$i', '')],
      visitsToReview: const [],
    ).message;

    expect(message(0, 0), 'Es sind keine Einsätze betroffen.');
    expect(
      message(1, 1),
      '1 Serie endet spätestens am 14.12.2026.\n'
      '1 geplanter Einsatz danach entfällt.',
    );
    expect(
      message(2, 3),
      '2 Serien enden spätestens am 14.12.2026.\n'
      '3 geplante Einsätze danach entfallen.',
    );
  });

  group('live mode', () {
    late AppState original;
    setUp(() => original = appState);
    tearDown(() => appState = original);

    final client = {
      'id': 'c1',
      'firstName': 'Anna',
      'lastName': 'Müller',
      'birthDate': '1940-01-01',
      'careLevel': 2,
      'billingMode': 'private',
      'budgetCents': 13100,
      'status': 'active',
    };

    // Story: kundenverwaltung: Betroffene Einsätze vor dem Speichern zeigen
    testWidgets('ending a client confirms the affected planning first', (
      tester,
    ) async {
      final today = apiDate(DateTime.now());
      final puts = <RequestOptions>[];
      final previews = <RequestOptions>[];
      final state = makeState(
        (request) => switch (request.path) {
          '/auth/login' => {'token': 'test-token'},
          '/me' => {
            'id': 'user',
            'name': 'Büro',
            'email': 'buero@example.de',
            ...meAccess('office'),
            'tenantId': 'tenant',
            'tenantName': 'Testbetrieb',
            'team': '',
          },
          '/clients' => {
            'items': [client],
          },
          '/clients/c1/contract-end' => () {
            previews.add(request);
            return {
              'endDate': today,
              'seriesEnded': 2,
              'removedVisits': [
                for (final id in ['v1', 'v2', 'v3'])
                  {
                    'id': id,
                    'plannedStart': '2026-12-16T08:00:00Z',
                    'plannedEnd': '2026-12-16T09:00:00Z',
                  },
              ],
              'visitsToReview': [
                {
                  'id': 'v4',
                  'employeeName': 'Sabine Vogt',
                  'plannedStart': '2026-12-17T08:00:00Z',
                  'plannedEnd': '2026-12-17T09:00:00Z',
                },
              ],
            };
          }(),
          '/clients/c1' when request.method == 'PUT' => () {
            puts.add(request);
            return {...client, 'status': 'ended', 'endDate': today};
          }(),
          _ => {'items': []},
        },
      );
      addTearDown(state.dispose);
      expect(
        await tester.runAsync(() => state.connect('buero@example.de', 'x')),
        isTrue,
      );
      appState = state;

      await pumpHost(
        tester,
        (context) =>
            showClientDialog(context, existing: appState.clients.single),
        size: const Size(320, 800),
      );
      await tester.ensureVisible(find.text('Aktiv'));
      await tester.tap(find.text('Aktiv'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Beendet').last);
      await tester.pumpAndSettle();

      Future<void> save(String button) async {
        await tester.ensureVisible(find.text(button));
        await tester.tap(find.text(button));
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 100)),
        );
        await tester.pumpAndSettle();
      }

      await save('Speichern');
      expect(previews.single.queryParameters['endDate'], today);
      expect(find.text('Vertrag beenden?'), findsOneWidget);
      expect(
        find.textContaining('3 geplante Einsätze danach entfallen.'),
        findsOneWidget,
      );
      expect(find.textContaining('Sabine Vogt'), findsOneWidget);
      expect(tester.takeException(), isNull);

      await save('Zurück');
      expect(find.text('Vertrag beenden?'), findsNothing);
      expect(puts, isEmpty);

      await save('Speichern');
      await save('Vertrag beenden');
      expect(puts.single.data['status'], 'ended');
      expect(find.text('Kunden bearbeiten'), findsNothing);
    });
  });
}
