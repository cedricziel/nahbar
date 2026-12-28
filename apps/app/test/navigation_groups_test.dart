import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/screens/shell.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

void play(Access access) =>
    appState.openDemo(name: 'Test Person', demoRole: 'Test', access: access);

void playRole(String role) => play(Access.systemRole(role));

/// An office with every permission and every module except [without].
Access officeWithout({String? module}) => Access.fromJson({
  'kind': 'personal',
  'permissions': permissionModules.keys.toList(),
  'modules': allModules.where((m) => m != module).toList(),
});

/// A role that sees the staff list and nothing else.
final planner = Access.fromJson(const {
  'kind': 'personal',
  'roles': [
    {'key': 'planung', 'name': 'Planung', 'system': false},
  ],
  'permissions': ['mitarbeitende.lesen:alle'],
  'modules': ['kern'],
});

const _groupHeadings = ['Kunde', 'Abrechnung', 'Mitarbeiter'];

/// Labels of the office menu in the order the spec sets, headings included.
const _officeSidebar = [
  'Übersicht',
  'Kunde',
  'Kunden',
  'Budgetsteuerung',
  'Kassen & Kostenträger',
  'Termine',
  'Abrechnung',
  'Tagesprüfung',
  'Unterschriften',
  'Monatsfreigabe',
  'Fahrtkosten',
  'Rechnungen',
  'Monatsabrechnung',
  'Mahnwesen',
  'Mitarbeiter',
  'Mitarbeitende',
  'Dienstplan',
  'Planungstafel',
  'Auslastung',
  'Urlaub',
  'Assistent',
  'Einstellungen',
  'Feld-App',
];

Finder inSidebar(String text) => find.descendant(
  of: find.byKey(const Key('sidebar')),
  matching: find.text(text),
);

Finder navItem(String path) => find.byKey(ValueKey('nav:$path'));

Future<void> showShell(
  WidgetTester tester,
  double width, {
  String location = '/dashboard',
}) async {
  tester.view.physicalSize = Size(width, 1600);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: AdminShell(location: location, child: const SizedBox()),
    ),
  );
}

Future<GoRouter> showRouter(
  WidgetTester tester,
  double width,
  String location,
) async {
  tester.view.physicalSize = Size(width, 1600);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  // The test font is wider than the app's; scale it so the pages' own rows
  // fit and an overflow points at the navigation.
  tester.platformDispatcher.textScaleFactorTestValue = 0.6;
  addTearDown(tester.platformDispatcher.clearAllTestValues);
  final router = createRouter(location);
  addTearDown(router.dispose);
  await tester.pumpWidget(
    MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
  );
  await tester.pumpAndSettle();
  return router;
}

/// The table builds its rows lazily: scrolls [text] in when it is below the fold.
Future<void> showsRow(WidgetTester tester, String text) async {
  if (find.text(text).evaluate().isEmpty) {
    await tester.scrollUntilVisible(
      find.text(text),
      400,
      scrollable: find.byType(Scrollable).last,
    );
  }
}

/// The sidebar texts among [labels], from top to bottom.
List<String> sidebarOrder(WidgetTester tester, Iterable<String> labels) {
  final found = <(String, double)>[
    for (final label in labels)
      for (final element in inSidebar(label).evaluate())
        (label, tester.getTopLeft(find.byWidget(element.widget)).dy),
  ]..sort((a, b) => a.$2.compareTo(b.$2));
  return [for (final (label, _) in found) label];
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));
  tearDown(() => playRole('buero'));

  group('Gruppen in der Büro-Navigation', () {
    // Story: navigation-gruppen: Büro sieht die drei Gruppen
    testWidgets('the office sees the three groups in order at 1280 px', (
      tester,
    ) async {
      playRole('buero');
      await showShell(tester, 1280);
      expect(sidebarOrder(tester, _officeSidebar), _officeSidebar);
      expect(tester.takeException(), isNull);
    });

    // Story: navigation-gruppen: Fahrtkosten bei der Freigabe
    testWidgets('Fahrtkosten sits in Abrechnung between Monatsfreigabe and '
        'Rechnungen and opens /travel', (tester) async {
      final handle = tester.ensureSemantics();
      playRole('buero');
      final router = await showRouter(tester, 1280, '/dashboard');
      final travel = tester.getTopLeft(inSidebar('Fahrtkosten')).dy;
      expect(
        tester.getTopLeft(inSidebar('Monatsfreigabe')).dy,
        lessThan(travel),
      );
      expect(
        tester.getTopLeft(inSidebar('Rechnungen')).dy,
        greaterThan(travel),
      );
      final mitarbeiter = navSectionsOf(navEntries)
          .singleWhere((s) => s.group == NavGroup.mitarbeiter);
      expect(
        [for (final e in mitarbeiter.entries) e.label],
        [
          'Mitarbeitende',
          'Dienstplan',
          'Planungstafel',
          'Auslastung',
          'Urlaub',
        ],
      );

      await tester.tap(navItem('/travel'));
      await tester.pumpAndSettle();
      expect(router.state.uri.path, '/travel');
      expect(
        tester.getSemantics(navItem('/travel')),
        isSemantics(isSelected: true),
      );
      handle.dispose();
    });

    // Story: navigation-gruppen: Planungstafel in der Navigation
    testWidgets('Planungstafel sits between Dienstplan and Auslastung and '
        'stays highlighted on /utilization/board', (tester) async {
      final handle = tester.ensureSemantics();
      playRole('buero');
      final router = await showRouter(tester, 1280, '/dashboard');
      final board = tester.getTopLeft(inSidebar('Planungstafel')).dy;
      expect(tester.getTopLeft(inSidebar('Dienstplan')).dy, lessThan(board));
      expect(tester.getTopLeft(inSidebar('Auslastung')).dy, greaterThan(board));

      await tester.tap(navItem('/utilization/board'));
      await tester.pumpAndSettle();
      expect(router.state.uri.path, '/utilization/board');
      expect(
        tester.getSemantics(navItem('/utilization/board')),
        isSemantics(isSelected: true),
      );
      expect(
        tester.getSemantics(navItem('/utilization')),
        isNot(isSemantics(isSelected: true)),
      );
      handle.dispose();
    });

    // Story: navigation-gruppen: Budgetsteuerung als Unterpunkt
    testWidgets('Budgetsteuerung sits indented under Kunden', (tester) async {
      playRole('buero');
      await showShell(tester, 1280);
      final clients = tester.getTopLeft(inSidebar('Kunden')).dx;
      final budgets = tester.getTopLeft(inSidebar('Budgetsteuerung')).dx;
      expect(budgets, greaterThan(clients));
      expect(
        tester.getTopLeft(inSidebar('Budgetsteuerung')).dy,
        lessThan(tester.getTopLeft(inSidebar('Termine')).dy),
      );
      final entry = navEntries.singleWhere((e) => e.path == '/budgets');
      expect(entry.parent, '/clients');
      expect(
        navEntries.where((e) => e.parent == null && e.label == entry.label),
        isEmpty,
      );
    });

    // Story: navigation-gruppen: Zähler bleiben am Eintrag
    testWidgets('the counters stay on their entries', (tester) async {
      playRole('buero');
      final overdue = appState.invoices.where((i) => i.daysOverdue > 0);
      appState.invoices.removeWhere(
        (i) => i.daysOverdue > 0 && i != overdue.first,
      );
      expect(appState.pendingAbsences, 2);
      expect(appState.invoices.where((i) => i.daysOverdue > 0), hasLength(1));
      await showShell(tester, 1280);
      Finder badge(String path, String count) =>
          find.descendant(of: navItem(path), matching: find.text(count));
      expect(badge('/vacation', '2'), findsOne);
      expect(badge('/dunning', '1'), findsOne);
      expect(badge('/clients', '1'), findsNothing);
    });

    test(
      'paths, breadcrumbs and subtitles of the entries stay as they were',
      () {
        final byPath = {for (final e in navEntries) e.path: e};
        expect(byPath['/vacation']!.breadcrumb, 'Mitarbeiter › Urlaub');
        expect(byPath['/dashboard']!.breadcrumb, 'Übersicht');
        expect(byPath['/vacation']!.subtitle, 'Anträge, Salden und Kalender');
        expect(
          byPath['/budgets']!.subtitle,
          'Entlastungsbetrag, Verbrauch und Freigaben',
        );
        expect(
          byPath['/utilization/board']!.breadcrumb,
          'Mitarbeiter › Planungstafel',
        );
        expect(navEntries.map((e) => e.path).toSet(), hasLength(19));
      },
    );
  });

  group('Gruppen nach Rolle und Modul', () {
    // Story: navigation-gruppen: Teamleitung ohne Rechnungen
    testWidgets(
      'a team lead sees no Rechnungen, Monatsabrechnung or Mahnwesen',
      (tester) async {
        playRole('teamleitung');
        await showShell(tester, 1280);
        expect(
          sidebarOrder(tester, [
            'Abrechnung',
            'Tagesprüfung',
            'Unterschriften',
            'Monatsfreigabe',
            'Fahrtkosten',
            'Rechnungen',
            'Monatsabrechnung',
            'Mahnwesen',
            'Mitarbeiter',
          ]),
          [
            'Abrechnung',
            'Tagesprüfung',
            'Unterschriften',
            'Monatsfreigabe',
            'Fahrtkosten',
            'Mitarbeiter',
          ],
        );
      },
    );

    // Story: navigation-gruppen: Gruppe ohne sichtbaren Eintrag
    testWidgets('a group without a visible entry loses its heading', (
      tester,
    ) async {
      play(planner);
      await showShell(tester, 1280, location: '/employees');
      expect(inSidebar('Abrechnung'), findsNothing);
      expect(inSidebar('Kunde'), findsNothing);
      expect(inSidebar('Mitarbeiter'), findsOne);
      expect(inSidebar('Mitarbeitende'), findsOne);
      for (final label in [
        'Tagesprüfung',
        'Unterschriften',
        'Monatsfreigabe',
        'Rechnungen',
        'Monatsabrechnung',
        'Mahnwesen',
      ]) {
        expect(inSidebar(label), findsNothing, reason: label);
      }
    });

    // Story: navigation-gruppen: Modul Abrechnung abgeschaltet
    testWidgets('switching the module abrechnung off drops two entries', (
      tester,
    ) async {
      play(officeWithout(module: 'abrechnung'));
      await showShell(tester, 1280);
      expect(inSidebar('Budgetsteuerung'), findsNothing);
      expect(inSidebar('Monatsabrechnung'), findsNothing);
      // Rechnungen needs the permission rechnungen.lesen, which belongs to the
      // same module, so it leaves with it.
      expect(inSidebar('Rechnungen'), findsNothing);
      for (final label in [
        'Kunden',
        'Termine',
        'Tagesprüfung',
        'Mahnwesen',
        'Mitarbeitende',
        'Urlaub',
      ]) {
        expect(inSidebar(label), findsOne, reason: label);
      }
    });

    // Story: navigation-gruppen: Fahrtkosten ohne Modul Abrechnung
    testWidgets(
      'Fahrtkosten stays in Abrechnung without the module abrechnung',
      (tester) async {
        play(officeWithout(module: 'abrechnung'));
        await showShell(tester, 1280);
        expect(inSidebar('Fahrtkosten'), findsOne);
        expect(inSidebar('Abrechnung'), findsOne);
        expect(
          tester.getTopLeft(inSidebar('Abrechnung')).dy,
          lessThan(tester.getTopLeft(inSidebar('Fahrtkosten')).dy),
        );
        expect(
          tester.getTopLeft(inSidebar('Fahrtkosten')).dy,
          lessThan(tester.getTopLeft(inSidebar('Mitarbeiter')).dy),
        );
      },
    );

    test('Budgetsteuerung is a plain entry of Kunde when Kunden is hidden', () {
      final sections = navSectionsOf([
        for (final e in navEntries)
          if (e.path != '/clients') e,
      ]);
      final kunde = sections.singleWhere((s) => s.group == NavGroup.kunde);
      expect(
        [for (final e in kunde.entries) e.label],
        ['Budgetsteuerung', 'Kassen & Kostenträger', 'Termine'],
      );
      expect(kunde.indented(kunde.entries.first), isFalse);
    });

    test('Budgetsteuerung is indented while Kunden is visible', () {
      final kunde = navSectionsOf(navEntries)
          .singleWhere((s) => s.group == NavGroup.kunde);
      final budgets = kunde.entries.singleWhere((e) => e.path == '/budgets');
      expect(kunde.indented(budgets), isTrue);
    });
  });

  group('Aktiver Eintrag und Direktlinks', () {
    // Story: navigation-gruppen: Budgetsteuerung per Direktlink
    testWidgets('/budgets highlights Budgetsteuerung and opens Kunden', (
      tester,
    ) async {
      final handle = tester.ensureSemantics();
      playRole('buero');
      final router = await showRouter(tester, 1280, '/budgets');
      expect(router.state.uri.path, '/budgets');
      expect(
        find.text(
          'Jahreskonto ${DateTime.now().year} · '
          'Entlastungsbetrag und Verhinderungspflege im Blick',
        ),
        findsOne,
      );
      expect(
        tester.getSemantics(navItem('/budgets')),
        isSemantics(isSelected: true),
      );
      expect(
        tester.getSemantics(navItem('/clients')),
        isSemantics(isSelected: false, isExpanded: true),
      );
      expect(
        tester.getSemantics(navItem('/termine')),
        isSemantics(isSelected: false),
      );
      handle.dispose();
    });

    // Story: navigation-gruppen: Kundendetail hebt Kunden hervor
    testWidgets('a client detail highlights Kunden in the group Kunde', (
      tester,
    ) async {
      final handle = tester.ensureSemantics();
      playRole('buero');
      final router = await showRouter(tester, 1280, '/clients/c1');
      expect(router.state.uri.path, '/clients/c1');
      expect(inSidebar('Kunde'), findsOne);
      expect(
        tester.getSemantics(navItem('/clients')),
        isSemantics(isSelected: true),
      );
      expect(
        tester.getSemantics(navItem('/budgets')),
        isSemantics(isSelected: false),
      );
      handle.dispose();
    });
  });

  group('Gruppen bei schmaler Breite', () {
    // Story: navigation-gruppen: Schmale Seitenleiste
    testWidgets('the icon rail separates the groups with lines at 1000 px', (
      tester,
    ) async {
      playRole('buero');
      await showShell(tester, 1000);
      for (final heading in _groupHeadings) {
        expect(find.text(heading), findsNothing, reason: heading);
      }
      expect(find.byTooltip('Budgetsteuerung'), findsOne);
      for (final label in _officeSidebar.where(
        (l) => !_groupHeadings.contains(l),
      )) {
        expect(find.byTooltip(label), findsOne, reason: label);
      }
      double y(Finder f) => tester.getCenter(f).dy;
      final lines = find
          .descendant(
            of: find.byKey(const Key('sidebar')),
            matching: find.byType(Divider),
          )
          .evaluate()
          .map((e) => tester.getCenter(find.byWidget(e.widget)).dy)
          .toList();
      bool lineBetween(String above, String below) => lines.any(
        (dy) => dy > y(find.byTooltip(above)) && dy < y(find.byTooltip(below)),
      );
      expect(lineBetween('Termine', 'Tagesprüfung'), isTrue);
      expect(lineBetween('Mahnwesen', 'Mitarbeitende'), isTrue);
      expect(lineBetween('Kunden', 'Budgetsteuerung'), isFalse);
      expect(lineBetween('Tagesprüfung', 'Unterschriften'), isFalse);
    });

    testWidgets('the icon rail survives navigating between groups', (
      tester,
    ) async {
      playRole('buero');
      await showRouter(tester, 1000, '/dashboard');
      for (final label in ['Kunden', 'Mitarbeitende', 'Übersicht']) {
        await tester.tap(find.byTooltip(label));
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull, reason: label);
        expect(find.byTooltip(label), findsOne);
      }
    });

    // Story: navigation-gruppen: Schublade auf dem Handy
    testWidgets('the phone drawer shows the groups and closes on a tap', (
      tester,
    ) async {
      playRole('teamleitung');
      final router = await showRouter(tester, 320, '/dashboard');
      await tester.tap(find.byTooltip('Navigation'));
      await tester.pumpAndSettle();
      for (final heading in _groupHeadings) {
        expect(inSidebar(heading), findsOne, reason: heading);
      }
      expect(inSidebar('Rechnungen'), findsNothing);
      expect(tester.takeException(), isNull);

      await tester.tap(inSidebar('Urlaub'));
      await tester.pumpAndSettle();
      expect(router.state.uri.path, '/vacation');
      expect(find.byType(Drawer), findsNothing);
      expect(tester.takeException(), isNull);
    });
  });

  group('Vom Kunden zur Budgetsteuerung', () {
    for (final width in [320.0, 1280.0]) {
      final w = width.toInt();

      // Story: navigation-gruppen: Link auf der Kundenseite
      testWidgets(
        'the client page links to the budget of that client at $w px',
        (tester) async {
          playRole('buero');
          final router = await showRouter(
            tester,
            width,
            '/clients/c1?tab=budgets',
          );
          final link = find.text('Budgetsteuerung öffnen');
          await tester.ensureVisible(link);
          await tester.tap(link);
          await tester.pumpAndSettle();

          expect(router.state.uri.toString(), '/budgets?client=c1');
          expect(find.text('Anna Berger'), findsWidgets);
          expect(find.text('Helmut Krause'), findsNothing);
          expect(find.text('Kunde nicht gefunden'), findsNothing);

          await tester.tap(find.text('Alle Kunden'));
          await tester.pumpAndSettle();
          expect(find.text('Anna Berger'), findsWidgets);
          await showsRow(tester, 'Helmut Krause');
          expect(find.text('Helmut Krause'), findsWidgets);
          expect(tester.takeException(), isNull);
        },
      );

      // Story: navigation-gruppen: Kein Link ohne Recht
      testWidgets(
        'without the right to open /budgets the link is gone at $w px',
        (tester) async {
          play(officeWithout(module: 'abrechnung'));
          expect(mayOpen(appState.access, '/budgets'), isFalse);
          await showRouter(tester, width, '/clients/c1?tab=budgets');
          expect(find.text('Budget & Leistungen'), findsOne);
          expect(find.text('Budgetsteuerung öffnen'), findsNothing);
        },
      );

      // Story: navigation-gruppen: Unbekannte Kunden-ID
      testWidgets('an unknown client id shows everyone and a notice at $w px', (
        tester,
      ) async {
        playRole('buero');
        await showRouter(tester, width, '/budgets?client=unbekannt');
        expect(find.text('Kunde nicht gefunden'), findsOne);
        expect(find.text('Anna Berger'), findsWidgets);
        await showsRow(tester, 'Helmut Krause');
        expect(find.text('Helmut Krause'), findsWidgets);
        expect(tester.takeException(), isNull);
      });
    }
  });
}
