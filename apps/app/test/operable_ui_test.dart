import 'package:material_ui/material_ui.dart';
import 'package:flutter/semantics.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/palette/palette_panel.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/screens/termine.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'palette_test.dart' show openPaletteIn;
import 'support/palette_app.dart';

Future<void> _pumpAt(WidgetTester tester, double width, Widget page) async {
  tester.view.physicalSize = Size(width, 1400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  // The test font is wider than the app's.
  tester.platformDispatcher.textScaleFactorTestValue = 0.6;
  addTearDown(tester.platformDispatcher.clearAllTestValues);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(
        body: AnimatedBuilder(animation: appState, builder: (_, _) => page),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    playRole('office');
  });
  tearDown(() => playRole('office'));

  for (final width in [320.0, 1280.0]) {
    group('at ${width.toInt()} px', () {
      // Story: bedienbare-oberflaeche: Alle Einsätze eines Kunden
      testWidgets('the visit list of a client shows only its visits and the '
          'filter', (tester) async {
        final client = appState.clients.firstWhere(
          (c) => appState.visits.any((v) => !v.belongsTo(c)),
        );
        final others =
            appState.visits
                .where((v) => !v.belongsTo(client))
                .map((v) => v.clientName)
                .toSet()
              ..removeAll(
                appState.visits
                    .where((v) => v.belongsTo(client))
                    .map((v) => v.clientName),
              );
        expect(others, isNotEmpty);

        await _pumpAt(tester, width, TerminePage(clientId: client.id));

        expect(find.text('Kunde: ${client.name}'), findsOneWidget);
        for (final other in others) {
          expect(find.text(other), findsNothing);
        }
      });

      // Story: bedienbare-oberflaeche: Woche im Dienstplan wechseln
      testWidgets('the arrow right of "Heute" reads "Nächste Woche"', (
        tester,
      ) async {
        final semantics = tester.ensureSemantics();
        await _pumpAt(tester, width, const SchedulePage());

        final next = find.byTooltip('Nächste Woche');
        expect(next, findsOneWidget);
        final node = tester.getSemantics(next);
        expect(node.tooltip, 'Nächste Woche');
        expect(node.hasFlag(SemanticsFlag.isButton), isTrue);
        expect(
          tester.getCenter(next).dx,
          greaterThan(tester.getCenter(find.text('Heute')).dx),
        );
        expect(find.byTooltip('Vorherige Woche'), findsOneWidget);
        semantics.dispose();
      });
    });
  }

  group('header search', () {
    Future<SemanticsHandle> search(WidgetTester tester, String query) async {
      final semantics = tester.ensureSemantics();
      await pumpPaletteApp(tester);
      await openPaletteIn(tester);
      await tester.enterText(
        find.descendant(
          of: find.byType(PalettePanel),
          matching: find.byType(TextField),
        ),
        query,
      );
      await tester.pumpAndSettle();
      return semantics;
    }

    // Story: bedienbare-oberflaeche: Rechnung nach Nummer finden
    testWidgets('an invoice number leads to that invoice', (tester) async {
      final invoice = appState.invoices.first;
      final semantics = await search(tester, invoice.number);

      await tester.tap(find.bySemanticsLabel(RegExp('^Rechnungen: ')));
      await tester.pumpAndSettle();

      expect(find.byType(PalettePanel), findsNothing);
      expect(find.text('at /invoices/${invoice.id}'), findsOneWidget);
      semantics.dispose();
    });

    // Story: bedienbare-oberflaeche: Teamleitung sucht eine Rechnungsnummer
    testWidgets('a team lead finds no invoice by its number', (tester) async {
      playRole('teamlead');
      final invoice = appState.invoices.first;
      final semantics = await search(tester, invoice.number);

      expect(find.bySemanticsLabel(RegExp('^Rechnungen: ')), findsNothing);
      expect(
        find.text('Keine Treffer für „${invoice.number}“'),
        findsOneWidget,
      );
      semantics.dispose();
    });
  });
}
