import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/employee_dialog.dart';
import 'package:nahbar/screens/employees.dart';
import 'package:nahbar/theme.dart';

import 'master_data_test.dart' show pumpHost;
import 'support/csv_capture.dart';

String _plain(String text) => text.replaceAll('\u00a0', ' ');

DateTime _today() {
  final now = DateTime.now();
  return DateTime(now.year, now.month, now.day);
}

DateTime _in(int days) {
  final today = _today();
  return DateTime(today.year, today.month, today.day + days);
}

Future<void> _pump(WidgetTester tester, double width, Widget page) async {
  tester.view.physicalSize = Size(width, 1200);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  tester.platformDispatcher.textScaleFactorTestValue = 0.6;
  addTearDown(tester.platformDispatcher.clearAllTestValues);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(body: page),
    ),
  );
  await tester.pumpAndSettle();
}

Employee _withContractEnd(Employee e, DateTime? end) => employeeFromJson({
  ...employeeToJson(e),
  'id': e.id,
  'targetHours': e.targetHours,
  'contractEnd': end == null ? null : apiDate(end),
});

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  AppState? original;
  void signIn(String role) {
    final session = demoSavingFiles(role: role);
    original = session.original;
  }

  tearDown(() {
    if (original case final saved?) appState = saved;
    original = null;
  });

  test('the contract end and a wage travel to and from the API as days', () {
    final employee = employeeFromJson({
      'id': 'e1',
      'firstName': 'Sandra',
      'lastName': 'Hoffmeister',
      'contractEnd': '2027-01-31T00:00:00Z',
    });
    expect(employee.contractEnd, DateTime(2027, 1, 31));
    expect(employeeToJson(employee)['contractEnd'], '2027-01-31');
    expect(
      employeeToJson(employeeFromJson({'id': 'e2'}))['contractEnd'],
      isNull,
    );

    final wage = employeeWageFromJson({
      'id': 'w1',
      'validFrom': '2027-01-01',
      'hourlyCents': 1500,
      'monthlyCents': null,
    });
    expect(_plain(wage.label), '15,00 €/Std. seit 01.01.2027');
    final split = employeeWageFromJson({
      'id': 'w2',
      'validFrom': '2025-02-01',
      'hourlyCents': 1450,
      'allowance45bCents': 50,
      'totalHourlyCents': 1500,
    });
    expect(split.totalHourlyCents, 1500);
    expect(
      _plain(split.label),
      '14,50 € + 0,50 € Zulage § 45b = 15,00 €/Std. seit 01.02.2025',
    );
    expect(
      _plain(
        EmployeeWage(
          validFrom: DateTime(2027, 1, 1),
          monthlyCents: 55600,
        ).label,
      ),
      '556,00 €/Monat seit 01.01.2027',
    );
  });

  test('a contract ends soon in the next 30 days only', () {
    final today = DateTime(2027, 1, 5);
    Employee until(String? end) =>
        employeeFromJson({'id': 'e', 'contractEnd': end});
    expect(until('2027-01-31').contractEndsSoon(today), isTrue);
    expect(until('2027-01-05').contractEndsSoon(today), isTrue);
    expect(until('2027-02-04').contractEndsSoon(today), isTrue);
    expect(until('2027-02-05').contractEndsSoon(today), isFalse);
    expect(until('2027-03-31').contractEndsSoon(today), isFalse);
    expect(until('2027-01-04').contractEndsSoon(today), isFalse);
    expect(until(null).contractEndsSoon(today), isFalse);
  });

  test('the server code before_start reads as the contract-end hint', () {
    const error = ApiError(
      'invalid',
      status: 422,
      fields: {'contractEnd': 'before_start', 'exitDate': 'before_start'},
    );
    expect(
      error.fieldMessage('contractEnd'),
      'Die Befristung darf nicht vor dem Eintritt enden.',
    );
    expect(error.fieldMessage('exitDate'), 'Liegt vor dem Eintrittsdatum.');
  });

  for (final width in [320.0, 1280.0]) {
    // Story: lohn-und-befristung: Befristung endet bald
    testWidgets('${width.toInt()} px: the list marks a contract that ends '
        'within 30 days and has a sortable column', (tester) async {
      signIn('buero');
      final byName = appState.employees.toList()
        ..sort((a, b) => a.name.compareTo(b.name));
      for (final (i, end) in [(0, _in(26)), (1, _in(85))]) {
        final at = appState.employees.indexWhere((e) => e.id == byName[i].id);
        appState.employees[at] = _withContractEnd(appState.employees[at], end);
      }
      await _pump(tester, width, const EmployeesPage());

      expect(find.text('Befristung endet ${dateDe(_in(26))}'), findsOneWidget);
      expect(find.textContaining('Befristung endet'), findsOneWidget);
      expect(
        find.byWidgetPredicate(
          (w) => w is Text && w.data?.toLowerCase() == 'befristet bis',
        ),
        findsWidgets,
      );
      expect(tester.takeException(), isNull);
    });

    testWidgets('${width.toInt()} px: the section shows, enters and deletes '
        'wages', (tester) async {
      signIn('buero');
      final id = appState.employees.first.id;
      await _pump(tester, width, EmployeeDetailPage(employeeId: id));

      expect(find.text('Vergütung'), findsOneWidget);
      expect(find.text('Kein Lohn gültig oder erfasst.'), findsOneWidget);
      expect(find.text('unbefristet'), findsOneWidget);

      Future<void> save(String hourly) async {
        await tester.enterText(
          find.widgetWithText(TextField, 'Grundlohn in €/Std.'),
          hourly,
        );
        await tester.tap(find.text('Speichern'));
        await tester.pumpAndSettle();
      }

      await tester.ensureVisible(find.text('Lohn eintragen'));
      await tester.tap(find.text('Lohn eintragen'));
      await tester.pumpAndSettle();
      await save('');
      expect(
        find.text('Bitte einen Stundenlohn oder ein Monatsgehalt angeben'),
        findsOneWidget,
      );
      await save('0');
      expect(
        find.text('Bitte einen Stundenlohn oder ein Monatsgehalt angeben'),
        findsOneWidget,
      );
      await save('15,00');
      expect(
        find.text(EmployeeWage(validFrom: _today(), hourlyCents: 1500).label),
        findsWidgets,
      );
      expect(tester.takeException(), isNull);

      await tester.ensureVisible(find.byTooltip('Lohneintrag löschen'));
      await tester.tap(find.byTooltip('Lohneintrag löschen'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Löschen').last);
      await tester.pumpAndSettle();
      expect(find.text('Kein Lohn gültig oder erfasst.'), findsOneWidget);
    });

    // Story: lohn-und-befristung: Grundlohn mit Zulage § 45b
    // Story: lohn-und-befristung: Kraft ohne Zulage
    // Story: lohn-und-befristung: Zulage nur mit Stundenlohn
    testWidgets('${width.toInt()} px: the dialog splits base wage and '
        'allowance and shows the total while typing', (tester) async {
      signIn('buero');
      final id = appState.employees.first.id;
      await _pump(tester, width, EmployeeDetailPage(employeeId: id));
      await tester.ensureVisible(find.text('Lohn eintragen'));
      await tester.tap(find.text('Lohn eintragen'));
      await tester.pumpAndSettle();

      Future<void> enter(String label, String value) =>
          tester.enterText(find.widgetWithText(TextField, label), value);
      const hint = 'Die Zulage § 45b gilt nur zusammen mit einem Stundenlohn';

      await enter('Zulage § 45b in €/Std.', '0,50');
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();
      expect(find.text(hint), findsOneWidget);
      expect(await appState.employeeWages(id), isEmpty);

      await enter('Grundlohn in €/Std.', '14,50');
      await tester.pumpAndSettle();
      expect(_plain('Gesamt 15,00 €/Std.'), 'Gesamt 15,00 €/Std.');
      expect(
        find.byWidgetPredicate(
          (w) => w is Text && _plain(w.data ?? '') == 'Gesamt 15,00 €/Std.',
        ),
        findsOneWidget,
      );
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();
      final split = EmployeeWage(
        validFrom: _today(),
        hourlyCents: 1450,
        allowance45bCents: 50,
      );
      expect(
        _plain(split.label),
        '14,50 € + 0,50 € Zulage § 45b = 15,00 €/Std. seit ${dateDe(_today())}',
      );
      expect(find.text(split.label), findsWidgets);
      expect(tester.takeException(), isNull);

      await tester.ensureVisible(find.text('Lohn eintragen'));
      await tester.tap(find.text('Lohn eintragen'));
      await tester.pumpAndSettle();
      await enter('Grundlohn in €/Std.', '14,50');
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();
      final plain = EmployeeWage(validFrom: _today(), hourlyCents: 1450);
      expect(_plain(plain.label), '14,50 €/Std. seit ${dateDe(_today())}');
      expect(find.text(plain.label), findsWidgets);
      expect(find.text(split.label), findsNothing);
    });

    testWidgets('${width.toInt()} px: only wages valid today count as the '
        'current wage, the newer entry on top', (tester) async {
      signIn('buero');
      final id = appState.employees.first.id;
      await appState.saveEmployeeWage(
        id,
        EmployeeWage(validFrom: _in(-30), hourlyCents: 1500),
      );
      await appState.saveEmployeeWage(
        id,
        EmployeeWage(validFrom: _in(30), hourlyCents: 1560),
      );
      await _pump(tester, width, EmployeeDetailPage(employeeId: id));

      final current = find.text(
        EmployeeWage(validFrom: _in(-30), hourlyCents: 1500).label,
      );
      final raise = find.text(
        EmployeeWage(validFrom: _in(30), hourlyCents: 1560).label,
      );
      expect(current, findsNWidgets(2));
      expect(raise, findsOneWidget);
      expect(
        tester.getTopLeft(raise).dy,
        lessThan(tester.getTopLeft(current.last).dy),
      );
    });

    testWidgets('${width.toInt()} px: the section is missing without '
        'verguetung.lesen', (tester) async {
      signIn('betreuungskraft');
      final id = appState.employees.first.id;
      await _pump(tester, width, EmployeeDetailPage(employeeId: id));

      expect(find.text('Vergütung'), findsNothing);
      expect(find.text('Lohn eintragen'), findsNothing);
      expect(find.text('Befristung'), findsOneWidget);
    });
  }

  testWidgets('the dialog sets and clears the contract end at phone width', (
    tester,
  ) async {
    signIn('buero');
    final id = appState.employees.first.id;
    Employee current() => appState.employees.firstWhere((e) => e.id == id);

    await pumpHost(
      tester,
      (context) => showEmployeeDialog(context, existing: current()),
      size: const Size(320, 800),
    );
    await tester.ensureVisible(find.text('Befristet bis festlegen'));
    await tester.tap(find.text('Befristet bis festlegen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('OK'));
    await tester.pumpAndSettle();
    expect(find.text('Befristet bis ${dateDe(_today())}'), findsOneWidget);
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();
    expect(current().contractEnd, _today());

    await pumpHost(
      tester,
      (context) => showEmployeeDialog(context, existing: current()),
      size: const Size(320, 800),
    );
    await tester.ensureVisible(find.byTooltip('Befristet bis entfernen'));
    await tester.tap(find.byTooltip('Befristet bis entfernen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();
    expect(current().contractEnd, isNull);
  });
}
