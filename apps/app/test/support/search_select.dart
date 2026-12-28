import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';

Future<void> searchAndSelect(
  WidgetTester tester,
  Finder field,
  String option, {
  String? query,
}) async {
  await Scrollable.ensureVisible(tester.element(field), alignment: 0.4);
  await tester.pumpAndSettle();
  await tester.showKeyboard(field);
  await tester.pumpAndSettle();
  await tester.enterText(field, query ?? option);
  await tester.pumpAndSettle();
  await tester.tap(find.widgetWithText(MenuItemButton, option).hitTestable());
  await tester.pumpAndSettle();
}
