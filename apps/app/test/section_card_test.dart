import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

Future<void> _pump(WidgetTester tester, double width) async {
  tester.view.physicalSize = Size(width, 800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(
        body: SectionCard(
          title: 'Auslastung im Team',
          subtitle: 'Ist-Stunden im Verhältnis zum Monats-Soll',
          action: StatusChip('Februar 2027', NahbarPalette.light.teal),
          child: const SizedBox(height: 40),
        ),
      ),
    ),
  );
}

void main() {
  testWidgets('keeps the action on the title row of a mid-width card', (
    tester,
  ) async {
    await _pump(tester, 650);
    final title = tester.getRect(find.text('Auslastung im Team'));
    final subtitle = tester.getRect(
      find.text('Ist-Stunden im Verhältnis zum Monats-Soll'),
    );
    final chip = tester.getRect(find.text('Februar 2027'));
    expect(chip.top, lessThan(subtitle.bottom));
    expect(chip.bottom, greaterThan(title.top));
    expect(chip.left, greaterThan(title.right));
  });

  testWidgets('wraps the action under the heading of a narrow card', (
    tester,
  ) async {
    await _pump(tester, 390);
    final subtitle = tester.getRect(
      find.text('Ist-Stunden im Verhältnis zum Monats-Soll'),
    );
    final chip = tester.getRect(find.text('Februar 2027'));
    expect(chip.top, greaterThanOrEqualTo(subtitle.bottom));
    expect(tester.takeException(), isNull);
  });
}
