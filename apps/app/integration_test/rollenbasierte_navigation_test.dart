import 'package:flutter/material.dart';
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
}
