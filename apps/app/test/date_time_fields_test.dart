import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  for (final width in [320.0, 1280.0]) {
    group('$width px', () {
      Future<void> pumpField(
        WidgetTester tester,
        Widget Function(StateSetter) build,
      ) async {
        tester.view.physicalSize = Size(width, 800);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: StatefulBuilder(
                builder: (_, setState) => Center(child: build(setState)),
              ),
            ),
          ),
        );
      }

      testWidgets('picks the last allowed day and clears the optional date', (
        tester,
      ) async {
        DateTime? day;
        await pumpField(
          tester,
          (setState) => DateField(
            label: 'Vertragsende',
            value: day,
            initialDate: DateTime(2026, 11, 1),
            firstDate: DateTime(2026, 12, 4),
            lastDate: DateTime(2026, 12, 16),
            clearable: true,
            onChanged: (value) => setState(() => day = value),
          ),
        );

        await tester.tap(find.text('Vertragsende festlegen'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('16'));
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();

        expect(day, DateTime(2026, 12, 16));
        expect(find.text('16.12.2026'), findsOneWidget);
        await tester.tap(find.byTooltip('Vertragsende entfernen'));
        await tester.pumpAndSettle();
        expect(day, isNull);
        expect(find.text('Vertragsende festlegen'), findsOneWidget);
      });

      testWidgets('German date entry rejects values outside both bounds', (
        tester,
      ) async {
        var day = DateTime(2026, 12, 10);
        await pumpField(
          tester,
          (setState) => DateField(
            label: 'Abreise',
            value: day,
            firstDate: DateTime(2026, 12, 4),
            lastDate: DateTime(2026, 12, 16),
            onChanged: (value) => setState(() => day = value!),
          ),
        );

        await tester.tap(find.text('10.12.2026'));
        await tester.pumpAndSettle();
        await tester.tap(find.byIcon(Icons.edit_outlined));
        await tester.pumpAndSettle();

        final input = find.byType(TextFormField);
        expect(find.text('Abbrechen'), findsOneWidget);
        await tester.enterText(input, '03.12.2026');
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();
        expect(find.text('Außerhalb des Zeitraums.'), findsOneWidget);
        expect(day, DateTime(2026, 12, 10));

        await tester.enterText(input, '17.12.2026');
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();
        expect(find.text('Außerhalb des Zeitraums.'), findsOneWidget);
        expect(day, DateTime(2026, 12, 10));

        await tester.enterText(input, '04.12.2026');
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();
        expect(day, DateTime(2026, 12, 4));
        expect(find.byTooltip('Abreise entfernen'), findsNothing);
      });

      testWidgets('German time entry validates 24-hour values and can clear', (
        tester,
      ) async {
        TimeOfDay? time;
        await pumpField(
          tester,
          (setState) => TimeField(
            label: 'Abfahrt',
            value: time,
            initialTime: const TimeOfDay(hour: 14, minute: 5),
            clearable: true,
            onChanged: (value) => setState(() => time = value),
          ),
        );

        await tester.tap(find.text('Abfahrt wählen'));
        await tester.pumpAndSettle();
        await tester.tap(find.byIcon(Icons.keyboard_outlined));
        await tester.pumpAndSettle();

        final picker = find.byType(TimePickerDialog);
        final inputs = find.descendant(
          of: picker,
          matching: find.byType(TextField),
        );
        expect(find.text('Abbrechen'), findsOneWidget);
        expect(tester.widget<TextField>(inputs.first).controller!.text, '14');
        expect(tester.widget<TextField>(inputs.last).controller!.text, '05');

        await tester.enterText(inputs.first, '24');
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();
        expect(find.text('Geben Sie eine gültige Uhrzeit ein'), findsOneWidget);
        expect(time, isNull);

        await tester.enterText(inputs.first, '18');
        await tester.enterText(inputs.last, '30');
        await tester.pumpAndSettle();
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();
        expect(time, const TimeOfDay(hour: 18, minute: 30));
        expect(find.text('18:30'), findsOneWidget);

        await tester.tap(find.byTooltip('Abfahrt entfernen'));
        await tester.pumpAndSettle();
        expect(time, isNull);
        expect(find.text('Abfahrt wählen'), findsOneWidget);
      });
    });
  }
}
