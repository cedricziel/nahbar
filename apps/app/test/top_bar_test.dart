import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/shell.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    appState.openDemo();
  });

  Future<GoRouter> showShell(WidgetTester tester) async {
    tester.view.physicalSize = const Size(1400, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = GoRouter(
      initialLocation: '/dashboard',
      routes: [
        GoRoute(path: '/login', builder: (_, _) => const Text('Login')),
        ShellRoute(
          builder: (_, state, child) =>
              AdminShell(location: state.uri.path, child: child),
          routes: [
            for (final path in ['/dashboard', '/vacation', '/settings'])
              GoRoute(path: path, builder: (_, _) => Text('Seite $path')),
          ],
        ),
      ],
    );
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();
    return router;
  }

  testWidgets('the sync button sends the waiting captures', (tester) async {
    await showShell(tester);
    expect(appState.pendingSync, greaterThan(0));

    await tester.tap(find.byTooltip('Jetzt synchronisieren'));
    await tester.pumpAndSettle();

    expect(appState.pendingSync, 0);
    expect(find.text('Alles synchronisiert'), findsOne);
  });

  testWidgets('a notification about open requests leads to the vacation page', (
    tester,
  ) async {
    final open = appState.pendingAbsences;
    expect(open, greaterThan(0));
    final router = await showShell(tester);

    await tester.tap(find.byTooltip('Benachrichtigungen'));
    await tester.pumpAndSettle();
    await tester.tap(find.textContaining('Urlaubsantr'));
    await tester.pumpAndSettle();

    expect(router.state.uri.path, '/vacation');
  });

  testWidgets('the avatar opens the account menu', (tester) async {
    final router = await showShell(tester);

    await tester.tap(find.byTooltip('Konto'));
    await tester.pumpAndSettle();
    expect(find.text(appState.userName), findsWidgets);
    await tester.tap(find.text('Einstellungen').last);
    await tester.pumpAndSettle();
    expect(router.state.uri.path, '/settings');

    await tester.tap(find.byTooltip('Konto'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Abmelden').last);
    // Signing out deletes device files through real I/O.
    await tester.runAsync(() async {
      final deadline = DateTime.now().add(const Duration(seconds: 5));
      while (router.state.uri.path != '/login' &&
          DateTime.now().isBefore(deadline)) {
        await Future<void>.delayed(const Duration(milliseconds: 20));
      }
    });
    await tester.pumpAndSettle();
    expect(router.state.uri.path, '/login');
  });
}
