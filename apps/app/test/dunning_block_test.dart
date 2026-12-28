import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/dunning.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  for (final width in [320.0, 1280.0]) {
    final w = width.toInt();

    void size(WidgetTester tester) {
      tester.view.physicalSize = Size(width, 2400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
    }

    // Story: mahnsperre: Rechnung in Klärung mit der Pflegekasse
    // Story: mahnsperre: Mahnliste ohne gesperrte Rechnungen
    testWidgets('the list marks a blocked invoice and filters it at $w px', (
      tester,
    ) async {
      size(tester);
      final items = appState.dunningItems;
      final blocked = appState.invoices.firstWhere(
        (i) => i.id == items.first.invoiceId,
      );
      blocked.dunningBlock = DunningBlock(
        reason: 'Klärung mit der Pflegekasse',
        until: DateTime(2027, 1, 31),
      );
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: const Scaffold(body: DunningPage()),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Mahnsperre bis 31.01.2027'), findsOneWidget);
      expect(find.text('Klärung mit der Pflegekasse'), findsNothing);

      await tester.tap(find.text('Nicht gesperrt'));
      await tester.pumpAndSettle();
      expect(find.text('Mahnsperre bis 31.01.2027'), findsNothing);
      expect(find.text(items.first.number), findsNothing);

      await tester.tap(find.text('Gesperrt'));
      await tester.pumpAndSettle();
      expect(find.text('Mahnsperre bis 31.01.2027'), findsOneWidget);
      expect(find.text(items.first.number), findsOneWidget);

      await tester.tap(find.widgetWithText(StatusChip, 'Alle'));
      await tester.pumpAndSettle();
      expect(find.text('Mahnsperre bis 31.01.2027'), findsOneWidget);
      expect(find.text(items.first.number), findsOneWidget);
      expect(tester.takeException(), isNull);
      blocked.dunningBlock = null;
    });

    // Story: mahnsperre: Mahnung trotz Sperre
    testWidgets('a blocked invoice cannot be dunned at $w px', (tester) async {
      size(tester);
      final item = appState.dunningItems.first;
      final blocked = appState.invoices.firstWhere(
        (i) => i.id == item.invoiceId,
      );
      blocked.dunningLevel = 0;
      blocked.dunningBlock = const DunningBlock(reason: 'Klärung');
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: const Scaffold(body: DunningPage()),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Mahnsperre'), findsOneWidget);
      final button = find.widgetWithText(TextButton, item.actionLabel).first;
      expect(tester.widget<TextButton>(button).onPressed, isNull);
      blocked.dunningBlock = null;
    });

    // Story: mahnsperre: Sperre ohne Grund
    testWidgets('the invoice view sets and lifts a block at $w px', (
      tester,
    ) async {
      size(tester);
      final invoice = appState.invoices.firstWhere(
        (i) => i.status == 'issued' && i.openCents > 0,
      );
      invoice.dunningBlock = null;
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: InvoiceDetailPage(invoiceId: invoice.id, state: appState),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(PopupMenuButton<String>).last);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Mahnsperre setzen').last);
      await tester.pumpAndSettle();

      await tester.tap(find.text('Sperren'));
      await tester.pumpAndSettle();
      expect(
        find.text('Bitte einen Grund für die Mahnsperre angeben.'),
        findsOneWidget,
      );
      expect(invoice.dunningBlock, isNull);

      await tester.enterText(
        find.widgetWithText(TextField, 'Grund der Mahnsperre'),
        'Klärung mit der Pflegekasse',
      );
      await tester.tap(find.text('Sperren'));
      await tester.pumpAndSettle();
      expect(invoice.dunningBlocked, isTrue);
      expect(
        find.textContaining('Mahnsperre: Klärung mit der Pflegekasse'),
        findsOneWidget,
      );

      await tester.tap(find.byType(PopupMenuButton<String>).last);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Mahnsperre aufheben').last);
      await tester.pumpAndSettle();
      expect(invoice.dunningBlock, isNull);
      expect(find.textContaining('Mahnsperre:'), findsNothing);
      expect(tester.takeException(), isNull);
    });
  }
}
