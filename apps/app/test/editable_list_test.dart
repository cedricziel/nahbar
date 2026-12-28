import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/editable_list.dart';
import 'package:nahbar/theme.dart';

List<EditableListItem> _items() => [
  EditableListItem(id: 'a', label: 'Saugen'),
  EditableListItem(id: 'b', label: 'Wischen'),
  EditableListItem(id: 'c', label: 'Bad', active: false),
];

/// Hosts an [EditableList] that keeps its own items, like a screen does.
class _Host extends StatefulWidget {
  const _Host({
    this.editable = true,
    this.errors = const {},
    this.initial,
    this.onSave,
  });
  final bool editable;
  final Map<int, String> errors;
  final List<EditableListItem>? initial;
  final VoidCallback? onSave;

  @override
  State<_Host> createState() => _HostState();
}

class _HostState extends State<_Host> {
  late final saved = widget.initial ?? _items();
  late var items = [...saved];

  @override
  Widget build(BuildContext context) => Scaffold(
    body: SingleChildScrollView(
      child: EditableList(
        items: items,
        saved: saved,
        editable: widget.editable,
        errors: widget.errors,
        onChanged: (next) => setState(() => items = next),
        onSave: widget.onSave ?? () {},
        onDiscard: () => setState(() => items = [...saved]),
      ),
    ),
  );
}

Future<void> _pump(WidgetTester tester, double width, Widget host) async {
  tester.view.physicalSize = Size(width, 1200);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(MaterialApp(theme: buildNahbarTheme(), home: host));
  await tester.pumpAndSettle();
}

List<String> _labels(WidgetTester tester) => [
  for (final field in tester.widgetList<TextField>(find.byType(TextField)))
    if (field.controller!.text.isNotEmpty) field.controller!.text,
];

Finder get _menu => find.byTooltip('Weitere Aktionen');

Future<void> _menuAction(WidgetTester tester, int row, String action) async {
  await tester.tap(_menu.at(row));
  await tester.pumpAndSettle();
  await tester.tap(find.text(action).last);
  await tester.pumpAndSettle();
}

void main() {
  for (final width in [320.0, 1280.0]) {
    group('${width.toInt()} px', () {
      testWidgets('every entry is one row with all its controls', (
        tester,
      ) async {
        await _pump(tester, width, const _Host());

        expect(tester.takeException(), isNull);
        expect(find.byIcon(Icons.drag_indicator), findsNWidgets(3));
        expect(find.byType(Switch), findsNWidgets(3));
        expect(_menu, findsNWidgets(3));
        final heights = {
          for (final field in find.byType(TextField).evaluate().take(3))
            tester.getSize(find.byWidget(field.widget)).height,
        };
        expect(heights, hasLength(1));
        for (var i = 0; i < 3; i++) {
          final field = tester.getRect(find.byType(TextField).at(i));
          final menu = tester.getRect(_menu.at(i));
          expect(menu.center.dy, closeTo(field.center.dy, 4));
        }
        expect(
          tester.getSize(find.byType(ReorderableListView)).width,
          lessThanOrEqualTo(editableListMaxWidth),
        );
        expect(find.bySemanticsLabel(RegExp('Eintrag 1')), findsWidgets);
      });

      testWidgets('a deactivated entry is marked', (tester) async {
        await _pump(tester, width, const _Host());
        expect(
          find.text('Deaktiviert'),
          width < 400 ? findsNothing : findsOneWidget,
        );
        expect(tester.widget<Switch>(find.byType(Switch).at(2)).value, isFalse);
      });

      testWidgets('an entry moves up or down from its menu', (tester) async {
        await _pump(tester, width, const _Host());

        await _menuAction(tester, 1, 'Nach oben');
        expect(_labels(tester), ['Wischen', 'Saugen', 'Bad']);

        await _menuAction(tester, 0, 'Nach unten');
        expect(_labels(tester), ['Saugen', 'Wischen', 'Bad']);

        await tester.tap(_menu.at(0));
        await tester.pumpAndSettle();
        final up = tester.widget<PopupMenuItem<dynamic>>(
          find.ancestor(
            of: find.text('Nach oben'),
            matching: find.byWidgetPredicate((w) => w is PopupMenuItem),
          ),
        );
        expect(up.enabled, isFalse);
      });

      testWidgets('an entry is dragged by its handle', (tester) async {
        await _pump(tester, width, const _Host());

        final gesture = await tester.startGesture(
          tester.getCenter(find.byIcon(Icons.drag_indicator).first),
        );
        await gesture.moveBy(const Offset(0, 100));
        await tester.pump();
        await gesture.moveBy(const Offset(0, 40));
        await tester.pump();
        await gesture.up();
        await tester.pumpAndSettle();

        expect(_labels(tester), ['Wischen', 'Bad', 'Saugen']);
      });

      testWidgets('Enter adds an entry and keeps the focus for the next', (
        tester,
      ) async {
        await _pump(tester, width, const _Host());
        expect(find.byType(TextField), findsNWidgets(3));

        await tester.tap(find.text('Eintrag hinzufügen'));
        await tester.pumpAndSettle();
        await tester.enterText(find.byType(TextField).last, 'Fenster');
        await tester.testTextInput.receiveAction(TextInputAction.done);
        await tester.pumpAndSettle();

        expect(_labels(tester), ['Saugen', 'Wischen', 'Bad', 'Fenster']);
        final add = tester.widget<TextField>(find.byType(TextField).last);
        expect(add.controller!.text, isEmpty);
        expect(add.focusNode!.hasFocus, isTrue);

        await tester.enterText(find.byType(TextField).last, 'Küche');
        await tester.testTextInput.receiveAction(TextInputAction.done);
        await tester.pumpAndSettle();
        expect(_labels(tester).last, 'Küche');
      });

      testWidgets('an empty or duplicate entry is refused inline', (
        tester,
      ) async {
        await _pump(tester, width, const _Host());
        await tester.tap(find.text('Eintrag hinzufügen'));
        await tester.pumpAndSettle();

        await tester.testTextInput.receiveAction(TextInputAction.done);
        await tester.pumpAndSettle();
        expect(find.text(EditableList.requiredMessage), findsOneWidget);

        await tester.enterText(find.byType(TextField).last, 'saugen');
        await tester.pumpAndSettle();
        expect(find.text(EditableList.requiredMessage), findsNothing);
        await tester.testTextInput.receiveAction(TextInputAction.done);
        await tester.pumpAndSettle();
        expect(find.text(EditableList.duplicateMessage), findsOneWidget);
        expect(find.byType(TextField), findsNWidgets(4));
      });

      testWidgets('a removed entry can be brought back', (tester) async {
        await _pump(tester, width, const _Host());

        await _menuAction(tester, 1, 'Entfernen');
        expect(find.byType(AlertDialog), findsNothing);
        expect(_labels(tester), ['Saugen', 'Bad']);
        expect(find.text('„Wischen“ entfernt'), findsOneWidget);

        await tester.tap(find.text('Rückgängig'));
        await tester.pumpAndSettle();
        expect(_labels(tester), ['Saugen', 'Wischen', 'Bad']);
      });

      testWidgets('saving waits for a change and discarding resets it', (
        tester,
      ) async {
        var saves = 0;
        await _pump(tester, width, _Host(onSave: () => saves++));
        final save = find.widgetWithText(FilledButton, 'Speichern');
        expect(tester.widget<FilledButton>(save).onPressed, isNull);
        expect(find.text('Ungespeicherte Änderungen'), findsNothing);

        await tester.tap(find.byType(Switch).first);
        await tester.pumpAndSettle();
        expect(find.text('Ungespeicherte Änderungen'), findsOneWidget);
        await tester.tap(save);
        expect(saves, 1);

        await tester.tap(find.text('Verwerfen'));
        await tester.pumpAndSettle();
        expect(tester.widget<Switch>(find.byType(Switch).first).value, isTrue);
        expect(find.text('Ungespeicherte Änderungen'), findsNothing);
        expect(tester.widget<FilledButton>(save).onPressed, isNull);
      });

      testWidgets('an edit back to the saved text is not a change', (
        tester,
      ) async {
        await _pump(tester, width, const _Host());
        await tester.enterText(find.byType(TextField).first, 'Saugen x');
        await tester.pump();
        expect(find.text('Ungespeicherte Änderungen'), findsOneWidget);
        await tester.enterText(find.byType(TextField).first, 'Saugen ');
        await tester.pump();
        expect(find.text('Ungespeicherte Änderungen'), findsNothing);
      });

      testWidgets('errors stand under their row', (tester) async {
        await _pump(tester, width, const _Host(errors: {1: 'Schon da.'}));
        final text = tester.getRect(find.text('Schon da.'));
        final field = tester.getRect(find.byType(TextField).at(1));
        expect(text.top, greaterThanOrEqualTo(field.bottom));
        expect(
          text.top,
          lessThan(tester.getRect(find.byType(TextField).at(2)).top),
        );
      });

      testWidgets('read-only shows a plain list', (tester) async {
        await _pump(tester, width, const _Host(editable: false));
        expect(find.text('Saugen'), findsOneWidget);
        expect(find.byType(TextField), findsNothing);
        expect(find.byType(Switch), findsNothing);
        expect(_menu, findsNothing);
        expect(find.text('Eintrag hinzufügen'), findsNothing);
        expect(find.text('Speichern'), findsNothing);
      });

      testWidgets('an empty list says so and still offers to add', (
        tester,
      ) async {
        await _pump(tester, width, _Host(initial: []));
        expect(find.text('Noch keine Einträge.'), findsOneWidget);
        expect(find.text('Eintrag hinzufügen'), findsOneWidget);
      });
    });
  }
}
