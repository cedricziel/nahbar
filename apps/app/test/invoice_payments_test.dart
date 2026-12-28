import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/models.dart';

import 'support/me.dart';

/// A live API holding one issued invoice over 393,00 €; bookings and
/// deletions change it like the server would and land in [requests].
({AppState state, List<String> requests, List<Map> bodies}) _live({
  List<Map<String, dynamic>> payments = const [],
}) {
  final booked = [...payments];
  final requests = <String>[];
  final bodies = <Map>[];
  Map<String, dynamic> invoice() {
    int sum(String kind) => booked
        .where((p) => p['kind'] == kind)
        .fold(0, (s, p) => s + (p['amountCents'] as int));
    final open = 39300 - sum('payment') - sum('cut');
    return {
      'id': 'inv-1',
      'number': 'RE-2026-0001',
      'clientId': 'c1',
      'clientName': 'Karl Kunde',
      'payerName': 'AOK',
      'periodStart': '2026-03-01',
      'periodEnd': '2026-03-31',
      'status': open == 0 ? 'paid' : 'issued',
      'totalCents': 39300,
      'paidCents': sum('payment'),
      'cutCents': sum('cut'),
      'openCents': open,
      'lines': [
        {
          'description': 'Einzelbetreuung',
          'quantityMinutes': 360,
          'unitPriceCents': 6550,
          'amountCents': 39300,
        },
      ],
      'payments': booked,
    };
  }

  final dio = Dio();
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        Response<dynamic> ok(dynamic data) =>
            Response(requestOptions: request, data: data);
        final path = request.uri.path.replaceFirst('/api/v1', '');
        if (path.startsWith('/invoices/inv-1/payments')) {
          requests.add('${request.method} $path');
          if (request.method == 'DELETE') {
            booked.removeWhere((p) => path.endsWith('/${p['id']}'));
          } else {
            final body = Map<String, dynamic>.from(request.data as Map);
            bodies.add(body);
            booked.add({...body, 'id': 'p${booked.length + 1}'});
          }
          return handler.resolve(ok(invoice()));
        }
        handler.resolve(switch (path) {
          '/auth/login' => ok({'token': 'token'}),
          '/me' => ok({
            'id': 'user',
            'name': 'Sabine Weber',
            'email': 'office@matthias.de',
            ...meAccess('office'),
            'tenantId': 'tenant',
            'tenantName': 'Testbetrieb',
            'team': '',
          }),
          '/invoices' => ok({
            'items': [invoice()],
          }),
          '/invoices/inv-1' => ok(invoice()),
          _ => ok({'items': []}),
        });
      },
    ),
  );
  return (
    state: AppState(
      api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
    ),
    requests: requests,
    bodies: bodies,
  );
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<({AppState state, List<String> requests, List<Map> bodies})> pump(
    WidgetTester tester,
    double width, {
    List<Map<String, dynamic>> payments = const [],
  }) async {
    final live = _live(payments: payments);
    addTearDown(live.state.dispose);
    await tester.runAsync(() => live.state.connect('office@matthias.de', 'pw'));
    tester.view.physicalSize = Size(width, 2000);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: InvoiceDetailPage(invoiceId: 'inv-1', state: live.state),
        ),
      ),
    );
    await tester.pumpAndSettle();
    return live;
  }

  Future<void> openDialog(WidgetTester tester, double width) async {
    if (width < 600) {
      await tester.tap(find.byIcon(Icons.more_vert));
      await tester.pumpAndSettle();
    }
    await tester.tap(find.text('Zahlung erfassen').last);
    await tester.pumpAndSettle();
  }

  Future<void> book(WidgetTester tester) async {
    await tester.ensureVisible(find.text('Buchen'));
    await tester.tap(find.text('Buchen'));
    await tester.pumpAndSettle();
  }

  for (final width in [1280.0, 320.0]) {
    // Story: zahlungseingang: Teilzahlung in der App
    testWidgets('a partial payment leaves the rest open at $width px', (
      tester,
    ) async {
      final live = await pump(tester, width);
      expect(find.text('Zahlungen'), findsOneWidget);

      await openDialog(tester, width);
      expect(find.widgetWithText(TextField, '393,00'), findsOneWidget);
      await tester.enterText(find.widgetWithText(TextField, '393,00'), '200');
      await book(tester);

      expect(live.bodies.single, {
        'kind': 'payment',
        'date': live.bodies.single['date'],
        'amountCents': 20000,
        'method': 'ueberweisung',
      });
      expect(live.state.invoices.single.openCents, 19300);
      if (width > 600) expect(find.text('Teilweise bezahlt'), findsOneWidget);
      expect(find.text(euro(19300, precise: true)), findsWidgets);
      expect(tester.takeException(), isNull);
    });

    testWidgets('a cut needs a reason and is booked with the payment at '
        '$width px', (tester) async {
      final live = await pump(tester, width);
      await openDialog(tester, width);
      await tester.enterText(find.widgetWithText(TextField, '393,00'), '350');
      await tester.ensureVisible(find.text('Kostenträger hat gekürzt'));
      await tester.tap(find.text('Kostenträger hat gekürzt'));
      await tester.pumpAndSettle();
      expect(find.widgetWithText(TextField, '43,00'), findsOneWidget);

      await book(tester);
      expect(
        find.text('Bitte einen Grund für die Kürzung angeben.'),
        findsOneWidget,
      );
      expect(live.requests, isEmpty);

      await tester.enterText(
        find.widgetWithText(TextField, 'Grund der Kürzung'),
        'Leistung nicht anerkannt',
      );
      await book(tester);

      expect(live.bodies.map((b) => (b['kind'], b['amountCents'])), [
        ('payment', 35000),
        ('cut', 4300),
      ]);
      expect(live.bodies.last['reason'], 'Leistung nicht anerkannt');
      expect(live.state.invoices.single.status, 'paid');
      expect(tester.takeException(), isNull);
    });

    testWidgets('a booking can be deleted at $width px', (tester) async {
      final live = await pump(
        tester,
        width,
        payments: [
          {
            'id': 'p1',
            'kind': 'payment',
            'date': '2026-11-10',
            'amountCents': 20000,
            'method': 'ueberweisung',
            'reference': 'RE-2026-0001',
          },
        ],
      );
      expect(find.text('Überweisung · RE-2026-0001'), findsOneWidget);

      await tester.ensureVisible(find.byTooltip('Zahlung löschen'));
      await tester.tap(find.byTooltip('Zahlung löschen'));
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(FilledButton, 'Löschen'));
      await tester.pumpAndSettle();

      expect(live.requests, ['DELETE /invoices/inv-1/payments/p1']);
      expect(live.state.invoices.single.openCents, 39300);
      expect(tester.takeException(), isNull);
    });
  }
}
