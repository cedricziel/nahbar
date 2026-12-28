import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/main.dart';

Brightness _shownBrightness(WidgetTester tester) =>
    Theme.of(tester.element(find.text('Willkommen zurück'))).brightness;

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  testWidgets(
    'a switched-off dark theme leaves a dark device on the light theme',
    (tester) async {
      tester.platformDispatcher.platformBrightnessTestValue = Brightness.dark;
      addTearDown(tester.platformDispatcher.clearPlatformBrightnessTestValue);

      await tester.pumpWidget(const NahbarApp(darkReleased: false));

      expect(_shownBrightness(tester), Brightness.light);
    },
  );

  testWidgets('once released, a device in dark mode sees the dark theme', (
    tester,
  ) async {
    tester.platformDispatcher.platformBrightnessTestValue = Brightness.dark;
    addTearDown(tester.platformDispatcher.clearPlatformBrightnessTestValue);

    await tester.pumpWidget(const NahbarApp(darkReleased: true));

    expect(_shownBrightness(tester), Brightness.dark);
  });
}
