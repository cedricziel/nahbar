import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/dunning_fees.dart';
import 'package:nahbar/screens/settings.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

typedef _Handler = Object? Function(RequestOptions request);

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

Map<String, dynamic> _overview(List<int> fees) => {
  'items': [],
  'total': 0,
  'feeCents': fees,
};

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

  testWidgets('the card shows the fee of each level from the API', (
    tester,
  ) async {
    final state = await connected(tester, {
      'GET /dunning': (_) => _overview([250, 500, 1000]),
    });
    await pump(tester, DunningFeesCard(state: state), const Size(320, 900));

    expect(find.text('Mahngebühren'), findsOneWidget);
    expect(
      tester
          .widget<TextField>(
            find.widgetWithText(TextField, 'Zahlungserinnerung'),
          )
          .controller!
          .text,
      '2,50',
    );
    expect(find.widgetWithText(TextField, '1. Mahnung'), findsOneWidget);
    expect(find.widgetWithText(TextField, '2. Mahnung'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  // Story: mahnwesen: Gebühren in den Einstellungen
  testWidgets('office saves new fees through the API', (tester) async {
    Object? sent;
    var stored = [0, 500, 1000];
    final state = await connected(tester, {
      'GET /dunning': (_) => _overview(stored),
      'PUT /dunning/fees': (request) {
        sent = request.data;
        stored = [250, 500, 1000];
        return {'feeCents': stored};
      },
    });
    await pump(tester, DunningFeesCard(state: state), const Size(1280, 900));

    await tester.enterText(
      find.widgetWithText(TextField, 'Zahlungserinnerung'),
      '2,50',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();

    expect(sent, {
      'feeCents': [250, 500, 1000],
    });
    expect(state.dunningFees, [250, 500, 1000]);
    expect(find.text('Mahngebühren gespeichert.'), findsOneWidget);
  });

  testWidgets('invalid fees are refused before anything is sent', (
    tester,
  ) async {
    var requests = 0;
    final state = await connected(tester, {
      'PUT /dunning/fees': (_) {
        requests++;
        return {'feeCents': defaultDunningFees};
      },
    });
    await pump(tester, DunningFeesCard(state: state), const Size(1280, 900));

    await tester.enterText(
      find.widgetWithText(TextField, '1. Mahnung'),
      'viel',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();

    expect(
      find.text('Bitte einen Betrag zwischen 0,00 und 1.000,00 € angeben.'),
      findsOneWidget,
    );
    expect(requests, 0);
  });

  testWidgets('a server refusal is shown and the fees stay as they were', (
    tester,
  ) async {
    final state = await connected(tester, {
      'PUT /dunning/fees': (request) => throw DioException(
        requestOptions: request,
        response: Response(
          requestOptions: request,
          statusCode: 400,
          data: {'error': 'not allowed', 'message': 'Nicht erlaubt.'},
        ),
      ),
    });
    await pump(tester, DunningFeesCard(state: state), const Size(1280, 900));

    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();

    expect(find.text('Nicht erlaubt.'), findsOneWidget);
    expect(state.dunningFees, defaultDunningFees);
  });

  // Story: mahnwesen: Gebühren in den Einstellungen
  testWidgets('only the office edits the fees', (tester) async {
    final state = await connected(tester, {
      'GET /dunning': (_) => _overview([0, 500, 1000]),
    }, role: 'pdl');
    await pump(tester, DunningFeesCard(state: state), const Size(320, 900));

    expect(find.text('Mahngebühren'), findsOneWidget);
    expect(find.widgetWithText(FilledButton, 'Speichern'), findsNothing);
    expect(
      tester
          .widgetList<TextField>(find.byType(TextField))
          .every((f) => f.enabled == false),
      isTrue,
    );
  });

  testWidgets('demo mode keeps the fees locally', (tester) async {
    final state = AppState();
    addTearDown(state.dispose);
    await pump(tester, DunningFeesCard(state: state), const Size(320, 900));

    await tester.enterText(
      find.widgetWithText(TextField, '2. Mahnung'),
      '12,50',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();

    expect(state.dunningFees, [0, 500, 1250]);
    expect(tester.takeException(), isNull);
  });

  testWidgets('the settings page has a Mahnwesen tab with the fees', (
    tester,
  ) async {
    appState.openDemo();
    await pump(
      tester,
      const SizedBox(height: 900, child: SettingsPage()),
      const Size(1600, 900),
    );

    await tester.tap(find.text('Mahnwesen'));
    await tester.pumpAndSettle();

    expect(find.text('Mahngebühren'), findsOneWidget);
  });
}
