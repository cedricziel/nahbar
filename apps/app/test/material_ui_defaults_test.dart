import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/theme.dart';

void main() {
  testWidgets('a route change shows the new page without a transition', (
    tester,
  ) async {
    final router = GoRouter(
      initialLocation: '/a',
      routes: [
        GoRoute(path: '/a', builder: (_, _) => const Text('Seite A')),
        GoRoute(path: '/b', builder: (_, _) => const Text('Seite B')),
      ],
    );
    addTearDown(router.dispose);
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();

    router.go('/b');
    await tester.pump();
    await tester.pump();

    expect(find.text('Seite A'), findsNothing);
    expect(find.text('Seite B'), findsOne);
    expect(tester.hasRunningAnimations, isFalse);
  }, variant: TargetPlatformVariant.all());

  for (final brightness in Brightness.values) {
    testWidgets('dialogs and the drawer dim the page by 54 % in '
        '${brightness.name}', (tester) async {
      final scaffold = GlobalKey<ScaffoldState>();
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(brightness),
          home: Scaffold(
            key: scaffold,
            drawer: const Drawer(),
            body: const Text('Seite'),
          ),
        ),
      );

      scaffold.currentState!.openDrawer();
      await tester.pumpAndSettle();
      expect(
        find.byWidgetPredicate(
          (w) => w is ColoredBox && w.color == Colors.black54,
        ),
        findsOne,
      );
      scaffold.currentState!.closeDrawer();
      await tester.pumpAndSettle();

      showDialog<void>(
        context: scaffold.currentContext!,
        builder: (_) => const AlertDialog(content: Text('Dialog')),
      );
      await tester.pumpAndSettle();
      expect(
        tester.widgetList<ModalBarrier>(find.byType(ModalBarrier)).last.color,
        Colors.black54,
      );
    });
  }
}
