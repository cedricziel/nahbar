import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/offline_queue.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/screens/field.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/attachment_backend.dart';

Map<String, dynamic> _visit({
  String status = 'in_progress',
  String notes = '',
  String teamHint = '',
  String? reviewedBy,
}) {
  final today = DateTime.now();
  DateTime at(int hour) => DateTime(today.year, today.month, today.day, hour);
  return {
    'id': 'besonderheit',
    'clientName': 'Frau Meier',
    'clientStreet': 'Weg 1',
    'serviceName': 'Einzelbetreuung',
    'employeeName': 'Petra Vogt',
    'plannedStart': at(9).toIso8601String(),
    'plannedEnd': at(10).toIso8601String(),
    'status': status,
    'careHints': 'Hund im Haus',
    'teamHint': teamHint,
    'teamHintBy': ?(teamHint.isEmpty ? null : 'Nicole Wagner'),
    'teamHintAt': ?(teamHint.isEmpty ? null : at(8).toIso8601String()),
    'notes': notes,
    'reviewedBy': ?reviewedBy,
    'reviewedAt': ?(reviewedBy == null ? null : at(11).toIso8601String()),
  };
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));
  tearDown(() => appState.openDemo());

  Future<void> open(
    WidgetTester tester,
    Map<String, dynamic> visit, {
    double width = 320,
  }) async {
    tester.view.physicalSize = Size(width, 1600);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    appState.openDemo();
    appState.visits
      ..clear()
      ..add(visitFromJson(visit));
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: const VisitDetailPage(visitId: 'besonderheit'),
      ),
    );
    await tester.pumpAndSettle();
  }

  final field = find.byType(TextField);

  for (final width in [320.0, 1280.0]) {
    // Story: einsatz-besonderheit: Reihenfolge der Besonderheiten am Einsatz
    testWidgets('the Besonderheiten come in order, the carer\'s own field '
        'below, at ${width.toInt()} px', (tester) async {
      await open(
        tester,
        _visit(status: 'planned', teamHint: 'Arztfahrt'),
        width: width,
      );

      double top(Finder f) => tester.getTopLeft(f).dy;
      final customer = find.text('Besonderheiten des Kunden');
      final office = find.text('Besonderheit vom Büro');
      final start = find.text('Einsatz starten');
      final own = find.text('Besonderheit von Petra');
      expect(find.text('Hund im Haus'), findsOneWidget);
      expect(
        find.text('Arztfahrt'),
        findsNWidgets(2),
        reason: 'the office text and the quick pick of the same name',
      );
      expect(find.textContaining('Nicole'), findsOneWidget);
      expect(top(customer), lessThan(top(office)));
      expect(top(office), lessThan(top(start)));
      expect(top(start), lessThan(top(own)));
      expect(find.text('Notizen zum Einsatz'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    // Story: einsatz-besonderheit: Schnellwahl Arztfahrt
    testWidgets('a quick pick adds its text to the field at ${width.toInt()} '
        'px', (tester) async {
      await open(tester, _visit(notes: 'Apotheke'), width: width);

      await tester.ensureVisible(find.text('Arztfahrt'));
      await tester.tap(find.text('Arztfahrt'));
      await tester.pump();

      expect(
        tester.widget<TextField>(field).controller!.text,
        'Apotheke, Arztfahrt',
      );
      expect(find.text('Einkauf'), findsOneWidget);
      expect(find.text('Begleitung'), findsOneWidget);
      expect(find.text('Wie vom Büro vermerkt'), findsNothing);
      await tester.enterText(field, 'Apotheke, Arztfahrt, Rezept');
      expect(
        tester.widget<TextField>(field).controller!.text,
        'Apotheke, Arztfahrt, Rezept',
        reason: 'the text stays editable',
      );
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('an empty field takes the quick pick without a separator', (
    tester,
  ) async {
    await open(tester, _visit());

    await tester.ensureVisible(find.text('Einkauf'));
    await tester.tap(find.text('Einkauf'));
    await tester.pump();

    expect(tester.widget<TextField>(field).controller!.text, 'Einkauf');
  });

  testWidgets('"Wie vom Büro vermerkt" takes over the office text', (
    tester,
  ) async {
    await open(tester, _visit(teamHint: 'Arztfahrt'));

    await tester.ensureVisible(find.text('Wie vom Büro vermerkt'));
    await tester.tap(find.text('Wie vom Büro vermerkt'));
    await tester.pump();

    expect(
      tester.widget<TextField>(field).controller!.text,
      'Erledigt: Arztfahrt',
    );
  });

  testWidgets('the input stops at 500 characters', (tester) async {
    await open(tester, _visit());

    await tester.enterText(field, 'a' * 501);

    expect(tester.widget<TextField>(field).controller!.text, hasLength(500));
  });

  testWidgets('a reviewed visit locks the field and says who reviewed it', (
    tester,
  ) async {
    await open(
      tester,
      _visit(
        status: 'completed',
        notes: 'Arztfahrt',
        reviewedBy: 'Nicole Wagner',
      ),
    );

    expect(find.text('Nicole hat den Einsatz geprüft.'), findsOneWidget);
    expect(tester.widget<TextField>(field).enabled, isFalse);
    expect(find.text('Speichern'), findsNothing);
  });

  testWidgets('a visit that has not started cannot take one yet', (
    tester,
  ) async {
    await open(tester, _visit(status: 'planned'));

    expect(tester.widget<TextField>(field).enabled, isFalse);
    expect(find.text('Möglich, sobald der Einsatz läuft.'), findsOneWidget);
  });

  group('offline', () {
    late AppState original;
    setUp(() => original = appState);
    tearDown(() => appState = original);

    // Story: einsatz-besonderheit: Arztfahrt ohne Netz
    testWidgets('a Besonderheit saved without a network waits in the queue and '
        'reaches the server afterwards', (tester) async {
      final backend = AttachmentBackend();
      appState = (await tester.runAsync(() => signedIn(backend)))!;
      backend.up = false;
      tester.view.physicalSize = const Size(320, 1800);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final router = GoRouter(
        initialLocation: '/visits/v1',
        routes: [
          GoRoute(
            path: '/visits/:id',
            builder: (_, state) =>
                VisitDetailPage(visitId: state.pathParameters['id']!),
          ),
        ],
      );
      addTearDown(router.dispose);
      await tester.pumpWidget(
        MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
      );
      await tester.pumpAndSettle();

      await tester.enterText(field, 'Arztfahrt');
      await tester.ensureVisible(find.text('Speichern'));
      await tester.tap(find.text('Speichern'));
      await tester.runAsync(
        () => Future<void>.delayed(const Duration(milliseconds: 200)),
      );
      await tester.pumpAndSettle();

      final queued = appState.queue.single;
      expect(queued.action, VisitAction.notes);
      expect(queued.path, '/visits/v1/notes');
      expect(queued.method, 'PUT');
      expect(queued.body, {'notes': 'Arztfahrt'});
      expect(appState.pendingSync, 1);
      expect(backend.notesPuts, isEmpty);
      final plan = createRouter('/field');
      addTearDown(plan.dispose);
      await tester.pumpWidget(
        MaterialApp.router(theme: buildNahbarTheme(), routerConfig: plan),
      );
      await tester.pumpAndSettle();
      expect(find.text('1 Erfassung wartet auf Verbindung'), findsOneWidget);
      await tester.pumpWidget(
        MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
      );
      await tester.pumpAndSettle();
      expect(
        appState.visits.single.notes,
        'Arztfahrt',
        reason: 'the visit shows it before the server has it',
      );

      backend.up = true;
      await tester.runAsync(appState.syncNow);
      await tester.pumpAndSettle();

      expect(appState.pendingSync, 0);
      expect(backend.notes, 'Arztfahrt');
      final sent = backend.notesPuts.single;
      expect(sent.data, {'notes': 'Arztfahrt'});
      expect(sent.headers['Idempotency-Key'], queued.key);
    });

    // Story: einsatz-besonderheit: Arztfahrt ohne Netz
    testWidgets('a check-out with Besonderheit without a network waits and '
        'reaches the server afterwards', (tester) async {
      final backend = AttachmentBackend();
      appState = (await tester.runAsync(() => signedIn(backend)))!;
      backend.up = false;
      await tester.runAsync(
        () => appState.completeVisit('v1', notes: 'Arztfahrt'),
      );
      expect(appState.pendingSync, 1);

      tester.view.physicalSize = const Size(320, 800);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final router = createRouter('/field');
      addTearDown(router.dispose);
      await tester.pumpWidget(
        MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
      );
      await tester.pumpAndSettle();
      expect(find.text('1 Erfassung wartet auf Verbindung'), findsOneWidget);

      backend.up = true;
      await tester.runAsync(appState.syncNow);
      await tester.pumpAndSettle();

      expect(appState.pendingSync, 0);
      expect(
        (backend.checkouts.single.data as Map<String, dynamic>)['notes'],
        'Arztfahrt',
      );
      expect(backend.notes, 'Arztfahrt');
      expect(find.textContaining('wartet auf'), findsNothing);
    });

    testWidgets('a refused Besonderheit is listed with its text', (
      tester,
    ) async {
      final backend = AttachmentBackend();
      appState = (await tester.runAsync(() => signedIn(backend)))!;
      backend.up = false;
      await tester.runAsync(() => appState.saveVisitNotes('v1', 'Arztfahrt'));
      backend
        ..up = true
        ..conflictReason = 'reviewed';
      await tester.runAsync(appState.syncNow);

      final conflict = appState.conflicts.single;
      expect(conflict.reasonLabel, 'Der Einsatz ist bereits geprüft.');
      expect(conflict.mutation.actionLabel, 'Besonderheit senden');
      expect(conflict.mutation.payload['notes'], 'Arztfahrt');

      tester.view.physicalSize = const Size(320, 800);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final router = createRouter('/field');
      addTearDown(router.dispose);
      await tester.pumpWidget(
        MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
      );
      await tester.pumpAndSettle();
      await tester.tap(find.text('Ansehen'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Details'));
      await tester.pumpAndSettle();

      expect(find.text('Arztfahrt'), findsOneWidget);
      expect(find.text('Der Einsatz ist bereits geprüft.'), findsOneWidget);
    });
  });
}
