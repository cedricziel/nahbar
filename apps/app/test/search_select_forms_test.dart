import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/budgets.dart';
import 'package:nahbar/screens/catalog_dialogs.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/screens/termine.dart';
import 'package:nahbar/screens/travel.dart';
import 'package:nahbar/screens/vacation.dart';
import 'package:nahbar/theme.dart';

import 'support/search_select.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() {
    original = appState;
    appState = AppState()..openDemo();
    appState.visits.clear();
  });
  tearDown(() {
    appState.dispose();
    appState = original;
  });

  Widget launcher(void Function(BuildContext) open) => Builder(
    builder: (context) => TextButton(
      onPressed: () => open(context),
      child: const Text('Dialog öffnen'),
    ),
  );

  final cases =
      <
        ({
          String name,
          Widget Function() page,
          String action,
          List<(String, String)> Function() choices,
        })
      >[
        (
          name: 'Einsatz planen',
          page: () => launcher(
            (context) =>
                showAssignmentDialog(context, monday: AppState.currentMonday()),
          ),
          action: 'Dialog öffnen',
          choices: () => [
            ('Mitarbeiter:in', appState.employees[1].name),
            (
              'Kunde',
              appState.clients.where((c) => c.status == 'active').last.name,
            ),
          ],
        ),
        (
          name: 'Einsatz verschieben',
          page: () => launcher(
            (context) => showMoveDialog(
              context,
              appState.assignments.first,
              AppState.currentMonday(),
            ),
          ),
          action: 'Dialog öffnen',
          choices: () => [('Mitarbeiter:in', appState.employees.last.name)],
        ),
        (
          name: 'Abwesenheit melden',
          page: () => launcher(showAbsenceDialog),
          action: 'Dialog öffnen',
          choices: () => [('Mitarbeiter:in', appState.employees[1].name)],
        ),
        (
          name: 'Fahrtkostenabrechnung',
          page: TravelPage.new,
          action: 'Abrechnung erzeugen',
          choices: () => [('Mitarbeiter:in', appState.employees[1].name)],
        ),
        (
          name: 'Budgetfreigabe',
          page: BudgetsPage.new,
          action: 'Freigabe erteilen',
          choices: () => [
            (
              'Kunde',
              switch (appState.clients
                  .where((c) => c.status == 'active')
                  .last) {
                final c =>
                  '${c.name} · ${euro(c.usedCents)} offen / ${euro(c.account.availableCents)} verfügbar',
              },
            ),
          ],
        ),
        (
          name: 'Termin anlegen',
          page: TerminePage.new,
          action: 'Termin anlegen',
          choices: () => [
            (
              'Kunde',
              appState.clients.where((c) => c.status == 'active').last.name,
            ),
            ('Mitarbeiter:in', appState.employees[1].name),
          ],
        ),
        (
          name: 'Leistungskatalog',
          page: () => launcher(showServiceTypeDialog),
          action: 'Dialog öffnen',
          choices: () => [('Kategorie', ServiceType.categories.values.last)],
        ),
        (
          name: 'Kostenträgerkatalog',
          page: () => launcher(showPayerDialog),
          action: 'Dialog öffnen',
          choices: () => [('Art', Payer.types.values.last)],
        ),
      ];

  for (final width in [320.0, 1280.0]) {
    for (final scenario in cases) {
      testWidgets('${scenario.name} supports search at $width px', (
        tester,
      ) async {
        tester.view.physicalSize = Size(width, 900);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(body: scenario.page()),
          ),
        );
        await tester.pumpAndSettle();
        await tester.tap(find.text(scenario.action).first);
        await tester.pumpAndSettle();

        for (final (label, option) in scenario.choices()) {
          // The dialog is the topmost route; a page behind it may carry a
          // filter of the same name.
          final field = find.widgetWithText(TextField, label).last;
          await searchAndSelect(
            tester,
            field,
            option,
            query: option.split(' ').first,
          );
          expect(tester.widget<TextField>(field).controller!.text, option);
        }
        expect(tester.takeException(), isNull);
      });
    }
  }
}
