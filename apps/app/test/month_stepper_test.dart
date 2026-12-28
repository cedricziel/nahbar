import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/filter_bar.dart';
import 'package:nahbar/theme.dart';

Future<List<DateTime>> _pump(
  WidgetTester tester,
  double width, {
  DateTime? month,
  DateTime? min,
  DateTime? max,
  bool enabled = true,
  bool showLabel = true,
  bool showToday = false,
}) async {
  tester.view.physicalSize = Size(width, 800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final picked = <DateTime>[];
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(
        body: MonthStepper(
          month: month ?? DateTime(2026, 12),
          onChanged: picked.add,
          min: min,
          max: max,
          enabled: enabled,
          showLabel: showLabel,
          showToday: showToday,
        ),
      ),
    ),
  );
  return picked;
}

bool _enabled(WidgetTester tester, String key) =>
    tester.widget<IconButton>(find.byKey(Key(key))).onPressed != null;

void main() {
  setUpAll(() => initializeDateFormatting('de'));

  for (final width in [320.0, 1280.0]) {
    group('MonthStepper at ${width.toInt()} px', () {
      testWidgets('shows the month and steps across the year end', (
        tester,
      ) async {
        final picked = await _pump(tester, width);
        expect(find.text('Dezember 2026'), findsOneWidget);
        await tester.tap(find.byTooltip('Vorheriger Monat'));
        await tester.tap(find.byTooltip('Nächster Monat'));
        expect(picked, [DateTime(2026, 11), DateTime(2027)]);
        expect(tester.takeException(), isNull);
      });

      testWidgets('hides the label on request', (tester) async {
        await _pump(tester, width, showLabel: false);
        expect(find.text('Dezember 2026'), findsNothing);
        expect(find.byKey(const Key('month-prev')), findsOneWidget);
      });

      testWidgets('min and max grey out the step beyond them', (tester) async {
        await _pump(
          tester,
          width,
          month: DateTime(2026, 12),
          min: DateTime(2026, 12, 15),
          max: DateTime(2027, 1),
        );
        expect(_enabled(tester, 'month-prev'), isFalse);
        expect(_enabled(tester, 'month-next'), isTrue);
        await _pump(
          tester,
          width,
          month: DateTime(2027, 1),
          min: DateTime(2026, 12),
          max: DateTime(2027, 1, 20),
        );
        expect(_enabled(tester, 'month-prev'), isTrue);
        expect(_enabled(tester, 'month-next'), isFalse);
      });

      testWidgets('Heute jumps to the current month', (tester) async {
        final picked = await _pump(tester, width, showToday: true);
        await tester.tap(find.text('Heute'));
        final now = DateTime.now();
        expect(picked, [DateTime(now.year, now.month)]);
      });

      testWidgets('Heute is greyed out when the bounds exclude today', (
        tester,
      ) async {
        final picked = await _pump(
          tester,
          width,
          showToday: true,
          min: DateTime(2001),
          max: DateTime(2001, 3),
        );
        await tester.tap(find.text('Heute'));
        expect(picked, isEmpty);
      });

      testWidgets('Heute is not offered unless asked for', (tester) async {
        await _pump(tester, width);
        expect(find.text('Heute'), findsNothing);
      });

      testWidgets('disabled ignores taps', (tester) async {
        final picked = await _pump(
          tester,
          width,
          enabled: false,
          showToday: true,
        );
        await tester.tap(find.byKey(const Key('month-prev')));
        await tester.tap(find.byKey(const Key('month-next')));
        await tester.tap(find.text('Heute'));
        expect(picked, isEmpty);
      });
    });
  }
}
