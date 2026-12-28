import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/theme.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Invoice withBasis(List<String> basis) {
    final base = appState.invoices.firstWhere((i) => i.status == 'issued');
    final inv = Invoice(
      id: 'basis-${basis.length}',
      number: base.number,
      clientName: base.clientName,
      payerName: base.payerName,
      periodStart: base.periodStart,
      periodEnd: base.periodEnd,
      status: base.status,
      lines: base.lines,
      issuedAt: base.issuedAt,
      contractBasis: basis,
    );
    appState.invoices.add(inv);
    addTearDown(() => appState.invoices.remove(inv));
    return inv;
  }

  for (final width in [320.0, 1280.0]) {
    final w = width.toInt();

    // Story: vertragsgrundlage-rechnung: Vertragsgrundlage im Rechnungsdetail
    testWidgets('the invoice head names the Vertragsgrundlage at $w px', (
      tester,
    ) async {
      tester.view.physicalSize = Size(width, 2400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final inv = withBasis([
        '§ 45b SGB XI',
        'Verhinderungspflege § 39 SGB XI',
      ]);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: InvoiceDetailPage(invoiceId: inv.id, state: appState),
          ),
        ),
      );
      await tester.pumpAndSettle();

      final head = find.byKey(const Key('invoice-contract-basis'));
      expect(head, findsOneWidget);
      expect(find.text('Vertragsgrundlage'), findsOneWidget);
      expect(
        find.descendant(
          of: head,
          matching: find.text('§ 45b SGB XI, Verhinderungspflege § 39 SGB XI'),
        ),
        findsOneWidget,
      );
      expect(tester.takeException(), isNull);
    });

    testWidgets('an invoice without a basis shows no line at $w px', (
      tester,
    ) async {
      tester.view.physicalSize = Size(width, 2400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final inv = withBasis([]);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: InvoiceDetailPage(invoiceId: inv.id, state: appState),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('invoice-contract-basis')), findsNothing);
    });
  }
}
