import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/client_absence_model.dart';
import 'package:nahbar/screens/client_absences.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/theme.dart';

import 'support/fake_api.dart';
import 'support/notices_backend.dart';

const _sizes = [Size(320, 900), Size(1280, 900)];

Map<String, dynamic> _absence(String id, String start, String end) => {
  'id': id,
  'clientId': 'c1',
  'startDate': start,
  'endDate': end,
  'reason': 'krankenhaus',
};

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  final today = DateTime.now();

  group('absenceProblem', () {
    final now = DateTime(2026, 12, 5, 12);

    test('accepts a span that starts today or in the past', () {
      expect(
        absenceProblem(DateTime(2026, 12, 5), DateTime(2026, 12, 5), now: now),
        isNull,
      );
      expect(
        absenceProblem(DateTime(2026, 12, 1), DateTime(2026, 12, 8), now: now),
        isNull,
      );
    });

    test('refuses an end before the start', () {
      expect(
        absenceProblem(DateTime(2026, 12, 8), DateTime(2026, 12, 6), now: now),
        contains('vor dem Beginn'),
      );
    });

    test('refuses an end before today', () {
      expect(
        absenceProblem(DateTime(2026, 12, 1), DateTime(2026, 12, 4), now: now),
        contains('Vergangenheit'),
      );
    });
  });

  group('absenceOutcome', () {
    ClientAbsenceResult result(int suspended, int undecided) =>
        ClientAbsenceResult(
          absence: ClientAbsence(
            id: 'a',
            start: today,
            end: today,
            reason: 'urlaub',
          ),
          suspended: suspended,
          undecided: [for (var i = 0; i < undecided; i++) today],
        );

    test('counts the suspended visits', () {
      expect(absenceOutcome(result(0, 0)), contains('keine Einsätze'));
      expect(absenceOutcome(result(1, 0)), contains('1 Einsatz ausgesetzt'));
      expect(absenceOutcome(result(4, 0)), contains('4 Einsätze ausgesetzt'));
    });

    test('names the visits of today that are still to decide', () {
      expect(absenceOutcome(result(2, 1)), contains('1 Einsatz von heute'));
      expect(absenceOutcome(result(2, 3)), contains('3 Einsätze von heute'));
    });
  });

  test('the API answer maps to the absence and the counts', () {
    final result = clientAbsenceResultFromJson({
      'absence': _absence('a1', '2026-12-03', '2026-12-10'),
      'suspendedCount': 3,
      'undecidedVisits': [
        {'id': 'v1', 'plannedStart': '2026-12-03T08:00:00Z'},
      ],
    });

    expect(result.absence.reasonLabel, 'Krankenhaus');
    expect(result.absence.start, DateTime(2026, 12, 3));
    expect(result.absence.end, DateTime(2026, 12, 10));
    expect(result.suspended, 3);
    expect(result.undecided, hasLength(1));
  });

  for (final size in _sizes) {
    final width = size.width.toInt();

    group('at $width px', () {
      Future<void> openClientPage(WidgetTester tester, String role) async {
        appState = (await tester.runAsync(
          NoticesBackend(
            role: role,
            absences: [_absence('a1', '2026-12-03', '2026-12-10')],
          ).signIn,
        ))!;
        tester.view.physicalSize = Size(size.width, 2400);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: const Scaffold(body: ClientDetailPage(clientId: 'c1')),
          ),
        );
        await tester.pumpAndSettle();
      }

      testWidgets('the client page offers absences to those who plan', (
        tester,
      ) async {
        await openClientPage(tester, 'office');

        expect(find.text('Abwesenheiten'), findsOneWidget);
        expect(find.text('Krankenhaus'), findsOneWidget);
      });

      testWidgets('the client page keeps them from field staff', (
        tester,
      ) async {
        await openClientPage(tester, 'field');

        expect(find.text('Abwesenheiten'), findsNothing);
      });

      Future<NoticesBackend> open(
        WidgetTester tester, {
        List<Map<String, dynamic>> absences = const [],
        Map<String, dynamic> Function(Map body)? capture,
      }) async {
        final backend = NoticesBackend(
          role: 'office',
          absences: absences,
          capture: capture,
        );
        appState = (await tester.runAsync(backend.signIn))!;
        tester.view.physicalSize = size;
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: SingleChildScrollView(
                child: ClientAbsencesCard(client: appState.clients.single),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();
        return backend;
      }

      testWidgets('lists the captured absences with their reason', (
        tester,
      ) async {
        await open(
          tester,
          absences: [_absence('a1', '2026-12-03', '2026-12-10')],
        );

        expect(find.text('Abwesenheiten'), findsOneWidget);
        expect(find.text('Krankenhaus'), findsOneWidget);
        expect(find.textContaining('03.12.2026'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('says so when there is none', (tester) async {
        await open(tester);

        expect(find.text('Keine Abwesenheiten erfasst.'), findsOneWidget);
      });

      testWidgets('captures an absence and tells what it suspended', (
        tester,
      ) async {
        final backend = await open(
          tester,
          capture: (body) => {
            'absence': _absence(
              'a2',
              body['startDate'] as String,
              body['endDate'] as String,
            ),
            'suspendedCount': 2,
            'undecidedVisits': [
              {'id': 'v1', 'plannedStart': '${apiDate(today)}T08:00:00Z'},
            ],
          },
        );

        await tester.tap(find.widgetWithText(TextButton, 'Erfassen'));
        await tester.pumpAndSettle();
        expect(find.text('Abwesenheit erfassen'), findsOneWidget);
        await tester.tap(find.widgetWithText(FilledButton, 'Erfassen'));
        await tester.pumpAndSettle();

        expect(backend.sent['POST /clients/c1/absences'], {
          'startDate': apiDate(today),
          'endDate': apiDate(today),
          'reason': 'krankenhaus',
        });
        expect(find.textContaining('2 Einsätze ausgesetzt'), findsOneWidget);
        expect(find.textContaining('1 Einsatz von heute'), findsOneWidget);
        expect(find.text('Krankenhaus'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('an overlap is refused in the dialog with the API text', (
        tester,
      ) async {
        await open(
          tester,
          capture: (_) => throw const FakeHttpError(409, {
            'error': 'overlap',
            'message': 'Für diesen Kunden besteht bereits eine Abwesenheit vom 03.12.2026 bis 10.12.2026, die sich überschneidet.',
            'reason': 'overlap',
          }),
        );

        await tester.tap(find.widgetWithText(TextButton, 'Erfassen'));
        await tester.pumpAndSettle();
        await tester.tap(find.widgetWithText(FilledButton, 'Erfassen'));
        await tester.pumpAndSettle();

        expect(find.textContaining('überschneidet'), findsOneWidget);
        expect(find.text('Abwesenheit erfassen'), findsOneWidget);
        expect(find.text('Keine Abwesenheiten erfasst.'), findsOneWidget);
      });
    });
  }
}
