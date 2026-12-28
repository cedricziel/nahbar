import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/screens/shell.dart';

import 'story.dart';

/// Vertical order of the sidebar entries among [labels].
List<String> sidebarOrder(WidgetTester tester, List<String> labels) {
  final found = <(String, double)>[
    for (final label in labels)
      for (final e
          in find
              .descendant(
                of: find.byKey(const Key('sidebar')),
                matching: find.text(label),
              )
              .evaluate())
        (label, tester.getTopLeft(find.byWidget(e.widget)).dy),
  ]..sort((a, b) => a.$2.compareTo(b.$2));
  return [for (final (label, _) in found) label];
}

void main() {
  setUpStories();

  String location() => appRouter.routerDelegate.currentConfiguration.uri.path;

  void wide(WidgetTester tester) {
    tester.view.physicalSize = const Size(1280, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
  }

  // Story: navigation-gruppen: Fahrtkosten bei der Freigabe
  testWidgets('Fahrtkosten bei der Freigabe', (tester) async {
    wide(tester);
    await signIn(tester, 'demo@matthias.de');
    await pumpUntilFound(tester, find.byKey(const Key('sidebar')));

    expect(
      sidebarOrder(tester, ['Monatsfreigabe', 'Fahrtkosten', 'Rechnungen']),
      ['Monatsfreigabe', 'Fahrtkosten', 'Rechnungen'],
    );
    final mitarbeiter = navSectionsOf(navEntries)
        .singleWhere((s) => s.group == NavGroup.mitarbeiter);
    expect(mitarbeiter.entries.last.label, 'Urlaub');

    await tester.tap(find.byKey(const ValueKey('nav:/travel')));
    await pumpUntil(tester, () => location() == '/travel', '/travel');
    expect(location(), '/travel');
  });

  // Story: navigation-gruppen: Fahrtkosten ohne Modul Abrechnung
  testWidgets('Fahrtkosten ohne Modul Abrechnung', (tester) async {
    wide(tester);
    final api = await storyApi('demo@matthias.de');
    // Dunning and the accounting export need „abrechnung“, so they go first.
    const dependents = ['buchhaltungsexport', 'mahnwesen', 'abrechnung'];
    final enabled = {for (final m in await api.modules()) m.key: m.enabled};
    final switchedOff = [
      for (final key in dependents)
        if (enabled[key] ?? false) key,
    ];
    addTearDown(() async {
      for (final key in switchedOff.reversed) {
        await api.switchModule(key, enabled: true);
      }
    });
    for (final key in switchedOff) {
      await api.switchModule(key, enabled: false);
    }

    await signIn(tester, 'demo@matthias.de');
    await pumpUntilFound(tester, find.byKey(const Key('sidebar')));

    Finder inSidebar(String label) => find.descendant(
      of: find.byKey(const Key('sidebar')),
      matching: find.text(label),
    );
    expect(inSidebar('Abrechnung'), findsOne);
    expect(inSidebar('Fahrtkosten'), findsOne);
    expect(inSidebar('Monatsabrechnung'), findsNothing);
    expect(sidebarOrder(tester, ['Monatsfreigabe', 'Fahrtkosten', 'Urlaub']), [
      'Monatsfreigabe',
      'Fahrtkosten',
      'Urlaub',
    ]);
  });
}
