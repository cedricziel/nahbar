import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/screens/client_home.dart';
import 'package:nahbar/screens/shell.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

const officeMenu = [
  'Übersicht',
  'Chat',
  'Kunden',
  'Budgetsteuerung',
  'Kassen & Kostenträger',
  'Termine',
  'Tagesprüfung',
  'Unterschriften',
  'Monatsfreigabe',
  'Fahrtkosten',
  'Rechnungen',
  'Monatsabrechnung',
  'Mahnwesen',
  'Mitarbeitende',
  'Dienstplan',
  'Planungstafel',
  'Auslastung',
  'Urlaub',
  'Assistent',
  'Einstellungen',
];

const teamleadMenu = [
  'Übersicht',
  'Chat',
  'Kunden',
  'Budgetsteuerung',
  'Kassen & Kostenträger',
  'Termine',
  'Tagesprüfung',
  'Unterschriften',
  'Monatsfreigabe',
  'Fahrtkosten',
  'Mitarbeitende',
  'Dienstplan',
  'Planungstafel',
  'Auslastung',
  'Urlaub',
  'Assistent',
  'Einstellungen',
];

/// The shell under test runs the demo, which has no chat.
Iterable<String> inDemo(List<String> menu) =>
    menu.where((label) => label != 'Chat');

void play(Access access) =>
    appState.openDemo(name: 'Test Person', demoRole: 'Test', access: access);

void playRole(String role) => play(Access.systemRole(role));

/// The billing clerk of the spec: invoices only, no schedule.
final billingClerk = Access.fromJson(const {
  'kind': 'personal',
  'roles': [
    {'key': 'abrechnung', 'name': 'Abrechnung', 'system': false},
  ],
  'permissions': ['rechnungen.lesen:alle', 'rechnungen.ausstellen'],
  'modules': ['kern', 'einsaetze', 'abrechnung', 'mahnwesen'],
});

/// The office of a tenant that switched dunning off.
final officeWithoutDunning = Access.fromJson({
  'kind': 'personal',
  'permissions': permissionModules.keys.toList(),
  'modules': allModules.where((m) => m != 'mahnwesen').toList(),
});

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));
  tearDown(() => playRole('buero'));

  group('menu per role', () {
    for (final (role, menu) in [
      ('buero', officeMenu),
      ('pdl', officeMenu),
      ('teamleitung', teamleadMenu),
      // Carers live in the field app; chat is the one desk page they may open.
      ('betreuungskraft', const ['Chat']),
      ('kunde', const <String>[]),
    ]) {
      test('$role sees ${menu.length} entries', () {
        expect(
          navEntriesFor(Access.systemRole(role)).map((e) => e.label),
          menu,
        );
      });
    }

    test('a custom billing role sees only Rechnungen', () {
      expect(navEntriesFor(billingClerk).map((e) => e.label), ['Rechnungen']);
    });

    // Story: module-und-berechtigungen: Menü nach Rechten
    test(
      'a custom role without billing rights sees no Rechnungen or Mahnwesen',
      () {
        final planner = Access.fromJson(const {
          'kind': 'personal',
          'roles': [
            {'key': 'planung', 'name': 'Planung', 'system': false},
          ],
          'permissions': ['dienstplan.lesen:alle', 'einsaetze.lesen:alle'],
          'modules': ['kern', 'einsaetze', 'abrechnung', 'mahnwesen'],
        });
        final labels = navEntriesFor(planner).map((e) => e.label);
        expect(labels, ['Termine']);
        expect(labels, isNot(contains('Rechnungen')));
        expect(labels, isNot(contains('Mahnwesen')));
        expect(redirectFor(planner, '/invoices'), homeFor(planner));
        expect(redirectFor(planner, '/invoices'), isNotNull);
      },
    );

    test('a switched-off module drops its entry', () {
      expect(
        navEntriesFor(officeWithoutDunning).map((e) => e.label),
        officeMenu.where((label) => label != 'Mahnwesen'),
      );
    });

    Future<void> showShell(WidgetTester tester, double width) async {
      tester.view.physicalSize = Size(width, 1800);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: const AdminShell(location: '/dashboard', child: SizedBox()),
        ),
      );
    }

    testWidgets('the wide sidebar hides billing from a team lead', (
      tester,
    ) async {
      playRole('teamleitung');
      await showShell(tester, 1400);
      for (final label in inDemo(teamleadMenu)) {
        expect(find.text(label), findsWidgets, reason: label);
      }
      expect(find.text('Rechnungen'), findsNothing);
      expect(find.text('Mahnwesen'), findsNothing);
    });

    testWidgets('the icon rail names the same entries in tooltips', (
      tester,
    ) async {
      playRole('teamleitung');
      await showShell(tester, 1000);
      for (final label in inDemo(teamleadMenu)) {
        expect(find.byTooltip(label), findsOne, reason: label);
      }
      expect(find.byTooltip('Rechnungen'), findsNothing);
    });

    testWidgets('the drawer on a phone lists the office entries', (
      tester,
    ) async {
      playRole('buero');
      await showShell(tester, 360);
      await tester.tap(find.byTooltip('Navigation'));
      await tester.pumpAndSettle();
      for (final label in inDemo(officeMenu)) {
        expect(find.text(label), findsWidgets, reason: label);
      }
    });
  });

  group('redirect', () {
    for (final (role, path, home) in [
      ('teamleitung', '/invoices', '/dashboard'),
      ('teamleitung', '/dunning', '/dashboard'),
      ('kunde', '/dashboard', '/betreuung'),
      ('kunde', '/employees', '/betreuung'),
      ('kunde', '/invoices/inv0', '/betreuung'),
      ('betreuungskraft', '/clients', '/field'),
      ('betreuungskraft', '/month-release', '/field'),
      ('kunde', '/month-release', '/betreuung'),
      ('buero', '/betreuung', '/dashboard'),
      ('pdl', '/settings/webhooks/w1', '/dashboard'),
      ('teamleitung', '/settings/webhooks/w1', '/dashboard'),
      ('betreuungskraft', '/settings/webhooks/w1', '/field'),
    ]) {
      test('$role opening $path lands on $home', () {
        expect(redirectFor(Access.systemRole(role), path), home);
      });
    }

    for (final (role, path) in [
      ('buero', '/dunning'),
      ('pdl', '/invoices/inv0'),
      ('teamleitung', '/schedule'),
      ('betreuungskraft', '/visits/v1'),
      ('kunde', '/betreuung'),
      ('kunde', '/login'),
      ('buero', '/settings/webhooks/w1'),
      ('pdl', '/settings'),
    ]) {
      test('$role may open $path', () {
        expect(redirectFor(Access.systemRole(role), path), isNull);
      });
    }

    // Story: rollenbasierte-navigation: Kunde folgt einem Link auf Mitarbeitende
    for (final path in ['/employees', '/dashboard']) {
      testWidgets('a client deep link to $path shows Meine Betreuung', (
        tester,
      ) async {
        playRole('kunde');
        final router = createRouter(path);
        addTearDown(router.dispose);
        await tester.pumpWidget(
          MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
        );
        await tester.pumpAndSettle();
        expect(router.state.uri.path, '/betreuung');
        expect(find.byType(ClientHomePage), findsOne);
        expect(find.text('Hallo Anna'), findsOne);
        expect(find.byType(AdminShell), findsNothing);
      });
    }

    for (final width in [320.0, 1280.0]) {
      // Story: reporting: Feldkraft öffnet Dashboard
      testWidgets('a field worker opening the dashboard gets the own day and '
          'week at $width px', (tester) async {
        playRole('betreuungskraft');
        tester.view.physicalSize = Size(width, 900);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        final router = createRouter('/dashboard');
        addTearDown(router.dispose);
        await tester.pumpWidget(
          MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
        );
        await tester.pumpAndSettle();

        expect(router.state.uri.path, '/field');
        expect(find.text('Heute'), findsWidgets);
        expect(find.text('Woche'), findsWidgets);
        expect(find.byType(AdminShell), findsNothing);
        expect(find.text('Aktive Kunden'), findsNothing);
      });
    }

    test('a custom billing role starts on Rechnungen', () {
      expect(homeFor(billingClerk), '/invoices');
      expect(redirectFor(billingClerk, '/schedule'), '/invoices');
      expect(redirectFor(billingClerk, '/dunning'), '/invoices');
      expect(redirectFor(billingClerk, '/invoices/inv0'), isNull);
    });

    test('a switched-off module closes its pages', () {
      expect(redirectFor(officeWithoutDunning, '/dunning'), '/dashboard');
      expect(redirectFor(officeWithoutDunning, '/invoices'), isNull);
    });

    testWidgets('a billing role opening /schedule on a phone sees Rechnungen', (
      tester,
    ) async {
      tester.view.physicalSize = const Size(320, 800);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      play(billingClerk);
      final router = createRouter('/schedule');
      addTearDown(router.dispose);
      await tester.pumpWidget(
        MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
      );
      await tester.pumpAndSettle();
      expect(router.state.uri.path, '/invoices');
      await tester.tap(find.byTooltip('Navigation'));
      await tester.pumpAndSettle();
      expect(find.text('Rechnungen'), findsWidgets);
      expect(find.text('Dienstplan'), findsNothing);
      expect(find.text('Mahnwesen'), findsNothing);
    });

    testWidgets('the phone drawer hides a switched-off module', (tester) async {
      tester.view.physicalSize = const Size(320, 800);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      play(officeWithoutDunning);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: const AdminShell(location: '/dashboard', child: SizedBox()),
        ),
      );
      await tester.tap(find.byTooltip('Navigation'));
      await tester.pumpAndSettle();
      expect(find.text('Rechnungen'), findsWidgets);
      expect(find.text('Mahnwesen'), findsNothing);
    });
  });
}
