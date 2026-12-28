import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/travel.dart';
import 'package:nahbar/screens/travel_signature.dart';
import 'package:nahbar/theme.dart';

import 'support/day_review_backend.dart' show Backend, openDayReview, petra;
import 'support/day_review_backend.dart' as review;
import 'support/me.dart';
import 'support/reveal.dart';

const _month = '2027-04';

Map<String, dynamic> _trip(
  String id,
  double km, {
  String statement = '',
  bool shopping = true,
}) => {
  'id': id,
  'employeeId': 'e1',
  'employeeName': 'Petra Probe',
  'tripDate': '$_month-30',
  'fromLabel': shopping ? 'Einkaufsfahrt' : 'Büro',
  'toLabel': 'Frau Meier',
  'distanceKm': km,
  'distanceSource': 'manual',
  'amountCents': (km * 30).round(),
  'status': 'complete',
  'statementId': statement,
  'kind': shopping ? 'shopping' : 'travel',
  'companyCar': false,
  'visitId': 'v1',
};

Map<String, dynamic> _statement(
  String id,
  double km, {
  bool supplement = false,
  String signature = 'signed',
}) => {
  'id': id,
  'employeeId': 'e1',
  'employeeName': 'Petra Probe',
  'periodStart': '$_month-01',
  'periodEnd': '$_month-30',
  'totalKm': km,
  'totalCents': (km * 30).round(),
  'status': 'approved',
  'signatureState': signature,
  'supplement': supplement,
};

/// A login of [role] with the given trips and statements; [requests] keeps
/// what it changed.
Future<AppState> _login(
  WidgetTester tester, {
  required List<Map<String, dynamic>> trips,
  required List<Map<String, dynamic>> statements,
  List<RequestOptions>? requests,
  String role = 'office',
}) async {
  final dio = Dio()
    ..interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          if (request.method == 'POST') requests?.add(request);
          final data = switch ('${request.method} ${request.path}') {
            'POST /auth/login' => {'token': 'token'},
            'GET /me' => {
              'id': 'user',
              'name': 'Petra Probe',
              'email': 'probe@example.test',
              ...meAccess(role),
              'tenantId': 'tenant',
              'tenantName': 'Testbetrieb',
              'team': 'Team A',
              'employeeId': role == 'field' ? 'e1' : null,
            },
            'GET /schedule' => {'assignments': []},
            'GET /trips' => {'items': trips},
            'GET /travel-statements' => {'items': statements},
            'POST /trips/late/discard' => trips.first,
            _ => {'items': []},
          };
          handler.resolve(Response(requestOptions: request, data: data));
        },
      ),
    );
  final state = AppState(
    api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
  );
  addTearDown(state.dispose);
  await tester.runAsync(() => state.connect('probe@example.test', 'pw'));
  return state;
}

Future<void> _pump(WidgetTester tester, Widget child, double width) async {
  tester.view.physicalSize = Size(width, 900);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(body: child),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  for (final width in [320.0, 1280.0]) {
    // Story: einkaufsfahrten: Petra trägt eine Einkaufsfahrt ein
    testWidgets('the day review lists the shopping trips of a visit at '
        '${width.toInt()} px', (tester) async {
      await openDayReview(
        tester,
        Backend(
          items: [
            {
              ...review.visit(
                'v1',
                petra,
                'Frau Meier',
                '09:00-10:00',
                actual: '09:00-10:00',
              ),
              'shoppingTrips': [
                {'distanceKm': 6.4, 'companyCar': false},
                {'distanceKm': 3.1, 'companyCar': true},
              ],
            },
          ],
        ),
        '/day-review?date=2027-01-12',
        width: width,
      );
      expect(find.text('Einkaufsfahrt: 6,4 km · privates Auto'), findsOne);
      expect(find.text('Einkaufsfahrt: 3,1 km · Dienstwagen'), findsOne);
      expect(tester.takeException(), isNull);
    });

    // Story: einkaufsfahrten: Fahrt nach der Unterschrift
    testWidgets('the travel page names late trips until a supplement holds '
        'them at ${width.toInt()} px', (tester) async {
      const hint = 'Nach der Abrechnung eingetroffen: Fahrten von Petra Probe';
      final page = DateTime(2027, 4);
      final open = await _login(
        tester,
        trips: [
          _trip('late', 10),
          _trip('t1', 4, statement: 's1', shopping: false),
        ],
        statements: [_statement('s1', 4)],
      );
      await _pump(tester, TravelPage(state: open, initialMonth: page), width);
      expect(find.textContaining(hint), findsOne);
      expect(tester.takeException(), isNull);

      final done = await _login(
        tester,
        trips: [_trip('late', 10, statement: 's2')],
        statements: [
          _statement('s1', 4),
          _statement('s2', 10, supplement: true),
        ],
      );
      await tester.pumpWidget(const SizedBox());
      await _pump(tester, TravelPage(state: done, initialMonth: page), width);
      expect(find.textContaining(hint), findsNothing);
      expect(done.statements.last.period, 'April 2027 (Nachtrag)');
    });
  }

  // Story: einkaufsfahrten: Fahrt nach der Unterschrift
  testWidgets('the card to sign a supplement lists only its own trips', (
    tester,
  ) async {
    final state = await _login(
      tester,
      role: 'field',
      trips: [
        _trip('late', 10, statement: 's2'),
        _trip('t1', 4, statement: 's1', shopping: false),
      ],
      statements: [
        _statement('s1', 4),
        _statement('s2', 10, supplement: true, signature: 'open'),
      ],
    );
    await _pump(
      tester,
      SingleChildScrollView(child: TravelSignatureCards(state: state)),
      320,
    );
    expect(find.textContaining('April 2027 (Nachtrag)'), findsOne);
    expect(find.text('Einkaufsfahrt → Frau Meier'), findsOne);
    expect(find.text('Büro → Frau Meier'), findsNothing);
    expect(tester.takeException(), isNull);
  });

  // Story: einkaufsfahrten: Doppelt erfasste Fahrt verwerfen
  testWidgets('the office discards a shopping trip with a reason', (
    tester,
  ) async {
    final requests = <RequestOptions>[];
    final state = await _login(
      tester,
      trips: [_trip('late', 10)],
      statements: [],
      requests: requests,
    );
    await _pump(
      tester,
      TravelPage(state: state, initialMonth: DateTime(2027, 4)),
      1280,
    );
    await reveal(tester, find.text('Korrigieren').first);
    await tester.tap(find.text('Korrigieren').first);
    await tester.pumpAndSettle();
    requests.clear();

    await tester.enterText(find.widgetWithText(TextField, 'Kilometer'), '0');
    await tester.enterText(find.widgetWithText(TextField, 'Grund'), 'x');
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();
    expect(find.text(shoppingKmMessage), findsOne);

    await tester.enterText(find.widgetWithText(TextField, 'Grund'), '');
    await tester.tap(find.text('Verwerfen'));
    await tester.pumpAndSettle();
    expect(find.text('Bitte einen Grund angeben.'), findsOne);
    expect(requests, isEmpty);

    await tester.enterText(
      find.widgetWithText(TextField, 'Grund'),
      'doppelt erfasst',
    );
    await tester.tap(find.text('Verwerfen'));
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 100)),
    );
    await tester.pumpAndSettle();
    expect(requests.single.path, '/trips/late/discard');
    expect(requests.single.data, {'reason': 'doppelt erfasst'});
    expect(state.trips, isEmpty);
    expect(find.text('Fahrt korrigieren'), findsNothing);
  });
}
