import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/billing_details.dart';
import 'package:nahbar/screens/settings.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

typedef _Handler = Object? Function(RequestOptions request);

const _stored = {
  'id': 'tenant',
  'name': 'Testbetrieb',
  'taxId': '106/5817/3901',
  'ikNumber': '510321234',
  'accountHolder': 'Nahbar Betreuung GmbH',
  'iban': 'DE89370400440532013000',
  'bic': 'COBADEFFXXX',
  'bankName': 'Commerzbank Köln',
  'invoiceFooter': 'Amtsgericht Düsseldorf HRB 12345',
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

DioException _refusal(RequestOptions request, int status, Object body) =>
    DioException(
      requestOptions: request,
      response: Response(
        requestOptions: request,
        statusCode: status,
        data: body,
      ),
    );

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

  String textOf(WidgetTester tester, String label) => tester
      .widget<TextField>(find.widgetWithText(TextField, label))
      .controller!
      .text;

  testWidgets('shows the stored billing details on a 320 px screen', (
    tester,
  ) async {
    final state = await connected(tester, {'GET /tenant': (_) => _stored});
    await pump(tester, BillingDetailsCard(state: state), const Size(320, 900));

    expect(find.text('Rechnungsdaten'), findsOneWidget);
    expect(textOf(tester, 'Kontoinhaber'), 'Nahbar Betreuung GmbH');
    expect(textOf(tester, 'IBAN'), 'DE89 3704 0044 0532 0130 00');
    expect(textOf(tester, 'BIC'), 'COBADEFFXXX');
    expect(textOf(tester, 'Bank'), 'Commerzbank Köln');
    expect(textOf(tester, 'Steuernummer'), '106/5817/3901');
    expect(textOf(tester, 'IK-Nummer'), '510321234');
    expect(textOf(tester, 'Fußtext'), 'Amtsgericht Düsseldorf HRB 12345');
    expect(find.textContaining('keine Rechnungen ausgestellt'), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('warns while the bank details are missing', (tester) async {
    final state = await connected(tester, {
      'GET /tenant': (_) => {..._stored, 'iban': '', 'accountHolder': ''},
    });
    await pump(tester, BillingDetailsCard(state: state), const Size(320, 900));

    expect(
      find.textContaining('Ohne Bankverbindung können keine Rechnungen'),
      findsOneWidget,
    );
  });

  testWidgets('office saves the edited details through the API', (
    tester,
  ) async {
    Object? sent;
    final state = await connected(tester, {
      'GET /tenant': (_) => _stored,
      'PUT /tenant': (request) {
        sent = request.data;
        return {..._stored, 'bic': 'GENODEM1GLS'};
      },
    });
    await pump(tester, BillingDetailsCard(state: state), const Size(1280, 900));

    await tester.enterText(
      find.widgetWithText(TextField, 'BIC'),
      'GENODEM1GLS',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();

    expect(sent, {
      'taxId': '106/5817/3901',
      'ikNumber': '510321234',
      'accountHolder': 'Nahbar Betreuung GmbH',
      'iban': 'DE89370400440532013000',
      'bic': 'GENODEM1GLS',
      'bankName': 'Commerzbank Köln',
      'invoiceFooter': 'Amtsgericht Düsseldorf HRB 12345',
      'paymentTermDays': 10,
      'payerPaymentTermDays': 28,
    });
    expect(state.billing.bic, 'GENODEM1GLS');
    expect(find.text('Rechnungsdaten gespeichert.'), findsOneWidget);
  });

  testWidgets('field errors from the server appear under their field', (
    tester,
  ) async {
    final state = await connected(tester, {
      'GET /tenant': (_) => _stored,
      'PUT /tenant': (request) => throw _refusal(request, 422, {
        'error': 'Die Rechnungsdaten sind unvollständig oder fehlerhaft.',
        'fields': {'iban': 'invalid'},
        'messages': {
          'iban': 'Die IBAN ist ungültig: Format oder Prüfsumme stimmt nicht.',
        },
      }),
    });
    await pump(tester, BillingDetailsCard(state: state), const Size(1280, 900));

    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();

    expect(
      find.text('Die IBAN ist ungültig: Format oder Prüfsumme stimmt nicht.'),
      findsOneWidget,
    );
    expect(find.text('Rechnungsdaten gespeichert.'), findsNothing);
    expect(state.billing.iban, 'DE89370400440532013000');
  });

  testWidgets('only the office edits the details', (tester) async {
    final state = await connected(tester, {
      'GET /tenant': (_) => _stored,
    }, role: 'pdl');
    await pump(tester, BillingDetailsCard(state: state), const Size(320, 900));

    expect(textOf(tester, 'IBAN'), 'DE89 3704 0044 0532 0130 00');
    expect(find.widgetWithText(FilledButton, 'Speichern'), findsNothing);
    expect(
      tester
          .widgetList<TextField>(find.byType(TextField))
          .every((field) => field.enabled == false),
      isTrue,
    );
  });

  testWidgets('demo mode keeps the details locally', (tester) async {
    final state = AppState();
    addTearDown(state.dispose);
    await pump(tester, BillingDetailsCard(state: state), const Size(320, 900));

    await tester.enterText(find.widgetWithText(TextField, 'Bank'), 'Sparkasse');
    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();

    expect(state.billing.bankName, 'Sparkasse');
    expect(find.text('Rechnungsdaten gespeichert.'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('the settings page has a Rechnungsdaten tab', (tester) async {
    appState.openDemo();
    await pump(
      tester,
      const SizedBox(height: 900, child: SettingsPage()),
      const Size(1600, 900),
    );

    await tester.tap(find.text('Rechnungsdaten'));
    await tester.pumpAndSettle();

    expect(find.widgetWithText(TextField, 'IBAN'), findsOneWidget);
  });
}
