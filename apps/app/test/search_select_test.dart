import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

void main() {
  const options = {
    'a': 'Anna Müller',
    'b': 'Ben Müller',
    'c': 'Clara Schmidt',
    'd': 'David Weiß',
    'e': 'Eva Wagner',
    'f': 'Franz Becker mit einem sehr langen Familiennamen',
  };
  final field = find.byType(TextField);

  Future<void> pumpField(
    WidgetTester tester, {
    ValueChanged<String?>? onChanged,
    String? value,
    GlobalKey<FormState>? form,
    String? clearLabel,
    bool enabled = true,
  }) async {
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: Form(
            key: form,
            child: SearchSelect<String>(
              label: 'Kunde',
              value: value,
              options: options,
              clearLabel: clearLabel,
              validator: (value) => value == null ? 'Kunde auswählen' : null,
              onChanged: enabled ? (value) => onChanged?.call(value) : null,
            ),
          ),
        ),
      ),
    );
  }

  testWidgets('filters by part of the label regardless of case', (
    tester,
  ) async {
    String? selection;
    await pumpField(tester, onChanged: (value) => selection = value);

    await tester.enterText(field, 'MÜLL');
    await tester.pumpAndSettle();

    expect(find.text('Clara Schmidt'), findsNothing);
    expect(find.text('Ben Müller'), findsOneWidget);
    await tester.tap(find.text('Anna Müller'));
    await tester.pumpAndSettle();
    expect(selection, 'a');
  });

  testWidgets('shows no results and Enter preserves the selected value', (
    tester,
  ) async {
    final changes = <String?>[];
    await pumpField(tester, value: 'a', onChanged: changes.add);

    await tester.enterText(field, 'Meier');
    await tester.pumpAndSettle();
    expect(find.text('Keine Treffer'), findsOneWidget);

    await tester.testTextInput.receiveAction(TextInputAction.done);
    await tester.pumpAndSettle();
    expect(changes, isEmpty);
    expect(find.text('Anna Müller'), findsOneWidget);
  });

  testWidgets('selects a filtered option with arrow keys and Enter', (
    tester,
  ) async {
    String? selection;
    await pumpField(tester, onChanged: (value) => selection = value);

    await tester.enterText(field, 'müll');
    await tester.pumpAndSettle();
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.testTextInput.receiveAction(TextInputAction.done);
    await tester.pumpAndSettle();

    expect(selection, 'b');
  });

  testWidgets('Escape closes the matches and restores the current value', (
    tester,
  ) async {
    await pumpField(tester, value: 'a');

    await tester.enterText(field, 'Schmidt');
    await tester.pumpAndSettle();
    expect(find.text('Clara Schmidt'), findsOneWidget);

    await tester.sendKeyEvent(LogicalKeyboardKey.escape);
    await tester.pumpAndSettle();

    expect(find.text('Clara Schmidt'), findsNothing);
    expect(find.text('Anna Müller'), findsOneWidget);
  });

  testWidgets('validates the committed value after clearing', (tester) async {
    final form = GlobalKey<FormState>();
    await pumpField(tester, value: 'a', form: form, clearLabel: 'Alle Kunden');

    await tester.enterText(field, 'Alle');
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(MenuItemButton, 'Alle Kunden'));
    await tester.pumpAndSettle();

    expect(form.currentState!.validate(), isFalse);
    await tester.pump();
    expect(find.text('Kunde auswählen'), findsOneWidget);
  });

  testWidgets('disables input when there is no change handler', (tester) async {
    await pumpField(tester, value: 'a', enabled: false);

    await tester.tap(field);
    await tester.pumpAndSettle();

    expect(tester.widget<TextField>(field).enabled, isFalse);
    expect(find.text('Anna Müller'), findsOneWidget);
    expect(find.text('Ben Müller'), findsNothing);
  });

  testWidgets('contains a long option at 320 px', (tester) async {
    tester.view.physicalSize = const Size(320, 700);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await pumpField(tester);

    await tester.enterText(field, 'Franz');
    await tester.pumpAndSettle();
    final option = find.text(options['f']!);
    expect(tester.getRect(option).right, lessThanOrEqualTo(320));
    expect(tester.takeException(), isNull);
  });
}
