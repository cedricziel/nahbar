import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/filter_bar.dart';
import 'package:nahbar/theme.dart';

Future<List<UtilizationView>> _pump(WidgetTester tester, double width) async {
  tester.view.physicalSize = Size(width, 800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final picked = <UtilizationView>[];
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(
        body: Row(
          children: [
            Flexible(
              child: UtilizationViewSwitch(
                view: UtilizationView.month,
                onChanged: picked.add,
              ),
            ),
          ],
        ),
      ),
    ),
  );
  return picked;
}

void main() {
  for (final width in [320.0, 1280.0]) {
    group('ViewSwitch at ${width.toInt()} px', () {
      testWidgets('shows every view and reports a tap', (tester) async {
        final picked = await _pump(tester, width);
        expect(find.text('Monat'), findsOneWidget);
        expect(find.text('Zwei Wochen'), findsOneWidget);
        expect(find.text('Planungstafel'), findsOneWidget);
        await tester.tap(find.text('Planungstafel'));
        expect(picked, [UtilizationView.board]);
        expect(tester.takeException(), isNull);
      });

      testWidgets('stays within the screen', (tester) async {
        await _pump(tester, width);
        final size = tester.getSize(find.byKey(const Key('utilization-view')));
        expect(size.width, lessThanOrEqualTo(width));
        if (width > 800) {
          expect(
            size.height,
            greaterThanOrEqualTo(AppControlHeight.viewSwitch),
          );
        }
      });
    });
  }
}
