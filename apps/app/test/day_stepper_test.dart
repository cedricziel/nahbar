import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/filter_bar.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/theme.dart';

Future<List<DateTime>> _pump(
  WidgetTester tester,
  double width, {
  bool enabled = true,
}) async {
  tester.view.physicalSize = Size(width, 800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final picked = <DateTime>[];
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(
        body: DayStepper(
          day: DateTime(2026, 11, 4),
          onChanged: picked.add,
          enabled: enabled,
        ),
      ),
    ),
  );
  return picked;
}

void main() {
  setUpAll(() => initializeDateFormatting('de'));

  for (final width in [320.0, 1280.0]) {
    group('DayStepper at ${width.toInt()} px', () {
      testWidgets('steps one day back and forth', (tester) async {
        final picked = await _pump(tester, width);
        expect(find.text(dateDe(DateTime(2026, 11, 4))), findsOneWidget);
        await tester.tap(find.byKey(const Key('day-prev')));
        await tester.tap(find.byKey(const Key('day-next')));
        expect(picked, [DateTime(2026, 11, 3), DateTime(2026, 11, 5)]);
        expect(tester.takeException(), isNull);
      });

      testWidgets('Heute jumps to today at midnight', (tester) async {
        final picked = await _pump(tester, width);
        await tester.tap(find.text('Heute'));
        final now = DateTime.now();
        expect(picked, [DateTime(now.year, now.month, now.day)]);
      });

      testWidgets('disabled ignores taps', (tester) async {
        final picked = await _pump(tester, width, enabled: false);
        await tester.tap(find.byKey(const Key('day-prev')));
        await tester.tap(find.text('Heute'));
        expect(picked, isEmpty);
      });
    });
  }
}
