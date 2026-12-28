import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/router.dart';

import 'story.dart';

void main() {
  setUpStories();

  for (final width in const [320.0, 1280.0]) {
    // Story: fahrtkosten-unterschrift: Hinweis auf fehlende Unterschriften
    testWidgets('Hinweis auf fehlende Unterschriften bei ${width.toInt()} px', (
      tester,
    ) async {
      tester.view.physicalSize = Size(width, 1600);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);

      // The demo tenant holds an approved statement nobody has signed.
      final api = await storyApi('demo@matthias.de');
      final open = [
        for (final s in await api.statements())
          if (s.status == 'approved' && s.signatureOpen && s.month != null) s,
      ];
      expect(open, isNotEmpty, reason: 'the demo has an unsigned statement');
      final month = open.first.month!;
      final now = DateTime.now();
      final back = (now.year - month.year) * 12 + now.month - month.month;
      expect(back, inInclusiveRange(0, 12), reason: 'month of the statement');
      final inMonth = [
        for (final s in open)
          if (s.month!.year == month.year && s.month!.month == month.month) s,
      ];

      await signIn(tester, 'demo@matthias.de');
      appRouter.go('/travel');
      await pumpUntilFound(tester, find.text('Lohnexport'));
      for (var i = 0; i < back; i++) {
        await tester.tap(find.byTooltip('Vorheriger Monat'));
        await tester.pump();
      }

      for (final s in inMonth) {
        await pumpUntilFound(
          tester,
          find.text(
            'Nicht im Lohnexport, weil die Unterschrift fehlt: '
            '${s.employeeName} (${s.period})',
          ),
        );
      }
      await tester.ensureVisible(find.text('Unterschrift offen anzeigen'));
      await tester.tap(find.text('Unterschrift offen anzeigen'));
      await pumpUntilFound(
        tester,
        find.text('Unterschrift: Unterschrift offen'),
      );
    });
  }
}
