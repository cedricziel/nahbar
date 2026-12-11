import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

Widget _chipOfVisit(String status) => Builder(
  builder: (context) {
    final style = visitStatusStyle(context, status);
    return StatusChip(style.label, style.color);
  },
);

Future<void> _pump(WidgetTester tester, Brightness brightness, Widget child) =>
    tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(brightness),
        home: Scaffold(body: child),
      ),
    );

void main() {
  for (final (brightness, palette) in [
    (Brightness.light, NahbarPalette.light),
    (Brightness.dark, NahbarPalette.dark),
  ]) {
    testWidgets('a missed visit carries the error colour of the '
        '${brightness.name} theme', (tester) async {
      await _pump(tester, brightness, _chipOfVisit('missed'));

      final text = tester.widget<Text>(find.text('Nicht stattgefunden'));
      expect(text.style?.color, palette.rose);
    });

    testWidgets('the named chips follow the ${brightness.name} theme', (
      tester,
    ) async {
      await _pump(
        tester,
        brightness,
        const Column(
          children: [
            StatusChip.rhythm('alle 14 Tage'),
            StatusChip.partnerMissing(),
            StatusChip.unplanned(),
          ],
        ),
      );

      Color? colorOf(String label) =>
          tester.widget<Text>(find.text(label)).style?.color;
      expect(colorOf('alle 14 Tage'), palette.blue);
      expect(colorOf(StatusChip.partnerMissingLabel), palette.amber);
      expect(colorOf(StatusChip.unplannedLabel), palette.amber);
      final soft =
          tester
                  .widget<Container>(
                    find.ancestor(
                      of: find.text(StatusChip.unplannedLabel),
                      matching: find.byType(Container),
                    ),
                  )
                  .decoration
              as BoxDecoration;
      expect(soft.color, palette.amberSoft);
    });
  }
}
