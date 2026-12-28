import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

Future<void> _pump(WidgetTester tester, double width, Widget notice) async {
  tester.view.physicalSize = Size(width, 800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(body: SingleChildScrollView(child: notice)),
    ),
  );
}

Color? _background(WidgetTester tester) =>
    ((tester.widget<Container>(find.byType(Container).first)).decoration!
            as BoxDecoration)
        .color;

void main() {
  for (final width in [320.0, 1280.0]) {
    group('WarningNotice at ${width.toInt()} px', () {
      testWidgets('takes colours and icon from every tone', (tester) async {
        for (final tone in NoticeTone.values) {
          await _pump(tester, width, WarningNotice('Hinweis', tone: tone));
          expect(_background(tester), tone.soft(NahbarPalette.light));
          expect(
            tester.widget<Icon>(find.byType(Icon)).color,
            tone.color(NahbarPalette.light),
          );
          expect(tester.takeException(), isNull);
        }
      });

      testWidgets('is amber without a tone', (tester) async {
        await _pump(tester, width, const WarningNotice('Hinweis'));
        expect(_background(tester), NahbarPalette.light.amberSoft);
      });

      testWidgets('shows title, child and actions', (tester) async {
        await _pump(
          tester,
          width,
          WarningNotice(
            'Ein sehr langer Hinweis, der auf einem schmalen Telefon '
            'umbrechen muss, ohne dass etwas überläuft.',
            title: 'Titel',
            action: TextButton(onPressed: () {}, child: const Text('Eins')),
            actions: [TextButton(onPressed: () {}, child: const Text('Zwei'))],
            child: const Text('Inhalt'),
          ),
        );
        for (final text in ['Titel', 'Inhalt', 'Eins', 'Zwei']) {
          expect(find.text(text), findsOneWidget);
        }
        expect(
          tester.getTopLeft(find.text('Eins')).dy,
          greaterThan(tester.getBottomLeft(find.text('Titel')).dy),
        );
        expect(tester.takeException(), isNull);
      });
    });
  }
}
