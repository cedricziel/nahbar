import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/employee_dialog.dart';
import 'package:nahbar/screens/employees.dart';
import 'package:nahbar/screens/tenant_profile.dart';
import 'package:nahbar/theme.dart';

import 'master_data_test.dart' show pumpHost;

const _sizes = [Size(320, 900), Size(1280, 900)];

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => appState.openDemo());

  Finder checkbox(String label) => find.widgetWithText(CheckboxListTile, label);
  Finder field(String label) => find.widgetWithText(TextField, label);

  Future<void> setFullTime(double hours) => appState.saveFullTimeHours(hours);

  Future<void> open(WidgetTester tester, Size size, {Employee? existing}) =>
      pumpHost(
        tester,
        (context) => showEmployeeDialog(context, existing: existing),
        size: size,
      );

  Future<void> fill(WidgetTester tester, String last) async {
    await tester.enterText(field('Vorname'), 'Petra');
    await tester.enterText(field('Nachname'), last);
  }

  Employee saved(String last) =>
      appState.employees.firstWhere((e) => e.lastName == last);

  test('the employment type follows from the flags and the hours', () {
    String type(
      bool honorary,
      bool minijob,
      double hours, [
      double full = 40,
    ]) => employmentTypeFor(
      honorary: honorary,
      minijob: minijob,
      weeklyHours: hours,
      fullTimeHours: full,
    );
    expect(type(true, false, 0), 'honorary');
    expect(type(false, true, 6), 'minijob');
    expect(type(false, false, 20), 'part_time');
    expect(type(false, false, 40), 'full_time');
    expect(type(false, false, 39), 'part_time');
    expect(type(false, false, 39, 39), 'full_time');
  });

  test('percent and hours convert with two decimals at most', () {
    expect(hoursFromPercent(50, 40), 20);
    expect(hoursFromPercent(30, 39), 11.7);
    expect(percentOfFullTime(20, 40), 50);
    expect(weeklyHoursWithShare(20, 40), '20 h (50 %)');
    expect(weeklyHoursWithShare(11.7, 39), '11,7 h (30 %)');
    expect(plainNumber(11.70), '11,7');
    expect(plainNumber(20), '20');
  });

  test('a tenant keeps its full-time hours when the profile is read', () {
    expect(tenantProfileFromJson({'name': 'A'}).fullTimeWeeklyHours, 39.5);
    expect(
      tenantProfileFromJson({'fullTimeWeeklyHours': 39}).fullTimeWeeklyHours,
      39,
    );
    final json = employeeToJson(
      employeeFromJson({'id': 'e1', 'employmentType': 'minijob'}),
    );
    expect(json['minijob'], isTrue);
    expect(json['honorary'], isFalse);
  });

  // Story: mitarbeiter-erfassung: Halbe Stelle in Prozent
  for (final width in [320.0, 1280.0]) {
    testWidgets('the employee page shows hours with their share at '
        '${width.toInt()} px', (tester) async {
      await setFullTime(40);
      final half = employeeFromJson({
        'id': 'half',
        'firstName': 'Petra',
        'lastName': 'Seite',
        'team': 'A',
        'employmentType': 'part_time',
        'weeklyHours': 20,
      });
      await appState.saveEmployee(half);
      tester.view.physicalSize = Size(width, 1200);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      tester.platformDispatcher.textScaleFactorTestValue = 0.6;
      addTearDown(tester.platformDispatcher.clearAllTestValues);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(body: EmployeeDetailPage(employeeId: 'half')),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.textContaining('20 h (50 %)/Woche'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  }

  for (final size in _sizes) {
    final at = '${size.width.toInt()} px';

    // Story: mitarbeiter-erfassung: Basisqualifikation ankreuzen
    testWidgets('ticking the basic qualification keeps first aid at $at', (
      tester,
    ) async {
      final petra = employeeFromJson({
        'id': 'petra',
        'firstName': 'Petra',
        'lastName': 'Basis$at',
        'team': 'A',
        'employmentType': 'part_time',
        'weeklyHours': 20,
        'qualifications': [
          {'name': 'Erste Hilfe'},
        ],
      });
      await appState.saveEmployee(petra);
      await open(tester, size, existing: petra);
      expect(
        tester.widget<CheckboxListTile>(checkbox(basicQualification)).value,
        isFalse,
      );
      await tester.ensureVisible(checkbox(basicQualification));
      await tester.tap(checkbox(basicQualification));
      await tester.pump();
      expect(tester.takeException(), isNull);
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();
      expect(saved('Basis$at').qualifications, [
        basicQualification,
        'Erste Hilfe',
      ]);
    });

    // Story: mitarbeiter-erfassung: Basisqualifikation entfernen
    testWidgets('unticking the basic qualification removes only it at $at', (
      tester,
    ) async {
      final petra = employeeFromJson({
        'id': 'petra2',
        'firstName': 'Petra',
        'lastName': 'Ohne$at',
        'team': 'A',
        'employmentType': 'part_time',
        'weeklyHours': 20,
        'qualifications': [
          {'name': basicQualification},
          {'name': 'Erste Hilfe'},
        ],
      });
      await appState.saveEmployee(petra);
      await open(tester, size, existing: petra);
      expect(
        tester.widget<CheckboxListTile>(checkbox(basicQualification)).value,
        isTrue,
      );
      expect(
        tester
            .widget<TextField>(
              field('Weitere Qualifikationen (durch Komma getrennt)'),
            )
            .controller!
            .text,
        'Erste Hilfe',
      );
      await tester.ensureVisible(checkbox(basicQualification));
      await tester.tap(checkbox(basicQualification));
      await tester.pump();
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();
      expect(saved('Ohne$at').qualifications, ['Erste Hilfe']);
    });

    // Story: mitarbeiter-erfassung: Halbe Stelle in Prozent
    testWidgets('half a position in percent is saved as hours at $at', (
      tester,
    ) async {
      await setFullTime(40);
      await open(tester, size);
      await fill(tester, 'Halb$at');
      await tester.tap(find.text('Prozent'));
      await tester.pump();
      await tester.enterText(field('Anteil der Vollzeit in Prozent'), '50');
      await tester.pump();
      expect(find.text('50 % = 20 h'), findsOneWidget);
      await tester.tap(find.text('Anlegen'));
      await tester.pumpAndSettle();
      final created = saved('Halb$at');
      expect(created.weeklyHours, 20);
      expect(created.employmentType, 'part_time');
      expect(weeklyHoursWithShare(created.weeklyHours, 40), '20 h (50 %)');
    });

    // Story: mitarbeiter-erfassung: Krummer Anteil
    testWidgets('an odd share is saved with two decimals at $at', (
      tester,
    ) async {
      await setFullTime(39);
      await open(tester, size);
      await fill(tester, 'Krumm$at');
      await tester.tap(find.text('Prozent'));
      await tester.pump();
      await tester.enterText(field('Anteil der Vollzeit in Prozent'), '30');
      await tester.pump();
      expect(find.text('30 % = 11,7 h'), findsOneWidget);
      await tester.tap(find.text('Anlegen'));
      await tester.pumpAndSettle();
      expect(saved('Krumm$at').weeklyHours, 11.7);
      await setFullTime(40);
    });

    testWidgets('switching the unit converts the value at $at', (tester) async {
      await setFullTime(40);
      await open(tester, size);
      await tester.enterText(field('Wochenstunden'), '10');
      await tester.tap(find.text('Prozent'));
      await tester.pump();
      expect(
        tester
            .widget<TextField>(field('Anteil der Vollzeit in Prozent'))
            .controller!
            .text,
        '25',
      );
      await tester.tap(find.text('Stunden'));
      await tester.pump();
      expect(
        tester.widget<TextField>(field('Wochenstunden')).controller!.text,
        '10',
      );
    });

    testWidgets('honorary and minijob together are refused at $at', (
      tester,
    ) async {
      await open(tester, size);
      await fill(tester, 'Beides$at');
      await tester.ensureVisible(checkbox('Ehrenamt'));
      await tester.tap(checkbox('Ehrenamt'));
      await tester.tap(checkbox('Minijob'));
      await tester.pump();
      await tester.tap(find.text('Anlegen'));
      await tester.pumpAndSettle();
      expect(
        find.text('Eine Kraft ist entweder ehrenamtlich oder im Minijob tätig'),
        findsOneWidget,
      );
      expect(
        appState.employees.where((e) => e.lastName == 'Beides$at'),
        isEmpty,
      );
    });

    testWidgets('an honorary employee may have no hours at $at', (
      tester,
    ) async {
      await open(tester, size);
      await fill(tester, 'Ehre$at');
      await tester.enterText(field('Wochenstunden'), '0');
      await tester.ensureVisible(checkbox('Ehrenamt'));
      await tester.tap(checkbox('Ehrenamt'));
      await tester.pump();
      await tester.tap(find.text('Anlegen'));
      await tester.pumpAndSettle();
      final created = saved('Ehre$at');
      expect(created.employmentType, 'honorary');
      expect(created.targetHours, 0);
    });

    // Story: mitarbeiter-erfassung: Vollzeit ab 39,5 Stunden
    testWidgets('the master data of a fresh tenant show 39,5 full-time hours '
        'at $at', (tester) async {
      tester.view.physicalSize = size;
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final fresh = AppState();
      addTearDown(fresh.dispose);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: SingleChildScrollView(child: FullTimeHoursCard(state: fresh)),
          ),
        ),
      );
      expect(
        tester
            .widget<TextField>(field('Vollzeit-Wochenstunden'))
            .controller!
            .text,
        '39,5',
      );
      await tester.enterText(field('Vollzeit-Wochenstunden'), '39,5');
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();
      expect(fresh.tenantProfile.fullTimeWeeklyHours, 39.5);
      expect(find.text('Vollzeit gespeichert.'), findsOneWidget);
    });

    // Story: mitarbeiter-erfassung: Vollzeit auf 39 Stunden stellen
    testWidgets('the full-time hours are set in the master data at $at', (
      tester,
    ) async {
      tester.view.physicalSize = size;
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await setFullTime(40);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: const Scaffold(
            body: SingleChildScrollView(child: FullTimeHoursCard()),
          ),
        ),
      );
      expect(field('Vollzeit-Wochenstunden'), findsOneWidget);
      expect(
        tester
            .widget<TextField>(field('Vollzeit-Wochenstunden'))
            .controller!
            .text,
        '40',
      );
      await tester.enterText(field('Vollzeit-Wochenstunden'), '39');
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();
      expect(appState.tenantProfile.fullTimeWeeklyHours, 39);
      expect(find.text('Vollzeit gespeichert.'), findsOneWidget);
      await setFullTime(40);
    });
  }
}
