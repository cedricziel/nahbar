import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/screens/field.dart';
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

  testWidgets('"Details" on a field visit card opens the visit', (
    tester,
  ) async {
    final done = appState.visits.firstWhere((v) => v.status == 'completed');
    final opened = await pumpRouted(tester, const FieldShell());

    await tester.tap(find.text('Details').first);
    await tester.pumpAndSettle();

    expect(opened.value?.path, '/visits/${done.id}');
  });

  testWidgets('the arrow of an appointment opens the visit', (tester) async {
    final opened = await pumpRouted(tester, const TerminePage());
    final visit = appState.visits.first;

    await tester.tap(find.byTooltip('Einsatz öffnen').first);
    await tester.pumpAndSettle();

    expect(opened.value?.path, '/visits/${visit.id}');
  });

  testWidgets('the appointment list narrows to one client', (tester) async {
    final client = appState.clients.first;
    await pumpRouted(tester, TerminePage(clientId: client.id));

    expect(find.text('Kunde: ${client.name}'), findsOneWidget);
    expect(find.byTooltip('Einsatz öffnen'), findsOneWidget);
    expect(find.text(appState.clients[1].name), findsNothing);
  });
}
