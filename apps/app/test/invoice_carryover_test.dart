import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/theme.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Invoice partlyPaid() {
    final invoice = appState.invoices.firstWhere(
      (i) => i.status == 'issued' && i.totalCents > 10000,
    );
    invoice.payments
      ..clear()
      ..add(
        InvoicePayment(
          id: 'p1',
          kind: 'payment',
          date: DateTime(2026, 12, 1),
          amountCents: 10000,
          method: 'ueberweisung',
        ),
      );
    return invoice;
  }

  /// The wide layout drops the menu when it has nothing to offer.
  Future<void> expectNoCarryOverAction(WidgetTester tester) async {
    final menu = find.byType(PopupMenuButton<String>);
    if (menu.evaluate().isNotEmpty) {
      await tester.tap(menu.last);
      await tester.pumpAndSettle();
    }
    expect(find.text('Rest auf Folgerechnung übertragen'), findsNothing);
  }

  test('a carried invoice is paid, carried and owes nothing', () {
    final invoice = partlyPaid();
    final rest = invoice.openCents;
    expect(rest, invoice.totalCents - 10000);
    invoice.payments.add(
      InvoicePayment(
        id: 'c1',
        kind: 'carryover',
        date: DateTime(2026, 12, 2),
        amountCents: rest,
      ),
    );
    invoice.status = 'paid';
    expect(invoice.carriedCents, rest);
    expect(invoice.carried, isTrue);
    expect(invoice.openCents, 0);
    expect(invoice.statusLabel, 'Übertragen');
    invoice.status = 'issued';
    invoice.payments.clear();
  });

  for (final width in [320.0, 1280.0]) {
    final w = width.toInt();

    // Story: rechnungsuebertrag: Teilzahlung und Übertrag
    testWidgets('the invoice view carries the rest over at $w px', (
      tester,
    ) async {
      tester.view.physicalSize = Size(width, 2400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final invoice = partlyPaid();
      final rest = invoice.openCents;
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: InvoiceDetailPage(invoiceId: invoice.id, state: appState),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Übertragen'), findsNothing);

      await tester.tap(find.byType(PopupMenuButton<String>).last);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Rest auf Folgerechnung übertragen').last);
      await tester.pumpAndSettle();
      expect(find.textContaining('gehen als eigene Position'), findsOneWidget);
      await tester.tap(find.widgetWithText(FilledButton, 'Übertragen'));
      await tester.pumpAndSettle();

      expect(invoice.status, 'paid');
      expect(invoice.carriedCents, rest);
      expect(invoice.openCents, 0);
      expect(find.text('Übertragen'), findsWidgets);
      expect(find.textContaining('Übertrag ·'), findsOneWidget);
      expect(tester.takeException(), isNull);

      await expectNoCarryOverAction(tester);

      invoice.status = 'issued';
      invoice.paidAt = null;
      invoice.payments.clear();
    });

    // Story: rechnungsuebertrag: Übertrag in der Januarrechnung
    testWidgets('a carry-over line shows its amount without hours at $w px', (
      tester,
    ) async {
      tester.view.physicalSize = Size(width, 2400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final invoice = appState.invoices.firstWhere(
        (i) => i.status == 'issued' && i.lines.isNotEmpty,
      );
      final line = InvoiceLine(
        'Übertrag aus Rechnung R-2026-0042',
        0,
        0,
        serverAmountCents: 6200,
        carryover: true,
      );
      invoice.lines.add(line);
      addTearDown(() => invoice.lines.remove(line));
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: InvoiceDetailPage(invoiceId: invoice.id, state: appState),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Übertrag aus Rechnung R-2026-0042'), findsOneWidget);
      expect(find.text('0,0 h'), findsNothing);
      expect(find.text('0.00 €'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    // Story: rechnungsuebertrag: Bezahlte Rechnung übertragen
    testWidgets('a paid invoice offers no carry-over at $w px', (tester) async {
      tester.view.physicalSize = Size(width, 2400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final invoice = appState.invoices.firstWhere((i) => i.status == 'paid');
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: InvoiceDetailPage(invoiceId: invoice.id, state: appState),
          ),
        ),
      );
      await tester.pumpAndSettle();
      await expectNoCarryOverAction(tester);
    });
  }
}
