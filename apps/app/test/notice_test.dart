import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/care_proof_model.dart';
import 'package:nahbar/screens/proofs.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

class _PaperProofs extends AppState {
  bool _onPaper = false;

  @override
  Future<ProofsToCheck> proofsToCheck(DateTime month) async => (
    assignmentWithdrawn: const <CareProof>[],
    open: [
      if (!_onPaper)
        CareProof(
          clientId: 'c1',
          clientName: 'Erika Muster',
          month: month,
          visitCount: 1,
          unsignedVisitIds: const ['v1'],
        ),
    ],
  );

  @override
  Future<void> setPaperSignature(
    String clientId,
    DateTime month, {
    required bool paper,
  }) async => _onPaper = paper;
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  for (final width in [320.0, 1280.0]) {
    Future<void> show(WidgetTester tester, Widget body) async {
      tester.view.physicalSize = Size(width, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(body: body),
        ),
      );
    }

    testWidgets(
      'renders an error with a custom action at ${width.toInt()} px',
      (tester) async {
        var retried = false;
        await show(
          tester,
          Builder(
            builder: (context) => TextButton(
              onPressed: () => showNotice(
                context,
                'Die Datei konnte nicht gespeichert werden.',
                kind: NoticeKind.error,
                actionLabel: 'Erneut versuchen',
                onAction: () => retried = true,
              ),
              child: const Text('Speichern'),
            ),
          ),
        );

        await tester.tap(find.text('Speichern'));
        await tester.pumpAndSettle();

        expect(
          find.text('Die Datei konnte nicht gespeichert werden.'),
          findsOne,
        );
        await tester.tap(find.text('Erneut versuchen'));
        await tester.pumpAndSettle();
        expect(retried, isTrue);
      },
    );

    testWidgets('keeps dismissible warnings visible at ${width.toInt()} px', (
      tester,
    ) async {
      await show(
        tester,
        Builder(
          builder: (context) => TextButton(
            onPressed: () => showNotice(
              context,
              'Termin gespeichert.',
              kind: NoticeKind.success,
              warnings: const ['Der Einsatz überschneidet sich.'],
            ),
            child: const Text('Speichern'),
          ),
        ),
      );

      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();
      await tester.pump(const Duration(seconds: 5));

      final warning = find.text('⚠ Der Einsatz überschneidet sich.');
      expect(warning, findsOne);
      await tester.tap(
        find.descendant(
          of: find.byType(SnackBar),
          matching: find.byIcon(Icons.close),
        ),
      );
      await tester.pumpAndSettle();
      expect(warning, findsNothing);
    });

    testWidgets('undo restores the missing proof at ${width.toInt()} px', (
      tester,
    ) async {
      final app = _PaperProofs();
      addTearDown(app.dispose);
      await show(
        tester,
        ProofsPage(state: app, initialMonth: DateTime(2026, 12)),
      );
      await tester.pumpAndSettle();

      final paper = find.text('Unterschrift liegt in Papierform vor');
      await tester.tap(paper);
      await tester.pumpAndSettle();
      expect(find.text('Papierform für Erika Muster vermerkt.'), findsOne);
      expect(find.text('Nichts offen'), findsOne);

      await tester.tap(find.text('Rückgängig'));
      await tester.pumpAndSettle();
      expect(paper, findsOne);
    });
  }
}
