import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/schedule_filter.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

import 'support/search_select.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  group('ScheduleFilter', () {
    Assignment slot({String state = 'draft'}) => Assignment(
      id: 'a1',
      clientId: 'c1',
      clientName: 'Anna Müller',
      employeeId: 'e1',
      weekday: 1,
      start: '09:00',
      end: '10:00',
      serviceName: 'Einzelbetreuung',
      color: 0,
      publishState: state,
    );

    test('round-trips through the URL query and ignores unknown keys', () {
      final filter = ScheduleFilter.fromQuery({
        'team': 'Essen',
        'status': 'changed',
        'service': '',
        'other': 'x',
      });

      expect(filter.toQuery(), {'team': 'Essen', 'status': 'changed'});
      expect(filter.isActive, isTrue);
      expect(const ScheduleFilter().isActive, isFalse);
    });

    test('set and clear a single criterion', () {
      final filter = const ScheduleFilter().set('client', 'c1');

      expect(filter['client'], 'c1');
      expect(filter.set('client', null).isActive, isFalse);
    });

    test('a slot must match every criterion', () {
      final filter = ScheduleFilter.fromQuery({
        'client': 'c1',
        'service': 'Einzelbetreuung',
        'status': 'draft',
      });

      expect(filter.matchesSlot(slot()), isTrue);
      expect(filter.matchesSlot(slot(state: 'published')), isFalse);
      expect(filter.set('client', 'c2').matchesSlot(slot()), isFalse);
      expect(
        filter.set('service', 'Hauswirtschaft').matchesSlot(slot()),
        isFalse,
      );
    });

    test('team and employee filter the rows, not the slots', () {
      final filter = ScheduleFilter.fromQuery({
        'team': 'Essen',
        'employee': 'e1',
      });
      final sabine = appState.employees.firstWhere((e) => e.id == 'e1');

      expect(filter.matchesEmployee(sabine), isFalse);
      expect(filter.set('team', null).matchesEmployee(sabine), isTrue);
      expect(filter.hasSlotFilters, isFalse);
    });
  });

  group('week view at phone width', () {
    setUp(() => appState.openDemo());

    Future<void> pump(
      WidgetTester tester, {
      Map<String, String> query = const {},
    }) async {
      tester.view.physicalSize = const Size(320, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: AnimatedBuilder(
              animation: appState,
              builder: (_, _) => SchedulePage(query: query),
            ),
          ),
        ),
      );
    }

    int weekday() => DateTime.now().weekday <= 5 ? DateTime.now().weekday : 1;

    Future<void> pick(WidgetTester tester, String label, String option) async {
      if (label != 'Status') {
        return searchAndSelect(
          tester,
          find.widgetWithText(TextField, label),
          option,
        );
      }
      await tester.ensureVisible(
        find.widgetWithText(DropdownButtonFormField<String?>, label),
      );
      await tester.tap(
        find.widgetWithText(DropdownButtonFormField<String?>, label),
      );
      await tester.pumpAndSettle();
      await tester.tap(
        find.descendant(of: find.byType(ListView), matching: find.text(option)),
      );
      await tester.pumpAndSettle();
    }

    // Story: deutsche-oberflaeche: Filter im Dienstplan
    testWidgets('der Personalfilter heißt Mitarbeiter:in', (tester) async {
      await pump(tester);
      await tester.tap(find.text('Filter'));
      await tester.pumpAndSettle();

      expect(find.widgetWithText(TextField, 'Mitarbeiter:in'), findsOneWidget);
    });

    // Story: dienstplanung: Wochenansicht filtern
    testWidgets('filtering by team narrows the day to that team', (
      tester,
    ) async {
      await pump(tester);
      final essen = appState.employees.where((e) => e.team == 'Essen').toList();
      final others = appState.employees.where((e) => e.team != 'Essen');
      expect(
        find.textContaining('Termine').evaluate().length,
        greaterThan(essen.length),
      );

      await tester.tap(find.text('Filter'));
      await tester.pumpAndSettle();
      await pick(tester, 'Team', 'Essen');

      for (final e in essen) {
        expect(find.text(e.name), findsOneWidget, reason: e.name);
      }
      for (final e in others) {
        expect(find.text(e.name), findsNothing, reason: e.name);
      }
      expect(find.text('1 aktiv'), findsOneWidget);
    });

    testWidgets('status and client filters combine and reset', (tester) async {
      await pump(tester);
      final active = appState.clients
          .where((c) => c.status == 'active')
          .map((c) => c.name)
          .toSet();
      final client = appState.assignments
          .firstWhere(
            (a) => a.weekday == weekday() && active.contains(a.clientName),
          )
          .clientName;

      await tester.tap(find.text('Filter'));
      await tester.pumpAndSettle();
      await pick(tester, 'Status', 'Veröffentlicht');
      expect(find.text('Keine Einsätze an diesem Tag.'), findsOneWidget);

      await pick(tester, 'Status', 'Entwurf');
      await pick(tester, 'Kunde', client);
      final shown = appState.assignments.where(
        (a) => a.weekday == weekday() && a.clientName == client,
      );
      for (final a in shown) {
        expect(find.byKey(ValueKey('slot-${a.id}')), findsOneWidget);
      }
      final hidden = appState.assignments.where(
        (a) => a.weekday == weekday() && a.clientName != client,
      );
      for (final a in hidden) {
        expect(find.byKey(ValueKey('slot-${a.id}')), findsNothing);
      }

      await tester.tap(find.text('Zurücksetzen'));
      await tester.pumpAndSettle();
      for (final a in hidden) {
        expect(find.byKey(ValueKey('slot-${a.id}')), findsOneWidget);
      }
      expect(tester.takeException(), isNull);
    });

    testWidgets('a filter from the URL query is applied on load', (
      tester,
    ) async {
      await pump(tester, query: const {'status': 'published'});

      expect(find.text('Keine Einsätze an diesem Tag.'), findsOneWidget);
      expect(find.text('1 aktiv'), findsOneWidget);
    });

    testWidgets('a value without an option keeps the filter usable', (
      tester,
    ) async {
      await pump(tester, query: const {'client': 'missing'});

      expect(tester.takeException(), isNull);
      expect(find.text('Nicht verfügbar'), findsOneWidget);
      await pick(tester, 'Kunde', 'Alle');
      expect(find.text('Nicht verfügbar'), findsNothing);
      expect(find.text('1 aktiv'), findsNothing);
    });

    testWidgets('clients shown in the week can be filtered even if paused', (
      tester,
    ) async {
      await pump(tester);
      final paused = appState.clients.firstWhere((c) => c.status != 'active');
      appState.assignments.add(
        Assignment(
          id: 'paused-slot',
          clientId: paused.id,
          clientName: paused.name,
          employeeId: appState.employees.first.id,
          weekday: weekday(),
          start: '07:00',
          end: '07:30',
          serviceName: 'Einzelbetreuung',
          color: 0,
        ),
      );
      await pump(tester);

      await tester.tap(find.text('Filter'));
      await tester.pumpAndSettle();
      await pick(tester, 'Kunde', paused.name);

      expect(find.byKey(const ValueKey('slot-paused-slot')), findsOneWidget);
    });

    testWidgets('changing a filter writes it to the URL', (tester) async {
      tester.view.physicalSize = const Size(320, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final router = GoRouter(
        initialLocation: '/schedule?team=Essen',
        routes: [
          GoRoute(
            path: '/schedule',
            builder: (_, state) => Scaffold(
              body: AnimatedBuilder(
                animation: appState,
                builder: (_, _) =>
                    SchedulePage(query: state.uri.queryParameters),
              ),
            ),
          ),
        ],
      );
      addTearDown(router.dispose);
      await tester.pumpWidget(
        MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
      );
      await tester.pumpAndSettle();
      expect(find.text('1 aktiv'), findsOneWidget);

      await pick(tester, 'Status', 'Entwurf');

      expect(router.state.uri.queryParameters, {
        'team': 'Essen',
        'status': 'draft',
      });
      expect(find.text('2 aktiv'), findsOneWidget);
    });
  });
}
