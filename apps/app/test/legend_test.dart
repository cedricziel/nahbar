import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/legend.dart';
import 'package:nahbar/theme.dart';

final _all = Legend(
  entries: [
    LegendEntry.dot(NahbarPalette.light.teal, 'Betreuung'),
    LegendEntry.bar(NahbarPalette.light.blue, 'Urlaub'),
    LegendEntry.outline(NahbarPalette.light.amber, 'Antrag offen'),
    LegendEntry.swatch(NahbarPalette.light.amberSoft, 'Feiertag'),
    LegendEntry.swatch(
      NahbarPalette.light.amberSoft,
      'Feiertag groß',
      large: true,
    ),
    LegendEntry.badge('U', NahbarPalette.light.blue, 'Urlaub Zelle'),
    LegendEntry.badge(
      'U',
      NahbarPalette.light.amber,
      'Beantragt',
      outlined: true,
    ),
  ],
);

Future<void> _pump(WidgetTester tester, double width, Legend legend) async {
  tester.view.physicalSize = Size(width, 600);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(
        body: Align(alignment: Alignment.topLeft, child: legend),
      ),
    ),
  );
}

void main() {
  for (final width in [320.0, 1280.0]) {
    testWidgets('every mark and label shows at ${width.toInt()} px', (
      tester,
    ) async {
      await _pump(tester, width, _all);

      expect(tester.takeException(), isNull);
      for (final label in [
        'Betreuung',
        'Urlaub',
        'Antrag offen',
        'Feiertag',
        'Feiertag groß',
        'Urlaub Zelle',
        'Beantragt',
      ]) {
        expect(find.text(label), findsOneWidget);
      }
      expect(find.text('U'), findsNWidgets(2));
    });
  }

  testWidgets('entries wrap onto a second line when narrow', (tester) async {
    await _pump(tester, 320, _all);
    final first = tester.getTopLeft(find.text('Betreuung')).dy;
    final last = tester.getTopLeft(find.text('Beantragt')).dy;
    expect(last, greaterThan(first));
  });

  testWidgets('an empty legend takes no space', (tester) async {
    await _pump(tester, 320, const Legend(entries: []));
    expect(tester.getSize(find.byType(Legend)), Size.zero);
  });

  testWidgets('the dot is a coloured circle', (tester) async {
    await _pump(
      tester,
      320,
      Legend(entries: [LegendEntry.dot(NahbarPalette.light.teal, 'Betreuung')]),
    );
    final mark = tester.widget<Container>(
      find.descendant(
        of: find.byType(Legend),
        matching: find.byType(Container),
      ),
    );
    final decoration = mark.decoration! as BoxDecoration;
    expect(decoration.shape, BoxShape.circle);
    expect(decoration.color, NahbarPalette.light.teal);
  });
}
