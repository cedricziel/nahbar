import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/mileage_rate.dart';
import 'package:nahbar/screens/settings.dart';
import 'package:nahbar/screens/travel.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

typedef _Handler = Object? Function(RequestOptions request);

Map<String, dynamic> _rates(List<(String, int)> rates, int current) => {
  'items': [
    for (final (from, cents) in rates)
      {'id': from, 'validFrom': from, 'rateCents': cents},
  ],
  'total': rates.length,
  'currentRateCents': current,
  'defaultRateCents': 30,
};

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
            'name': 'Sabine Weber',
            'email': 'office@matthias.de',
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

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<void> pump(WidgetTester tester, Widget child, Size size) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(body: SingleChildScrollView(child: child)),
      ),
    );
  }

  Future<AppState> connected(
    WidgetTester tester,
    Map<String, _Handler> routes, {
    String role = 'office',
  }) async {
    final state = _live(routes, role: role);
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('office@matthias.de', 'pw'));
    return state;
  }

  testWidgets('the card lists the rates and the one in force', (tester) async {
    final state = await connected(tester, {
      'GET /mileage-rates': (_) =>
          _rates([('2030-07-01', 35), ('2020-01-01', 30)], 35),
    });
    await pump(tester, MileageRateCard(state: state), const Size(320, 900));

    expect(find.text('Kilometerpauschale'), findsOneWidget);
    expect(find.textContaining(euro(35, precise: true)), findsWidgets);
    expect(find.textContaining('ab 01.07.2030'), findsOneWidget);
    expect(find.textContaining('ab 01.01.2020'), findsOneWidget);
    expect(find.text('Neuen Satz festlegen'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  // Story: fahrtkosten: Satz in den Einstellungen pflegen
  testWidgets('only the office sets rates', (tester) async {
    final state = await connected(tester, {}, role: 'teamlead');
    await pump(tester, MileageRateCard(state: state), const Size(320, 900));

    expect(find.text('Kilometerpauschale'), findsOneWidget);
    expect(
      find.text(
        'Noch kein eigener Satz – es gilt ${euro(30, precise: true)} je Kilometer.',
      ),
      findsOneWidget,
    );
    expect(find.text('Neuen Satz festlegen'), findsNothing);
  });

  // Story: fahrtkosten: Satz in den Einstellungen pflegen
  testWidgets('a new rate is validated, sent and listed afterwards', (
    tester,
  ) async {
    Object? sent;
    var stored = <(String, int)>[];
    final state = await connected(tester, {
      'GET /mileage-rates': (_) =>
          _rates(stored, stored.isEmpty ? 30 : stored.first.$2),
      'POST /mileage-rates': (request) {
        sent = request.data;
        stored = [('2030-07-01', 35)];
        return {'id': 'r1', 'validFrom': '2030-07-01', 'rateCents': 35};
      },
    });
    await pump(tester, MileageRateCard(state: state), const Size(320, 900));

    await tester.tap(find.text('Neuen Satz festlegen'));
    await tester.pumpAndSettle();
    expect(find.text('Kilometerpauschale festlegen'), findsOneWidget);

    await tester.enterText(
      find.widgetWithText(TextField, 'Gültig ab'),
      'morgen',
    );
    await tester.enterText(
      find.widgetWithText(TextField, 'Satz je Kilometer'),
      '0,00',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();
    expect(
      find.text('Bitte ein Datum im Format TT.MM.JJJJ angeben.'),
      findsOneWidget,
    );
    expect(
      find.text('Bitte einen Satz zwischen 0,01 und 5,00 € angeben.'),
      findsOneWidget,
    );
    expect(sent, isNull);

    await tester.enterText(
      find.widgetWithText(TextField, 'Gültig ab'),
      '01.07.2030',
    );
    await tester.enterText(
      find.widgetWithText(TextField, 'Satz je Kilometer'),
      '0,35',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();

    expect(sent, {'validFrom': '2030-07-01', 'rateCents': 35});
    expect(find.text('Kilometerpauschale festlegen'), findsNothing);
    expect(find.textContaining('ab 01.07.2030'), findsOneWidget);
    expect(state.mileageRateCents, 35);
  });

  testWidgets('a refused rate keeps the dialog open with the reason', (
    tester,
  ) async {
    final state = await connected(tester, {
      'POST /mileage-rates': (request) => throw DioException(
        requestOptions: request,
        response: Response(
          requestOptions: request,
          statusCode: 400,
          data: {
            'error': 'rateCents must be between 1 and 500',
            'message': 'Die Kilometerpauschale muss zwischen 0,01 € und 5,00 € liegen.',
          },
        ),
      ),
    });
    await pump(tester, MileageRateCard(state: state), const Size(320, 900));

    await tester.tap(find.text('Neuen Satz festlegen'));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.widgetWithText(TextField, 'Satz je Kilometer'),
      '0,35',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();

    expect(find.text('Kilometerpauschale festlegen'), findsOneWidget);
    expect(find.textContaining('zwischen 0,01 €'), findsOneWidget);
  });

  // Story: fahrtkosten: Satz in den Einstellungen pflegen
  testWidgets('the travel view shows the rate in force', (tester) async {
    final state = await connected(tester, {
      'GET /mileage-rates': (_) => _rates([('2020-01-01', 35)], 35),
    });
    await pump(
      tester,
      SizedBox(height: 900, child: TravelPage(state: state)),
      const Size(1200, 900),
    );

    expect(
      find.textContaining('Kilometerpauschale ${euro(35, precise: true)}'),
      findsOneWidget,
    );
    expect(
      find.text('${euro(35, precise: true)} je Kilometer'),
      findsOneWidget,
    );
    expect(find.textContaining(euro(30, precise: true)), findsNothing);
  });

  testWidgets('the settings page has a Fahrtkosten tab', (tester) async {
    appState.openDemo();
    await pump(
      tester,
      const SizedBox(height: 900, child: SettingsPage()),
      const Size(1600, 900),
    );

    await tester.tap(find.text('Fahrtkosten'));
    await tester.pumpAndSettle();

    expect(find.text('Kilometerpauschale'), findsOneWidget);
  });
}
