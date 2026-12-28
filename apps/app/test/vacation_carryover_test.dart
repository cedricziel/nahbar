import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/search_select.dart';
import 'package:nahbar/screens/tenant_profile.dart';
import 'package:nahbar/screens/vacation.dart';
import 'package:nahbar/theme.dart';

/// 10 days a year and 5 carried over, 2 taken: 3 carried days are unused.
Employee _employee({required bool lapsed}) => employeeFromJson({
  'id': 'emp-1',
  'firstName': 'Sabine',
  'lastName': 'Vogt',
  'team': 'Team A',
  'employmentType': 'part_time',
  'weeklyHours': 20,
  'vacationDays': 10,
  'vacationEntitlement': 10,
  'vacationCarryover': 5,
  'vacationUsed': 2,
  'vacationCarryoverLapsing': 3,
  'vacationCarryoverLapsed': lapsed,
  'vacationCarryoverExpires': '2028-03-31',
});

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => appState.openDemo());

  // Story: urlaubsplanung: Übertrag verfällt
  test('the lapsed carryover no longer counts as remaining vacation', () {
    expect(_employee(lapsed: false).vacationRemaining, 13);
    expect(_employee(lapsed: true).vacationRemaining, 10);
  });

  for (final size in [const Size(320, 900), const Size(1280, 900)]) {
    Future<void> showAccount(WidgetTester tester, Employee employee) async {
      tester.view.physicalSize = size;
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      appState.employees
        ..clear()
        ..add(employee);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: const Scaffold(body: VacationPage()),
        ),
      );
    }

    // Story: urlaubsplanung: Übertrag verfällt
    testWidgets('the account marks the lapsing carryover at ${size.width}px', (
      tester,
    ) async {
      await showAccount(tester, _employee(lapsed: false));
      await tester.scrollUntilVisible(
        find.text('davon 3 Tage Übertrag, verfallen am 31.03.2028'),
        300,
        scrollable: find.byType(Scrollable).first,
      );

      expect(find.textContaining('13 Tage'), findsWidgets);
    });

    // Story: urlaubsplanung: Übertrag verfällt
    testWidgets(
      'the account shows what lapsed at the cutoff at ${size.width}px',
      (tester) async {
        await showAccount(tester, _employee(lapsed: true));
        await tester.scrollUntilVisible(
          find.text('3 Tage Übertrag verfallen am 31.03.2028'),
          300,
          scrollable: find.byType(Scrollable).first,
        );

        expect(find.textContaining('10 Tage'), findsWidgets);
      },
    );
  }

  // Story: urlaubsplanung: Übertrag verfällt
  testWidgets('the cutoff is set in the master data', (tester) async {
    tester.view.physicalSize = const Size(1280, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    expect(appState.tenantProfile.vacationCarryoverCutoffMonth, 3);
    expect(appState.tenantProfile.vacationCarryoverCutoffDay, 31);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: const Scaffold(
          body: SingleChildScrollView(child: VacationCutoffCard()),
        ),
      ),
    );

    await tester.enterText(find.widgetWithText(TextField, 'Tag'), '30');
    await tester.tap(find.byType(SearchSelect<int>));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Juni').last);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();

    expect(appState.tenantProfile.vacationCarryoverCutoffMonth, 6);
    expect(appState.tenantProfile.vacationCarryoverCutoffDay, 30);
    expect(find.text('Stichtag gespeichert.'), findsOneWidget);
  });
}
