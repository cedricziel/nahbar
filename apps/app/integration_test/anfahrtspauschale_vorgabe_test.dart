import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/router.dart';

import 'story.dart';

Future<void> _openNewService(WidgetTester tester, double width) async {
  tester.view.physicalSize = Size(width, 2400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await signIn(tester, 'demo@matthias.de');
  appRouter.go('/settings/services');
  final add = find.widgetWithText(TextButton, 'Leistung');
  await pumpUntilFound(tester, add);
  await tester.tap(add);
  await pumpUntilFound(tester, find.text('Neue Leistung'));
}

Future<void> _chooseFlat(WidgetTester tester) async {
  await tester.tap(find.text('nach Zeit'));
  await tester.pumpAndSettle();
  await tester.tap(find.text('pauschal je Einsatz').last);
  await tester.pumpAndSettle();
}

String _price(WidgetTester tester, String label) => tester
    .widget<TextField>(find.widgetWithText(TextField, label))
    .controller!
    .text;

void main() {
  setUpStories();

  for (final width in [320.0, 1280.0]) {
    final w = width.toInt();

    // Story: anfahrtspauschale: Dialog schlägt 5,00 € vor
    testWidgets('Katalogdialog schlägt 5,00 € vor bei $w px', (tester) async {
      await _openNewService(tester, width);
      await _chooseFlat(tester);

      expect(_price(tester, 'Preis je Einsatz in €'), '5,00');
    });

    // Story: anfahrtspauschale: Eigener Preis bleibt
    testWidgets('Katalogdialog lässt den eigenen Preis bei $w px', (
      tester,
    ) async {
      await _openNewService(tester, width);
      await tester.enterText(
        find.widgetWithText(TextField, 'Preis pro Stunde in €'),
        '7,50',
      );
      await _chooseFlat(tester);

      expect(_price(tester, 'Preis je Einsatz in €'), '7,50');
    });
  }
}
