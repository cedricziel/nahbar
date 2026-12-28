import 'package:material_ui/material_ui.dart';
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

    test('allows an end before today when an absence is changed', () {
      expect(
        absenceProblem(
          DateTime(2026, 12, 1),
          DateTime(2026, 12, 4),
          now: now,
          change: true,
        ),
        isNull,
      );
    });

    test('refuses more than six months', () {
      expect(
        absenceProblem(DateTime(2026, 12, 5), DateTime(2027, 6, 5), now: now),
        isNull,
      );
      expect(
        absenceProblem(DateTime(2026, 12, 5), DateTime(2027, 6, 6), now: now),
        contains('höchstens 6 Monate'),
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

  group('absenceChangeOutcome', () {
    ClientAbsenceResult result({
      int suspended = 0,
      int reinstated = 0,
      int undecided = 0,
    }) => ClientAbsenceResult(
      absence: ClientAbsence(
        id: 'a',
        start: today,
        end: today,
        reason: 'urlaub',
      ),
      suspended: suspended,
      reinstated: reinstated,
      undecided: [for (var i = 0; i < undecided; i++) today],
    );

    test('says what was planned again when an absence is lifted', () {
      expect(
        absenceChangeOutcome(result(reinstated: 2), lifted: true),
        'Abwesenheit aufgehoben. 2 Einsätze wieder geplant.',
      );
      expect(
        absenceChangeOutcome(result(reinstated: 1), lifted: true),
        contains('1 Einsatz wieder geplant'),
      );
    });

    test('names both directions of a change', () {
      expect(
        absenceChangeOutcome(
          result(suspended: 1, reinstated: 3, undecided: 1),
          lifted: false,
        ),
        'Abwesenheit geändert. 1 Einsatz ausgesetzt. '
        '3 Einsätze wieder geplant. 1 Einsatz von heute ist noch zu entscheiden.',
      );
    });

    test('says nothing about visits when none changed', () {
      expect(
        absenceChangeOutcome(result(), lifted: false),
        'Abwesenheit geändert.',
      );
    });
  });

  test('the API answer maps to the absence and the counts', () {
    final result = clientAbsenceResultFromJson({
      'absence': _absence('a1', '2026-12-03', '2026-12-10'),
      'suspendedCount': 3,
      'reinstatedCount': 2,
      'undecidedVisits': [
        {'id': 'v1', 'plannedStart': '2026-12-03T08:00:00Z'},
      ],
    });

    expect(result.absence.reasonLabel, 'Krankenhaus');
    expect(result.absence.start, DateTime(2026, 12, 3));
    expect(result.absence.end, DateTime(2026, 12, 10));
    expect(result.suspended, 3);
    expect(result.reinstated, 2);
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
        Map<String, dynamic> Function(Map? body)? change,
      }) async {
        final backend = NoticesBackend(
          role: 'office',
          absences: absences,
          capture: capture,
          change: change,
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

      Future<void> chooseFromMenu(WidgetTester tester, String entry) async {
        await tester.tap(find.byTooltip('Abwesenheit bearbeiten'));
        await tester.pumpAndSettle();
        await tester.tap(find.text(entry).last);
        await tester.pumpAndSettle();
      }

      final one = [_absence('a1', '2026-12-03', '2026-12-10')];

      testWidgets('changes an absence and tells what it planned again', (
        tester,
      ) async {
        final backend = await open(
          tester,
          absences: one,
          change: (body) => {
            'absence': _absence(
              'a1',
              body!['startDate'] as String,
              body['endDate'] as String,
            ),
            'suspendedCount': 0,
            'reinstatedCount': 2,
            'undecidedVisits': [],
          },
        );

        await chooseFromMenu(tester, 'Ändern');
        expect(find.text('Abwesenheit ändern'), findsOneWidget);
        await tester.tap(find.textContaining('Bis'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('8'));
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();
        await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
        await tester.pumpAndSettle();

        expect(backend.sent['PUT /clients/c1/absences/a1'], {
          'startDate': '2026-12-03',
          'endDate': '2026-12-08',
          'reason': 'krankenhaus',
        });
        expect(
          find.textContaining('2 Einsätze wieder geplant'),
          findsOneWidget,
        );
        expect(find.textContaining('08.12.2026'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('a refused change stays in the dialog with the API text', (
        tester,
      ) async {
        await open(
          tester,
          absences: one,
          change: (_) => throw const FakeHttpError(422, {
            'error': 'validation failed',
            'message': 'Eine Abwesenheit darf höchstens 6 Monate dauern.',
          }),
        );

        await chooseFromMenu(tester, 'Ändern');
        await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
        await tester.pumpAndSettle();

        expect(find.textContaining('höchstens 6 Monate'), findsOneWidget);
        expect(find.text('Abwesenheit ändern'), findsOneWidget);
      });

      testWidgets('lifts an absence after asking', (tester) async {
        final backend = await open(
          tester,
          absences: one,
          change: (_) => {
            'absence': _absence('a1', '2026-12-03', '2026-12-10'),
            'suspendedCount': 0,
            'reinstatedCount': 2,
            'undecidedVisits': [],
          },
        );

        await chooseFromMenu(tester, 'Aufheben');
        expect(find.text('Abwesenheit aufheben?'), findsOneWidget);
        await tester.tap(find.widgetWithText(TextButton, 'Abbrechen'));
        await tester.pumpAndSettle();
        expect(backend.sent, isNot(contains('DELETE /clients/c1/absences/a1')));
        expect(find.text('Krankenhaus'), findsOneWidget);

        await chooseFromMenu(tester, 'Aufheben');
        await tester.tap(find.widgetWithText(FilledButton, 'Aufheben'));
        await tester.pumpAndSettle();

        expect(backend.sent, contains('DELETE /clients/c1/absences/a1'));
        expect(find.text('Keine Abwesenheiten erfasst.'), findsOneWidget);
        expect(
          find.textContaining(
            'Abwesenheit aufgehoben. 2 Einsätze wieder geplant',
          ),
          findsOneWidget,
        );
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
