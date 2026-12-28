import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/form_dialog.dart';
import 'package:nahbar/signature_dialog.dart';
import 'package:nahbar/theme.dart';

Future<void> pump(WidgetTester tester, double width, Widget dialog) async {
  tester.view.physicalSize = Size(width, 800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(body: dialog),
    ),
  );
}

FormDialog form({bool saving = false, String? error, VoidCallback? onSave}) =>
    FormDialog(
      title: 'Klientin bearbeiten',
      saveLabel: 'Speichern',
      saving: saving,
      error: error,
      onSave: onSave ?? () {},
      children: [textField(TextEditingController(text: 'Anna'), 'Name')],
    );

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  for (final width in [320.0, 1280.0]) {
    group('at $width px', () {
      testWidgets('FormDialog saves and shows its error', (tester) async {
        var saved = 0;
        await pump(
          tester,
          width,
          form(error: 'Bitte prüfe die Felder.', onSave: () => saved++),
        );

        expect(find.text('Bitte prüfe die Felder.'), findsOneWidget);
        await tester.tap(find.text('Speichern'));
        expect(saved, 1);
        expect(tester.takeException(), isNull);
      });

      testWidgets('FormDialog disables both buttons while saving', (
        tester,
      ) async {
        await pump(tester, width, form(saving: true));

        expect(find.text('Wird gespeichert …'), findsOneWidget);
        final cancel = tester.widget<TextButton>(
          find.widgetWithText(TextButton, 'Abbrechen'),
        );
        final save = tester.widget<FilledButton>(find.byType(FilledButton));
        expect(cancel.onPressed, isNull);
        expect(save.onPressed, isNull);
      });

      testWidgets('SignatureDialog cannot sign while the pad is empty', (
        tester,
      ) async {
        await pump(
          tester,
          width,
          const SignatureDialog(
            title: 'Unterschrift',
            message: 'Bitte unterschreiben.',
          ),
        );

        expect(
          tester.widget<FilledButton>(find.byType(FilledButton)).onPressed,
          isNull,
        );
        expect(tester.takeException(), isNull);
      });

      testWidgets('SignatureDialog can sign once the pad holds a stroke', (
        tester,
      ) async {
        await pump(
          tester,
          width,
          const SignatureDialog(
            title: 'Unterschrift',
            message: 'Bitte unterschreiben.',
            initialStroke: [Offset(10, 10), Offset(60, 40)],
          ),
        );

        expect(
          tester.widget<FilledButton>(find.byType(FilledButton)).onPressed,
          isNotNull,
        );
        expect(tester.takeException(), isNull);
      });
    });
  }

  test('parseCents reads German amounts and rejects the rest', () {
    expect(parseCents('35,50'), 3550);
    expect(parseCents('-1'), isNull);
    expect(parseCents('abc'), isNull);
    expect(decimalText(35.5), '35,50');
  });
}
