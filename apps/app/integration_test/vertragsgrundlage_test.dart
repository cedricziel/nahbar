import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/models.dart';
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
      final listed = (await office.invoices()).where(
        (i) => i.status != 'draft' && i.payerName.isNotEmpty,
      );
      Invoice? found;
      for (final candidate in listed.take(15)) {
        final detail = await office.invoice(candidate.id);
        if (detail.contractBasis.contains('§ 45b SGB XI')) {
          found = detail;
          break;
        }
      }
      expect(found, isNotNull, reason: 'a demo invoice to a payer');
      final invoice = found!;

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
          matching: find.text(invoice.contractBasis.join(', ')),
        ),
        findsOneWidget,
      );
      expect(find.text('Vertragsgrundlage'), findsOneWidget);
    });
  }
}
