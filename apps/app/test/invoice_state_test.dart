import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';

import 'support/me.dart';

final _invoiceJson = {
  'id': 'inv-new',
  'number': '',
  'clientName': 'Karl Kunde',
  'payerName': 'Kasse',
  'periodStart': '2026-03-01',
  'periodEnd': '2026-03-31',
  'status': 'draft',
  'totalCents': 7500,
  'lines': [
    {
      'description': 'Einzelbetreuung',
      'quantityMinutes': 150,
      'unitPriceCents': 3000,
      'amountCents': 7500,
    },
  ],
};

({AppState state, List<RequestOptions> calls}) _live() {
  final calls = <RequestOptions>[];
  final dio = Dio();
  final api = ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1');
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        Response<dynamic> ok(dynamic data) =>
            Response(requestOptions: request, data: data);
        calls.add(request);
        handler.resolve(switch (request.path) {
          '/auth/login' => ok({'token': 'token'}),
          '/me' => ok({
            'id': 'user',
            'name': 'Sabine Weber',
            'email': 'demo@matthias.de',
            ...meAccess('office'),
            'tenantId': 'tenant',
            'tenantName': 'Testbetrieb',
            'team': '',
          }),
          '/invoices/billable' => ok({
            'visitCount': 2,
            'totalCents': 7500,
            'lines': _invoiceJson['lines'],
          }),
          '/invoices/generate' => ok(_invoiceJson),
          _ => ok({'items': []}),
        });
      },
    ),
  );
  return (state: AppState(api: api), calls: calls);
}

Client _client() => Client(
  id: 'c1',
  firstName: 'Karl',
  lastName: 'Kunde',
  birthDate: DateTime(1940),
  careLevel: 2,
  street: '',
  zip: '',
  city: '',
  phone: '',
  payer: 'Kasse',
  billingMode: 'Abtretung',
  budgetCents: 0,
  usedCents: 0,
  status: 'active',
);

void main() {
  final march = DateTime(2026, 3, 15);
  setUpAll(() => initializeDateFormatting('de_DE'));

  test('the preview asks the API for the whole month', () async {
    final live = _live();
    addTearDown(live.state.dispose);
    await live.state.connect('office@matthias.de', 'pw');

    final preview = await live.state.previewInvoice(_client(), march);

    final call = live.calls.singleWhere((c) => c.path == '/invoices/billable');
    expect(call.method, 'GET');
    expect(call.queryParameters, {
      'clientId': 'c1',
      'periodStart': '2026-03-01',
      'periodEnd': '2026-03-31',
    });
    expect(preview.visitCount, 2);
    expect(preview.totalCents, 7500);
    expect(preview.lines.single.description, 'Einzelbetreuung');
    expect(preview.lines.single.amountCents, 7500);
  });

  test('creating posts the period, then lists the draft first', () async {
    final live = _live();
    addTearDown(live.state.dispose);
    await live.state.connect('office@matthias.de', 'pw');

    final created = await live.state.createInvoice(_client(), march);

    final call = live.calls.singleWhere((c) => c.path == '/invoices/generate');
    expect(call.data, {
      'clientId': 'c1',
      'periodStart': '2026-03-01',
      'periodEnd': '2026-03-31',
    });
    expect(created.id, 'inv-new');
    expect(created.status, 'draft');
    expect(live.state.invoices.first, same(created));
    expect(created.lines.single.description, 'Einzelbetreuung');
  });

  test('the demo previews a sample and creates a local draft', () async {
    final state = AppState()..openDemo();
    addTearDown(state.dispose);
    final before = state.invoices.length;

    final preview = await state.previewInvoice(state.clients.first, march);
    final created = await state.createInvoice(state.clients.first, march);

    expect(preview.lines, isNotEmpty);
    expect(created.status, 'draft');
    expect(created.periodStart, DateTime(2026, 3, 1));
    expect(created.periodEnd, DateTime(2026, 3, 31));
    expect(state.invoices, hasLength(before + 1));
    expect(state.invoices.first, same(created));
  });
}
