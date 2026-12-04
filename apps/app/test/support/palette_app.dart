import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/palette/palette_panel.dart';
import 'package:nahbar/theme.dart';

void playRole(String access) =>
    appState.openDemo(name: 'Test Person', demoRole: access, access: access);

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
      ...routeRoles.keys.where((p) => p != '/field'),
    ])
      GoRoute(
        path: path,
        builder: (context, state) => Scaffold(
          body: Column(
            children: [
              Text('at ${state.uri}'),
              const TextField(key: Key('page-field')),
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
    ),
  );
  await tester.pumpAndSettle();
  return router;
}

String locationOf(GoRouter router) => router.state.uri.toString();
