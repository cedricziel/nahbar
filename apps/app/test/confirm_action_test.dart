import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/widgets.dart';

Future<Future<bool>> openConfirm(WidgetTester tester) async {
  late Future<bool> result;
  await tester.pumpWidget(
    MaterialApp(
      home: Builder(
        builder: (context) => TextButton(
          onPressed: () => result = confirmAction(
            context,
            title: 'Eintrag entfernen?',
            message: 'Das lässt sich nicht rückgängig machen.',
            confirmLabel: 'Entfernen',
          ),
          child: const Text('Öffnen'),
        ),
      ),
    ),
  );
  await tester.tap(find.text('Öffnen'));
  await tester.pumpAndSettle();
  return result;
}

void main() {
  testWidgets('confirming returns true', (tester) async {
    final result = await openConfirm(tester);
    expect(
      find.text('Das lässt sich nicht rückgängig machen.'),
      findsOneWidget,
    );
    await tester.tap(find.text('Entfernen'));
    await tester.pumpAndSettle();
    expect(await result, isTrue);
  });

  testWidgets('cancelling returns false', (tester) async {
    final result = await openConfirm(tester);
    await tester.tap(find.text('Abbrechen'));
    await tester.pumpAndSettle();
    expect(await result, isFalse);
  });

  testWidgets('dismissing the dialog returns false', (tester) async {
    final result = await openConfirm(tester);
    await tester.tapAt(const Offset(5, 5));
    await tester.pumpAndSettle();
    expect(await result, isFalse);
  });
}
