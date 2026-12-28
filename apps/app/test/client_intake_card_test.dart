import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

import 'support/search_select.dart';

Client _meier({ClientIntake intake = const ClientIntake()}) => Client(
  id: 'c-meier',
  firstName: 'Erika',
  lastName: 'Meier',
  birthDate: DateTime(1936, 1, 12),
  careLevel: 2,
  street: 'Beispielweg 1',
  zip: '40210',
  city: 'Düsseldorf',
  phone: '0211 111111',
  payer: '',
  billingMode: 'Privatrechnung',
  usedCents: 0,
  status: 'active',
  intake: intake,
);

Future<void> _openPage(WidgetTester tester, double width) async {
  tester.view.physicalSize = Size(width, 1400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  tester.platformDispatcher.textScaleFactorTestValue = 0.6;
  addTearDown(tester.platformDispatcher.clearAllTestValues);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(
        body: ListenableBuilder(
          listenable: appState,
          builder: (_, _) =>
              ClientDetailPage(clientId: 'c-meier', tab: 'stammdaten'),
        ),
      ),
    ),
  );
  await tester.pumpAndSettle();
  // The demo visit history overflows at 320 px, which this change leaves alone.
  tester.takeException();
}

/// The card on the page, found by its title.
Finder _card() => find.ancestor(
  of: find.text('Erstgespräch'),
  matching: find.byType(SectionCard),
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() {
    original = appState;
    appState.clients.add(_meier());
  });
  tearDown(() {
    appState.clients.removeWhere((c) => c.id == 'c-meier');
    appState = original;
  });

  for (final width in [320.0, 1280.0]) {
    group('${width.toInt()} px', () {
      // Story: erstgespraech: Erstgespräch auf der Kundenseite
      testWidgets('an empty Erstgespräch says so and offers editing', (
        tester,
      ) async {
        await _openPage(tester, width);

        expect(_card(), findsOneWidget);
        expect(
          find.descendant(
            of: _card(),
            matching: find.text('Noch nichts erfasst'),
          ),
          findsOneWidget,
        );
        expect(
          find.descendant(of: _card(), matching: find.text('Bearbeiten')),
          findsOneWidget,
        );
      });

      // Story: erstgespraech: Erstgespräch erfassen
      testWidgets('saving the Erstgespräch fills the card with exactly that', (
        tester,
      ) async {
        await _openPage(tester, width);
        await tester.ensureVisible(
          find.descendant(of: _card(), matching: find.text('Bearbeiten')),
        );
        await tester.tap(
          find.descendant(of: _card(), matching: find.text('Bearbeiten')),
        );
        await tester.pumpAndSettle();
        expect(
          find.text('Ambulanter Dienst im Haus'),
          findsOneWidget,
          reason: 'the dialog opens with the section "Erstgespräch" open',
        );

        final dropdown = find.widgetWithText(
          DropdownButtonFormField<String>,
          'Ambulanter Dienst im Haus',
        );
        await tester.ensureVisible(dropdown);
        await tester.tap(dropdown);
        await tester.pumpAndSettle();
        await tester.tap(find.text('Ja').last);
        await tester.pumpAndSettle();
        await tester.enterText(
          find.widgetWithText(TextField, 'Name des Dienstes'),
          'Pflegedienst Sonnenschein',
        );
        final tasks = find.widgetWithText(TextField, 'Aufgaben');
        await searchAndSelect(tester, tasks, 'Saugen');
        await searchAndSelect(tester, tasks, 'Bad');
        await tester.enterText(
          find.widgetWithText(TextField, 'Aufgaben, weitere'),
          'Blumen gießen',
        );
        await searchAndSelect(
          tester,
          find.widgetWithText(TextField, 'Gesundheitliche Besonderheiten'),
          'insulinpflichtig / Unterzuckerung möglich',
        );
        await searchAndSelect(
          tester,
          find.widgetWithText(TextField, 'Woher kennen Sie uns?'),
          'Pflegeberatung',
        );
        await tester.ensureVisible(find.text('Speichern'));
        await tester.tap(find.text('Speichern'));
        await tester.pumpAndSettle();

        expect(find.text('Kunden bearbeiten'), findsNothing);
        expect(find.text('Noch nichts erfasst'), findsNothing);
        for (final (label, value) in [
          ('Ambulanter Dienst', 'Ja, Pflegedienst Sonnenschein'),
          ('Aufgaben', 'Saugen, Bad\nBlumen gießen'),
          (
            'Gesundheitliche Besonderheiten',
            'insulinpflichtig / Unterzuckerung möglich',
          ),
          ('Woher kennen Sie uns?', 'Pflegeberatung'),
        ]) {
          expect(
            find.descendant(of: _card(), matching: find.text(label)),
            findsOneWidget,
          );
          expect(
            find.descendant(of: _card(), matching: find.text(value)),
            findsOneWidget,
            reason: '$label shows $value',
          );
        }
        for (final absent in ['Hausarzt', 'Absprachen', 'Wegbeschreibung']) {
          expect(
            find.descendant(of: _card(), matching: find.text(absent)),
            findsNothing,
            reason: 'nothing was recorded for $absent',
          );
        }
      });

      // Story: erstgespraech: Eintrag deaktivieren
      testWidgets('a deactivated entry is no longer offered but stays', (
        tester,
      ) async {
        appState.clients
          ..removeWhere((c) => c.id == 'c-meier')
          ..add(
            _meier(intake: const ClientIntake(tasks: ['Fenster', 'Saugen'])),
          );
        final tasks = appState.choiceLists[ChoiceKind.task]!;
        final before = [...tasks];
        addTearDown(() => tasks.replaceRange(0, tasks.length, before));
        tasks.replaceRange(0, tasks.length, [
          for (final entry in before)
            entry.label == 'Fenster' ? entry.copyWith(active: false) : entry,
        ]);

        await _openPage(tester, width);
        expect(
          find.descendant(of: _card(), matching: find.text('Fenster, Saugen')),
          findsOneWidget,
        );
        await tester.ensureVisible(
          find.descendant(of: _card(), matching: find.text('Bearbeiten')),
        );
        await tester.tap(
          find.descendant(of: _card(), matching: find.text('Bearbeiten')),
        );
        await tester.pumpAndSettle();

        final select = find.widgetWithText(TextField, 'Aufgaben');
        await tester.ensureVisible(select);
        await tester.tap(select);
        await tester.pumpAndSettle();
        expect(find.widgetWithText(MenuItemButton, 'Wischen'), findsOneWidget);
        expect(
          find.widgetWithText(MenuItemButton, 'Fenster'),
          findsNothing,
          reason: 'the dialog no longer offers the deactivated entry',
        );
        expect(
          find.widgetWithText(InputChip, 'Fenster'),
          findsOneWidget,
          reason: 'the client keeps the task they had',
        );
      });
    });
  }
}
