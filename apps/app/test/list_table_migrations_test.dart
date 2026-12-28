import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/employees.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

import 'support/csv_capture.dart';
import 'support/fake_api.dart';
import 'support/me.dart';
import 'support/search_select.dart';
import 'support/table_filters.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  for (final width in [320.0, 1280.0]) {
    group('${width.toInt()} px', () {
      testWidgets('staff filters, sort, paging and export agree', (
        tester,
      ) async {
        final session = demoSavingFiles();
        addTearDown(() => appState = session.original);
        appState.employees
          ..clear()
          ..addAll([
            for (var n = 1; n <= 54; n++) _employee(n),
            _employee(55, employment: 'minijob'),
            _employee(56, team: 'Süd'),
          ]);

        await _pump(tester, width, const EmployeesPage());
        await searchAndSelect(tester, _field('Team'), 'Team Nord');
        await searchAndSelect(tester, _field('Beschäftigung'), 'Vollzeit');
        final summary = find.text(
          width < 600 ? 'Gesamt: 54 Personen' : '54 Personen',
        );
        expect(summary, findsOneWidget);
        final bottom = tester.getBottomLeft(summary);

        final sort = find.byKey(const Key('sort-name'));
        await _reveal(tester, find.text('Kraft 01'), step: 210, alignment: .85);
        expect(find.text('Kraft 01').hitTestable(), findsOneWidget);
        expect(tester.any(find.byType(MobileCard)), width == 320);
        await _tap(tester, sort);
        await _reveal(tester, find.text('Kraft 54'), step: 210, alignment: .85);
        expect(find.text('Kraft 54').hitTestable(), findsOneWidget);
        expect(find.text('Kraft 01'), findsNothing);

        await _tap(tester, find.text('Export'));
        final lines = csvLines(session.saved.single);
        expect(lines, hasLength(55));
        expect(lines.skip(1).map((line) => line.split(';').first), [
          for (var n = 54; n >= 1; n--) _staffName(n),
        ]);

        await _reveal(tester, find.text('Kraft 01'));
        expect(find.text('Kraft 01').hitTestable(), findsOneWidget);
        expect(tester.getBottomLeft(summary), bottom);
        expect(tester.takeException(), isNull);
      });

      testWidgets('staff without a team have a team filter of their own', (
        tester,
      ) async {
        final session = demoSavingFiles();
        addTearDown(() => appState = session.original);
        appState.employees
          ..clear()
          ..addAll([_employee(1), _employee(2), _employee(3, team: '')]);
        Finder total(int n) =>
            find.text(width < 600 ? 'Gesamt: $n Personen' : '$n Personen');

        await _pump(tester, width, const EmployeesPage());
        await searchAndSelect(tester, _field('Team'), 'Ohne Team');
        expect(total(1), findsOneWidget);

        await searchAndSelect(tester, _field('Team'), 'Alle Teams', query: '');
        expect(total(3), findsOneWidget);
      });

      testWidgets('staff table shows empty and load error states', (
        tester,
      ) async {
        var fail = false;
        final original = appState;
        appState = await _connect(
          tester,
          staff: () {
            if (fail) throw const FakeHttpError(503);
            return {'items': []};
          },
        );
        addTearDown(() => appState = original);
        await _pump(tester, width, const EmployeesPage());
        await _reveal(tester, find.byType(EmptyState));
        expect(
          find.text(width < 600 ? 'Gesamt: 0 Personen' : '0 Personen'),
          findsOneWidget,
        );
        expect(
          tester
              .widget<ExportButton>(find.widgetWithText(ExportButton, 'Export'))
              .file,
          isNull,
        );

        fail = true;
        await tester.runAsync(
          () => expectLater(appState.refresh(), throwsA(isA<ApiError>())),
        );
        await tester.pumpAndSettle();
        await _reveal(tester, find.byType(LoadError));
        expect(
          find.text('Mitarbeitende konnten nicht geladen werden.'),
          findsOneWidget,
        );
        fail = false;
        await _tap(tester, find.text('Erneut versuchen'));
        await _reveal(tester, find.byType(EmptyState));
        expect(tester.takeException(), isNull);
      });

      testWidgets('invoice filters, sort, paging and export agree', (
        tester,
      ) async {
        final saved = <Download>[];
        final state = await _connect(
          tester,
          saver: (file) async => saved.add(file),
        );

        await _pump(tester, width, InvoicesPage(state: state));
        await openTableFilters(tester);
        await _reveal(tester, _field('Team'), step: 210);
        await searchAndSelect(tester, _field('Team'), 'Nord');
        await _reveal(tester, _field('Kostenträger'), step: 210);
        await searchAndSelect(tester, _field('Kostenträger'), 'Pflegekasse A');
        final summary = find.text(
          width < 600 ? 'Gesamt: 54 Belege' : '54 Belege',
        );
        expect(summary, findsOneWidget);
        expect(
          find.text(width < 600 ? 'Summe: ${euro(148500)}' : euro(148500)),
          findsOneWidget,
        );
        final bottom = tester.getBottomLeft(summary);

        final sort = find.byKey(const Key('sort-amount'));
        await _tap(tester, sort);
        await _reveal(tester, find.text('RE-01'), step: 210, alignment: .85);
        expect(find.text('RE-01').hitTestable(), findsOneWidget);
        expect(tester.any(find.byType(MobileCard)), width == 320);
        await _tap(tester, sort);
        await _reveal(tester, find.text('RE-54'), step: 210, alignment: .85);
        expect(find.text('RE-54').hitTestable(), findsOneWidget);
        expect(find.text('RE-01'), findsNothing);

        // The page header is only built near the viewport, so go back up.
        tester
            .widget<CustomScrollView>(find.byType(CustomScrollView))
            .controller!
            .jumpTo(0);
        await tester.pumpAndSettle();
        await _tap(tester, find.text('Listen-CSV'));
        final lines = csvLines(saved.single);
        expect(lines, hasLength(55));
        expect(lines.skip(1).map((line) => line.split(';').first), [
          for (var n = 54; n >= 1; n--) _invoiceNumber(n),
        ]);

        await _reveal(tester, find.text('RE-01'));
        expect(find.text('RE-01').hitTestable(), findsOneWidget);
        expect(tester.getBottomLeft(summary), bottom);
        expect(tester.takeException(), isNull);
      });

      testWidgets('invoice scope errors can be retried into an empty list', (
        tester,
      ) async {
        var fail = true;
        final state = await _connect(
          tester,
          scoped: () {
            if (fail) throw const FakeHttpError(503);
            return {'items': []};
          },
        );

        await _pump(
          tester,
          width,
          InvoicesPage(state: state, initialTeam: 'Nord'),
        );
        await _reveal(tester, find.byType(LoadError));
        expect(find.byType(EmptyState), findsNothing);

        fail = false;
        await _tap(tester, find.text('Erneut versuchen'));
        await _reveal(tester, find.byType(EmptyState));
        expect(
          find.text(width < 600 ? 'Gesamt: 0 Belege' : '0 Belege'),
          findsOneWidget,
        );
        expect(
          tester.widget<ExportButton>(find.byType(ExportButton)).file,
          isNull,
        );
        expect(tester.takeException(), isNull);
      });
    });
  }
}

String _staffName(int n) => 'Kraft ${n.toString().padLeft(2, '0')}';
String _invoiceNumber(int n) => 'RE-${n.toString().padLeft(2, '0')}';

Employee _employee(
  int n, {
  String team = 'Nord',
  String employment = 'full_time',
}) => Employee(
  id: '$n',
  firstName: 'Kraft',
  lastName: n.toString().padLeft(2, '0'),
  team: team,
  employmentType: employment,
  weeklyHours: 40,
  targetHours: 160,
  plannedHours: 160,
  actualHours: 160,
  vacationDays: 30,
  vacationUsed: 5,
  qualifications: const ['Fachkraft'],
);

Map<String, dynamic> _invoice(int n, {String payer = 'Pflegekasse A'}) => {
  'id': '$n',
  'number': _invoiceNumber(n),
  'clientName': 'Kunde $n',
  'payerName': payer,
  'periodStart': '2027-02-01',
  'periodEnd': '2027-02-28',
  'status': 'issued',
  'totalCents': 100 * n,
  'lines': [],
};

Future<AppState> _connect(
  WidgetTester tester, {
  FileSaver? saver,
  Map<String, dynamic> Function()? scoped,
  Map<String, dynamic> Function()? staff,
}) async {
  final north = [
    for (var n = 1; n <= 54; n++) _invoice(n),
    _invoice(55, payer: 'Pflegekasse B'),
  ];
  final api = FakeApi((request) {
    return switch (request.path) {
      '/auth/login' => {'token': 'token'},
      '/me' => {
        'id': 'user',
        'name': 'Testperson',
        'email': 'office@example.test',
        'team': '',
        'tenantId': 'tenant',
        'tenantName': 'Testbetrieb',
        ...meAccess('office'),
      },
      '/employees' =>
        staff?.call() ??
            {
              'items': [
                {
                  'id': '1',
                  'firstName': 'Test',
                  'lastName': 'Kraft',
                  'team': 'Nord',
                },
              ],
            },
      '/invoices' when request.queryParameters['team'] == 'Nord' =>
        scoped?.call() ?? {'items': north},
      '/invoices' => {
        'items': [...north, _invoice(56)],
      },
      _ => {'items': []},
    };
  });
  final state = api.state(saver: saver);
  addTearDown(state.dispose);
  expect(
    await tester.runAsync(() => state.connect('office@example.test', 'pw')),
    isTrue,
  );
  return state;
}

Future<void> _pump(WidgetTester tester, double width, Widget page) async {
  tester.view.physicalSize = Size(width, 900);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(body: page),
    ),
  );
  await tester.pumpAndSettle();
}

Finder _field(String label) => find.widgetWithText(TextField, label);

Future<void> _tap(WidgetTester tester, Finder finder) async {
  await tester.ensureVisible(finder);
  await tester.pumpAndSettle();
  await tester.tap(finder);
  await tester.pumpAndSettle();
}

Future<void> _reveal(
  WidgetTester tester,
  Finder finder, {
  double step = 700,
  double alignment = .5,
}) async {
  if (finder.evaluate().isEmpty) {
    final table = find.byType(CustomScrollView);
    final controller = tester.widget<CustomScrollView>(table).controller;
    await tester.scrollUntilVisible(
      finder,
      step,
      scrollable: find.byWidgetPredicate(
        (widget) => widget is Scrollable && widget.controller == controller,
      ),
    );
  }
  await Scrollable.ensureVisible(tester.element(finder), alignment: alignment);
  await tester.pumpAndSettle();
}
