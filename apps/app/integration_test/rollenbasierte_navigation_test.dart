import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/router.dart';

import 'story.dart';

void main() {
  setUpStories();

  String location() => appRouter.routerDelegate.currentConfiguration.uri.path;

  // Story: rollenbasierte-navigation: Kunde meldet sich an
  testWidgets('Kunde meldet sich an', (tester) async {
    await signIn(tester, 'kunde@matthias.de');
    await pumpUntilFound(tester, find.text('Meine Betreuung'));
    expect(location(), '/betreuung');
  });

  // Story: rollenbasierte-navigation: Teamleitung öffnet das Menü
  testWidgets('Teamleitung öffnet das Menü', (tester) async {
    tester.view.physicalSize = const Size(360, 800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await signIn(tester, 'team@matthias.de');
    await pumpUntilFound(tester, find.byTooltip('Navigation'));
    await tester.tap(find.byTooltip('Navigation'));
    await tester.pumpAndSettle();

    Finder inMenu(String label) =>
        find.descendant(of: find.byType(Drawer), matching: find.text(label));
    expect(inMenu('Kunden'), findsOne);
    expect(inMenu('Rechnungen'), findsNothing);
    expect(inMenu('Mahnwesen'), findsNothing);
  });

  // Story: rollenbasierte-navigation: Teamleitung folgt einem Link auf Rechnungen
  testWidgets('Teamleitung folgt einem Link auf Rechnungen', (tester) async {
    await signIn(tester, 'team@matthias.de');
    appRouter.go('/invoices');
    await pumpUntil(tester, () => location() == '/dashboard', 'redirect');
    expect(location(), '/dashboard');
  });

  // Journey of the change fahrtkosten-bei-freigabe: office and team lead find
  // Fahrtkosten right after Monatsfreigabe in the phone menu and open /travel.
  for (final (who, email) in [
    ('Büro', 'demo@matthias.de'),
    ('Teamleitung', 'team@matthias.de'),
  ]) {
    testWidgets('fahrtkosten bei der Freigabe: $who', (tester) async {
      tester.view.physicalSize = const Size(360, 800);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await signIn(tester, email);
      await pumpUntilFound(tester, find.byTooltip('Navigation'));
      await tester.tap(find.byTooltip('Navigation'));
      await tester.pumpAndSettle();

      Finder inMenu(String label) =>
          find.descendant(of: find.byType(Drawer), matching: find.text(label));
      expect(
        tester.getTopLeft(inMenu('Monatsfreigabe')).dy,
        lessThan(tester.getTopLeft(inMenu('Fahrtkosten')).dy),
      );
      final next = who == 'Büro' ? 'Rechnungen' : 'Mitarbeitende';
      expect(
        tester.getTopLeft(inMenu('Fahrtkosten')).dy,
        lessThan(tester.getTopLeft(inMenu(next)).dy),
      );

      await tester.tap(inMenu('Fahrtkosten'));
      await pumpUntil(tester, () => location() == '/travel', '/travel');
      expect(location(), '/travel');
    });
  }
}
