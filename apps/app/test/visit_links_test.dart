import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/screens/termine.dart';
import 'package:nahbar/theme.dart';

import 'support/csv_capture.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() {
    original = demoSavingFiles().original;
  });
  tearDown(() => appState = original);

  /// Pumps [home] at `/start` and returns the URI the router last opened
  /// elsewhere.
  Future<ValueNotifier<Uri?>> pumpRouted(
    WidgetTester tester,
    Widget home,
  ) async {
    tester.view.physicalSize = const Size(1400, 1000);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    tester.platformDispatcher.textScaleFactorTestValue = 0.6;
    addTearDown(tester.platformDispatcher.clearAllTestValues);
    final opened = ValueNotifier<Uri?>(null);
    Widget landing(GoRouterState state) {
      opened.value = state.uri;
      return const SizedBox();
    }

    final router = GoRouter(
      initialLocation: '/start',
      routes: [
        GoRoute(
          path: '/start',
          builder: (_, _) => Scaffold(body: home),
        ),
        GoRoute(path: '/visits/:id', builder: (_, s) => landing(s)),
        GoRoute(path: '/termine', builder: (_, s) => landing(s)),
      ],
    );
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();
    return opened;
  }

  testWidgets('"Alle anzeigen" opens the visits of the client', (tester) async {
    final client = appState.clients.first;
    final opened = await pumpRouted(
      tester,
      ClientDetailPage(clientId: client.id),
    );

    await tester.tap(find.text('Alle anzeigen'));
    await tester.pumpAndSettle();

    expect(opened.value?.path, '/termine');
    expect(opened.value?.queryParameters, {'client': client.id});
  });

  testWidgets('the appointment list narrows to one client', (tester) async {
    final client = appState.clients.first;
    await pumpRouted(tester, TerminePage(clientId: client.id));

    expect(find.text('Kunde: ${client.name}'), findsOneWidget);
    expect(find.textContaining(appState.visits.first.address), findsOneWidget);
    expect(find.text(appState.visits[1].clientName), findsNothing);
  });
}
