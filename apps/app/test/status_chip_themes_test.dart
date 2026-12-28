import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/care_proof_model.dart';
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

    testWidgets('the proof chip names its state in the ${brightness.name} '
        'theme', (tester) async {
      await _pump(
        tester,
        brightness,
        Column(
          children: [for (final s in ProofStatus.values) StatusChip.proof(s)],
        ),
      );

      Color? colorOf(ProofStatus status) =>
          tester.widget<Text>(find.text(status.label)).style?.color;
      expect(colorOf(ProofStatus.open), palette.amber);
      expect(colorOf(ProofStatus.signed), palette.green);
      expect(colorOf(ProofStatus.locked), palette.blue);
      final soft =
          tester
                  .widget<Container>(
                    find.ancestor(
                      of: find.text(ProofStatus.signed.label),
                      matching: find.byType(Container),
                    ),
                  )
                  .decoration
              as BoxDecoration;
      expect(soft.color, palette.greenSoft);
    });
  }

  for (final width in [320.0, 1280.0]) {
    testWidgets('proof chips fit at $width px', (tester) async {
      tester.view.physicalSize = Size(width, 600);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await _pump(
        tester,
        Brightness.light,
        Wrap(
          spacing: 10,
          children: [for (final s in ProofStatus.values) StatusChip.proof(s)],
        ),
      );

      expect(tester.takeException(), isNull);
      expect(find.text('Unterschrieben'), findsOneWidget);
    });
  }
}
