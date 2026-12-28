import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/client_intake_model.dart' show demoChoiceLists;
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/client_choices.dart';
import 'package:nahbar/screens/client_dialog.dart';
import 'package:nahbar/screens/settings.dart';
import 'package:nahbar/theme.dart';

import 'master_data_test.dart' show pumpHost;
import 'support/fake_api.dart';
import 'support/me.dart';

const _duplicate = 'Diesen Eintrag gibt es schon.';

Future<void> _openCard(WidgetTester tester, double width) async {
  tester.view.physicalSize = Size(width, 2400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      themeAnimationDuration: Duration.zero,
      home: const Scaffold(
        body: SingleChildScrollView(child: ClientChoicesCard()),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

/// The card of the list [title].
Finder _card(String title) =>
    find.ancestor(of: find.text(title), matching: find.byType(Container)).first;

/// Adds [text] as a new entry of the list [title] with Enter; no save.
Future<void> _add(WidgetTester tester, String title, String text) async {
  final open = find.descendant(
    of: _card(title),
    matching: find.text('Eintrag hinzufügen'),
  );
  await tester.ensureVisible(open);
  await tester.tap(open);
  await tester.pumpAndSettle();
  await tester.enterText(
    find.descendant(of: _card(title), matching: find.byType(TextField)).last,
    text,
  );
  await tester.testTextInput.receiveAction(TextInputAction.done);
  await tester.pumpAndSettle();
}

Future<void> _save(WidgetTester tester, String title) async {
  final save = find.descendant(
    of: _card(title),
    matching: find.widgetWithText(FilledButton, 'Speichern'),
  );
  await tester.ensureVisible(save);
  await tester.tap(save);
  await tester.pumpAndSettle();
}

/// Adds [text] to the list [title] and saves that list.
Future<void> _addAndSave(WidgetTester tester, String title, String text) async {
  await _add(tester, title, text);
  await _save(tester, title);
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  void resetLists() => demoChoiceLists().forEach(
    (kind, entries) => appState.choiceLists[kind]!
      ..clear()
      ..addAll(entries),
  );
  setUp(() {
    original = appState;
    appState.openDemo();
    resetLists();
  });
  tearDown(() {
    appState = original;
    appState.openDemo();
    resetLists();
  });

  for (final width in [320.0, 1280.0]) {
    group('${width.toInt()} px', () {
      // Story: erstgespraech: Aufgabenliste erweitern
      testWidgets('a new task is offered in the dialog, a second one refused', (
        tester,
      ) async {
        await _openCard(tester, width);
        for (final task in ['Saugen', 'Wischen', 'Bad', 'Fenster', 'Küche']) {
          expect(find.widgetWithText(TextField, task), findsOneWidget);
        }

        await _addAndSave(tester, 'Aufgaben', 'Einkaufen');
        expect(
          appState.activeChoices(ChoiceKind.task).map((e) => e.label),
          contains('Einkaufen'),
        );

        // pumpHost swaps in an unthemed app; clear the themed one first.
        await tester.pumpWidget(const SizedBox.shrink());
        await pumpHost(
          tester,
          (context) => showClientDialog(context),
          size: Size(width, 900),
        );
        if (width < 600) {
          await tester.ensureVisible(find.text('Erstgespräch'));
          await tester.tap(find.text('Erstgespräch'));
          await tester.pumpAndSettle();
        }
        final select = find.widgetWithText(TextField, 'Aufgaben');
        await tester.ensureVisible(select);
        await tester.tap(select);
        await tester.pumpAndSettle();
        expect(
          find.widgetWithText(MenuItemButton, 'Einkaufen'),
          findsOneWidget,
        );
        Navigator.of(tester.element(find.text('Abbrechen'))).pop();
        await tester.pumpAndSettle();

        await _openCard(tester, width);
        await _add(tester, 'Aufgaben', 'einkaufen');
        expect(find.text(_duplicate), findsOneWidget);
        expect(
          appState.choiceLists[ChoiceKind.task]!.where(
            (e) => e.label.toLowerCase() == 'einkaufen',
          ),
          hasLength(1),
        );
      });

      testWidgets('the message of the server stands at the refused entry', (
        tester,
      ) async {
        final api = FakeApi((request) {
          switch (request.path) {
            case '/auth/login':
              return {'token': 'test-token'};
            case '/me':
              return {
                'id': 'user',
                'name': 'Büro',
                'email': 'buero@example.de',
                ...meAccess('office'),
                'tenantId': 'tenant',
                'tenantName': 'Testbetrieb',
                'team': '',
              };
          }
          if (request.path.startsWith('/settings/client-choices/')) {
            if (request.method == 'PUT') {
              throw const FakeHttpError(422, {
                'error': 'validation failed',
                'fields': {'items[1].label': 'duplicate'},
                'messages': {'items[1].label': _duplicate},
              });
            }
            return {
              'items': [
                {'id': 't1', 'label': 'Saugen', 'active': true, 'position': 1},
              ],
            };
          }
          return {'items': []};
        });
        final state = api.state();
        addTearDown(state.dispose);
        expect(
          await tester.runAsync(() => state.connect('buero@example.de', 'x')),
          isTrue,
        );
        appState = state;
        await _openCard(tester, width);

        await _addAndSave(tester, 'Aufgaben', 'Putzen');

        expect(find.text(_duplicate), findsOneWidget);
        expect(api.calls.where((c) => c.startsWith('PUT')), hasLength(1));
      });

      testWidgets('a list can be sorted and an entry deactivated', (
        tester,
      ) async {
        await _openCard(tester, width);
        final card = _card('Aufgaben');
        final menus = find.descendant(
          of: card,
          matching: find.byTooltip('Weitere Aktionen'),
        );
        await tester.ensureVisible(menus.first);
        await tester.tap(menus.first);
        await tester.pumpAndSettle();
        await tester.tap(find.text('Nach unten').last);
        await tester.pumpAndSettle();
        final off = find.descendant(of: card, matching: find.byType(Switch));
        await tester.ensureVisible(off.at(3));
        await tester.tap(off.at(3));
        await tester.pumpAndSettle();
        await _save(tester, 'Aufgaben');

        final tasks = appState.choiceLists[ChoiceKind.task]!;
        expect(tasks.map((e) => e.label).take(2), ['Wischen', 'Saugen']);
        expect(tasks.where((e) => !e.active).map((e) => e.label), ['Fenster']);
        expect(
          appState.activeChoices(ChoiceKind.task).map((e) => e.label),
          isNot(contains('Fenster')),
        );
      });

      testWidgets('saving waits for a change', (tester) async {
        await _openCard(tester, width);
        final save = find.descendant(
          of: _card('Aufgaben'),
          matching: find.widgetWithText(FilledButton, 'Speichern'),
        );
        expect(tester.widget<FilledButton>(save).onPressed, isNull);
        await _add(tester, 'Aufgaben', 'Einkaufen');
        expect(tester.widget<FilledButton>(save).onPressed, isNotNull);
        expect(find.text('Ungespeicherte Änderungen'), findsOneWidget);
      });
    });
  }

  testWidgets('the lists are a tab of the settings with their own route', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1280, 1000);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    expect(SettingsSection.clientChoices.path, '/settings/client-choices');
    expect(SettingsSection.clientChoices.available, isTrue);

    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: const Scaffold(
          body: SettingsPage(section: SettingsSection.clientChoices),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Kundenlisten'), findsOneWidget);
    expect(
      find.text('Gesundheitliche Besonderheiten', skipOffstage: false),
      findsWidgets,
    );
    expect(find.widgetWithText(TextField, 'Saugen'), findsOneWidget);
  });
}
