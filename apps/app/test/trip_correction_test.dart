import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/travel.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';
import 'support/reveal.dart';

typedef _Handler = Object? Function(RequestOptions request);

Map<String, dynamic> _trip(double km, {String statementId = ''}) {
  final now = DateTime.now();
  return {
    'id': 't1',
    'employeeId': 'e1',
    'employeeName': 'Sabine Vogt',
    'tripDate':
        '${now.year}-${now.month.toString().padLeft(2, '0')}-${now.day.toString().padLeft(2, '0')}',
    'fromLabel': 'Büro',
    'toLabel': 'Anna Berger',
    'distanceKm': km,
    'distanceSource': 'routing',
    'rateCents': 30,
    'amountCents': (km * 30).round(),
    'status': 'complete',
    'statementId': statementId,
  };
}

Map<String, dynamic> _correction(double from, double to, String reason) => {
  'at': '2026-12-01T09:30:00Z',
  'userName': 'Tamara Teamleitung',
  'oldKm': from,
  'newKm': to,
  'reason': reason,
};

/// A connected state; [routes] answers by "METHOD path", everything else is
/// an empty list.
AppState _live(Map<String, _Handler> routes, {String role = 'office'}) {
  final dio = Dio();
  final client = ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1');
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        final data = switch ('${request.method} ${request.path}') {
          'POST /auth/login' => {'token': 'token'},
          'GET /me' => {
            'id': 'user',
            'name': 'Tamara Teamleitung',
            'email': 'tl@matthias.de',
            ...meAccess(role),
            'tenantId': 'tenant',
            'tenantName': 'Testbetrieb',
            'team': 'Team A',
          },
          'GET /schedule' => {'assignments': []},
          final key => routes[key]?.call(request) ?? {'items': []},
        };
        handler.resolve(Response(requestOptions: request, data: data));
      },
    ),
  );
  return AppState(api: client);
}

DioException _conflict(RequestOptions request) => DioException(
  requestOptions: request,
  response: Response(
    requestOptions: request,
    statusCode: 409,
    data: {'error': 'travel statement is locked'},
  ),
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<void> pumpTravel(
    WidgetTester tester,
    AppState state,
    Size size,
  ) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(body: TravelPage(state: state)),
      ),
    );
  }

  Future<AppState> connected(
    WidgetTester tester,
    Map<String, _Handler> routes, {
    String role = 'office',
  }) async {
    final state = _live({
      'GET /trips': (_) => {
        'items': [_trip(4.2)],
      },
      ...routes,
    }, role: role);
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('tl@matthias.de', 'pw'));
    return state;
  }

  for (final size in const [Size(320, 900), Size(1200, 900)]) {
    // Story: fahrtkosten: Korrektur in der App
    testWidgets('office corrects a trip at ${size.width.toInt()} px', (
      tester,
    ) async {
      Object? sent;
      final state = await connected(tester, {
        'GET /trips/t1/corrections': (_) => {
          'items': [_correction(4.8, 4.2, 'Umweg über die Apotheke')],
        },
        'POST /trips/t1/correct': (request) {
          sent = request.data;
          return _trip(3.8);
        },
      });
      await pumpTravel(tester, state, size);

      await reveal(tester, find.text('Korrigieren').first);
      await tester.tap(find.text('Korrigieren').first);
      await tester.pumpAndSettle();

      // The history comes from the API and is readable next to the form.
      expect(find.text('Fahrt korrigieren'), findsOneWidget);
      expect(find.textContaining('Tamara Teamleitung'), findsOneWidget);
      expect(find.textContaining('4,8 km → 4,2 km'), findsOneWidget);
      expect(find.textContaining('Umweg über die Apotheke'), findsOneWidget);

      await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
      await tester.pumpAndSettle();
      expect(find.text('Bitte einen Grund angeben.'), findsOneWidget);
      expect(sent, isNull);

      await tester.enterText(
        find.widgetWithText(TextField, 'Kilometer'),
        '3,8',
      );
      await tester.enterText(
        find.widgetWithText(TextField, 'Grund'),
        'Route geprüft',
      );
      await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
      await tester.pumpAndSettle();

      expect(sent, {'distanceKm': 3.8, 'reason': 'Route geprüft'});
      expect(find.text('Fahrt korrigieren'), findsNothing);
      expect(find.textContaining('3,8 km'), findsWidgets);
      expect(find.textContaining('4,2 km'), findsNothing);
      expect(tester.takeException(), isNull);
    });
  }

  // Story: fahrtkosten: Korrektur in der App
  testWidgets('an invalid distance is rejected before the request', (
    tester,
  ) async {
    var posted = false;
    final state = await connected(tester, {
      'POST /trips/t1/correct': (_) {
        posted = true;
        return _trip(1);
      },
    });
    await pumpTravel(tester, state, const Size(320, 900));

    await reveal(tester, find.text('Korrigieren').first);
    await tester.tap(find.text('Korrigieren').first);
    await tester.pumpAndSettle();
    await tester.enterText(find.widgetWithText(TextField, 'Kilometer'), 'abc');
    await tester.enterText(find.widgetWithText(TextField, 'Grund'), 'x');
    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();

    expect(
      find.text('Bitte Kilometer zwischen 0 und 5000 angeben.'),
      findsOneWidget,
    );
    expect(posted, isFalse);
  });

  // Story: fahrtkosten: Korrektur in der App
  testWidgets('a locked statement keeps the dialog open with a German hint', (
    tester,
  ) async {
    final state = await connected(tester, {
      'POST /trips/t1/correct': (request) => throw _conflict(request),
    });
    await pumpTravel(tester, state, const Size(320, 900));

    await reveal(tester, find.text('Korrigieren').first);
    await tester.tap(find.text('Korrigieren').first);
    await tester.pumpAndSettle();
    await tester.enterText(find.widgetWithText(TextField, 'Grund'), 'Umweg');
    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();

    expect(find.textContaining('nicht mehr korrigiert'), findsOneWidget);
    expect(find.text('Fahrt korrigieren'), findsOneWidget);
    expect(state.trips.single.km, 4.2);
  });

  // Story: fahrtkosten: Korrektur in der App
  testWidgets('field staff cannot correct trips', (tester) async {
    final state = await connected(tester, {}, role: 'field');
    await pumpTravel(tester, state, const Size(1200, 900));

    expect(find.textContaining('4,2 km'), findsWidgets);
    expect(find.text('Korrigieren'), findsNothing);
    expect(find.byTooltip('Korrigieren'), findsNothing);
  });

  testWidgets('team leads can correct trips', (tester) async {
    final state = await connected(tester, {}, role: 'teamlead');
    await pumpTravel(tester, state, const Size(320, 900));

    expect(find.text('Korrigieren'), findsOneWidget);
  });

  testWidgets('the demo keeps its own correction history', (tester) async {
    final state = AppState();
    addTearDown(state.dispose);
    state.openDemo();
    state.trips
      ..clear()
      ..add(
        Trip(
          id: 'd1',
          employeeName: 'Sabine Vogt',
          date: DateTime.now(),
          from: 'Büro',
          to: 'Anna Berger',
          km: 4.2,
          source: 'routing',
        ),
      );
    await pumpTravel(tester, state, const Size(320, 900));

    await reveal(tester, find.text('Korrigieren').first);
    await tester.tap(find.text('Korrigieren').first);
    await tester.pumpAndSettle();
    expect(find.text('Noch keine Korrekturen.'), findsOneWidget);
    await tester.enterText(find.widgetWithText(TextField, 'Kilometer'), '1,5');
    await tester.enterText(find.widgetWithText(TextField, 'Grund'), 'Demo');
    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();

    await reveal(tester, find.text('Korrigieren').first);
    await tester.tap(find.text('Korrigieren').first);
    await tester.pumpAndSettle();
    expect(find.textContaining('→ 1,5 km'), findsOneWidget);
  });

  for (final size in const [Size(320, 900), Size(1200, 900)]) {
    // Story: fahrtkosten: Fahrt prüfen
    testWidgets('a trip shows its route, distance, kind, amount and history at '
        '${size.width.toInt()} px', (tester) async {
      final state = await connected(tester, {
        'GET /trips/t1/corrections': (_) => {
          'items': [_correction(4.8, 4.2, 'Umweg über die Apotheke')],
        },
      }, role: 'teamlead');
      await pumpTravel(tester, state, size);
      final trip = state.trips.single;

      expect(find.text(dateShort(trip.date)), findsWidgets);
      expect(find.textContaining('Büro'), findsWidgets);
      expect(find.textContaining('Anna Berger'), findsWidgets);
      expect(find.textContaining('4,2 km'), findsWidgets);
      expect(find.text('Routing'), findsWidgets);
      expect(find.text(euro(trip.amountCents)), findsWidgets);

      await reveal(tester, find.text('Korrigieren').first);
      await tester.tap(find.text('Korrigieren').first);
      await tester.pumpAndSettle();
      expect(find.textContaining('4,8 km → 4,2 km'), findsOneWidget);
      expect(find.textContaining('Tamara Teamleitung'), findsOneWidget);
      expect(find.textContaining('Umweg über die Apotheke'), findsOneWidget);
    });
  }
}
