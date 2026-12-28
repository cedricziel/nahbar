import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

Map<String, dynamic> _invoice(String status) => {
  'id': 'inv-1',
  'number': status == 'draft' ? '' : 'RE-2026-0001',
  'clientId': 'c1',
  'clientName': 'Karl Kunde',
  'payerName': 'AOK',
  'periodStart': '2026-03-01',
  'periodEnd': '2026-03-31',
  'status': status,
  'totalCents': 21000,
  'lines': [],
};

Response<dynamic> _conflict(
  RequestOptions request,
  Map<String, dynamic> body,
) => Response(requestOptions: request, statusCode: 409, data: body);

/// A live [AppState] whose API refuses to issue until the request confirms
/// the uncovered Abtretung and then the budget overrun; issue requests land
/// in [issued].
({AppState state, List<Map> issued}) _live() {
  final issued = <Map>[];
  final dio = Dio();
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        Response<dynamic> ok(dynamic data) =>
            Response(requestOptions: request, data: data);
        void refuse(Map<String, dynamic> body) => handler.reject(
          DioException.badResponse(
            statusCode: 409,
            requestOptions: request,
            response: _conflict(request, body),
          ),
        );
        final path = request.uri.path.replaceFirst('/api/v1', '');
        if (path == '/invoices/inv-1/issue') {
          final data = request.data as Map;
          issued.add(data);
          if (data['confirmAssignment'] != true) {
            return refuse({
              'message':
                  'Die Abtretungserklärung gilt nur ab 10.03.2026 und deckt '
                  'den Rechnungszeitraum nicht ab.',
              'reason': 'assignment_not_covered',
              'validFrom': '2026-03-10',
            });
          }
          if (data['overrideBudget'] != true) {
            return refuse({
              'message': 'Die Rechnung übersteigt das verfügbare Budget.',
              'reason': 'budget_exceeded',
              'totalCents': 21000,
              'budgetCents': 13100,
            });
          }
          return handler.resolve(ok(_invoice('issued')));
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
            'items': [_invoice('draft')],
          }),
          '/invoices/inv-1' => ok(_invoice('draft')),
          _ => ok({'items': []}),
        });
      },
    ),
  );
  return (
    state: AppState(
      api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
    ),
    issued: issued,
  );
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  test('the Abtretung validity round-trips through the API mapping', () {
    final client = clientFromJson({
      'id': 'c1',
      'firstName': 'Karl',
      'lastName': 'Kunde',
      'birthDate': '1940-01-01',
      'assignmentValidFrom': '2026-01-01T00:00:00Z',
    });
    expect(client.assignmentValidFrom, DateTime(2026, 1, 1));
    expect(client.assignmentValidUntil, isNull);
    final json = clientToJson(client);
    expect(json['assignmentValidFrom'], '2026-01-01');
    expect(json.containsKey('assignmentValidUntil'), isTrue);
    expect(json['assignmentValidUntil'], isNull);
  });

  testWidgets('issuing outside the Abtretung asks for confirmation first', (
    tester,
  ) async {
    final live = _live();
    addTearDown(live.state.dispose);
    await tester.runAsync(() => live.state.connect('office@matthias.de', 'pw'));
    tester.view.physicalSize = const Size(1200, 1600);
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

    await tester.ensureVisible(find.text('Ausstellen'));
    await tester.tap(find.text('Ausstellen'));
    await tester.pumpAndSettle();
    expect(find.text('Abtretung prüfen'), findsOneWidget);
    expect(find.textContaining('gilt nur ab 10.03.2026'), findsOneWidget);
    expect(tester.takeException(), isNull);

    await tester.tap(find.text('An Pflegekasse ausstellen'));
    await tester.pumpAndSettle();
    expect(find.text('Budget überschritten'), findsOneWidget);
    await tester.enterText(find.byType(TextField).last, 'Mit PDL geklärt');
    await tester.pump();
    await tester.tap(find.text('Trotzdem ausstellen'));
    await tester.pumpAndSettle();

    expect(live.issued, hasLength(3));
    expect(live.issued.last['confirmAssignment'], isTrue);
    expect(live.issued.last['overrideReason'], 'Mit PDL geklärt');
    expect(live.state.invoices.single.status, 'issued');
  });
}
