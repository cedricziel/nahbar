import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/field.dart';
import 'package:nahbar/screens/visit_correction.dart';
import 'package:nahbar/theme.dart';

import 'support/corrections_backend.dart';
import 'support/fake_api.dart';

const _sizes = [Size(320, 1800), Size(1280, 1800)];

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  Future<CorrectionsBackend> openVisit(
    WidgetTester tester,
    Size size, {
    String role = 'office',
    String status = 'in_progress',
    FakeHttpError? refusal,
    Map<String, dynamic>? extra,
  }) async {
    final backend = CorrectionsBackend(
      role: role,
      status: status,
      refusal: refusal,
      visitExtra: extra,
    );
    appState = (await tester.runAsync(backend.signIn))!;
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = GoRouter(
      initialLocation: '/visits/v1',
      routes: [
        GoRoute(path: '/field', builder: (_, _) => const Text('Tagesplan')),
        GoRoute(
          path: '/visits/:id',
          builder: (_, state) =>
              VisitDetailPage(visitId: state.pathParameters['id']!),
        ),
      ],
    );
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();
    return backend;
  }

  Future<void> choose(WidgetTester tester, String entry) async {
    await tester.tap(find.byTooltip('Einsatz korrigieren'));
    await tester.pumpAndSettle();
    await tester.tap(find.text(entry));
    await tester.pumpAndSettle();
  }

  final save = find.widgetWithText(FilledButton, 'Speichern');

  bool enabled(WidgetTester tester, Finder button) =>
      tester.widget<FilledButton>(button).onPressed != null;

  for (final size in _sizes) {
    final width = size.width.toInt();

    group('at $width px', () {
      testWidgets('office offers the three corrections for a running visit', (
        tester,
      ) async {
        await openVisit(tester, size);

        await tester.tap(find.byTooltip('Einsatz korrigieren'));
        await tester.pumpAndSettle();

        expect(find.text('Zeiten korrigieren'), findsOneWidget);
        expect(find.text('Einsatz absagen'), findsOneWidget);
        expect(find.text('Nicht stattgefunden'), findsOneWidget);
      });

      testWidgets('field staff sees no corrections', (tester) async {
        await openVisit(tester, size, role: 'field');

        expect(find.byTooltip('Einsatz korrigieren'), findsNothing);
      });

      testWidgets('a completed visit can only get its times corrected', (
        tester,
      ) async {
        await openVisit(tester, size, status: 'completed');

        await tester.tap(find.byTooltip('Einsatz korrigieren'));
        await tester.pumpAndSettle();

        expect(find.text('Zeiten korrigieren'), findsOneWidget);
        expect(find.text('Einsatz absagen'), findsNothing);
      });

      testWidgets('a cancelled visit offers nothing and says why', (
        tester,
      ) async {
        await openVisit(
          tester,
          size,
          status: 'cancelled',
          extra: {
            'statusReason': 'Arzttermin',
            'shortNotice': true,
            'cancelledBy': 'client',
            'plannedEnd': '2026-12-01T10:30:00Z',
          },
        );

        expect(find.byTooltip('Einsatz korrigieren'), findsNothing);
        expect(find.text('Abgesagt'), findsWidgets);
        expect(find.text('Arzttermin (Ausfall, 90 Minuten)'), findsOneWidget);
      });

      testWidgets('only a cancellation by the client is called an outage', (
        tester,
      ) async {
        await openVisit(
          tester,
          size,
          status: 'cancelled',
          extra: {
            'statusReason': 'Kein Personal',
            'shortNotice': true,
            'cancelledBy': 'service',
          },
        );

        expect(find.text('Kein Personal'), findsOneWidget);
        expect(find.textContaining('Ausfall'), findsNothing);
      });

      testWidgets('a missed visit shows its own status', (tester) async {
        await openVisit(
          tester,
          size,
          status: 'missed',
          extra: {'statusReason': 'Kunde nicht angetroffen'},
        );

        expect(find.text('Nicht stattgefunden'), findsWidgets);
        expect(find.text('Kunde nicht angetroffen'), findsOneWidget);
      });

      testWidgets('corrected and added visits carry their reason', (
        tester,
      ) async {
        await openVisit(
          tester,
          size,
          status: 'completed',
          extra: {'correctionReason': 'Check-out vergessen'},
        );
        expect(find.text('Korrigiert'), findsOneWidget);
        expect(find.text('Check-out vergessen'), findsOneWidget);

        await openVisit(
          tester,
          size,
          status: 'completed',
          extra: {'correctionReason': 'Zettel', 'manualEntry': true},
        );
        expect(find.text('Nachgetragen'), findsOneWidget);
        expect(find.text('Korrigiert'), findsNothing);
      });

      testWidgets('times need a reason, then reach the API', (tester) async {
        final backend = await openVisit(tester, size);
        await choose(tester, 'Zeiten korrigieren');

        expect(enabled(tester, save), isFalse);

        await tester.enterText(find.widgetWithText(TextField, 'Grund'), ' ');
        await tester.pump();
        expect(enabled(tester, save), isFalse);

        await tester.enterText(
          find.widgetWithText(TextField, 'Grund'),
          'Check-out vergessen',
        );
        await tester.pump();
        expect(enabled(tester, save), isTrue);
        await tester.tap(save);
        await tester.pumpAndSettle();

        expect(backend.sent['PUT /visits/v1/actual-times'], {
          'actualStart': DateTime.utc(2026, 12, 1, 9).toIso8601String(),
          'actualEnd': DateTime.utc(2026, 12, 1, 10).toIso8601String(),
          'reason': 'Check-out vergessen',
        });
        expect(find.text('Abgeschlossen'), findsWidgets);
        expect(find.text('Check-out vergessen'), findsOneWidget);
      });

      Future<void> pickDayAndTime(WidgetTester tester) async {
        await tester.tap(find.text('Tag wählen'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Uhrzeit wählen'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();
      }

      testWidgets('a visit that is over has no who and no time to start with', (
        tester,
      ) async {
        await openVisit(tester, size);
        await choose(tester, 'Einsatz absagen');
        await tester.enterText(
          find.widgetWithText(TextField, 'Grund'),
          'Arzttermin',
        );
        await tester.pump();

        expect(find.text('Tag wählen'), findsOneWidget);
        expect(find.text('Uhrzeit wählen'), findsOneWidget);
        expect(
          tester
              .widget<SegmentedButton<String>>(
                find.byType(SegmentedButton<String>),
              )
              .selected,
          isEmpty,
        );
        expect(enabled(tester, save), isFalse);

        await tester.tap(find.text('Kunde'));
        await tester.pump();
        expect(enabled(tester, save), isFalse);

        await pickDayAndTime(tester);
        expect(enabled(tester, save), isTrue);
      });

      testWidgets('a cancellation names who cancelled and when', (
        tester,
      ) async {
        final backend = await openVisit(tester, size);
        await choose(tester, 'Einsatz absagen');

        expect(find.text('Abgesagt von'), findsOneWidget);
        expect(enabled(tester, save), isFalse);
        await tester.enterText(
          find.widgetWithText(TextField, 'Grund'),
          'Arzttermin',
        );
        await tester.pump();
        await tester.tap(find.text('Kunde'));
        await tester.pump();
        await pickDayAndTime(tester);
        expect(
          find.text('Wird als Ausfall (60 Minuten) berechnet.'),
          findsOneWidget,
        );
        await tester.tap(save);
        await tester.pumpAndSettle();

        // The pickers start at the beginning of the visit.
        expect(backend.sent['POST /visits/v1/cancel'], {
          'status': 'cancelled',
          'reason': 'Arzttermin',
          'cancelledBy': 'client',
          'cancelledAt': DateTime.utc(2026, 12, 1, 9).toIso8601String(),
        });
        expect(find.text('Arzttermin (Ausfall, 60 Minuten)'), findsOneWidget);
        expect(find.textContaining('Durch den Kunden'), findsOneWidget);
      });

      testWidgets('the service can be the one who cancelled', (tester) async {
        final backend = await openVisit(tester, size);
        await choose(tester, 'Einsatz absagen');

        await tester.tap(find.text('Dienst'));
        await tester.pump();
        await tester.enterText(
          find.widgetWithText(TextField, 'Grund'),
          'Krankmeldung',
        );
        await tester.pump();
        await pickDayAndTime(tester);
        expect(find.textContaining('Ausfall'), findsNothing);
        await tester.tap(save);
        await tester.pumpAndSettle();

        expect(
          (backend.sent['POST /visits/v1/cancel'] as Map)['cancelledBy'],
          'service',
        );
        expect(find.text('Krankmeldung (Ausfall, 60 Minuten)'), findsNothing);
        expect(find.textContaining('Durch den Dienst'), findsOneWidget);
      });

      testWidgets('a missed visit has no who and no time', (tester) async {
        final backend = await openVisit(tester, size);
        await choose(tester, 'Nicht stattgefunden');

        expect(find.text('Abgesagt von'), findsNothing);
        expect(enabled(tester, save), isFalse);
        await tester.enterText(
          find.widgetWithText(TextField, 'Grund'),
          'Kunde nicht angetroffen',
        );
        await tester.pump();
        await tester.tap(save);
        await tester.pumpAndSettle();

        expect(backend.sent['POST /visits/v1/cancel'], {
          'status': 'missed',
          'reason': 'Kunde nicht angetroffen',
        });
      });

      testWidgets('a visit suspended by an absence says so', (tester) async {
        await openVisit(
          tester,
          size,
          status: 'cancelled',
          extra: {'statusReason': 'Kunde abwesend', 'cancelledBy': 'absence'},
        );

        expect(find.byTooltip('Einsatz korrigieren'), findsNothing);
        expect(find.text('Ausgesetzt'), findsOneWidget);
        expect(find.text('Kunde abwesend'), findsOneWidget);
        expect(find.textContaining('Durch den'), findsNothing);
      });

      testWidgets('the German refusal of the API stays in the dialog', (
        tester,
      ) async {
        await openVisit(
          tester,
          size,
          refusal: const FakeHttpError(409, {
            'error': 'visit is invoiced',
            'message': 'Der Einsatz ist bereits abgerechnet.',
            'reason': 'invoiced',
          }),
        );
        await choose(tester, 'Zeiten korrigieren');
        await tester.enterText(
          find.widgetWithText(TextField, 'Grund'),
          'Check-out vergessen',
        );
        await tester.pump();
        await tester.tap(save);
        await tester.pumpAndSettle();

        expect(
          find.text('Der Einsatz ist bereits abgerechnet.'),
          findsOneWidget,
        );
        expect(find.text('Wird gespeichert …'), findsNothing);
        expect(enabled(tester, save), isTrue);
      });
    });
  }

  group('visitTimesProblem', () {
    final now = DateTime(2026, 12, 5, 12);

    test('accepts a finished span', () {
      expect(
        visitTimesProblem(
          DateTime(2026, 12, 5, 9),
          DateTime(2026, 12, 5, 10),
          now: now,
        ),
        isNull,
      );
    });

    test('refuses an end that is not after the start', () {
      expect(
        visitTimesProblem(
          DateTime(2026, 12, 5, 9),
          DateTime(2026, 12, 5, 9),
          now: now,
        ),
        contains('nach dem Beginn'),
      );
    });

    test('refuses an end in the future', () {
      expect(
        visitTimesProblem(
          DateTime(2026, 12, 5, 11),
          DateTime(2026, 12, 5, 13),
          now: now,
        ),
        contains('Zukunft'),
      );
    });
  });

  group('cancellationProblem', () {
    final now = DateTime(2026, 12, 5, 12);
    final visit = Visit(
      id: 'v',
      clientName: 'Anna Müller',
      address: '',
      serviceName: '',
      employeeName: '',
      start: DateTime(2026, 12, 5, 14),
      end: DateTime(2026, 12, 5, 15),
    );

    test('accepts a cancellation before the visit ends', () {
      expect(
        cancellationProblem(visit, DateTime(2026, 12, 5, 8), now: now),
        isNull,
      );
    });

    test('refuses a time in the future', () {
      expect(
        cancellationProblem(visit, DateTime(2026, 12, 5, 13), now: now),
        contains('Zukunft'),
      );
    });

    test('refuses a time after the end of the visit', () {
      expect(
        cancellationProblem(
          visit,
          DateTime(2026, 12, 5, 15, 30),
          now: DateTime(2026, 12, 6),
        ),
        contains('Ende des Einsatzes'),
      );
    });
  });
}
