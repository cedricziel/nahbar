import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/client_home.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

void playClient() => appState.openDemo(
  name: 'Anna Berger',
  demoRole: 'Kunde',
  access: Access.systemRole('kunde'),
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));
  tearDown(() => appState.openDemo());

  group('Meine Betreuung', () {
    for (final width in [320.0, 1280.0]) {
      testWidgets('shows visits, budget and invoices at ${width}px', (
        tester,
      ) async {
        tester.view.physicalSize = Size(width, 2400);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        playClient();
        await tester.pumpWidget(
          MaterialApp(theme: buildNahbarTheme(), home: const ClientHomePage()),
        );

        expect(find.text('Hallo Anna'), findsOne);
        expect(find.text('Entlastungsbetrag'), findsOne);
        expect(find.textContaining('verfügbar'), findsOne);
        expect(find.text('Nächste Termine'), findsOne);
        expect(find.text('Vergangene Termine'), findsOne);
        expect(find.text('Rechnungen'), findsOne);
        expect(find.textContaining('mit Sabine'), findsWidgets);
        expect(find.textContaining('Vogt'), findsNothing);
        expect(find.byTooltip('PDF herunterladen'), findsWidgets);
        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('lists only the visits of the own client', (tester) async {
      playClient();
      final names = appState.ownVisits.map((v) => v.clientName).toSet();
      expect(names, {'Anna Berger'});
      expect(appState.ownInvoices.map((i) => i.clientName).toSet(), {
        'Anna Berger',
      });
    });
  });
}
