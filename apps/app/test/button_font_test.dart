import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/theme.dart';

/// A button replaces its text style instead of merging into it, so the theme's
/// styles must carry the family themselves.
void main() {
  for (final brightness in Brightness.values) {
    testWidgets('button labels resolve a font family in $brightness', (
      tester,
    ) async {
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(brightness),
          home: Column(
            children: [
              FilledButton(onPressed: () {}, child: const Text('Speichern')),
              OutlinedButton(onPressed: () {}, child: const Text('Abbrechen')),
              TextButton(onPressed: () {}, child: const Text('Mehr')),
            ],
          ),
        ),
      );

      for (final label in ['Speichern', 'Abbrechen', 'Mehr']) {
        final style = DefaultTextStyle.of(tester.element(find.text(label)));
        expect(style.style.fontFamily, 'Roboto', reason: label);
        expect(style.style.fontFamilyFallback, symbolFallbackFonts);
        expect(style.style.fontWeight, FontWeight.w600, reason: label);
      }
    });
  }
}
