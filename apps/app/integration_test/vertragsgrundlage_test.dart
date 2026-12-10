import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/router.dart';

import 'story.dart';

void main() {
  setUpStories();

  for (final width in [320.0, 1280.0]) {
    final w = width.toInt();

    // Story: vertragsgrundlage-rechnung: Vertragsgrundlage im Rechnungsdetail
    testWidgets('Rechnungsdetail zeigt die Vertragsgrundlage bei $w px', (
      tester,
    ) async {
      final office = await storyApi('demo@matthias.de');
      final invoice = (await office.invoices()).firstWhere(
        (i) => i.status != 'draft' && i.payerName != 'Selbstzahler',
      );
      final detail = await office.invoice(invoice.id);
      expect(detail.contractBasis, contains('§ 45b SGB XI'));

      tester.view.physicalSize = Size(width, 2400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await signIn(tester, 'demo@matthias.de');
      appRouter.go('/invoices/${invoice.id}');

      final head = find.byKey(const Key('invoice-contract-basis'));
      await pumpUntilFound(tester, head);
      expect(
        find.descendant(
          of: head,
          matching: find.textContaining('§ 45b SGB XI'),
        ),
        findsOneWidget,
      );
      expect(find.text('Vertragsgrundlage'), findsOneWidget);
    });
  }
}
