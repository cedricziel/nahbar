import 'package:flutter/material.dart';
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
  'Termine',
  'Kunden',
  'Budgetsteuerung',
  'Mitarbeitende',
  'Dienstplan',
  'Auslastung',
  'Urlaub',
  'Rechnungen',
  'Mahnwesen',
  'Fahrtkosten',
  'Einstellungen',
  'Assistent',
];

const teamleadMenu = [
  'Übersicht',
  'Termine',
  'Kunden',
  'Budgetsteuerung',
  'Mitarbeitende',
  'Dienstplan',
  'Auslastung',
  'Urlaub',
  'Fahrtkosten',
  'Einstellungen',
  'Assistent',
];

void playRole(String access) =>
    appState.openDemo(name: 'Test Person', demoRole: access, access: access);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));
  tearDown(() => playRole('office'));

  group('menu per role', () {
    for (final (role, menu) in [
      ('office', officeMenu),
      ('pdl', officeMenu),
      ('teamlead', teamleadMenu),
      ('field', const <String>[]),
      ('client', const <String>[]),
    ]) {
      test('$role sees ${menu.length} entries', () {
        expect(navEntriesFor(role).map((e) => e.label), menu);
      });
    }

    Future<void> showShell(WidgetTester tester, double width) async {
      tester.view.physicalSize = Size(width, 900);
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
      playRole('teamlead');
      await showShell(tester, 1400);
      for (final label in teamleadMenu) {
        expect(find.text(label), findsWidgets, reason: label);
      }
      expect(find.text('Rechnungen'), findsNothing);
      expect(find.text('Mahnwesen'), findsNothing);
    });

    testWidgets('the icon rail names the same entries in tooltips', (
      tester,
    ) async {
      playRole('teamlead');
      await showShell(tester, 1000);
      for (final label in teamleadMenu) {
        expect(find.byTooltip(label), findsOne, reason: label);
      }
      expect(find.byTooltip('Rechnungen'), findsNothing);
    });

    testWidgets('the drawer on a phone lists the office entries', (
      tester,
    ) async {
      playRole('office');
      await showShell(tester, 360);
      await tester.tap(find.byTooltip('Navigation'));
      await tester.pumpAndSettle();
      for (final label in officeMenu) {
        expect(find.text(label), findsWidgets, reason: label);
      }
    });
  });

  group('redirect', () {
    for (final (role, path, home) in [
      ('teamlead', '/invoices', '/dashboard'),
      ('teamlead', '/dunning', '/dashboard'),
      ('client', '/dashboard', '/betreuung'),
      ('client', '/employees', '/betreuung'),
      ('client', '/invoices/inv0', '/betreuung'),
      ('field', '/clients', '/field'),
      ('office', '/betreuung', '/dashboard'),
      ('pdl', '/settings/webhooks/w1', '/dashboard'),
      ('teamlead', '/settings/webhooks/w1', '/dashboard'),
      ('field', '/settings/webhooks/w1', '/field'),
    ]) {
      test('$role opening $path lands on $home', () {
        expect(redirectFor(role, path), home);
      });
    }

    for (final (role, path) in [
      ('office', '/dunning'),
      ('pdl', '/invoices/inv0'),
      ('teamlead', '/schedule'),
      ('field', '/visits/v1'),
      ('client', '/betreuung'),
      ('client', '/login'),
      ('office', '/settings/webhooks/w1'),
      ('pdl', '/settings'),
    ]) {
      test('$role may open $path', () {
        expect(redirectFor(role, path), isNull);
      });
    }

    testWidgets('a client deep link to the dashboard shows Meine Betreuung', (
      tester,
    ) async {
      playRole('client');
      final router = createRouter('/dashboard');
      addTearDown(router.dispose);
      await tester.pumpWidget(
        MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
      );
      await tester.pumpAndSettle();
      expect(router.state.uri.path, '/betreuung');
      expect(find.byType(ClientHomePage), findsOne);
      expect(find.byType(AdminShell), findsNothing);
    });
  });
}
