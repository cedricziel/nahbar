import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

const invalidMessage = 'Bitte ein gültiges Datum eingeben, z. B. 12011936';
const futureMessage = 'Das Geburtsdatum darf nicht in der Zukunft liegen';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  for (final width in [320.0, 1280.0]) {
    group('$width px', () {
      DateTime? day;

      Future<void> pumpField(
        WidgetTester tester, {
        DateTime? initial,
        DateTime? today,
      }) async {
        day = initial;
        tester.view.physicalSize = Size(width, 800);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        final last = today ?? DateTime(2026, 12, 10);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: StatefulBuilder(
                builder: (_, setState) => Padding(
                  padding: const EdgeInsets.all(16),
                  child: DateField.typed(
                    label: 'Geburtsdatum',
                    value: day,
                    initialDate: DateTime(1940),
                    firstDate: DateTime(1900),
                    lastDate: last,
                    lastDateMessage: futureMessage,
                    onChanged: (value) => setState(() => day = value),
                  ),
                ),
              ),
            ),
          ),
        );
      }

      final input = find.widgetWithText(TextField, 'Geburtsdatum');

      Future<void> type(WidgetTester tester, String text) async {
        await tester.enterText(input, text);
        await tester.testTextInput.receiveAction(TextInputAction.done);
        await tester.pumpAndSettle();
      }

      String shown(WidgetTester tester) =>
          tester.widget<TextField>(input).controller!.text;

      testWidgets('eight digits become the German date on leaving the field', (
        tester,
      ) async {
        await pumpField(tester);

        await tester.enterText(input, '12011936');
        expect(
          day,
          DateTime(1936, 1, 12),
          reason: 'the value follows the typing',
        );
        await tester.testTextInput.receiveAction(TextInputAction.done);
        await tester.pumpAndSettle();

        expect(shown(tester), '12.01.1936');
        expect(day, DateTime(1936, 1, 12));
        expect(find.text(invalidMessage), findsNothing);
      });

      // Story: kunden-eingabehilfen: Geburtsdatum mit Punkten
      testWidgets('one-digit day and month are padded', (tester) async {
        await pumpField(tester);

        await type(tester, '3.7.1941');

        expect(shown(tester), '03.07.1941');
        expect(day, DateTime(1941, 7, 3));
      });

      testWidgets('leaving the field by focus takes the date as well', (
        tester,
      ) async {
        await pumpField(tester);

        await tester.tap(input);
        await tester.enterText(input, '5.11.1938');
        FocusManager.instance.primaryFocus?.unfocus();
        await tester.pumpAndSettle();

        expect(shown(tester), '05.11.1938');
      });

      for (final text in [
        '31021936',
        '120136',
        '31121899',
        '12.01.36',
        '2011936',
        '1..2.1936',
      ]) {
        testWidgets('"$text" is refused with the hint', (tester) async {
          await pumpField(tester);

          await type(tester, text);

          expect(find.text(invalidMessage), findsOneWidget);
          expect(day, isNull, reason: 'nothing valid is passed on');
          expect(shown(tester), text, reason: 'the typing stays for fixing');
        });
      }

      testWidgets('letters cannot be typed', (tester) async {
        await pumpField(tester);

        await tester.enterText(input, 'zwölf');

        expect(shown(tester), isEmpty);
      });

      testWidgets('a day after the last day names the future', (tester) async {
        await pumpField(tester, today: DateTime(2026, 12, 10));

        await type(tester, '11122026');

        expect(find.text(futureMessage), findsOneWidget);
        expect(find.text(invalidMessage), findsNothing);
        expect(day, isNull);

        await type(tester, '10122026');
        expect(find.text(futureMessage), findsNothing);
        expect(day, DateTime(2026, 12, 10));
        expect(shown(tester), '10.12.2026');
      });

      testWidgets('the message goes away when the text is fixed', (
        tester,
      ) async {
        await pumpField(tester);
        await type(tester, '31021936');
        expect(find.text(invalidMessage), findsOneWidget);

        await tester.enterText(input, '29021936');
        await tester.pump();
        expect(find.text(invalidMessage), findsNothing);
        await type(tester, '28021936');

        expect(find.text(invalidMessage), findsNothing);
        expect(day, DateTime(1936, 2, 28));
      });

      testWidgets('emptying the field passes null without a message', (
        tester,
      ) async {
        await pumpField(tester, initial: DateTime(1936, 1, 12));
        expect(shown(tester), '12.01.1936');

        await type(tester, '');

        expect(day, isNull);
        expect(find.text(invalidMessage), findsNothing);
      });

      testWidgets('the calendar opens in 1940 and fills the field', (
        tester,
      ) async {
        await pumpField(tester);

        await tester.tap(find.byTooltip('Kalender öffnen'));
        await tester.pumpAndSettle();
        expect(find.textContaining('1940'), findsWidgets);
        expect(find.text('Januar 1940'), findsOneWidget);
        await tester.tap(find.text('15'));
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();

        expect(day, DateTime(1940, 1, 15));
        expect(shown(tester), '15.01.1940');
      });

      testWidgets('a value set from outside replaces the text', (tester) async {
        await pumpField(tester, initial: DateTime(1936, 1, 12));
        await tester.enterText(input, '3.7.1941');
        await tester.pump();
        expect(day, DateTime(1941, 7, 3));

        await tester.tap(find.byTooltip('Kalender öffnen'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('20'));
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();

        expect(shown(tester), '20.07.1941');
      });
    });
  }
}
