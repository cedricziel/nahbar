import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/record_tabs.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/screens/client_photo_dialog.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() {
    original = appState;
    appState = AppState()..openDemo();
  });
  tearDown(() => appState = original);

  void resize(WidgetTester tester, double width, [double height = 900]) {
    tester.view.physicalSize = Size(width, height);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
  }

  Future<GoRouter> open(
    WidgetTester tester, {
    String query = '',
    double width = 1280,
    double height = 900,
    ThemeData? theme,
  }) async {
    resize(tester, width, height);
    final router = GoRouter(
      initialLocation: '/clients/${appState.clients.first.id}$query',
      routes: [
        GoRoute(
          path: '/schedule',
          builder: (_, state) =>
              Text('Dienstplan ${state.uri.queryParameters['client']}'),
        ),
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
    expect(find.text('Bereiche'), findsOneWidget);
  });

  // Story: kundenakte: Übersicht zeigt das Wichtigste
  testWidgets('the overview shows budget and visits', (tester) async {
    await open(tester);

    final client = appState.clients.first;
    expect(find.textContaining(client.address), findsOneWidget);
    expect(find.text('Budget ${client.account.year}'), findsOneWidget);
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

  // Story: kundenakte: Kundenkopf auf dem PC
  testWidgets('the header names the client in one band above the tabs', (
    tester,
  ) async {
    await open(tester);

    final client = appState.clients.first;
    final header = find.byType(PageHeader);
    Finder inHeader(String text) =>
        find.descendant(of: header, matching: find.textContaining(text));
    expect(inHeader(client.name), findsOneWidget);
    expect(
      inHeader('geb. ${dateDe(client.birthDate)} (${client.age} J.)'),
      findsOneWidget,
    );
    expect(
      inHeader(
        '${client.address} · '
        '${'Tel. ${client.phone}'.replaceAll(' ', '\u00a0')}',
      ),
      findsOneWidget,
    );
    expect(
      inHeader('Pflegegrad ${client.careLevel} · ${client.payer}'),
      findsOneWidget,
    );
    expect(inHeader('Seniorenservice: Aktiv'), findsOneWidget);
    expect(find.text('Auf einen Blick'), findsNothing);
    expect(
      tester.getBottomLeft(header).dy,
      lessThanOrEqualTo(tester.getTopLeft(find.byType(TabBar)).dy),
    );
  });

  // Story: kundenakte: Kopf und Reiter bleiben beim Blättern stehen
  testWidgets('header and tabs stay while the content scrolls', (tester) async {
    for (final width in [320.0, 1280.0]) {
      await open(tester, width: width, height: 640);
      final header = tester.getTopLeft(find.byType(PageHeader));
      final bar = tester.getTopLeft(find.byType(TabBar));
      final tile = tester.getTopLeft(find.text('Bereiche')).dy;

      await tester.drag(find.byType(TabBarView), const Offset(0, -200));
      await tester.pumpAndSettle();

      expect(tester.getTopLeft(find.text('Bereiche')).dy, lessThan(tile));
      expect(tester.getTopLeft(find.byType(PageHeader)), header);
      expect(tester.getTopLeft(find.byType(TabBar)), bar);
    }
  });

  // Story: kundenakte: Kompakter Kundenkopf
  testWidgets('a small window gets the compact header', (tester) async {
    for (final (width, height) in [(320.0, 700.0), (900.0, 400.0)]) {
      await open(tester, width: width, height: height);

      final client = appState.clients.first;
      expect(
        find.text('${client.age} Jahre · Pflegegrad ${client.careLevel}'),
        findsOneWidget,
      );
      expect(tester.getSize(find.byType(PageHeader)).height, lessThan(120));
      expect(find.text('Auf einen Blick'), findsOneWidget);
      expect(find.text(client.phone), findsOneWidget);
      expect(tester.takeException(), isNull);
    }
  });

  testWidgets('the compact menu opens the schedule of the client', (
    tester,
  ) async {
    await open(tester, width: 320);
    await tester.tap(
      find.descendant(
        of: find.byType(PageHeader),
        matching: find.byIcon(Icons.more_vert),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Einsatz planen'));
    await tester.pumpAndSettle();

    expect(
      find.text('Dienstplan ${appState.clients.first.id}'),
      findsOneWidget,
    );
  });

  testWidgets('the photo is a circle and larger on the PC', (tester) async {
    Avatar avatar() => tester.widget<Avatar>(
      find.descendant(
        of: find.byType(ClientPhotoAvatar),
        matching: find.byType(Avatar),
      ),
    );
    await open(tester);
    expect(avatar().round, isTrue);
    expect(avatar().size, 72);
    await open(tester, width: 320);
    expect(avatar().size, 44);
  });

  // Story: kundenakte: Gleich breite Reiter
  testWidgets('the tabs share the width of a PC', (tester) async {
    await open(tester);

    final widths = [
      for (final element in find.byType(Tab).evaluate())
        tester.getRect(find.byWidget(element.widget)).center.dx,
    ];
    final steps = [
      for (var i = 1; i < widths.length; i++) widths[i] - widths[i - 1],
    ];
    for (final step in steps) {
      expect(step, closeTo(1280 / widths.length, 1));
    }
    expect(tester.widget<TabBar>(find.byType(TabBar)).isScrollable, isFalse);
  });

  // Story: kundenakte: Kacheln der Übersicht
  testWidgets('the tiles stand in two columns on a PC, else below each other', (
    tester,
  ) async {
    Offset at(String title) =>
        tester.getTopLeft(find.widgetWithText(SectionCard, title));
    final budget = 'Budget ${appState.clients.first.account.year}';

    await open(tester);
    expect(at('Bereiche').dy, at(budget).dy);
    expect(at('Bereiche').dx, lessThan(at(budget).dx));
    expect(at('Fristen').dx, at('Bereiche').dx);
    expect(at('Einsätze').dx, at(budget).dx);

    await open(tester, width: 800, height: 2400);
    final order = ['Bereiche', budget, 'Fristen', 'Einsätze'];
    for (var i = 1; i < order.length; i++) {
      expect(at(order[i]).dx, at(order[i - 1]).dx);
      expect(at(order[i]).dy, greaterThan(at(order[i - 1]).dy));
    }
  });

  // Story: kundenakte: Einsatzbedarf bei den Stammdaten
  testWidgets('the care demand is edited on the Stammdaten tab only', (
    tester,
  ) async {
    appState.openDemo(demoRole: 'office', access: Access.systemRole('buero'));
    await open(tester);
    expect(find.text('Betreuungsbedarf'), findsOneWidget);
    expect(find.byTooltip('Betreuungsbedarf bearbeiten'), findsNothing);
    expect(find.text('Einsatz hinzufügen'), findsNothing);

    await show(tester, 'Stammdaten');
    expect(find.byTooltip('Betreuungsbedarf bearbeiten'), findsOneWidget);
  });
}
