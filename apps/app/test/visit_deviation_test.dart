import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/field.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/visit_deviation.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/attachment_backend.dart';

/// A running visit planned for one hour that was started [startedAgo] ago.
class DeviationBackend extends AttachmentBackend {
  DeviationBackend(this.startedAgo);
  final Duration startedAgo;

  @override
  Map<String, dynamic> visit() => {
    ...super.visit(),
    'actualStart': DateTime.now()
        .subtract(startedAgo)
        .toUtc()
        .toIso8601String(),
  };
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  group('visitDeviationMinutes', () {
    final plannedStart = DateTime(2026, 12, 7, 10);
    final plannedEnd = DateTime(2026, 12, 7, 11);

    int minutes(DateTime stop) => visitDeviationMinutes(
      plannedStart: plannedStart,
      plannedEnd: plannedEnd,
      actualStart: plannedStart,
      stop: stop,
    );

    test('counts whole minutes, negative under the plan', () {
      expect(minutes(DateTime(2026, 12, 7, 11, 40)), 40);
      expect(minutes(DateTime(2026, 12, 7, 10, 25)), -35);
      expect(minutes(DateTime(2026, 12, 7, 11)), 0);
    });

    test('30 minutes need no comment and 31 minutes do', () {
      expect(
        needsDeviationComment(minutes(DateTime(2026, 12, 7, 11, 30))),
        isFalse,
      );
      expect(
        needsDeviationComment(minutes(DateTime(2026, 12, 7, 10, 30))),
        isFalse,
      );
      expect(
        needsDeviationComment(minutes(DateTime(2026, 12, 7, 11, 31))),
        isTrue,
      );
      expect(
        needsDeviationComment(minutes(DateTime(2026, 12, 7, 10, 29))),
        isTrue,
      );
    });

    test('a part minute does not count, like on the server', () {
      expect(
        needsDeviationComment(minutes(DateTime(2026, 12, 7, 11, 30, 59))),
        isFalse,
      );
    });
  });

  group('Einsatz beenden', () {
    Future<DeviationBackend> openVisit(
      WidgetTester tester,
      Duration startedAgo, {
      required Size size,
    }) async {
      final backend = DeviationBackend(startedAgo);
      appState = (await tester.runAsync(() => signedIn(backend)))!;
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

    Future<void> stop(WidgetTester tester) async {
      await tester.ensureVisible(find.text('Einsatz abschließen'));
      await tester.tap(find.text('Einsatz abschließen'));
      await tester.pumpAndSettle();
    }

    Finder endButton() => find.widgetWithText(FilledButton, 'Einsatz beenden');

    for (final size in const [Size(320, 1800), Size(1280, 1800)]) {
      final width = size.width.toInt();

      testWidgets('asks for a comment after a long visit at $width px', (
        tester,
      ) async {
        final backend = await openVisit(
          tester,
          const Duration(minutes: 100),
          size: size,
        );

        await stop(tester);

        expect(find.text('Kommentar zur Abweichung'), findsOneWidget);
        expect(find.textContaining('40 Minuten länger'), findsOneWidget);
        expect(tester.widget<FilledButton>(endButton()).onPressed, isNull);
        expect(backend.checkouts, isEmpty);

        await tester.enterText(find.byType(TextField).last, '   ');
        await tester.pump();
        expect(tester.widget<FilledButton>(endButton()).onPressed, isNull);

        await tester.enterText(
          find.byType(TextField).last,
          'Frau Meier wollte noch spazieren gehen',
        );
        await tester.pump();
        await tester.tap(endButton());
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(seconds: 1)),
        );
        await tester.pumpAndSettle();

        final sent = backend.checkouts.single.data as Map<String, dynamic>;
        expect(
          sent['deviationComment'],
          'Frau Meier wollte noch spazieren gehen',
        );
        expect(find.text('Tagesplan'), findsOneWidget);
        expect(tester.takeException(), isNull, reason: 'no overflow');
      });

      testWidgets('asks for a comment after a short visit at $width px', (
        tester,
      ) async {
        await openVisit(
          tester,
          const Duration(minutes: 4, seconds: 30),
          size: size,
        );

        await stop(tester);

        expect(find.textContaining('55 Minuten kürzer'), findsOneWidget);
        expect(tester.widget<FilledButton>(endButton()).onPressed, isNull);
        expect(tester.takeException(), isNull, reason: 'no overflow');
      });
    }

    testWidgets('cancelling the question keeps the visit running', (
      tester,
    ) async {
      final backend = await openVisit(
        tester,
        const Duration(minutes: 100),
        size: const Size(320, 1800),
      );

      await stop(tester);
      await tester.tap(find.text('Abbrechen'));
      await tester.pumpAndSettle();

      expect(find.text('Kommentar zur Abweichung'), findsNothing);
      expect(backend.checkouts, isEmpty);
      expect(appState.visits.single.status, 'in_progress');
    });

    testWidgets('a visit within 30 minutes ends without a question', (
      tester,
    ) async {
      final backend = await openVisit(
        tester,
        const Duration(minutes: 80),
        size: const Size(320, 1800),
      );

      await stop(tester);
      await tester.runAsync(
        () => Future<void>.delayed(const Duration(seconds: 1)),
      );
      await tester.pumpAndSettle();

      expect(find.text('Kommentar zur Abweichung'), findsNothing);
      final sent = backend.checkouts.single.data as Map<String, dynamic>;
      expect(sent.containsKey('deviationComment'), isFalse);
    });

    testWidgets('asks without a network and queues the comment', (
      tester,
    ) async {
      final backend = await openVisit(
        tester,
        const Duration(minutes: 100),
        size: const Size(320, 1800),
      );
      backend.up = false;

      await stop(tester);
      expect(find.text('Kommentar zur Abweichung'), findsOneWidget);
      await tester.enterText(
        find.byType(TextField).last,
        'Hausarzt kam vorbei',
      );
      await tester.pump();
      await tester.tap(endButton());
      await tester.runAsync(
        () => Future<void>.delayed(const Duration(seconds: 1)),
      );
      await tester.pumpAndSettle();

      expect(backend.checkouts, isEmpty);
      final queued = appState.queue.single;
      expect(queued.payload['deviationComment'], 'Hausarzt kam vorbei');
      expect(appState.visits.single.deviationComment, 'Hausarzt kam vorbei');
    });
  });
}
