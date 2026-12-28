import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/record_tabs.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() {
    original = appState;
    appState = AppState()..openDemo();
  });
  tearDown(() => appState = original);

  void resize(WidgetTester tester, double width) {
    tester.view.physicalSize = Size(width, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
  }

  Future<GoRouter> open(
    WidgetTester tester, {
    String query = '',
    double width = 1280,
    ThemeData? theme,
  }) async {
    resize(tester, width);
    final router = GoRouter(
      initialLocation: '/clients/${appState.clients.first.id}$query',
      routes: [
        GoRoute(
          path: '/clients/:id',
          builder: (_, state) => ClientDetailPage(
            clientId: state.pathParameters['id']!,
            tab: state.uri.queryParameters['tab'],
          ),
        ),
      ],
    );
    addTearDown(router.dispose);
    await tester.pumpWidget(
      MaterialApp.router(
        theme: theme ?? buildNahbarTheme(),
        routerConfig: router,
      ),
    );
    await tester.pumpAndSettle();
    return router;
  }

  Finder tab(String label) => find.widgetWithText(Tab, label);

  Future<void> show(WidgetTester tester, String label) async {
    await tester.ensureVisible(tab(label));
    await tester.tap(tab(label));
    await tester.pumpAndSettle();
  }

  // Story: kundenakte: Reiter der Kundenakte
  testWidgets('the client page is split into tabs', (tester) async {
    await open(tester);

    for (final label in [
      'Übersicht',
      'Stammdaten',
      'Kontakte',
      'Budgets',
      'Dokumente',
    ]) {
      expect(tab(label), findsOneWidget);
    }
    await show(tester, 'Stammdaten');
    expect(find.text('Erstgespräch'), findsOneWidget);
    await show(tester, 'Budgets');
    expect(find.text('Budget & Leistungen'), findsOneWidget);
  });

  // Story: kundenakte: Reiter ohne Berechtigung fehlen
  testWidgets('the demo has no change log and so no Verlauf', (tester) async {
    await open(tester, query: '?tab=verlauf');

    expect(tab('Verlauf'), findsNothing);
    expect(find.text('Auf einen Blick'), findsOneWidget);
  });

  // Story: kundenakte: Übersicht zeigt das Wichtigste
  testWidgets('the overview shows budget and visits', (tester) async {
    await open(tester);

    expect(find.text('Auf einen Blick'), findsOneWidget);
    expect(find.text('Budget kurz'), findsOneWidget);
    expect(find.text('Nächste Einsätze'), findsOneWidget);
    expect(find.text('Letzte Einsätze'), findsOneWidget);
    final hints = appState.clients.first.careHints;
    if (hints.isNotEmpty) {
      expect(find.text('Besonderheiten des Kunden'), findsOneWidget);
      expect(find.text(hints), findsOneWidget);
    }
  });

  // Story: kundenakte: Kontakte mit Bevollmächtigung
  testWidgets('relatives are on the Kontakte tab', (tester) async {
    await open(tester, query: '?tab=kontakte');

    final contacts = appState.clients.first.contacts;
    expect(find.text('Angehörige'), findsOneWidget);
    for (final contact in contacts) {
      expect(
        find.text('${contact.name} · ${contact.relation}'),
        findsOneWidget,
      );
    }
    expect(
      find.text('Bevollmächtigt'),
      findsNWidgets(contacts.where((c) => c.authorized).length),
    );
  });

  // Story: kundenakte: Reiter ist verlinkbar
  testWidgets('the open tab is part of the address', (tester) async {
    final router = await open(tester);

    await show(tester, 'Budgets');

    expect(
      router.routerDelegate.currentConfiguration.uri.queryParameters['tab'],
      'budgets',
    );
    expect(find.text('Budget & Leistungen'), findsOneWidget);
  });

  // Story: kundenakte: Reiterleiste auf schmalen Bildschirmen
  testWidgets('every tab fits 320 px, light and dark', (tester) async {
    for (final theme in [
      buildNahbarTheme(),
      buildNahbarTheme(Brightness.dark),
    ]) {
      await open(tester, width: 320, theme: theme);
      for (final label in [
        'Stammdaten',
        'Kontakte',
        'Budgets',
        'Dokumente',
        'Übersicht',
      ]) {
        await show(tester, label);
        expect(tester.takeException(), isNull, reason: label);
      }
    }
  });

  testWidgets('a single tab has no bar', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: const Scaffold(
          body: RecordTabs(
            tabs: [RecordTab(id: 'a', label: 'A', child: Text('Inhalt'))],
          ),
        ),
      ),
    );

    expect(find.byType(TabBar), findsNothing);
    expect(find.text('Inhalt'), findsOneWidget);
  });

  // Story: kundenakte: Budgethinweis beim Einsatz planen
  testWidgets('planning a visit shows the budget of the client', (
    tester,
  ) async {
    resize(tester, 1280);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: Builder(
            builder: (context) => TextButton(
              onPressed: () => showAssignmentDialog(
                context,
                monday: AppState.currentMonday(),
              ),
              child: const Text('planen'),
            ),
          ),
        ),
      ),
    );

    await tester.tap(find.text('planen'));
    await tester.pumpAndSettle();

    expect(find.textContaining('% verbraucht'), findsOneWidget);
  });
}
