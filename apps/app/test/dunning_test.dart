import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/dunning.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  for (final width in [320.0, 1280.0]) {
    testWidgets(
      'demo dunning page escalates an invoice at ${width.toInt()} px',
      (tester) async {
        tester.view.physicalSize = Size(width, 1600);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        final item = appState.dunningItems.first;
        final invoice = appState.invoices.firstWhere(
          (i) => i.id == item.invoiceId,
        );
        invoice.dunningLevel = 0;

        await tester.pumpWidget(
          const MaterialApp(home: Scaffold(body: DunningPage())),
        );
        expect(find.text('Mahnwesen'), findsOneWidget);
        expect(tester.takeException(), isNull);

        final button = find.widgetWithText(TextButton, 'Mahnung').first;
        await tester.ensureVisible(button);
        await tester.tap(button);
        await tester.pumpAndSettle();
        expect(
          find.textContaining('Nächste Stufe: Erinnerung'),
          findsOneWidget,
        );

        await tester.tap(find.text('Mahnung erstellen'));
        await tester.pumpAndSettle();

        expect(invoice.dunningLevel, 1);
        expect(find.textContaining('erstellt.'), findsOneWidget);
        expect(tester.takeException(), isNull);
      },
    );
  }
}
