import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/theme.dart';

import 'support/fake_api.dart';
import 'support/me.dart';
import 'support/search_select.dart';

Map<String, dynamic> _invoice(String id, String client, int cents) => {
  'id': id,
  'number': 'RE-$id',
  'clientName': client,
  'payerName': 'AOK',
  'periodStart': '2027-02-01',
  'periodEnd': '2027-02-28',
  'status': 'issued',
  'totalCents': cents,
  'lines': [],
};

Map<String, dynamic> _employee(String id, String team, String location) => {
  'id': id,
  'firstName': id,
  'lastName': 'Kraft',
  'team': team,
  'location': location,
  'active': true,
};

final _a = _invoice('1', 'Karl Kunde', 10000);
final _b = _invoice('2', 'Berta Beispiel', 30000);

Map<String, dynamic> _respond(RequestOptions request) =>
    _respondAs('office', request);

Map<String, dynamic> _respondAs(String role, RequestOptions request) {
  final q = request.queryParameters;
  return switch (request.uri.path.replaceFirst('/api/v1', '')) {
    '/auth/login' => {'token': 'token'},
    '/me' => {
      'id': 'user',
      'name': 'Sabine Weber',
      'email': 'demo@matthias.de',
      ...meAccess(role),
      'tenantId': 'tenant',
      'tenantName': 'Testbetrieb',
      'team': '',
    },
    '/employees' => {
      'items': [
        _employee('a', 'Team A', 'Neuss'),
        _employee('b', 'Team B', 'Düsseldorf'),
      ],
    },
    '/invoices' when q['team'] == 'Team B' => {
      'items': [_b],
    },
    '/invoices' when q['location'] == 'Neuss' => {
      'items': [_a],
    },
    '/invoices' => {
      'items': [_a, _b],
    },
    _ => {'items': []},
  };
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<(AppState, FakeApi)> connect(WidgetTester tester) async {
    final api = FakeApi(_respond);
    final state = api.state();
    await tester.runAsync(() => state.connect('demo@matthias.de', 'demo1234'));
    return (state, api);
  }

  Future<void> pump(
    WidgetTester tester,
    AppState state, {
    String team = '',
    String client = '',
    double width = 1200,
  }) async {
    tester.view.physicalSize = Size(width, 1600);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: InvoicesPage(
            state: state,
            initialTeam: team,
            initialClient: client,
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
  }

  Future<void> choose(WidgetTester tester, String filter, String value) =>
      searchAndSelect(
        tester,
        find.descendant(
          of: find.byKey(Key(filter)),
          matching: find.byType(TextField),
        ),
        value,
      );

  // Story: reporting: Rechnungsliste nach Team und Standort filtern
  testWidgets('team and location narrow the list and the figures', (
    tester,
  ) async {
    final (state, api) = await connect(tester);
    await pump(tester, state);
    expect(find.text('2 Belege · Abrechnung je Kostenträger'), findsOneWidget);
    // the KPI card and the amount column's summary row
    expect(find.text(euro(40000)), findsNWidgets(2));

    await choose(tester, 'team-filter', 'Team B');
    expect(api.calls, contains('GET /api/v1/invoices?team=Team B'));
    expect(find.text('1 Belege · Abrechnung je Kostenträger'), findsOneWidget);
    expect(find.text('Berta Beispiel'), findsWidgets);
    expect(find.text('Karl Kunde'), findsNothing);
    expect(find.text(euro(30000)), findsWidgets);

    await choose(tester, 'team-filter', 'Alle');
    await choose(tester, 'location-filter', 'Neuss');
    expect(api.calls, contains('GET /api/v1/invoices?location=Neuss'));
    expect(find.text('Karl Kunde'), findsWidgets);
    expect(find.text('Berta Beispiel'), findsNothing);
  });

  testWidgets('the dashboard team arrives with the page and fits 320 px', (
    tester,
  ) async {
    final (state, api) = await connect(tester);
    await pump(tester, state, team: 'Team B', width: 320);
    expect(api.calls, contains('GET /api/v1/invoices?team=Team B'));
    expect(find.text('Karl Kunde'), findsNothing);
    expect(find.text('Berta Beispiel'), findsWidgets);
    expect(tester.takeException(), isNull);
  });

  testWidgets('a client login ignores a team carried in the URL', (
    tester,
  ) async {
    final api = FakeApi((r) => _respondAs('client', r));
    final state = api.state();
    await tester.runAsync(() => state.connect('kunde@matthias.de', 'demo1234'));
    await pump(tester, state, team: 'Team B');
    expect(find.byKey(const Key('team-filter')), findsNothing);
    expect(api.calls, isNot(contains('GET /api/v1/invoices?team=Team B')));
    expect(find.text('2 Belege · Abrechnung je Kostenträger'), findsOneWidget);
  });

  testWidgets('demo mode has no team filter for invoices', (tester) async {
    appState.openDemo();
    await pump(tester, appState);
    expect(find.byKey(const Key('team-filter')), findsNothing);
  });

  testWidgets('a client carried in the URL narrows the list until cleared', (
    tester,
  ) async {
    appState.openDemo();
    final client = appState.invoices.first;
    final own = appState.invoices.where((i) => i.clientId == client.clientId);
    final all = appState.invoices.length;
    expect(own.length, lessThan(all));

    await pump(tester, appState, client: client.clientId);
    expect(
      find.text('${own.length} Belege · Abrechnung je Kostenträger'),
      findsOneWidget,
    );
    expect(find.text('Kunde: ${client.clientName}'), findsOneWidget);

    await tester.tap(find.byTooltip('Kundenfilter entfernen'));
    await tester.pumpAndSettle();
    expect(
      find.text('$all Belege · Abrechnung je Kostenträger'),
      findsOneWidget,
    );
    expect(find.textContaining('Kunde: '), findsNothing);
  });
}
