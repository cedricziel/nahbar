import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar_widgetbook/main.dart';
import 'package:widgetbook/widgetbook.dart';

void main() {
  testWidgets('the catalog offers theme, three widths, text size and German', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1600, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    await tester.pumpWidget(const NahbarCatalog());
    await tester.pumpAndSettle();

    final addons = tester.widget<Widgetbook>(find.byType(Widgetbook)).addons!;

    final theme = addons.whereType<ThemeAddon<ThemeData>>().single;
    expect(theme.themes.map((t) => t.name), ['Hell', 'Dunkel']);
    expect(
      theme.themes.first.data.colorScheme.primary,
      buildNahbarTheme().colorScheme.primary,
    );
    final dark = theme.themes.last.data;
    expect(dark.brightness, Brightness.dark);
    expect(
      dark.colorScheme.primary,
      buildNahbarTheme(Brightness.dark).colorScheme.primary,
    );
    expect(dark.extension<NahbarPalette>(), NahbarPalette.dark);

    final viewport = addons.whereType<ViewportAddon>().single;
    expect(viewport.viewports.map((v) => (v.name, v.width)), [
      ('Schmal 320 px', 320.0),
      ('Mittel 800 px', 800.0),
      ('Breit 1280 px', 1280.0),
    ]);

    final textScale = addons.whereType<TextScaleAddon>().single;
    expect(
      (textScale.min, textScale.max, textScale.initialScale),
      (1.0, 2.0, 1.0),
    );
    // The slider's steps include the factors the house rule names.
    final steps = [
      for (var i = 0; i <= textScale.divisions; i++)
        textScale.min +
            i * (textScale.max - textScale.min) / textScale.divisions,
    ];
    expect(
      steps,
      containsAll([closeTo(1.0, 1e-9), closeTo(1.3, 1e-9), closeTo(2.0, 1e-9)]),
    );

    final localization = addons.whereType<LocalizationAddon>().single;
    expect(localization.locales, [const Locale('de', 'DE')]);
    expect(localization.initialLocale, const Locale('de', 'DE'));
  });
}
