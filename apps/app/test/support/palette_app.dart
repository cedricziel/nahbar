import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/filter_bar.dart';
import 'package:nahbar/palette/palette_host.dart';
import 'package:nahbar/theme.dart';

/// Plays the system role behind a legacy role name such as `teamlead`.
void playRole(String role) => appState.openDemo(
  name: 'Test Person',
  demoRole: role,
  access: Access.systemRole(legacyRoleKeys[role]!),
);

/// A router whose pages only show their location, so tests see where the
/// palette sent them.
GoRouter fakeRouter(String initial) => GoRouter(
  initialLocation: initial,
  routes: [
    for (final path in [
      '/login',
      '/field',
      '/dashboard',
      '/clients/:id',
      '/visits/:id',
      '/invoices/:id',
      ...pageAccess.keys.where((p) => p != '/field'),
    ])
      GoRoute(
        path: path,
        builder: (context, state) => Scaffold(
          body: Column(
            children: [
              Text('at ${state.uri}'),
              const TextField(key: Key('page-field')),
              if (path == '/clients')
                FilterSearchField(hint: 'Name', onChanged: (_) {}),
              Builder(
                builder: (context) => TextButton(
                  onPressed: () => openPalette(context),
                  child: const Text('open palette'),
                ),
              ),
            ],
          ),
        ),
      ),
  ],
);

Future<GoRouter> pumpPaletteApp(
  WidgetTester tester, {
  String at = '/dashboard',
}) async {
  final router = fakeRouter(at);
  await tester.pumpWidget(
    MaterialApp.router(
      theme: buildNahbarTheme(),
      routerConfig: router,
      builder: (context, child) =>
          PaletteHost(router: router, child: child ?? const SizedBox()),
    ),
  );
  await tester.pumpAndSettle();
  return router;
}

String locationOf(GoRouter router) => router.state.uri.toString();
