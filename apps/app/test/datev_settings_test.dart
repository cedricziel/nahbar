import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/datev_settings.dart';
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

const _stored = {
  'consultantNumber': 4711,
  'clientNumber': 42,
  'revenueAccount': 8100,
  'debtorAccount': 10000,
};

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<void> pump(WidgetTester tester, Widget child, double width) async {
    tester.view.physicalSize = Size(width, 1000);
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

  String field(WidgetTester tester, String label) => tester
      .widget<TextField>(find.widgetWithText(TextField, label))
      .controller!
      .text;

  for (final width in [320.0, 1280.0]) {
    // Story: buchhaltungsexport: Beraternummer ändern
    testWidgets('office saves the DATEV numbers at ${width.toInt()} px', (
      tester,
    ) async {
      Object? sent;
      final state = await connected(tester, {
        'GET /invoices/export/settings': (_) => _stored,
        'PUT /invoices/export/settings': (request) => sent = request.data,
      });
      await pump(tester, DatevSettingsCard(state: state), width);

      expect(find.text('DATEV-Export'), findsOneWidget);
      expect(field(tester, 'Beraternummer'), '4711');
      expect(field(tester, 'Mandantennummer'), '42');
      expect(field(tester, 'Erlöskonto'), '8100');
      expect(field(tester, 'Debitorenkonto'), '10000');

      await tester.enterText(
        find.widgetWithText(TextField, 'Beraternummer'),
        '1234567',
      );
      await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
      await tester.pumpAndSettle();

      expect(sent, {..._stored, 'consultantNumber': 1234567});
      expect(state.datevSettings.consultantNumber, 1234567);
      expect(find.text('DATEV-Einstellungen gespeichert.'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  }

  // Story: buchhaltungsexport: Ungültige Mandantennummer
  testWidgets('invalid numbers are refused with German messages', (
    tester,
  ) async {
    var requests = 0;
    final state = await connected(tester, {
      'GET /invoices/export/settings': (_) => _stored,
      'PUT /invoices/export/settings': (_) {
        requests++;
        return _stored;
      },
    });
    await pump(tester, DatevSettingsCard(state: state), 320);

    for (final (label, value) in [
      ('Beraternummer', '1000'),
      ('Mandantennummer', '0'),
      ('Erlöskonto', '81000'),
      ('Debitorenkonto', 'abc'),
    ]) {
      await tester.enterText(find.widgetWithText(TextField, label), value);
    }
    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();

    expect(
      find.text('Bitte eine Zahl zwischen 1001 und 9999999 angeben.'),
      findsOneWidget,
    );
    expect(
      find.text('Bitte eine Zahl zwischen 1 und 99999 angeben.'),
      findsOneWidget,
    );
    expect(find.text('Bitte ein vierstelliges Konto angeben.'), findsOneWidget);
    expect(find.text('Bitte ein fünfstelliges Konto angeben.'), findsOneWidget);
    expect(requests, 0);
    expect(tester.takeException(), isNull);
  });

  testWidgets('a server refusal is shown and the settings stay', (
    tester,
  ) async {
    final state = await connected(tester, {
      'GET /invoices/export/settings': (_) => _stored,
      'PUT /invoices/export/settings': (request) => throw DioException(
        requestOptions: request,
        response: Response(
          requestOptions: request,
          statusCode: 400,
          data: {
            'error': 'clientNumber must be between 1 and 99999',
            'message': 'Die Mandantennummer muss zwischen 1 und 99999 liegen.',
          },
        ),
      ),
    });
    await pump(tester, DatevSettingsCard(state: state), 1280);

    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();

    expect(
      find.text('Die Mandantennummer muss zwischen 1 und 99999 liegen.'),
      findsOneWidget,
    );
    expect(state.datevSettings.clientNumber, 42);
  });

  testWidgets('without the permission the numbers are read-only', (
    tester,
  ) async {
    final state = await connected(tester, {
      'GET /invoices/export/settings': (_) => _stored,
    }, role: 'pdl');
    await pump(tester, DatevSettingsCard(state: state), 320);

    expect(field(tester, 'Beraternummer'), '4711');
    expect(find.widgetWithText(FilledButton, 'Speichern'), findsNothing);
    expect(
      tester
          .widgetList<TextField>(find.byType(TextField))
          .every((f) => f.enabled == false),
      isTrue,
    );
  });

  testWidgets('demo mode keeps the settings locally', (tester) async {
    final state = AppState();
    addTearDown(state.dispose);
    await pump(tester, DatevSettingsCard(state: state), 320);

    expect(
      field(tester, 'Beraternummer'),
      '${defaultDatevSettings.consultantNumber}',
    );
    await tester.enterText(
      find.widgetWithText(TextField, 'Mandantennummer'),
      '7',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();

    expect(state.datevSettings.clientNumber, 7);
  });

  testWidgets('the settings page has a Buchhaltung tab with the form', (
    tester,
  ) async {
    appState.openDemo();
    tester.view.physicalSize = const Size(1600, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: const Scaffold(
          body: SizedBox(height: 900, child: SettingsPage()),
        ),
      ),
    );

    await tester.tap(find.text('Buchhaltung'));
    await tester.pumpAndSettle();

    expect(find.text('DATEV-Export'), findsOneWidget);
  });
}
